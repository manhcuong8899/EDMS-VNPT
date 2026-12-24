// Package audit ghi NHẬT KÝ BĂM MÓC XÍCH (append-only) vào nhat_ky_thao_tac.
//
// bam = SHA256( canonical(nội_dung) || bam_truoc ) — tính ở Go (ADR-002: KHÔNG đặt
// thuật toán băm trong CSDL). Ghi trong CÙNG giao dịch nghiệp vụ (DEV-01 §4).
package audit

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
)

// Thucthi là giao diện chung cho *pgxpool.Pool và pgx.Tx.
type Thucthi interface {
	QueryRow(ctx context.Context, sql string, args ...any) pgx.Row
	Exec(ctx context.Context, sql string, args ...any) (pgconn.CommandTag, error)
}

// batDau là giao diện mở giao dịch — thoả bởi cả *pgxpool.Pool và pgx.Tx.
type batDau interface {
	Begin(ctx context.Context) (pgx.Tx, error)
}

// Khoá advisory tuần tự hoá việc NỐI CHUỖI băm theo TỪNG bảng (M-1): tránh hai ghi
// đồng thời cùng đọc một "băm cuối" rồi rẽ nhánh chuỗi. Hằng số cố định theo bảng.
const (
	khoaChuoiThaoTac int64 = 0x6e6b7474 // 'nktt' — nhat_ky_thao_tac
	khoaChuoiTruyCap int64 = 0x6e6b7463 // 'nktc' — nhat_ky_truy_cap
)

// trongGiaoDich chạy fn trong MỘT giao dịch: nếu ex mở được giao dịch (pool/tx) thì
// begin/commit để advisory_xact_lock có hiệu lực tới hết giao dịch; nếu không thì chạy
// trực tiếp (chỉ dùng cho adapter không chuẩn). Lồng trong giao dịch nghiệp vụ vẫn an
// toàn: khoá do pg_advisory_xact_lock giữ tới khi giao dịch GỐC kết thúc.
func trongGiaoDich(ctx context.Context, ex Thucthi, fn func(q Thucthi) error) error {
	b, ok := ex.(batDau)
	if !ok {
		return fn(ex)
	}
	tx, err := b.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)
	if err := fn(tx); err != nil {
		return err
	}
	return tx.Commit(ctx)
}

// BanGhiThaoTac là một bản ghi nhật ký nghiệp vụ.
type BanGhiThaoTac struct {
	NguoiDungID  *int64
	TenDangNhap  string
	HanhDong     string
	LoaiDoiTuong string
	IDDoiTuong   string
	DuAnID       *int64
	GiaTriTruoc  any
	GiaTriSau    any
	IP           string
}

// GhiThaoTac nối một bản ghi vào móc xích và trả về băm vừa ghi.
// Tuần tự hoá bằng pg_advisory_xact_lock để ghi đồng thời KHÔNG rẽ nhánh chuỗi (M-1).
func GhiThaoTac(ctx context.Context, ex Thucthi, b BanGhiThaoTac) (string, error) {
	var bam string
	err := trongGiaoDich(ctx, ex, func(q Thucthi) error {
		// Khoá tuần tự chuỗi (giữ tới hết giao dịch) TRƯỚC khi đọc băm cuối + chèn.
		if _, err := q.Exec(ctx, "select pg_advisory_xact_lock($1)", khoaChuoiThaoTac); err != nil {
			return err
		}
		var bamTruoc *string
		// Băm bản ghi liền trước (NULL cho bản ghi đầu tiên).
		row := q.QueryRow(ctx, "select bam from nhat_ky_thao_tac order by id desc limit 1")
		var bt string
		switch err := row.Scan(&bt); err {
		case nil:
			bamTruoc = &bt
		case pgx.ErrNoRows:
			// chuỗi rỗng — bản ghi đầu
		default:
			return err
		}

		truoc := jsonBytes(b.GiaTriTruoc)
		sau := jsonBytes(b.GiaTriSau)
		// Băm trên dạng CHÍNH TẮC (canonical) của nội dung JSON để kiểm toàn vẹn khớp lại
		// được dù PostgreSQL chuẩn hoá jsonb (thứ tự khoá/khoảng trắng) khác bytes gốc.
		bam = tinhBamThaoTac(contentThaoTac(b), bamTruoc)

		_, err := q.Exec(ctx, `insert into nhat_ky_thao_tac(
			nguoi_dung_id, ten_dang_nhap, hanh_dong, loai_doi_tuong, id_doi_tuong,
			du_an_id, gia_tri_truoc, gia_tri_sau, ip, bam_truoc, bam)
			values($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11)`,
			b.NguoiDungID, nullNeuRong(b.TenDangNhap), b.HanhDong, nullNeuRong(b.LoaiDoiTuong),
			nullNeuRong(b.IDDoiTuong), b.DuAnID, truoc, sau, nullNeuRong(b.IP), bamTruoc, bam)
		return err
	})
	if err != nil {
		return "", err
	}
	return bam, nil
}

// contentThaoTac gom các trường NỘI DUNG (không gồm thời điểm/băm) của một bản ghi
// thao tác thành dạng chính tắc để băm. truoc/sau dùng chính tắc JSON (canonicalJSON)
// nên tính lại từ jsonb đã chuẩn hoá vẫn khớp.
func contentThaoTac(b BanGhiThaoTac) []byte {
	canon, _ := json.Marshal(struct {
		N  *int64          `json:"nguoiDungId"`
		T  string          `json:"tenDangNhap"`
		H  string          `json:"hanhDong"`
		L  string          `json:"loaiDoiTuong"`
		ID string          `json:"idDoiTuong"`
		D  *int64          `json:"duAnId"`
		Tr json.RawMessage `json:"truoc"`
		Sa json.RawMessage `json:"sau"`
	}{b.NguoiDungID, b.TenDangNhap, b.HanhDong, b.LoaiDoiTuong, b.IDDoiTuong, b.DuAnID,
		canonicalJSON(b.GiaTriTruoc), canonicalJSON(b.GiaTriSau)})
	return canon
}

func tinhBamThaoTac(content []byte, bamTruoc *string) string {
	h := sha256.New()
	h.Write(content)
	if bamTruoc != nil {
		h.Write([]byte(*bamTruoc))
	}
	return hex.EncodeToString(h.Sum(nil))
}

// canonicalJSON chuẩn hoá một giá trị JSON về dạng độc lập với cách biểu diễn: marshal
// → unmarshal → marshal (Go sắp khoá map theo thứ tự chữ cái). Nhờ đó nội dung lấy lại
// từ jsonb (PostgreSQL chuẩn hoá khác) vẫn sinh cùng chuỗi chính tắc → băm khớp.
func canonicalJSON(v any) json.RawMessage {
	raw := jsonBytes(v)
	if len(raw) == 0 {
		return json.RawMessage("null")
	}
	var tmp any
	if err := json.Unmarshal(raw, &tmp); err != nil {
		return json.RawMessage("null")
	}
	out, err := json.Marshal(tmp)
	if err != nil {
		return json.RawMessage("null")
	}
	return out
}

func jsonBytes(v any) []byte {
	if v == nil {
		return nil
	}
	switch t := v.(type) {
	case json.RawMessage:
		return t
	case []byte:
		return t
	}
	b, _ := json.Marshal(v)
	return b
}

func nullNeuRong(s string) any {
	if s == "" {
		return nil
	}
	return s
}

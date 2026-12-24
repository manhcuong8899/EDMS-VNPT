package audit

import (
	"context"
	"time"

	"github.com/jackc/pgx/v5"
)

// Truyvan là giao diện đọc dùng cho AuditVerifier (thoả bởi *pgxpool.Pool/pgx.Tx).
type Truyvan interface {
	Query(ctx context.Context, sql string, args ...any) (pgx.Rows, error)
}

// KetQuaKiemToan là kết quả kiểm tra toàn vẹn một bảng nhật ký băm móc xích.
type KetQuaKiemToan struct {
	ToanVen   bool
	SoBanGhi  int
	ViTriLech *int64 // id bản ghi ĐẦU TIÊN phát hiện lệch (nil nếu toàn vẹn)
	LyDo      string // mô tả ngắn chỗ lệch (rỗng nếu toàn vẹn)
}

// KiemToanThaoTac tính LẠI chuỗi băm của nhat_ky_thao_tac trong [tu,den] và đối chiếu
// với băm + móc xích đã lưu. Phát hiện: sửa nội dung (băm tính lại khác), gãy móc xích
// (bam_truoc không trỏ bản ghi liền trước), hoặc xoá bản ghi giữa chuỗi.
//
// tu/den là nil → không giới hạn. Kiểm toàn bộ chuỗi (từ bản ghi đầu) để băm_truoc của
// bản ghi đầu khoảng cũng được xác thực liên tục.
func KiemToanThaoTac(ctx context.Context, q Truyvan, tu, den *time.Time) (KetQuaKiemToan, error) {
	rows, err := q.Query(ctx, `
		select id, nguoi_dung_id, ten_dang_nhap, hanh_dong, loai_doi_tuong, id_doi_tuong,
		       du_an_id, gia_tri_truoc, gia_tri_sau, bam_truoc, bam
		from nhat_ky_thao_tac
		where ($1::timestamptz is null or thoi_diem >= $1)
		  and ($2::timestamptz is null or thoi_diem <= $2)
		order by id`, tu, den)
	if err != nil {
		return KetQuaKiemToan{}, err
	}
	defer rows.Close()

	var prevBam *string
	var soBanGhi int
	for rows.Next() {
		var id int64
		var b BanGhiThaoTac
		var tenDN, loaiDT, idDT *string
		var truoc, sau []byte
		var bamTruoc, bam *string
		if err := rows.Scan(&id, &b.NguoiDungID, &tenDN, &b.HanhDong, &loaiDT, &idDT,
			&b.DuAnID, &truoc, &sau, &bamTruoc, &bam); err != nil {
			return KetQuaKiemToan{}, err
		}
		b.TenDangNhap = deref(tenDN)
		b.LoaiDoiTuong = deref(loaiDT)
		b.IDDoiTuong = deref(idDT)
		b.GiaTriTruoc = jsonHoacNil(truoc)
		b.GiaTriSau = jsonHoacNil(sau)
		soBanGhi++

		if !mocXichKhop(prevBam, bamTruoc) {
			return lech(id, soBanGhi, "móc xích gãy: bam_truoc không trỏ bản ghi liền trước"), nil
		}
		tinh := tinhBamThaoTac(contentThaoTac(b), bamTruoc)
		if bam == nil || tinh != *bam {
			return lech(id, soBanGhi, "băm tính lại khác băm đã lưu (nội dung bị sửa)"), nil
		}
		prevBam = bam
	}
	if err := rows.Err(); err != nil {
		return KetQuaKiemToan{}, err
	}
	return KetQuaKiemToan{ToanVen: true, SoBanGhi: soBanGhi}, nil
}

// KiemToanTruyCap kiểm toàn vẹn chuỗi băm của nhat_ky_truy_cap.
func KiemToanTruyCap(ctx context.Context, q Truyvan, tu, den *time.Time) (KetQuaKiemToan, error) {
	rows, err := q.Query(ctx, `
		select id, nguoi_dung_id, ten_dang_nhap, hanh_dong, ip, user_agent, bam_truoc, bam
		from nhat_ky_truy_cap
		where ($1::timestamptz is null or thoi_diem >= $1)
		  and ($2::timestamptz is null or thoi_diem <= $2)
		order by id`, tu, den)
	if err != nil {
		return KetQuaKiemToan{}, err
	}
	defer rows.Close()

	var prevBam *string
	var soBanGhi int
	for rows.Next() {
		var id int64
		var b BanGhiTruyCap
		var tenDN, ip, ua, bamTruoc, bam *string
		if err := rows.Scan(&id, &b.NguoiDungID, &tenDN, &b.HanhDong, &ip, &ua, &bamTruoc, &bam); err != nil {
			return KetQuaKiemToan{}, err
		}
		b.TenDangNhap = deref(tenDN)
		b.IP = deref(ip)
		b.UserAgent = deref(ua)
		soBanGhi++
		if !mocXichKhop(prevBam, bamTruoc) {
			return lech(id, soBanGhi, "móc xích gãy: bam_truoc không trỏ bản ghi liền trước"), nil
		}
		tinh := tinhBamTruyCap(contentTruyCap(b), bamTruoc)
		if bam == nil || tinh != *bam {
			return lech(id, soBanGhi, "băm tính lại khác băm đã lưu (nội dung bị sửa)"), nil
		}
		prevBam = bam
	}
	if err := rows.Err(); err != nil {
		return KetQuaKiemToan{}, err
	}
	return KetQuaKiemToan{ToanVen: true, SoBanGhi: soBanGhi}, nil
}

func mocXichKhop(prev, bamTruoc *string) bool {
	if prev == nil {
		return bamTruoc == nil
	}
	return bamTruoc != nil && *bamTruoc == *prev
}

func lech(id int64, soBanGhi int, lyDo string) KetQuaKiemToan {
	idCopy := id
	return KetQuaKiemToan{ToanVen: false, SoBanGhi: soBanGhi, ViTriLech: &idCopy, LyDo: lyDo}
}

func deref(s *string) string {
	if s == nil {
		return ""
	}
	return *s
}

func jsonHoacNil(b []byte) any {
	if len(b) == 0 {
		return nil
	}
	return b
}

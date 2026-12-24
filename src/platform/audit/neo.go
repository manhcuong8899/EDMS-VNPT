package audit

import (
	"context"
	"encoding/json"
)

// Neo chốt một ĐIỂM NEO (anchor) cho bảng nhật ký: lưu băm gốc (băm của bản ghi cuối
// khoảng) + số bản ghi vào neo_nhat_ky (append-only). Chữ ký TSA (RFC 3161) để KHUNG —
// bangChung ghi rõ là mô phỏng; tích hợp TSA thật để lại (SD-02 §5.1, F-S2-05).
//
// Đối chiếu neo với chuỗi tính lại cho phép phát hiện giả mạo mà "tính lại chuỗi" đơn
// thuần có thể bỏ sót (nếu kẻ tấn công băm lại toàn chuỗi): neo đã cố định băm_gốc tại
// thời điểm neo nên băm_gốc mới sẽ lệch neo.
func Neo(ctx context.Context, ex Thucthi, bang, nguonNeo string, nguoiTaoID *int64) (coNeo bool, err error) {
	if bang != "nhat_ky_thao_tac" && bang != "nhat_ky_truy_cap" {
		return false, errBangNeoSai
	}
	// Lấy khoảng chưa neo: từ (den_id neo gần nhất + 1) tới id lớn nhất hiện có.
	var tuID int64 = 0
	_ = ex.QueryRow(ctx, "select coalesce(max(den_id),0) from neo_nhat_ky where bang=$1", bang).Scan(&tuID)
	tuID++

	var denID, soBanGhi int64
	var bamGoc *string
	row := ex.QueryRow(ctx,
		"select coalesce(max(id),0), count(*), (array_agg(bam order by id desc))[1] from "+bangAnToan(bang)+" where id >= $1", tuID)
	if err := row.Scan(&denID, &soBanGhi, &bamGoc); err != nil {
		return false, err
	}
	if soBanGhi == 0 || bamGoc == nil {
		return false, nil // không có bản ghi mới để neo
	}
	bangChung, _ := json.Marshal(map[string]any{
		"tsa":    "MÔ PHỎNG — chưa tích hợp TSA RFC 3161 thật (F-S2-05)",
		"nguon":  nguonNeo,
		"so_ban": soBanGhi,
	})
	_, err = ex.Exec(ctx, `insert into neo_nhat_ky(
		bang, tu_id, den_id, so_ban_ghi, bam_goc, nguon_neo, bang_chung, nguoi_tao_id)
		values($1,$2,$3,$4,$5,$6,$7,$8)`,
		bang, tuID, denID, soBanGhi, *bamGoc, nguonNeo, bangChung, nguoiTaoID)
	if err != nil {
		return false, err
	}
	return true, nil
}

// bangAnToan trả tên bảng đã kiểm (whitelist) để nội suy an toàn vào câu lệnh.
func bangAnToan(bang string) string {
	switch bang {
	case "nhat_ky_thao_tac":
		return "nhat_ky_thao_tac"
	case "nhat_ky_truy_cap":
		return "nhat_ky_truy_cap"
	}
	return "nhat_ky_thao_tac"
}

type loiNeo string

func (e loiNeo) Error() string { return string(e) }

const errBangNeoSai = loiNeo("bảng neo không hợp lệ")

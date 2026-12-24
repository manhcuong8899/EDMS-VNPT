// Package binhluan là GÓI API CÔNG KHAI của module bình luận & ý kiến kiểm tra (SD-02 §4).
// Phơi Module lắp sẵn, khai báo quyền (nhóm II.4 ý kiến + II.6 bình luận trực tiếp), và nối
// route gồm endpoint SSE một chiều (bọc secmw + phiên ở bootstrap).
package binhluan

import (
	"net/http"

	"github.com/jackc/pgx/v5/pgxpool"

	"edms/src/modules/binhluan/internal/application"
	"edms/src/modules/binhluan/internal/infrastructure"
	"edms/src/modules/binhluan/internal/presentation"
	"edms/src/modules/phanquyen/phanquyen"
	"edms/src/platform/sse"
)

// Module lắp ráp nội bộ module bình luận và phơi cổng công khai.
type Module struct {
	svc *application.Service
}

// Moi lắp ráp module bình luận. hub là hub SSE dùng chung toàn hệ; tb thoả Notifier
// (thongbao.Module) — có thể nil nếu chưa dùng thông báo cho nhắc tên.
func Moi(pool *pgxpool.Pool, hub *sse.Hub, tb application.Notifier) *Module {
	repo := infrastructure.New(pool)
	return &Module{svc: application.New(repo, hub, tb)}
}

// QuyenCuaModule khai báo quyền của module (REQ-09) — nhóm II.4 (ý kiến) + II.6 (bình luận).
func (m *Module) QuyenCuaModule() []phanquyen.MoTaQuyen {
	q := func(ma, nhom, tt, mo string) phanquyen.MoTaQuyen {
		return phanquyen.MoTaQuyen{Ma: ma, PhanHe: "II", Nhom: nhom, ThaoTac: tt, MoTa: mo, Module: "binhluan", LoaiDoiTuong: "DOC"}
	}
	return []phanquyen.MoTaQuyen{
		// II.4 Ý kiến kiểm tra (thẩm định).
		q("PERM.II.4.VIEW", "II.4", "VIEW", "Ý kiến kiểm tra — Xem / Tra cứu"),
		q("PERM.II.4.CREATE", "II.4", "CREATE", "Ý kiến kiểm tra — Thêm / Tạo mới"),
		q("PERM.II.4.UPDATE", "II.4", "UPDATE", "Ý kiến kiểm tra — Sửa / Cập nhật / Cấu hình"),
		q("PERM.II.4.REVIEW_ADD", "II.4", "REVIEW_ADD", "Ý kiến kiểm tra — Thêm ý kiến"),
		q("PERM.II.4.REVIEW_EDIT", "II.4", "REVIEW_EDIT", "Ý kiến kiểm tra — Sửa ý kiến"),
		q("PERM.II.4.REVIEW_DELETE", "II.4", "REVIEW_DELETE", "Ý kiến kiểm tra — Xoá ý kiến"),
		q("PERM.II.4.REVIEW_REPLY", "II.4", "REVIEW_REPLY", "Ý kiến kiểm tra — Phản hồi ý kiến"),
		q("PERM.II.4.REVIEW_CLOSE", "II.4", "REVIEW_CLOSE", "Ý kiến kiểm tra — Đóng / Mở lại ý kiến"),
		q("PERM.II.4.EXPORT", "II.4", "EXPORT", "Ý kiến kiểm tra — Export phiếu ý kiến"),
		// II.6 Bình luận trực tiếp trên tài liệu.
		q("PERM.II.6.UPDATE", "II.6", "UPDATE", "Bình luận — Sửa / Cập nhật / Cấu hình"),
		q("PERM.II.6.COMMENT_ADD", "II.6", "COMMENT_ADD", "Bình luận — Thêm bình luận trên tài liệu"),
		q("PERM.II.6.COMMENT_EDIT", "II.6", "COMMENT_EDIT", "Bình luận — Sửa bình luận"),
		q("PERM.II.6.COMMENT_DELETE", "II.6", "COMMENT_DELETE", "Bình luận — Xoá bình luận"),
		q("PERM.II.6.COMMENT_REPLY", "II.6", "COMMENT_REPLY", "Bình luận — Trả lời / nhắc tên"),
		q("PERM.II.6.COMMENT_ASSIGN", "II.6", "COMMENT_ASSIGN", "Bình luận — Giao người xử lý"),
		q("PERM.II.6.COMMENT_SCOPE", "II.6", "COMMENT_SCOPE", "Bình luận — Đặt phạm vi nhìn thấy"),
		q("PERM.II.6.COMMENT_CLOSE", "II.6", "COMMENT_CLOSE", "Bình luận — Đóng / Mở lại bình luận"),
		q("PERM.II.6.COMMENT_VIEW", "II.6", "COMMENT_VIEW", "Bình luận — Xem / lọc bình luận"),
		q("PERM.II.6.COMMENT_LIVE", "II.6", "COMMENT_LIVE", "Bình luận — Nhận bình luận tức thời (SSE)"),
		q("PERM.II.6.COMMENT_CARRY", "II.6", "COMMENT_CARRY", "Bình luận — Chuyển sang phiên bản mới"),
		q("PERM.II.6.COMMENT_CONVERT", "II.6", "COMMENT_CONVERT", "Bình luận — Chuyển thành ý kiến/RFI"),
		q("PERM.II.6.COMMENT_TOGGLE", "II.6", "COMMENT_TOGGLE", "Bình luận — Bật / Tắt bình luận"),
		q("PERM.II.6.EXPORT", "II.6", "EXPORT", "Bình luận — Xuất PDF / bảng tổng hợp bình luận"),
		q("PERM.II.6.IMPORT", "II.6", "IMPORT", "Bình luận — Nhập bình luận (BCF)"),
	}
}

// DangKyHTTP nối route của module (pdp lấy từ module phân quyền).
func (m *Module) DangKyHTTP(mux *http.ServeMux, pdp phanquyen.PDP) {
	h := presentation.New(m.svc, pdp)
	// Bình luận trực tiếp (II.6).
	mux.HandleFunc("POST /tai-lieu/{id}/binh-luan", h.ThemBinhLuan)
	mux.HandleFunc("GET /tai-lieu/{id}/binh-luan", h.DanhSach)
	mux.HandleFunc("GET /tai-lieu/{id}/binh-luan/stream", h.Stream)
	mux.HandleFunc("PUT /binh-luan/{id}", h.SuaBinhLuan)
	mux.HandleFunc("DELETE /binh-luan/{id}", h.XoaBinhLuan)
	mux.HandleFunc("POST /binh-luan/{id}/dong-mo", h.DongMoBinhLuan)
	// Ý kiến kiểm tra (II.4).
	mux.HandleFunc("POST /bo-ho-so/{id}/y-kien", h.ThemYKien)
	mux.HandleFunc("POST /y-kien/{id}/dong-mo", h.DongMoYKien)
}

// DichVu trả service nội bộ (phục vụ kiểm thử tích hợp cùng gói kiểm thử).
func (m *Module) DichVu() *application.Service { return m.svc }

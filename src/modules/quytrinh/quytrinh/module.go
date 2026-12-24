// Package quytrinh là GÓI API CÔNG KHAI của module máy quy trình tự xây (ADR-014).
// Phơi Module lắp sẵn, khai báo quyền (nhóm II.* trình/xử lý/điều phối + IV.* cấu hình),
// và nối route (bọc secmw ở bootstrap). Dùng lại được cho phân hệ văn bản sau.
package quytrinh

import (
	"net/http"

	"github.com/jackc/pgx/v5/pgxpool"

	"edms/src/modules/phanquyen/phanquyen"
	"edms/src/modules/quytrinh/internal/application"
	"edms/src/modules/quytrinh/internal/infrastructure"
	"edms/src/modules/quytrinh/internal/presentation"
)

// Module lắp ráp nội bộ module quy trình và phơi cổng công khai.
type Module struct {
	svc *application.Service
}

// Moi lắp ráp module quy trình. org thoả OrgResolver (tochuc.Module), tb thoả Notifier
// (thongbao.Module) — có thể nil nếu chưa dùng thông báo.
func Moi(pool *pgxpool.Pool, org application.OrgResolver, tb application.Notifier) *Module {
	repo := infrastructure.New(pool)
	return &Module{svc: application.New(repo, org, tb)}
}

// QuyenCuaModule khai báo quyền của module (REQ-09) — nhóm II.1/II.2/II.3/II.5 + IV.1/IV.2/IV.3.
func (m *Module) QuyenCuaModule() []phanquyen.MoTaQuyen {
	q := func(ma, nhom, tt, mo string) phanquyen.MoTaQuyen {
		phanHe := "II"
		if len(ma) > 7 && ma[5:7] == "IV" {
			phanHe = "IV"
		}
		return phanquyen.MoTaQuyen{Ma: ma, PhanHe: phanHe, Nhom: nhom, ThaoTac: tt, MoTa: mo, Module: "quytrinh", LoaiDoiTuong: "DOCSET"}
	}
	return []phanquyen.MoTaQuyen{
		q("PERM.II.1.PRECHECK_SUBMIT", "II.1", "PRECHECK_SUBMIT", "Trình bộ hồ sơ — Kiểm tra điều kiện trình"),
		q("PERM.II.1.SUBMIT", "II.1", "SUBMIT", "Trình bộ hồ sơ — Trình vào quy trình"),
		q("PERM.II.1.RESUBMIT", "II.1", "RESUBMIT", "Trình bộ hồ sơ — Trình lại"),
		q("PERM.II.1.RETURN", "II.1", "RETURN", "Trình bộ hồ sơ — Trả lại"),
		q("PERM.II.1.WITHDRAW", "II.1", "WITHDRAW", "Trình bộ hồ sơ — Thu hồi"),
		q("PERM.II.2.VIEW", "II.2", "VIEW", "Việc của tôi — Xem / Tra cứu"),
		q("PERM.II.2.TRACK", "II.2", "TRACK", "Việc của tôi — Theo dõi"),
		q("PERM.II.3.OPEN_TASK", "II.3", "OPEN_TASK", "Xử lý bước kiểm tra – phê duyệt — Mở hồ sơ cần xử lý"),
		q("PERM.II.3.APPROVE_PASS", "II.3", "APPROVE_PASS", "Xử lý bước kiểm tra – phê duyệt — Duyệt Đạt / chuyển bước"),
		q("PERM.II.3.RETURN", "II.3", "RETURN", "Xử lý bước kiểm tra – phê duyệt — Trả lại"),
		q("PERM.II.5.DELEGATE_CREATE", "II.5", "DELEGATE_CREATE", "Điều phối công việc — Tạo uỷ quyền"),
		q("PERM.II.5.DELEGATE_MANAGE", "II.5", "DELEGATE_MANAGE", "Điều phối công việc — Tra cứu / Huỷ uỷ quyền"),
		q("PERM.II.5.VIEW", "II.5", "VIEW", "Điều phối công việc — Xem / Tra cứu"),
		q("PERM.II.5.REASSIGN", "II.5", "REASSIGN", "Điều phối công việc — Chuyển người xử lý"),
		q("PERM.II.5.TRANSFER_LEAD", "II.5", "TRANSFER_LEAD", "Điều phối công việc — Chuyển quyền chủ trì"),
		q("PERM.IV.1.VIEW", "IV.1", "VIEW", "Danh sách quy trình — Xem / Tra cứu"),
		q("PERM.IV.1.CREATE", "IV.1", "CREATE", "Danh sách quy trình — Thêm / Tạo mới"),
		q("PERM.IV.1.UPDATE", "IV.1", "UPDATE", "Danh sách quy trình — Sửa / Cập nhật / Cấu hình"),
		q("PERM.IV.1.TOGGLE_ACTIVE", "IV.1", "TOGGLE_ACTIVE", "Danh sách quy trình — Kích hoạt / Ngừng sử dụng"),
		q("PERM.IV.1.DELETE", "IV.1", "DELETE", "Danh sách quy trình — Xoá / Gỡ"),
		q("PERM.IV.2.CREATE", "IV.2", "CREATE", "Cấu hình bước quy trình — Thêm / Tạo mới"),
		q("PERM.IV.2.UPDATE", "IV.2", "UPDATE", "Cấu hình bước quy trình — Sửa / Cập nhật / Cấu hình"),
		q("PERM.IV.2.DELETE", "IV.2", "DELETE", "Cấu hình bước quy trình — Xoá / Gỡ"),
		q("PERM.IV.2.RESUBMIT", "IV.2", "RESUBMIT", "Cấu hình bước quy trình — Trình lại"),
		q("PERM.IV.2.RETURN", "IV.2", "RETURN", "Cấu hình bước quy trình — Trả lại"),
		q("PERM.IV.2.VALIDATE", "IV.2", "VALIDATE", "Cấu hình bước quy trình — Kiểm tra hợp lệ"),
		q("PERM.IV.3.SUBMIT", "IV.3", "SUBMIT", "Áp dụng quy trình cho dự án — Trình vào quy trình"),
		q("PERM.IV.3.UPDATE", "IV.3", "UPDATE", "Áp dụng quy trình cho dự án — Sửa / Cập nhật / Cấu hình"),
		q("PERM.IV.3.IMPORT_EXCEL", "IV.3", "IMPORT_EXCEL", "Áp dụng quy trình cho dự án — Nhập Excel / Nhập dữ liệu"),
		q("PERM.IV.3.EXPORT_EXCEL", "IV.3", "EXPORT_EXCEL", "Áp dụng quy trình cho dự án — Xuất Excel / Export"),
	}
}

// DangKyHTTP nối route của module (pdp lấy từ module phân quyền).
func (m *Module) DangKyHTTP(mux *http.ServeMux, pdp phanquyen.PDP) {
	h := presentation.New(m.svc, pdp)
	// Cấu hình định nghĩa (IV).
	mux.HandleFunc("POST /quy-trinh", h.TaoDinhNghia)
	mux.HandleFunc("POST /quy-trinh/tra-cuu", h.DanhSachDinhNghia)
	mux.HandleFunc("GET /quy-trinh/{id}", h.ChiTietDinhNghia)
	mux.HandleFunc("POST /quy-trinh/{id}/buoc", h.ThemBuoc)
	mux.HandleFunc("PUT /quy-trinh/{id}/buoc/{buocId}", h.SuaBuoc)
	mux.HandleFunc("DELETE /quy-trinh/{id}/buoc/{buocId}", h.XoaBuoc)
	mux.HandleFunc("POST /quy-trinh/{id}/chuyen-tiep", h.ThemChuyenTiep)
	mux.HandleFunc("DELETE /quy-trinh/{id}/chuyen-tiep/{ctId}", h.XoaChuyenTiep)
	mux.HandleFunc("POST /quy-trinh/{id}/phien-ban-moi", h.NhanBanDinhNghia)
	mux.HandleFunc("POST /quy-trinh/{id}/kich-hoat", h.KichHoat)
	// Gán quy trình cho dự án / bộ hồ sơ (IV.3).
	mux.HandleFunc("PUT /du-an/{id}/quy-trinh", h.GanQuyTrinhDuAn)
	mux.HandleFunc("PUT /bo-ho-so/{id}/quy-trinh", h.GanQuyTrinhBo)
	// Theo dõi tiến trình thể hiện (II.2).
	mux.HandleFunc("GET /bo-ho-so/{id}/the-hien", h.TienTrinhBo)
	// Trình / xử lý (II).
	mux.HandleFunc("POST /bo-ho-so/{id}/trinh", h.Trinh)
	mux.HandleFunc("POST /bo-ho-so/{id}/trinh-lai", h.TrinhLai)
	mux.HandleFunc("POST /nhiem-vu/tra-cuu", h.ViecCuaToi)
	mux.HandleFunc("GET /nhiem-vu/{id}", h.MoNhiemVu)
	mux.HandleFunc("POST /nhiem-vu/{id}/ket-luan", h.KetLuan)
	// Uỷ quyền / điều phối (II.5).
	mux.HandleFunc("POST /uy-quyen", h.TaoUyQuyen)
	mux.HandleFunc("DELETE /uy-quyen/{id}", h.HuyUyQuyen)
	mux.HandleFunc("POST /nhiem-vu/{id}/chuyen-nguoi", h.ChuyenNguoiXuLy)
}

// Dịch vụ trả service nội bộ (phục vụ kiểm thử tích hợp cùng gói kiểm thử).
func (m *Module) DichVu() *application.Service { return m.svc }

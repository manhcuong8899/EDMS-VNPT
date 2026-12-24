// Package hoso là GÓI API CÔNG KHAI của module hồ sơ/tài liệu (SD-02 §nghiệp vụ).
// Phơi Module lắp sẵn, cổng khai báo quyền (nhóm I.*), bộ phân giải thư mục cho PDP, và nối route.
package hoso

import (
	"context"
	"net/http"

	"github.com/jackc/pgx/v5/pgxpool"

	"edms/src/modules/hoso/internal/application"
	"edms/src/modules/hoso/internal/infrastructure"
	"edms/src/modules/hoso/internal/presentation"
	"edms/src/modules/phanquyen/phanquyen"
	"edms/src/platform/baomat"
)

// Module lắp ráp nội bộ module hồ sơ và phơi cổng công khai.
type Module struct {
	svc    *application.Service
	thuMuc *infrastructure.ThuMucRepo
	tv     *infrastructure.ThanhVienRepo
	khoa   *baomat.Khoa
	tep    application.TepGateway
}

// Moi lắp ráp module hồ sơ (constructor injection — DEV-01 §3).
// tep là cổng tải xuống tệp (tep.Module.DichVu()). khoa dùng ký URL tải xuống (HMAC).
func Moi(pool *pgxpool.Pool, tep application.TepGateway, khoa *baomat.Khoa) *Module {
	duAnRepo := infrastructure.NewDuAnRepo(pool)
	thuMucRepo := infrastructure.NewThuMucRepo(pool)
	boHoSoRepo := infrastructure.NewBoHoSoRepo(pool)
	taiLieuRepo := infrastructure.NewTaiLieuRepo(pool)
	tvRepo := infrastructure.NewThanhVienRepo(pool)
	svc := application.New(duAnRepo, thuMucRepo, boHoSoRepo, taiLieuRepo, tep)
	return &Module{svc: svc, thuMuc: thuMucRepo, tv: tvRepo, khoa: khoa, tep: tep}
}

// DuongDanThuMuc phân giải đường dẫn ltree thư mục theo id — thoả phanquyen.PhanGiaiThuMuc
// (cho phạm vi FOLDER/DOC của PDP). Gắn vào PDP ở bootstrap qua pqMod.DatPhanGiaiThuMuc.
func (m *Module) DuongDanThuMuc(ctx context.Context, ids []int64) (map[int64]string, error) {
	return m.thuMuc.DuongDanThuMuc(ctx, ids)
}

// QuyenCuaModule khai báo quyền của module (REQ-09) — nhóm I.1/I.3/I.4/I.5/I.6/I.7.
func (m *Module) QuyenCuaModule() []phanquyen.MoTaQuyen {
	q := func(ma, phanHe, nhom, tt, mo, loai string) phanquyen.MoTaQuyen {
		return phanquyen.MoTaQuyen{Ma: ma, PhanHe: phanHe, Nhom: nhom, ThaoTac: tt, MoTa: mo, Module: "hoso", LoaiDoiTuong: loai}
	}
	return []phanquyen.MoTaQuyen{
		// I.1 Dự án
		q("PERM.I.1.VIEW", "I", "I.1", "VIEW", "Dự án — Xem / Tra cứu", "PROJECT"),
		// I.2 Thành viên dự án (nhập/xuất Excel)
		q("PERM.I.2.IMPORT_EXCEL", "I", "I.2", "IMPORT_EXCEL", "Thành viên dự án — Nhập Excel", "PROJECT"),
		q("PERM.I.2.EXPORT_EXCEL", "I", "I.2", "EXPORT_EXCEL", "Thành viên dự án — Xuất Excel", "PROJECT"),
		q("PERM.I.1.CREATE_PROJECT", "I", "I.1", "CREATE_PROJECT", "Dự án — Khởi tạo", "PROJECT"),
		q("PERM.I.1.UPDATE", "I", "I.1", "UPDATE", "Dự án — Cập nhật", "PROJECT"),
		q("PERM.I.1.CHANGE_STATE", "I", "I.1", "CHANGE_STATE", "Dự án — Chuyển trạng thái", "PROJECT"),
		q("PERM.I.1.EXPORT_EXCEL", "I", "I.1", "EXPORT_EXCEL", "Dự án — Xuất Excel", "PROJECT"),
		// I.3 Cây thư mục
		q("PERM.I.3.VIEW", "I", "I.3", "VIEW", "Cây thư mục — Xem", "FOLDER"),
		q("PERM.I.3.CREATE", "I", "I.3", "CREATE", "Cây thư mục — Thêm thư mục", "FOLDER"),
		q("PERM.I.3.UPDATE", "I", "I.3", "UPDATE", "Cây thư mục — Sửa / Di chuyển", "FOLDER"),
		q("PERM.I.3.DELETE", "I", "I.3", "DELETE", "Cây thư mục — Xoá thư mục", "FOLDER"),
		// I.4 Phân quyền thư mục
		q("PERM.I.4.VIEW", "I", "I.4", "VIEW", "Phân quyền thư mục — Xem", "FOLDER"),
		q("PERM.I.4.CREATE", "I", "I.4", "CREATE", "Phân quyền thư mục — Thêm quyền", "FOLDER"),
		q("PERM.I.4.UPDATE", "I", "I.4", "UPDATE", "Phân quyền thư mục — Sửa / Thu hồi", "FOLDER"),
		q("PERM.I.4.INHERIT_TOGGLE", "I", "I.4", "INHERIT_TOGGLE", "Phân quyền thư mục — Ngắt / Khôi phục kế thừa", "FOLDER"),
		// I.5 Bộ hồ sơ
		q("PERM.I.5.VIEW", "I", "I.5", "VIEW", "Bộ hồ sơ — Xem / Tra cứu", "DOCSET"),
		q("PERM.I.5.CREATE", "I", "I.5", "CREATE", "Bộ hồ sơ — Thêm", "DOCSET"),
		q("PERM.I.5.UPDATE", "I", "I.5", "UPDATE", "Bộ hồ sơ — Cập nhật", "DOCSET"),
		q("PERM.I.5.TOGGLE_ACTIVE", "I", "I.5", "TOGGLE_ACTIVE", "Bộ hồ sơ — Kích hoạt / Ngừng", "DOCSET"),
		q("PERM.I.5.DELETE", "I", "I.5", "DELETE", "Bộ hồ sơ — Xoá", "DOCSET"),
		q("PERM.I.5.DISCARD", "I", "I.5", "DISCARD", "Bộ hồ sơ — Huỷ bản nháp", "DOCSET"),
		q("PERM.I.5.MANAGE", "I", "I.5", "MANAGE", "Bộ hồ sơ — Quản lý mục con", "DOCSET"),
		q("PERM.I.5.EXPORT_EXCEL", "I", "I.5", "EXPORT_EXCEL", "Bộ hồ sơ — Xuất Excel", "DOCSET"),
		// I.6 Tài liệu
		q("PERM.I.6.VIEW", "I", "I.6", "VIEW", "Tài liệu — Xem / Tra cứu", "DOC"),
		q("PERM.I.6.UPLOAD", "I", "I.6", "UPLOAD", "Tài liệu — Tải lên / Phiên bản mới", "DOC"),
		q("PERM.I.6.UPDATE", "I", "I.6", "UPDATE", "Tài liệu — Cập nhật thông tin", "DOC"),
		q("PERM.I.6.DELETE", "I", "I.6", "DELETE", "Tài liệu — Xoá", "DOC"),
		q("PERM.I.6.DOWNLOAD", "I", "I.6", "DOWNLOAD", "Tài liệu — Tải xuống", "DOC"),
		q("PERM.I.6.CHECKOUT", "I", "I.6", "CHECKOUT", "Tài liệu — Khoá sửa (check-out)", "DOC"),
		q("PERM.I.6.CHECKIN", "I", "I.6", "CHECKIN", "Tài liệu — Trả tệp (check-in)", "DOC"),
		q("PERM.I.6.FORCE_UNLOCK", "I", "I.6", "FORCE_UNLOCK", "Tài liệu — Buộc mở khoá", "DOC"),
		q("PERM.I.6.PRINT", "I", "I.6", "PRINT", "Tài liệu — In", "DOC"),
		q("PERM.I.6.IMPORT_EXCEL", "I", "I.6", "IMPORT_EXCEL", "Tài liệu — Nhập Excel", "DOC"),
		q("PERM.I.6.EXPORT_EXCEL", "I", "I.6", "EXPORT_EXCEL", "Tài liệu — Xuất Excel", "DOC"),
		q("PERM.I.6.CONFIG", "I", "I.6", "CONFIG", "Tài liệu — Khai báo / Cấu hình", "DOC"),
		// I.7 Phiên bản & lịch sử
		q("PERM.I.7.VIEW", "I", "I.7", "VIEW", "Phiên bản & lịch sử — Xem", "DOC"),
		q("PERM.I.7.RESTORE_VER", "I", "I.7", "RESTORE_VER", "Phiên bản — Khôi phục phiên bản cũ", "DOC"),
		q("PERM.I.7.COMPARE", "I", "I.7", "COMPARE", "Phiên bản — So sánh", "DOC"),
		q("PERM.I.7.EXPORT_EXCEL", "I", "I.7", "EXPORT_EXCEL", "Lịch sử — Xuất Excel", "DOC"),
	}
}

// DangKyHTTP đăng ký endpoint của module vào mux (pdp lấy từ module phân quyền).
func (m *Module) DangKyHTTP(mux *http.ServeMux, pdp phanquyen.PDP) {
	h := presentation.New(m.svc, pdp, m.tep, m.khoa, m.tv)

	// Dự án (I.1).
	mux.HandleFunc("POST /du-an/tra-cuu", h.TraCuuDuAn)
	mux.HandleFunc("POST /du-an/xuat", h.XuatDuAn)
	mux.HandleFunc("POST /du-an", h.TaoDuAn)
	mux.HandleFunc("GET /du-an/{id}", h.XemDuAn)
	mux.HandleFunc("PUT /du-an/{id}", h.CapNhatDuAn)
	mux.HandleFunc("POST /du-an/{id}/trang-thai", h.DoiTrangThaiDuAn)
	mux.HandleFunc("GET /du-an/{id}/cay-thu-muc", h.CayThuMuc)

	// Thành viên dự án (I.2) — nhập/xuất Excel + tải mẫu.
	mux.HandleFunc("GET /du-an/thanh-vien/mau", h.MauThanhVien)
	mux.HandleFunc("GET /du-an/{id}/thanh-vien/xuat", h.XuatThanhVien)
	mux.HandleFunc("POST /du-an/{id}/thanh-vien/nhap", h.NhapThanhVien)

	// Thư mục (I.3/I.4).
	mux.HandleFunc("POST /thu-muc", h.TaoThuMuc)
	mux.HandleFunc("PUT /thu-muc/{id}", h.SuaThuMuc)
	mux.HandleFunc("DELETE /thu-muc/{id}", h.XoaThuMuc)
	mux.HandleFunc("POST /thu-muc/{id}/ke-thua-quyen", h.KeThuaThuMuc)

	// Bộ hồ sơ (I.5).
	mux.HandleFunc("POST /bo-ho-so/tra-cuu", h.TraCuuBoHoSo)
	mux.HandleFunc("POST /bo-ho-so/xuat", h.XuatBoHoSo)
	mux.HandleFunc("POST /bo-ho-so", h.TaoBoHoSo)
	mux.HandleFunc("GET /bo-ho-so/{id}", h.XemBoHoSo)
	mux.HandleFunc("PUT /bo-ho-so/{id}", h.CapNhatBoHoSo)
	mux.HandleFunc("DELETE /bo-ho-so/{id}", h.XoaBoHoSo)

	// Tài liệu (I.6/I.7).
	mux.HandleFunc("POST /tai-lieu/tra-cuu", h.TraCuuTaiLieu)
	mux.HandleFunc("POST /tai-lieu/xuat", h.XuatTaiLieu)
	mux.HandleFunc("GET /tai-lieu/mau", h.MauTaiLieu)
	mux.HandleFunc("POST /tai-lieu/nhap", h.NhapTaiLieu)
	mux.HandleFunc("POST /tai-lieu", h.TaoTaiLieu)
	mux.HandleFunc("GET /tai-lieu/{id}", h.XemTaiLieu)
	mux.HandleFunc("PUT /tai-lieu/{id}", h.CapNhatTaiLieu)
	mux.HandleFunc("DELETE /tai-lieu/{id}", h.XoaTaiLieu)
	mux.HandleFunc("GET /tai-lieu/{id}/phien-ban", h.DanhSachPhienBan)
	mux.HandleFunc("POST /tai-lieu/{id}/phien-ban", h.ThemPhienBan)
	mux.HandleFunc("POST /tai-lieu/{id}/khoa", h.KhoaTaiLieu)
	mux.HandleFunc("DELETE /tai-lieu/{id}/khoa", h.MoKhoaTaiLieu)

	// Tải xuống tài liệu (I.6.14) — URL ký + stream kiểm quyền máy chủ.
	mux.HandleFunc("GET /tai-lieu/{id}/url-tai", h.URLTai)
	mux.HandleFunc("GET /tai-lieu/{id}/tai-xuong", h.TaiXuong)
}

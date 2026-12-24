package application

import (
	"context"

	"edms/src/modules/phanquyen/internal/domain"
)

// KhaiBaoQuyen — cổng mỗi module hiện thực để tự khai báo quyền (REQ-09).
type KhaiBaoQuyen interface {
	QuyenCuaModule() []domain.MoTaQuyen
}

// PhanGiaiToChuc — phần phụ thuộc tổ chức mà PDP cần (thoả bởi tochuc.Module).
type PhanGiaiToChuc interface {
	DuongDanCacNut(ctx context.Context, ids []int64) (map[int64]string, error)
}

// PhanGiaiThuMuc — phần phụ thuộc thư mục mà PDP cần để dựng phạm vi FOLDER/DOC
// (thoả bởi module hồ sơ). Trả đường dẫn ltree (chuỗi) của các thư mục theo id.
// TUỲ CHỌN: nếu chưa gắn (nil), phạm vi FOLDER/DOC chỉ dựa trên grant PROJECT (an toàn: từ chối thêm).
type PhanGiaiThuMuc interface {
	DuongDanThuMuc(ctx context.Context, ids []int64) (map[int64]string, error)
}

// QuyenRepository — đồng bộ & tra cứu danh mục quyền (registry).
type QuyenRepository interface {
	// Upsert thêm/cập nhật danh mục quyền; trả số bản ghi MỚI thêm.
	Upsert(ctx context.Context, ds []domain.MoTaQuyen) (them int, err error)
	// DanhDauGoBo đánh con_khai_bao=false cho quyền của các module khai báo nhưng
	// không còn trong danh sách giữ; KHÔNG xoá (giữ FK). Trả số bản ghi vừa gỡ.
	DanhDauGoBo(ctx context.Context, modules []string, giuMa []string) (goBo int, err error)
	DanhMuc(ctx context.Context) ([]domain.MoTaQuyen, error)
}

// GanRepository — tra cứu gán vai trò + quyền hiệu lực của người dùng.
type GanRepository interface {
	// GanHieuLucCuaNguoi trả các lần gán (USER trực tiếp + qua GROUP) còn hiệu lực.
	GanHieuLucCuaNguoi(ctx context.Context, nguoiID int64) ([]domain.Gan, error)
	// QuyenCuaVaiTro trả tập quyền (Lớp 1) theo từng vai trò.
	QuyenCuaVaiTro(ctx context.Context, vaiTroIDs []int64) (map[int64]map[string]bool, error)
}

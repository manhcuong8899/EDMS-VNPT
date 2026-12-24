// Package phanquyen là GÓI API CÔNG KHAI của module phân quyền (SD-02 §2):
// PermissionRegistry, PDP, và các kiểu dùng chung liên module.
//
// Các kiểu dữ liệu/interface tiêu thụ nội bộ được ALIAS từ internal để tránh phụ
// thuộc vòng (internal KHÔNG import gói công khai này).
package phanquyen

import (
	"context"

	"edms/src/modules/phanquyen/internal/application"
	"edms/src/modules/phanquyen/internal/domain"
)

// Kiểu dữ liệu liên module (alias domain).
type (
	MoTaQuyen       = domain.MoTaQuyen
	ScopeRef        = domain.ScopeRef
	DataScopeFilter = domain.DataScopeFilter
)

// Interface phần phụ thuộc/khai báo (alias application) — thoả cấu trúc liên module.
type (
	KhaiBaoQuyen   = application.KhaiBaoQuyen
	PhanGiaiToChuc = application.PhanGiaiToChuc
	PhanGiaiThuMuc = application.PhanGiaiThuMuc
)

// PermissionRegistry — cổng công khai đồng bộ danh mục quyền.
type PermissionRegistry interface {
	DangKy(nguon KhaiBaoQuyen)
	DongBo(ctx context.Context) (them, goBo int, err error)
	DanhMuc(ctx context.Context) ([]MoTaQuyen, error)
}

// PDP — cổng công khai quyết định phân quyền.
type PDP interface {
	Can(ctx context.Context, perm string) bool
	Authorize(ctx context.Context, perm string, scope ScopeRef) error
	BuildDataScopeFilter(ctx context.Context, objectType string) (DataScopeFilter, error)
}

// VoiBoNhoGrant gắn bộ nhớ grant theo-yêu-cầu vào ctx để PDP không tra lặp (m4). Gọi ở
// middleware phiên sau khi đã gắn danh tính.
var VoiBoNhoGrant = application.VoiBoNhoGrant

// Package domain chứa kiểu dữ liệu + quy tắc thuần của phân quyền.
// KHÔNG import framework/pgx/http (DEV-01 §1).
package domain

// MoTaQuyen mô tả một quyền do module khai báo (REQ-09).
type MoTaQuyen struct {
	Ma           string
	PhanHe       string
	Nhom         string
	ThaoTac      string
	MoTa         string
	Module       string
	LoaiDoiTuong string
}

// ScopeRef trỏ tới một đối tượng cụ thể để kiểm phạm vi (Lớp 2).
type ScopeRef struct {
	ObjectType string
	ObjectID   int64
}

// DataScopeFilter là mảnh WHERE phạm vi (Lớp 2) đã tham số hoá.
type DataScopeFilter struct {
	SQL      string
	Args     []any
	AllowAll bool
}

// Các loại phạm vi (scope_type) — khớp ràng buộc CHECK của gan_vai_tro.
const (
	ScopeSystem  = "SYSTEM"
	ScopeOrg     = "ORG"
	ScopeProject = "PROJECT"
	ScopeFolder  = "FOLDER"
	ScopeDocset  = "DOCSET"
	ScopeDoc     = "DOC"
)

// Gan là một lần gán vai trò theo phạm vi (Lớp 2) đã phân giải hiệu lực.
type Gan struct {
	VaiTroID  int64
	ScopeType string
	ScopeID   *int64
	KeThua    bool
}

// GrantHieuLuc gộp phạm vi + tập quyền của vai trò, phục vụ quyết định PDP.
type GrantHieuLuc struct {
	Gan   Gan
	Quyen map[string]bool // tập quyền của vai trò này
}

// CoQuyen trả true nếu grant chứa perm.
func (g GrantHieuLuc) CoQuyen(perm string) bool { return g.Quyen[perm] }

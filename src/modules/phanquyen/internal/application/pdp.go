package application

import (
	"context"
	"strings"

	"edms/src/modules/phanquyen/internal/domain"
	"edms/src/platform/danhtinh"
	"edms/src/shared/errs"
)

// PDP hiện thực quyết định phân quyền hai lớp (SD-02 §2.3).
// Mọi phạm vi suy từ danh tính phiên trong ctx (danhtinh), KHÔNG nhận từ client.
type PDP struct {
	ganRepo GanRepository
	org     PhanGiaiToChuc
}

// NewPDP tạo PDP.
func NewPDP(ganRepo GanRepository, org PhanGiaiToChuc) *PDP {
	return &PDP{ganRepo: ganRepo, org: org}
}

// khoaCacheGrant là khoá ctx cho BỘ NHỚ grant theo-yêu-cầu (m4).
type khoaCacheGrant struct{}

// boNhoGrant lưu kết quả tra grant MỘT LẦN mỗi yêu cầu (tránh lặp 2 truy vấn cho mỗi
// lần Can/Authorize/BuildDataScopeFilter).
type boNhoGrant struct {
	daNap  bool
	grants []domain.GrantHieuLuc
	uid    int64
	err    error
}

// VoiBoNhoGrant gắn một bộ nhớ grant rỗng vào ctx (gọi ở middleware sau khi có danh tính).
// Không gắn → PDP vẫn chạy nhưng tra lại mỗi lần (không tối ưu).
func VoiBoNhoGrant(ctx context.Context) context.Context {
	return context.WithValue(ctx, khoaCacheGrant{}, &boNhoGrant{})
}

// grantsCuaPhien dựng tập grant hiệu lực (phạm vi + quyền) của người dùng phiên; dùng
// bộ nhớ theo-yêu-cầu nếu ctx có (m4).
func (p *PDP) grantsCuaPhien(ctx context.Context) ([]domain.GrantHieuLuc, int64, error) {
	if c, ok := ctx.Value(khoaCacheGrant{}).(*boNhoGrant); ok && c.daNap {
		return c.grants, c.uid, c.err
	}
	grants, uid, err := p.napGrants(ctx)
	if c, ok := ctx.Value(khoaCacheGrant{}).(*boNhoGrant); ok {
		c.daNap, c.grants, c.uid, c.err = true, grants, uid, err
	}
	return grants, uid, err
}

func (p *PDP) napGrants(ctx context.Context) ([]domain.GrantHieuLuc, int64, error) {
	dt, ok := danhtinh.Tu(ctx)
	if !ok {
		return nil, 0, errs.ChuaXacThuc("Chưa xác thực")
	}
	gans, err := p.ganRepo.GanHieuLucCuaNguoi(ctx, dt.NguoiDungID)
	if err != nil {
		return nil, dt.NguoiDungID, err
	}
	ids := make([]int64, 0, len(gans))
	for _, g := range gans {
		ids = append(ids, g.VaiTroID)
	}
	perms, err := p.ganRepo.QuyenCuaVaiTro(ctx, ids)
	if err != nil {
		return nil, dt.NguoiDungID, err
	}
	out := make([]domain.GrantHieuLuc, 0, len(gans))
	for _, g := range gans {
		out = append(out, domain.GrantHieuLuc{Gan: g, Quyen: perms[g.VaiTroID]})
	}
	return out, dt.NguoiDungID, nil
}

// Can kiểm Lớp 1.
func (p *PDP) Can(ctx context.Context, perm string) bool {
	grants, _, err := p.grantsCuaPhien(ctx)
	if err != nil {
		return false
	}
	for _, g := range grants {
		if g.CoQuyen(perm) {
			return true
		}
	}
	return false
}

// Authorize kiểm Lớp 1 AND Lớp 2 cho một đối tượng cụ thể.
func (p *PDP) Authorize(ctx context.Context, perm string, scope domain.ScopeRef) error {
	grants, _, err := p.grantsCuaPhien(ctx)
	if err != nil {
		return err
	}
	// Lớp 1: lọc các grant có perm.
	var coPerm []domain.GrantHieuLuc
	for _, g := range grants {
		if g.CoQuyen(perm) {
			coPerm = append(coPerm, g)
		}
	}
	if len(coPerm) == 0 {
		return errs.PDPDeny("Thiếu quyền chức năng")
	}
	// SCOPE.SYSTEM phủ mọi đối tượng.
	for _, g := range coPerm {
		if g.Gan.ScopeType == domain.ScopeSystem {
			return nil
		}
	}
	// Không có đối tượng ràng buộc (route không truyền scope) → chỉ Lớp 1 (SD-02 §2.3).
	if scope.ObjectType == "" {
		return nil
	}
	// Lớp 2 theo loại đối tượng.
	switch scope.ObjectType {
	case domain.ScopeOrg:
		ok, err := p.phuNhanhORG(ctx, coPerm, scope.ObjectID)
		if err != nil {
			return err
		}
		if ok {
			return nil
		}
	default:
		// Khớp đúng theo loại + id (PROJECT/DOCSET/DOC…) — đợt 1 chỉ so khớp trực tiếp.
		for _, g := range coPerm {
			if g.Gan.ScopeType == scope.ObjectType && g.Gan.ScopeID != nil && *g.Gan.ScopeID == scope.ObjectID {
				return nil
			}
		}
	}
	return errs.PDPDeny("Ngoài phạm vi được cấp")
}

// phuNhanhORG kiểm nút đích có thuộc nhánh ORG được cấp (kế thừa / đúng nút) không.
func (p *PDP) phuNhanhORG(ctx context.Context, grants []domain.GrantHieuLuc, nutDichID int64) (bool, error) {
	var orgIDs []int64
	for _, g := range grants {
		if g.Gan.ScopeType == domain.ScopeOrg && g.Gan.ScopeID != nil {
			orgIDs = append(orgIDs, *g.Gan.ScopeID)
		}
	}
	if len(orgIDs) == 0 {
		return false, nil
	}
	ids := append([]int64{nutDichID}, orgIDs...)
	paths, err := p.org.DuongDanCacNut(ctx, ids)
	if err != nil {
		return false, err
	}
	dich, ok := paths[nutDichID]
	if !ok {
		return false, nil
	}
	for _, g := range grants {
		if g.Gan.ScopeType != domain.ScopeOrg || g.Gan.ScopeID == nil {
			continue
		}
		pp, ok := paths[*g.Gan.ScopeID]
		if !ok {
			continue
		}
		if g.Gan.KeThua {
			if laTienTo(pp, dich) {
				return true, nil
			}
		} else if pp == dich {
			return true, nil
		}
	}
	return false, nil
}

// BuildDataScopeFilter dựng mảnh WHERE phạm vi (Lớp 2) cho objectType.
func (p *PDP) BuildDataScopeFilter(ctx context.Context, objectType string) (domain.DataScopeFilter, error) {
	grants, _, err := p.grantsCuaPhien(ctx)
	if err != nil {
		return domain.DataScopeFilter{}, err
	}
	for _, g := range grants {
		if g.Gan.ScopeType == domain.ScopeSystem {
			return domain.DataScopeFilter{AllowAll: true}, nil
		}
	}
	switch objectType {
	case domain.ScopeOrg:
		return p.filterORG(ctx, grants)
	default:
		// Loại đối tượng chưa khai báo builder (đợt 1 chỉ ORG) → mặc định từ chối dòng.
		return domain.DataScopeFilter{SQL: "false"}, nil
	}
}

func (p *PDP) filterORG(ctx context.Context, grants []domain.GrantHieuLuc) (domain.DataScopeFilter, error) {
	var ids []int64
	for _, g := range grants {
		if g.Gan.ScopeType == domain.ScopeOrg && g.Gan.ScopeID != nil {
			ids = append(ids, *g.Gan.ScopeID)
		}
	}
	paths, err := p.org.DuongDanCacNut(ctx, ids)
	if err != nil {
		return domain.DataScopeFilter{}, err
	}
	keThua := []string{}
	dungNut := []string{}
	for _, g := range grants {
		if g.Gan.ScopeType != domain.ScopeOrg || g.Gan.ScopeID == nil {
			continue
		}
		pp, ok := paths[*g.Gan.ScopeID]
		if !ok {
			continue
		}
		if g.Gan.KeThua {
			keThua = append(keThua, pp)
		} else {
			dungNut = append(dungNut, pp)
		}
	}
	// Mảng rỗng → so khớp any('{}') tự nhiên là false (từ chối). Tham số hoá hoàn toàn.
	return domain.DataScopeFilter{
		SQL:  "(don_vi_to_chuc.duong_dan <@ any($1::ltree[]) or don_vi_to_chuc.duong_dan = any($2::ltree[]))",
		Args: []any{keThua, dungNut},
	}, nil
}

// laTienTo trả true nếu prefix là tổ tiên-hoặc-bằng của con (ltree).
func laTienTo(prefix, con string) bool {
	if prefix == con {
		return true
	}
	return strings.HasPrefix(con, prefix+".")
}

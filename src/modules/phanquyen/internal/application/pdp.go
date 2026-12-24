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
	thuMuc  PhanGiaiThuMuc // tuỳ chọn: phân giải đường dẫn thư mục cho phạm vi FOLDER/DOC
}

// NewPDP tạo PDP.
func NewPDP(ganRepo GanRepository, org PhanGiaiToChuc) *PDP {
	return &PDP{ganRepo: ganRepo, org: org}
}

// DatPhanGiaiThuMuc gắn bộ phân giải đường dẫn thư mục (module hồ sơ cung cấp ở bootstrap).
// Gọi sau khi lắp module hồ sơ để bật phạm vi FOLDER/DOC theo nhánh ltree thư mục.
func (p *PDP) DatPhanGiaiThuMuc(tm PhanGiaiThuMuc) { p.thuMuc = tm }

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
	case domain.ScopeProject:
		return p.filterPROJECT(ctx, grants)
	case domain.ScopeFolder:
		return p.filterFOLDER(ctx, grants)
	case domain.ScopeDoc:
		return p.filterDOC(ctx, grants)
	default:
		// Loại đối tượng chưa khai báo builder → mặc định TỪ CHỐI dòng (an toàn).
		return domain.DataScopeFilter{SQL: "false"}, nil
	}
}

// idTheoLoai gom scope_id của các grant theo một scope_type.
func idTheoLoai(grants []domain.GrantHieuLuc, loai string) []int64 {
	var ids []int64
	for _, g := range grants {
		if g.Gan.ScopeType == loai && g.Gan.ScopeID != nil {
			ids = append(ids, *g.Gan.ScopeID)
		}
	}
	return ids
}

// filterPROJECT dựng phạm vi theo grant PROJECT: dự án lọt nếu id thuộc tập được cấp.
// (du_an.id — lưới dự án FROM du_an). Mảng rỗng → không khớp dòng nào (từ chối).
func (p *PDP) filterPROJECT(_ context.Context, grants []domain.GrantHieuLuc) (domain.DataScopeFilter, error) {
	ids := idTheoLoai(grants, domain.ScopeProject)
	if ids == nil {
		ids = []int64{}
	}
	return domain.DataScopeFilter{
		SQL:  "du_an.id = any($1::bigint[])",
		Args: []any{ids},
	}, nil
}

// pathsThuMuc phân giải đường dẫn ltree của các thư mục được cấp FOLDER (ke_thua / đúng nút).
// Trả (keThua[], dungNut[]). Nếu chưa gắn PhanGiaiThuMuc → trả rỗng (chỉ dựa PROJECT).
func (p *PDP) pathsThuMuc(ctx context.Context, grants []domain.GrantHieuLuc) (keThua, dungNut []string, err error) {
	ids := idTheoLoai(grants, domain.ScopeFolder)
	if len(ids) == 0 || p.thuMuc == nil {
		return []string{}, []string{}, nil
	}
	paths, err := p.thuMuc.DuongDanThuMuc(ctx, ids)
	if err != nil {
		return nil, nil, err
	}
	keThua, dungNut = []string{}, []string{}
	for _, g := range grants {
		if g.Gan.ScopeType != domain.ScopeFolder || g.Gan.ScopeID == nil {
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
	return keThua, dungNut, nil
}

// filterFOLDER dựng phạm vi cho lưới thư mục/bộ hồ sơ (FROM … thu_muc …): thư mục lọt nếu
// thuộc dự án được cấp (thu_muc.du_an_id) HOẶC nằm trong nhánh FOLDER được cấp (thu_muc.duong_dan).
func (p *PDP) filterFOLDER(ctx context.Context, grants []domain.GrantHieuLuc) (domain.DataScopeFilter, error) {
	duAn := idTheoLoai(grants, domain.ScopeProject)
	if duAn == nil {
		duAn = []int64{}
	}
	keThua, dungNut, err := p.pathsThuMuc(ctx, grants)
	if err != nil {
		return domain.DataScopeFilter{}, err
	}
	return domain.DataScopeFilter{
		SQL:  "(thu_muc.du_an_id = any($1::bigint[]) OR thu_muc.duong_dan <@ any($2::ltree[]) OR thu_muc.duong_dan = any($3::ltree[]))",
		Args: []any{duAn, keThua, dungNut},
	}, nil
}

// filterDOC dựng phạm vi cho lưới tài liệu (FROM tai_lieu JOIN bo_ho_so JOIN thu_muc): tài liệu
// lọt nếu bộ hồ sơ thuộc dự án được cấp (bo_ho_so.du_an_id) HOẶC thư mục của bộ hồ sơ nằm trong
// nhánh FOLDER được cấp (thu_muc.duong_dan). Grant DOCSET/DOC trực tiếp để ngỏ cho đợt sau.
func (p *PDP) filterDOC(ctx context.Context, grants []domain.GrantHieuLuc) (domain.DataScopeFilter, error) {
	duAn := idTheoLoai(grants, domain.ScopeProject)
	if duAn == nil {
		duAn = []int64{}
	}
	keThua, dungNut, err := p.pathsThuMuc(ctx, grants)
	if err != nil {
		return domain.DataScopeFilter{}, err
	}
	return domain.DataScopeFilter{
		SQL:  "(bo_ho_so.du_an_id = any($1::bigint[]) OR thu_muc.duong_dan <@ any($2::ltree[]) OR thu_muc.duong_dan = any($3::ltree[]))",
		Args: []any{duAn, keThua, dungNut},
	}, nil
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

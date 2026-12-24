package application

import (
	"context"

	"edms/src/modules/tochuc/internal/domain"
)

// KieuPhanGiai — cách phân giải người theo tổ chức cho quy trình động (UC-ORG-01).
type KieuPhanGiai string

const (
	PhanGiaiORGPosition    KieuPhanGiai = "ORG_POSITION"
	PhanGiaiRelToSubmitter KieuPhanGiai = "REL_TO_SUBMITTER"
	PhanGiaiProjectOrg     KieuPhanGiai = "PROJECT_ORG"
)

// PhanGiaiYC mô tả "ai" theo tổ chức; máy quy trình truyền vào tại runtime.
type PhanGiaiYC struct {
	Kieu         KieuPhanGiai
	ChucDanhID   *int64
	DonViID      *int64 // ORG_POSITION: nút cụ thể
	NguoiTrinhID *int64 // REL_TO_SUBMITTER: đi lên cây từ nút chính của người trình
	LoaiViTri    string // REL_TO_SUBMITTER: loại vị trí cần tìm (ví dụ TRUONG_DON_VI)
	DuAnDonViID  *int64 // PROJECT_ORG: nút tổ chức gắn dự án
}

// Service hiện thực logic tổ chức trên OrgRepository.
type Service struct {
	repo OrgRepository
}

// New tạo service.
func New(repo OrgRepository) *Service { return &Service{repo: repo} }

// NhanhHieuLuc mở tập nút gốc thành danh sách tiền tố ltree (kế thừa nhánh con).
// Mỗi tiền tố ứng một nút gốc; consumer (PDP) so khớp bằng '<@' (kế thừa) hoặc '='
// (đúng nút) tuỳ keThua. Union nhiều nút = gộp danh sách (loại trùng).
func (s *Service) NhanhHieuLuc(ctx context.Context, nutGoc []int64, keThua bool) ([]domain.Ltree, error) {
	if len(nutGoc) == 0 {
		return nil, nil
	}
	m, err := s.repo.DuongDanCacNut(ctx, nutGoc)
	if err != nil {
		return nil, err
	}
	seen := make(map[domain.Ltree]struct{})
	var out []domain.Ltree
	for _, id := range nutGoc {
		dd, ok := m[id]
		if !ok {
			continue
		}
		if _, trung := seen[dd]; trung {
			continue
		}
		seen[dd] = struct{}{}
		out = append(out, dd)
	}
	return out, nil
}

// DuongDanCacNut uỷ thác xuống repo (phục vụ PDP dựng DataScopeFilter).
func (s *Service) DuongDanCacNut(ctx context.Context, ids []int64) (map[int64]domain.Ltree, error) {
	return s.repo.DuongDanCacNut(ctx, ids)
}

// LayNut, TimCon, DuongDan — tra cứu cây.
func (s *Service) LayNut(ctx context.Context, id int64) (*domain.DonViToChuc, error) {
	return s.repo.TimNut(ctx, id)
}
func (s *Service) TimCon(ctx context.Context, chaID int64) ([]domain.DonViToChuc, error) {
	return s.repo.TimCon(ctx, chaID)
}
func (s *Service) DuongDan(ctx context.Context, id int64) (domain.Ltree, error) {
	m, err := s.repo.DuongDanCacNut(ctx, []int64{id})
	if err != nil {
		return "", err
	}
	return m[id], nil
}

// TraCuuCay trả danh sách nút theo mệnh đề WHERE/ORDER đã dựng (lưới) + phạm vi.
func (s *Service) TraCuuCay(ctx context.Context, where, order string, args []any) ([]domain.DonViToChuc, error) {
	return s.repo.TraCuuNhanh(ctx, where, order, args)
}

// NguoiTheoViTri phân giải danh sách người theo yêu cầu tổ chức (UC-ORG-01).
func (s *Service) NguoiTheoViTri(ctx context.Context, yc PhanGiaiYC) ([]int64, error) {
	switch yc.Kieu {
	case PhanGiaiORGPosition, PhanGiaiProjectOrg:
		donVi := yc.DonViID
		if yc.Kieu == PhanGiaiProjectOrg {
			donVi = yc.DuAnDonViID
		}
		if donVi == nil {
			return nil, nil
		}
		return s.repo.NguoiTaiNut(ctx, *donVi, yc.ChucDanhID)
	case PhanGiaiRelToSubmitter:
		if yc.NguoiTrinhID == nil || yc.LoaiViTri == "" {
			return nil, nil
		}
		tv, err := s.repo.MembershipChinh(ctx, *yc.NguoiTrinhID)
		if err != nil || tv == nil {
			return nil, err
		}
		nut, err := s.repo.TimNut(ctx, tv.DonViID)
		if err != nil || nut == nil {
			return nil, err
		}
		return s.repo.NguoiTheoLoaiViTriTrenNhanh(ctx, nut.DuongDan, yc.LoaiViTri)
	}
	return nil, nil
}

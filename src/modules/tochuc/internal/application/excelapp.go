package application

import (
	"context"

	"edms/src/shared/errs"
	"edms/src/shared/excel"
)

// TranDongNhap là trần số dòng một lần nhập cơ cấu tổ chức.
const TranDongNhap = 5000

// DonViExcelRepo là cổng dữ liệu phục vụ nhập Excel cơ cấu tổ chức.
type DonViExcelRepo interface {
	MaTonTai(ctx context.Context, ma string) (bool, error)
	IDTheoMa(ctx context.Context, ma string) (int64, bool, error)
	LoaiCapIDTheoMa(ctx context.Context, ma string) (int64, bool, error)
	NutTrongPhamVi(ctx context.Context, id int64, pvSQL string, pvArgs []any) (bool, error)
	ChenNhieu(ctx context.Context, rows []DonViGhi) (int, error)
}

// DonViGhi là một nút đơn vị đã phân giải khoá ngoại, sẵn sàng ghi.
type DonViGhi struct {
	Ma         string
	Ten        string
	LoaiCapID  int64
	ChaID      *int64
	LaPhapNhan bool
}

// DongDonViNhap là một dòng nhập đơn vị đã map cột từ Excel.
type DongDonViNhap struct {
	SoDong     int
	Ma         string
	Ten        string
	MaLoaiCap  string
	MaCha      string // rỗng = nút gốc
	LaPhapNhan string
}

// KetQuaNhap là kết quả dry-run/ghi.
type KetQuaNhap struct {
	TongDong int             `json:"tongDong"`
	HopLe    int             `json:"hopLe"`
	DaGhi    int             `json:"daGhi"`
	DryRun   bool            `json:"dryRun"`
	Loi      []excel.LoiDong `json:"loi"`
}

// PhamViORG đóng gói mảnh phạm vi ORG để kiểm nút cha khi nhập.
type PhamViORG struct {
	SQL      string
	Args     []any
	AllowAll bool
}

// NhapDonVi kiểm hợp lệ từng dòng (bắt buộc, mã trùng, loại cấp tồn tại, cha tồn tại +
// TRONG PHẠM VI ORG) rồi dry-run hoặc ghi all-or-nothing. Nút GỐC (không cha) chỉ cho phép
// khi phạm vi AllowAll (SYSTEM) — chống tạo gốc vượt quyền.
func (s *Service) NhapDonVi(ctx context.Context, repo DonViExcelRepo, rows []DongDonViNhap, pv PhamViORG, dryRun bool) (*KetQuaNhap, error) {
	if len(rows) > TranDongNhap {
		return nil, errs.DuLieuSai("Số dòng vượt trần cho phép")
	}
	kq := &KetQuaNhap{TongDong: len(rows), DryRun: dryRun, Loi: []excel.LoiDong{}}
	var bo excel.BoLoi
	var hopLe []DonViGhi

	maMoi := map[string]bool{} // mã trùng trong CHÍNH tệp nhập
	loaiCache := map[string]int64{}
	chaCache := map[string]int64{}

	for _, d := range rows {
		loiDong := false
		if d.Ma == "" {
			bo.Them(d.SoDong, "ma", "bắt buộc")
			loiDong = true
		}
		if d.Ten == "" {
			bo.Them(d.SoDong, "ten", "bắt buộc")
			loiDong = true
		}
		if d.MaLoaiCap == "" {
			bo.Them(d.SoDong, "maLoaiCap", "bắt buộc")
			loiDong = true
		}
		if loiDong {
			continue
		}
		// Mã trùng (trong tệp hoặc đã tồn tại trong CSDL).
		if maMoi[d.Ma] {
			bo.Them(d.SoDong, "ma", "mã trùng trong tệp")
			continue
		}
		ton, err := repo.MaTonTai(ctx, d.Ma)
		if err != nil {
			return nil, err
		}
		if ton {
			bo.Them(d.SoDong, "ma", "mã đơn vị đã tồn tại")
			continue
		}
		// Loại cấp tồn tại.
		lcID, ok := loaiCache[d.MaLoaiCap]
		if !ok {
			id, coMat, err := repo.LoaiCapIDTheoMa(ctx, d.MaLoaiCap)
			if err != nil {
				return nil, err
			}
			if !coMat {
				bo.Them(d.SoDong, "maLoaiCap", "loại cấp không tồn tại")
				continue
			}
			lcID = id
			loaiCache[d.MaLoaiCap] = id
		}
		// Cha: rỗng → gốc (chỉ AllowAll); có → tồn tại + trong phạm vi.
		var chaID *int64
		if d.MaCha == "" {
			if !pv.AllowAll {
				bo.Them(d.SoDong, "maCha", "không đủ quyền tạo nút gốc (thiếu mã đơn vị cha)")
				continue
			}
		} else {
			cid, ok := chaCache[d.MaCha]
			if !ok {
				id, coMat, err := repo.IDTheoMa(ctx, d.MaCha)
				if err != nil {
					return nil, err
				}
				if !coMat {
					bo.Them(d.SoDong, "maCha", "đơn vị cha không tồn tại")
					continue
				}
				// Phạm vi: cha phải trong ORG scope (trừ AllowAll).
				if !pv.AllowAll {
					trong, err := repo.NutTrongPhamVi(ctx, id, pv.SQL, pv.Args)
					if err != nil {
						return nil, err
					}
					if !trong {
						bo.Them(d.SoDong, "maCha", "đơn vị cha ngoài phạm vi được cấp")
						continue
					}
				}
				cid = id
				chaCache[d.MaCha] = id
			}
			chaID = &cid
		}
		laPN, _, err := excel.ParseBool(d.LaPhapNhan)
		if err != nil {
			bo.Them(d.SoDong, "laPhapNhan", "giá trị đúng/sai không hợp lệ")
			continue
		}
		maMoi[d.Ma] = true
		hopLe = append(hopLe, DonViGhi{Ma: d.Ma, Ten: d.Ten, LoaiCapID: lcID, ChaID: chaID, LaPhapNhan: laPN})
	}

	kq.HopLe = len(hopLe)
	kq.Loi = bo.DanhSach()
	if dryRun || bo.Co() {
		return kq, nil
	}
	n, err := repo.ChenNhieu(ctx, hopLe)
	if err != nil {
		return nil, err
	}
	kq.DaGhi = n
	return kq, nil
}

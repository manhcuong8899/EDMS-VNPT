package presentation

import (
	"edms/src/modules/hoso/internal/application"
	"edms/src/modules/hoso/internal/domain"
)

// --- DTO GHI RIÊNG (chống Mass Assignment — chỉ trường client được phép đặt) ---

type duAnGhiDTO struct {
	Ma          string  `json:"ma" validate:"required,max=50"`
	Ten         string  `json:"ten" validate:"required,max=300"`
	MoTa        *string `json:"moTa" validate:"omitempty,max=2000"`
	DonViID     *int64  `json:"donViId"`
	ChoBinhLuan *bool   `json:"choBinhLuan"`
	BatXacNhan  *bool   `json:"batXacNhan"`
}

func (d duAnGhiDTO) toGhi() application.DuAnGhi {
	g := application.DuAnGhi{Ma: d.Ma, Ten: d.Ten, MoTa: d.MoTa, DonViID: d.DonViID, ChoBinhLuan: true, BatXacNhan: true}
	if d.ChoBinhLuan != nil {
		g.ChoBinhLuan = *d.ChoBinhLuan
	}
	if d.BatXacNhan != nil {
		g.BatXacNhan = *d.BatXacNhan
	}
	return g
}

type thuMucGhiDTO struct {
	DuAnID int64  `json:"duAnId" validate:"required,gt=0"`
	ChaID  *int64 `json:"chaId"`
	Ten    string `json:"ten" validate:"required,max=200"`
	ThuTu  int    `json:"thuTu"`
}

func (d thuMucGhiDTO) toGhi() application.ThuMucGhi {
	return application.ThuMucGhi{DuAnID: d.DuAnID, ChaID: d.ChaID, Ten: d.Ten, ThuTu: d.ThuTu}
}

type boHoSoGhiDTO struct {
	DuAnID   int64   `json:"duAnId" validate:"required,gt=0"`
	ThuMucID int64   `json:"thuMucId" validate:"required,gt=0"`
	Ma       string  `json:"ma" validate:"required,max=150"`
	Ten      string  `json:"ten" validate:"required,max=300"`
	MoTa     *string `json:"moTa" validate:"omitempty,max=2000"`
	LoaiHoSo string  `json:"loaiHoSo" validate:"required,max=50"`
	GiaiDoan string  `json:"giaiDoan" validate:"required,max=50"`
	BoMon    string  `json:"boMon" validate:"required,max=50"`
}

func (d boHoSoGhiDTO) toGhi() application.BoHoSoGhi {
	return application.BoHoSoGhi{
		DuAnID: d.DuAnID, ThuMucID: d.ThuMucID, Ma: d.Ma, Ten: d.Ten, MoTa: d.MoTa,
		LoaiHoSo: d.LoaiHoSo, GiaiDoan: d.GiaiDoan, BoMon: d.BoMon,
	}
}

type taiLieuGhiDTO struct {
	BoHoSoID    int64  `json:"boHoSoId" validate:"required,gt=0"`
	Ma          string `json:"ma" validate:"required,max=180"`
	Ten         string `json:"ten" validate:"required,max=300"`
	LoaiTaiLieu string `json:"loaiTaiLieu" validate:"required,max=50"`
	TepID       *int64 `json:"tepId"`
}

func (d taiLieuGhiDTO) toGhi() application.TaiLieuGhi {
	return application.TaiLieuGhi{BoHoSoID: d.BoHoSoID, Ma: d.Ma, Ten: d.Ten, LoaiTaiLieu: d.LoaiTaiLieu, TepID: d.TepID}
}

// --- DTO ĐỌC ---

func duAnDTO(d domain.DuAn) map[string]any {
	return map[string]any{
		"id": d.ID, "ma": d.Ma, "ten": d.Ten, "moTa": d.MoTa, "trangThai": d.TrangThai,
		"donViId": d.DonViID, "choBinhLuan": d.ChoBinhLuan, "batXacNhan": d.BatXacNhan,
	}
}

func thuMucDTO(t domain.ThuMuc) map[string]any {
	return map[string]any{
		"id": t.ID, "duAnId": t.DuAnID, "chaId": t.ChaID, "duongDan": t.DuongDan,
		"ten": t.Ten, "thuTu": t.ThuTu, "keThuaQuyen": t.KeThuaQuyen,
	}
}

func boHoSoDTO(b domain.BoHoSo) map[string]any {
	return map[string]any{
		"id": b.ID, "duAnId": b.DuAnID, "thuMucId": b.ThuMucID, "ma": b.Ma, "ten": b.Ten,
		"moTa": b.MoTa, "loaiHoSo": b.LoaiHoSo, "giaiDoan": b.GiaiDoan, "boMon": b.BoMon,
		"trangThai": b.TrangThai, "revision": b.Revision,
	}
}

func taiLieuDTO(t domain.TaiLieu) map[string]any {
	return map[string]any{
		"id": t.ID, "boHoSoId": t.BoHoSoID, "ma": t.Ma, "ten": t.Ten, "loaiTaiLieu": t.LoaiTaiLieu,
		"phienBanHienTaiId": t.PhienBanHienTaiID, "khoaBoi": t.KhoaBoi,
	}
}

func phienBanDTO(p domain.PhienBan) map[string]any {
	return map[string]any{
		"id": p.ID, "taiLieuId": p.TaiLieuID, "soPhienBan": p.SoPhienBan, "revision": p.Revision,
		"tepId": p.TepID, "ghiChu": p.GhiChu, "createdAt": p.CreatedAt,
	}
}

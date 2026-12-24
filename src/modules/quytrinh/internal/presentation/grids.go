package presentation

import "edms/src/shared/grid"

// LuoiNhiemVu whitelist cột cho lưới "Việc của tôi" / nhiệm vụ theo hồ sơ.
// ObjectType rỗng: phạm vi cá nhân (nguoi_xu_ly) áp ở handler, KHÔNG dùng data-scope ORG.
var LuoiNhiemVu = grid.LuoiDef{
	Bang: "nhiem_vu",
	Cols: map[string]grid.CotDef{
		"trangThai":   {Col: "nhiem_vu.trang_thai", Loai: "set", Ops: []string{"in"}},
		"ketLuan":     {Col: "nhiem_vu.ket_luan", Loai: "set", Ops: []string{"in"}},
		"tenBuoc":     {Col: "nhiem_vu.ten_buoc", Loai: "text", Ops: []string{"contains", "equals"}},
		"hanXuLy":     {Col: "nhiem_vu.han_xu_ly", Loai: "date", Ops: []string{"eq", "lt", "le", "gt", "ge", "inRange"}},
		"boHoSoMa":    {Col: "b.ma", Loai: "text", Ops: []string{"contains", "equals", "startsWith"}},
		"boTrangThai": {Col: "b.trang_thai", Loai: "set", Ops: []string{"in"}},
	},
	MacDinhSap: []grid.SapCot{{Cot: "hanXuLy", Chieu: "asc"}},
}

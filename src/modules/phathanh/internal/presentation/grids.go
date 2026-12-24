package presentation

import "edms/src/shared/grid"

// LuoiSoPhatHanh whitelist cột cho lưới "Sổ phát hành" (III.4). ObjectType FOLDER để AND
// mảnh phạm vi dữ liệu của PDP (bộ hồ sơ qua thư mục) — client KHÔNG gỡ được (BR-07).
var LuoiSoPhatHanh = grid.LuoiDef{
	Bang:       "phat_hanh",
	ObjectType: "FOLDER",
	Cols: map[string]grid.CotDef{
		"soPhieu":     {Col: "phat_hanh.so_phieu", Loai: "text", Ops: []string{"contains", "equals", "startsWith"}},
		"trangThai":   {Col: "phat_hanh.trang_thai", Loai: "set", Ops: []string{"in"}},
		"mucDich":     {Col: "phat_hanh.muc_dich", Loai: "set", Ops: []string{"in"}},
		"revision":    {Col: "phat_hanh.revision", Loai: "number", Ops: []string{"eq", "lt", "le", "gt", "ge"}},
		"phatHanhLuc": {Col: "phat_hanh.phat_hanh_luc", Loai: "date", Ops: []string{"eq", "lt", "le", "gt", "ge", "inRange"}},
		"boHoSoMa":    {Col: "b.ma", Loai: "text", Ops: []string{"contains", "equals", "startsWith"}},
	},
	MacDinhSap: []grid.SapCot{{Cot: "phatHanhLuc", Chieu: "desc"}},
}

// LuoiPhatHanhChoToi whitelist cột cho lưới "Phát hành cho tôi" (III.3). Phạm vi CÁ NHÂN
// (pn.nguoi_dung_id = phiên) áp ở repo, KHÔNG dùng data-scope FOLDER.
var LuoiPhatHanhChoToi = grid.LuoiDef{
	Bang: "phat_hanh",
	Cols: map[string]grid.CotDef{
		"soPhieu":     {Col: "phat_hanh.so_phieu", Loai: "text", Ops: []string{"contains", "equals", "startsWith"}},
		"trangThai":   {Col: "phat_hanh.trang_thai", Loai: "set", Ops: []string{"in"}},
		"phatHanhLuc": {Col: "phat_hanh.phat_hanh_luc", Loai: "date", Ops: []string{"eq", "lt", "le", "gt", "ge", "inRange"}},
		"boHoSoMa":    {Col: "b.ma", Loai: "text", Ops: []string{"contains", "equals", "startsWith"}},
	},
	MacDinhSap: []grid.SapCot{{Cot: "phatHanhLuc", Chieu: "desc"}},
}

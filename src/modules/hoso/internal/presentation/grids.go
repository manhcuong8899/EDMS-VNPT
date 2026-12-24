package presentation

import (
	"edms/src/modules/hoso/internal/domain"
	"edms/src/shared/grid"
)

// LuoiDuAn — whitelist cột lưới dự án (I.1). ObjectType=PROJECT → AND phạm vi du_an.id.
var LuoiDuAn = grid.LuoiDef{
	Bang: "du_an",
	Cols: map[string]grid.CotDef{
		"ma":        {Col: "du_an.ma", Loai: "text", Ops: []string{"contains", "equals", "startsWith"}},
		"ten":       {Col: "du_an.ten_kd", Loai: "text", Ops: []string{"contains", "equals"}, KhongDau: true},
		"trangThai": {Col: "du_an.trang_thai", Loai: "set", Ops: []string{"in"}},
		"donViId":   {Col: "du_an.don_vi_id", Loai: "number", Ops: []string{"eq"}},
	},
	TuKhoaCols: []string{"du_an.ten_kd", "du_an.ma"},
	ObjectType: domain.ScopeProjectType,
	MacDinhSap: []grid.SapCot{{Cot: "ma", Chieu: "asc"}},
}

// LuoiBoHoSo — whitelist cột lưới bộ hồ sơ (I.5). ObjectType=FOLDER → AND phạm vi thư mục.
var LuoiBoHoSo = grid.LuoiDef{
	Bang: "bo_ho_so",
	Cols: map[string]grid.CotDef{
		"ma":        {Col: "bo_ho_so.ma", Loai: "text", Ops: []string{"contains", "equals", "startsWith"}},
		"ten":       {Col: "bo_ho_so.ten_kd", Loai: "text", Ops: []string{"contains", "equals"}, KhongDau: true},
		"loaiHoSo":  {Col: "bo_ho_so.loai_ho_so", Loai: "set", Ops: []string{"in"}},
		"giaiDoan":  {Col: "bo_ho_so.giai_doan", Loai: "set", Ops: []string{"in"}},
		"boMon":     {Col: "bo_ho_so.bo_mon", Loai: "set", Ops: []string{"in"}},
		"trangThai": {Col: "bo_ho_so.trang_thai", Loai: "set", Ops: []string{"in"}},
		"duAnId":    {Col: "bo_ho_so.du_an_id", Loai: "number", Ops: []string{"eq"}},
		"thuMucId":  {Col: "bo_ho_so.thu_muc_id", Loai: "number", Ops: []string{"eq"}},
	},
	TuKhoaCols: []string{"bo_ho_so.ten_kd", "bo_ho_so.ma"},
	ObjectType: domain.ScopeFolderType,
	MacDinhSap: []grid.SapCot{{Cot: "ma", Chieu: "asc"}},
}

// LuoiTaiLieu — whitelist cột lưới tài liệu (I.6). ObjectType=DOC → AND phạm vi tài liệu.
var LuoiTaiLieu = grid.LuoiDef{
	Bang: "tai_lieu",
	Cols: map[string]grid.CotDef{
		"ma":          {Col: "tai_lieu.ma", Loai: "text", Ops: []string{"contains", "equals", "startsWith"}},
		"ten":         {Col: "tai_lieu.ten_kd", Loai: "text", Ops: []string{"contains", "equals"}, KhongDau: true},
		"loaiTaiLieu": {Col: "tai_lieu.loai_tai_lieu", Loai: "set", Ops: []string{"in"}},
		"boHoSoId":    {Col: "tai_lieu.bo_ho_so_id", Loai: "number", Ops: []string{"eq"}},
	},
	TuKhoaCols: []string{"tai_lieu.ten_kd", "tai_lieu.ma"},
	ObjectType: domain.ScopeDocType,
	MacDinhSap: []grid.SapCot{{Cot: "ma", Chieu: "asc"}},
}

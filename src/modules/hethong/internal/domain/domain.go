// Package domain chứa quy tắc thuần của quản trị hệ thống: hợp lệ hoá THAM SỐ theo kiểu,
// hợp lệ hoá DANH MỤC, ràng buộc phạm vi gán vai trò. KHÔNG import framework/pgx/HTTP.
package domain

import (
	"encoding/json"
	"strconv"
	"strings"

	"edms/src/shared/errs"
)

// Kiểu tham số (tham_so.kieu).
const (
	KieuInt  = "INT"
	KieuText = "TEXT"
	KieuBool = "BOOL"
	KieuJSON = "JSON"
)

// HopLeGiaTriThamSo kiểm giá trị tham số có đúng theo kiểu khai báo không.
func HopLeGiaTriThamSo(kieu, giaTri string) error {
	switch kieu {
	case KieuInt:
		if _, err := strconv.Atoi(strings.TrimSpace(giaTri)); err != nil {
			return errs.MoiViPham("THAM_SO_SAI", "Tham số kiểu INT phải là số nguyên",
				[]errs.ViPhamTruong{{Truong: "giaTri", Ly: "không phải số nguyên"}})
		}
	case KieuBool:
		v := strings.TrimSpace(giaTri)
		if v != "true" && v != "false" {
			return errs.MoiViPham("THAM_SO_SAI", "Tham số kiểu BOOL phải là true/false",
				[]errs.ViPhamTruong{{Truong: "giaTri", Ly: "phải là true hoặc false"}})
		}
	case KieuJSON:
		var tmp any
		if err := json.Unmarshal([]byte(giaTri), &tmp); err != nil {
			return errs.MoiViPham("THAM_SO_SAI", "Tham số kiểu JSON không hợp lệ",
				[]errs.ViPhamTruong{{Truong: "giaTri", Ly: "JSON không phân tích được"}})
		}
	case KieuText:
		// mọi chuỗi hợp lệ
	default:
		return errs.DuLieuSai("Kiểu tham số không hỗ trợ: " + kieu)
	}
	return nil
}

// DanhMucGhi là dữ liệu tạo/sửa một mục danh mục dùng chung (danh_muc).
type DanhMucGhi struct {
	Loai      string
	Ma        string
	Ten       string
	ChaID     *int64
	Active    bool
	ThuTu     int
	ThuocTinh json.RawMessage // jsonb; mặc định "{}"
}

// HopLe kiểm dữ liệu danh mục tối thiểu.
func (d DanhMucGhi) HopLe() error {
	var vp []errs.ViPhamTruong
	if strings.TrimSpace(d.Loai) == "" {
		vp = append(vp, errs.ViPhamTruong{Truong: "loai", Ly: "bắt buộc"})
	}
	if strings.TrimSpace(d.Ma) == "" {
		vp = append(vp, errs.ViPhamTruong{Truong: "ma", Ly: "bắt buộc"})
	}
	if strings.TrimSpace(d.Ten) == "" {
		vp = append(vp, errs.ViPhamTruong{Truong: "ten", Ly: "bắt buộc"})
	}
	if len(d.ThuocTinh) > 0 {
		var tmp any
		if err := json.Unmarshal(d.ThuocTinh, &tmp); err != nil {
			vp = append(vp, errs.ViPhamTruong{Truong: "thuocTinh", Ly: "JSON không hợp lệ"})
		}
	}
	if len(vp) > 0 {
		return errs.MoiViPham("DANH_MUC_SAI", "Dữ liệu danh mục không hợp lệ", vp)
	}
	return nil
}

// Các loại phạm vi gán vai trò (gan_vai_tro.scope_type) — khớp CHECK của CSDL.
var scopeHopLe = map[string]bool{
	"SYSTEM": true, "ORG": true, "PROJECT": true, "FOLDER": true, "DOCSET": true, "DOC": true,
}

// HopLeGanVaiTro kiểm ràng buộc chủ thể + phạm vi trước khi ghi (phản chiếu CHECK CSDL,
// trả lỗi 400 thân thiện thay vì 500 từ ràng buộc).
func HopLeGanVaiTro(loaiChuThe string, nguoiDungID, nhomID *int64, scopeType string, scopeID *int64) error {
	var vp []errs.ViPhamTruong
	switch loaiChuThe {
	case "USER":
		if nguoiDungID == nil || nhomID != nil {
			vp = append(vp, errs.ViPhamTruong{Truong: "nguoiDungId", Ly: "USER cần nguoiDungId, không có nhomId"})
		}
	case "GROUP":
		if nhomID == nil || nguoiDungID != nil {
			vp = append(vp, errs.ViPhamTruong{Truong: "nhomId", Ly: "GROUP cần nhomId, không có nguoiDungId"})
		}
	default:
		vp = append(vp, errs.ViPhamTruong{Truong: "loaiChuThe", Ly: "phải là USER hoặc GROUP"})
	}
	if !scopeHopLe[scopeType] {
		vp = append(vp, errs.ViPhamTruong{Truong: "scopeType", Ly: "không hợp lệ"})
	} else if scopeType == "SYSTEM" && scopeID != nil {
		vp = append(vp, errs.ViPhamTruong{Truong: "scopeId", Ly: "SYSTEM không có scopeId"})
	} else if scopeType != "SYSTEM" && scopeID == nil {
		vp = append(vp, errs.ViPhamTruong{Truong: "scopeId", Ly: "bắt buộc khi scopeType khác SYSTEM"})
	}
	if len(vp) > 0 {
		return errs.MoiViPham("GAN_VAI_TRO_SAI", "Gán vai trò không hợp lệ", vp)
	}
	return nil
}

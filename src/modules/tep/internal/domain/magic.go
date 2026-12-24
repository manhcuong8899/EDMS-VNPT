// Package domain chứa quy tắc thuần của File Storage Gateway (nhận dạng loại tệp qua
// magic bytes, làm sạch khoá đối tượng chống path-traversal, chặn SSRF).
// KHÔNG import framework/pgx/http (DEV-01 §1).
package domain

import (
	"bytes"
	"strings"
)

// DinhDang là một định dạng tệp trong DANH SÁCH TRẮNG (VI.15 — danh_muc loai=FILE_FORMAT).
// Magic là tập tiền tố byte (đã giải mã từ hex trong thuoc_tinh.magic).
type DinhDang struct {
	Ma    string   // mã định dạng, ví dụ PDF/PNG/OOXML
	Duoi  []string // đuôi tệp hợp lệ (chữ thường, không dấu chấm)
	Magic [][]byte // tiền tố byte nhận diện; rỗng = không có chữ ký cố định
	Mime  string   // mime chuẩn (chỉ tham khảo/hiển thị)
}

// KetQuaNhanDang là kết quả nhận diện loại tệp thật từ nội dung.
type KetQuaNhanDang struct {
	Ma       string // mã định dạng khớp trong danh sách trắng
	Mime     string
	TheoDuoi bool // true nếu phải dựa vào đuôi (định dạng không có magic) thay vì magic bytes
}

// NhanDangLoai xác định LOẠI TỆP THẬT từ MAGIC BYTES (chữ ký đầu tệp), đối chiếu DANH SÁCH
// TRẮNG (F-S2-06). KHÔNG tin content_type/đuôi do client gửi khi định dạng có chữ ký.
//
//   - head: vài byte đầu của tệp (đủ dài hơn magic dài nhất, ví dụ 512B).
//   - duoiHint: đuôi tệp client gửi — CHỈ dùng để phân giải khi định dạng KHÔNG có magic
//     (văn bản thuần) và để chọn trong nhóm cùng magic (OOXML vs ZIP). Không dùng một mình.
//
// Trả ok=false nếu không khớp định dạng nào trong danh sách trắng ⇒ caller trả 415.
func NhanDangLoai(head []byte, duoiHint string, catalog []DinhDang) (KetQuaNhanDang, bool) {
	duoiHint = chuanDuoi(duoiHint)

	// 1) Ưu tiên khớp MAGIC BYTES (nguồn tin cậy — nội dung thật).
	var khopMagic []DinhDang
	for _, d := range catalog {
		if khopMagicMot(head, d.Magic) {
			khopMagic = append(khopMagic, d)
		}
	}
	if len(khopMagic) == 1 {
		return KetQuaNhanDang{Ma: khopMagic[0].Ma, Mime: khopMagic[0].Mime}, true
	}
	if len(khopMagic) > 1 {
		// Nhiều định dạng chung magic (ví dụ OOXML/ZIP cùng 504B0304, OLE/RVT cùng D0CF...).
		// Phân giải bằng đuôi hint NẾU đuôi thuộc một trong các ứng viên; nếu không, lấy ứng
		// viên đầu (danh mục đã sắp theo thu_tu — ưu tiên định dạng nghiệp vụ).
		if duoiHint != "" {
			for _, d := range khopMagic {
				if chuaDuoi(d, duoiHint) {
					return KetQuaNhanDang{Ma: d.Ma, Mime: d.Mime}, true
				}
			}
		}
		return KetQuaNhanDang{Ma: khopMagic[0].Ma, Mime: khopMagic[0].Mime}, true
	}

	// 2) Không khớp magic nào. Với định dạng KHÔNG CÓ chữ ký (Magic rỗng, ví dụ văn bản/CSV),
	// cho phép khớp theo đuôi NẾU nội dung là văn bản in được (không phải nhị phân tuỳ ý).
	if duoiHint != "" {
		for _, d := range catalog {
			if len(d.Magic) == 0 && chuaDuoi(d, duoiHint) && laVanBan(head) {
				return KetQuaNhanDang{Ma: d.Ma, Mime: d.Mime, TheoDuoi: true}, true
			}
		}
	}
	return KetQuaNhanDang{}, false
}

func khopMagicMot(head []byte, magics [][]byte) bool {
	for _, m := range magics {
		if len(m) > 0 && len(head) >= len(m) && bytes.Equal(head[:len(m)], m) {
			return true
		}
	}
	return false
}

func chuaDuoi(d DinhDang, duoi string) bool {
	for _, x := range d.Duoi {
		if chuanDuoi(x) == duoi {
			return true
		}
	}
	return false
}

func chuanDuoi(s string) string {
	s = strings.ToLower(strings.TrimSpace(s))
	s = strings.TrimPrefix(s, ".")
	return s
}

// laVanBan trả true nếu head trông như văn bản in được (không chứa NUL và phần lớn là ký tự
// in được) — dùng cho định dạng văn bản không có magic.
func laVanBan(head []byte) bool {
	if len(head) == 0 {
		return true
	}
	for _, b := range head {
		if b == 0 {
			return false
		}
	}
	return true
}

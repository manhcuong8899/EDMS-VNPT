package integration

import (
	"context"
	"testing"
)

// TestQuyTrinhCauHinhVaTienTrinh kiểm trên PG THẬT qua HTTP: đọc định nghĩa (bước + chuyển
// tiếp), chặn sửa bản đã dùng → tạo phiên bản mới (thể hiện cũ không đổi), gán quy trình cho
// dự án, trình → theo dõi tiến trình thể hiện.
func TestQuyTrinhCauHinhVaTienTrinh(t *testing.T) {
	pool := moPool(t)
	ctx := context.Background()
	h := dungStackNV(t, pool)

	const mk = "QTCfg#Pass2026"
	adminID, adminTen := themNguoiMatKhau(t, pool, "NOI_BO", mk)
	u2ID, _ := themNguoiMatKhau(t, pool, "NOI_BO", mk)
	u3ID, _ := themNguoiMatKhau(t, pool, "NOI_BO", mk)
	capVaiTroPham(t, pool, adminID, "SYSTEM", nil,
		"PERM.IV.1.VIEW", "PERM.IV.1.CREATE", "PERM.IV.1.TOGGLE_ACTIVE",
		"PERM.IV.2.CREATE", "PERM.IV.2.UPDATE", "PERM.IV.2.DELETE",
		"PERM.IV.3.UPDATE", "PERM.II.1.SUBMIT", "PERM.II.2.TRACK")
	ca := dangNhap(t, h, adminTen, mk)

	// 1) Tạo định nghĩa (DRAFT v1) + 2 bước + tuyến, rồi kích hoạt.
	w, body := ca.do("POST", "/quy-trinh", map[string]any{"ma": "QTC_" + rnd(), "ten": "QT cấu hình"})
	if w.Code != 201 {
		t.Fatalf("tạo định nghĩa phải 201, nhận %d %v", w.Code, body)
	}
	qtV1 := int64(body["id"].(float64))

	w, body = ca.do("POST", "/quy-trinh/"+itoaI(qtV1)+"/buoc", map[string]any{
		"thuTu": 1, "ten": "Kiểm tra", "loaiBuoc": "CHECK", "cheDo": "ANY", "hanNgay": 3,
		"kieuPhanGiai": "USER", "nguoiDungId": u2ID,
	})
	if w.Code != 201 {
		t.Fatalf("thêm bước 1 phải 201, nhận %d %v", w.Code, body)
	}
	buoc1 := int64(body["id"].(float64))
	w, body = ca.do("POST", "/quy-trinh/"+itoaI(qtV1)+"/buoc", map[string]any{
		"thuTu": 2, "ten": "Phê duyệt", "loaiBuoc": "APPROVE", "cheDo": "ANY", "hanNgay": 3,
		"kieuPhanGiai": "USER", "nguoiDungId": u3ID,
	})
	if w.Code != 201 {
		t.Fatalf("thêm bước 2 phải 201, nhận %d", w.Code)
	}
	buoc2 := int64(body["id"].(float64))
	// Tuyến: start→buoc1, buoc1→buoc2 (PASS), buoc2→kết thúc (PASS).
	ca.do("POST", "/quy-trinh/"+itoaI(qtV1)+"/chuyen-tiep", map[string]any{"denBuocId": buoc1, "ketQua": "PASS"})
	ca.do("POST", "/quy-trinh/"+itoaI(qtV1)+"/chuyen-tiep", map[string]any{"tuBuocId": buoc1, "denBuocId": buoc2, "ketQua": "PASS"})
	ca.do("POST", "/quy-trinh/"+itoaI(qtV1)+"/chuyen-tiep", map[string]any{"tuBuocId": buoc2, "ketQua": "PASS"})
	if w, _ := ca.do("POST", "/quy-trinh/"+itoaI(qtV1)+"/kich-hoat", map[string]any{}); w.Code != 204 {
		t.Fatalf("kích hoạt phải 204, nhận %d", w.Code)
	}

	// 2) Đọc chi tiết định nghĩa: phải có 2 bước + 3 tuyến.
	w, det := ca.do("GET", "/quy-trinh/"+itoaI(qtV1), nil)
	if w.Code != 200 {
		t.Fatalf("đọc định nghĩa phải 200, nhận %d %v", w.Code, det)
	}
	if bs, _ := det["buoc"].([]any); len(bs) != 2 {
		t.Fatalf("phải có 2 bước, nhận %v", det["buoc"])
	}
	if cts, _ := det["chuyenTiep"].([]any); len(cts) != 3 {
		t.Fatalf("phải có 3 tuyến, nhận %v", det["chuyenTiep"])
	}

	// 3) Sửa bước của bản ĐÃ KÍCH HOẠT → 409 (phải tạo phiên bản mới).
	if w, _ := ca.do("PUT", "/quy-trinh/"+itoaI(qtV1)+"/buoc/"+itoaI(buoc1), map[string]any{
		"thuTu": 1, "ten": "Sửa trực tiếp", "loaiBuoc": "CHECK", "cheDo": "ANY", "hanNgay": 5,
		"kieuPhanGiai": "USER", "nguoiDungId": u2ID,
	}); w.Code != 409 {
		t.Fatalf("sửa bản đã dùng phải 409, nhận %d", w.Code)
	}

	// 4) Tạo PHIÊN BẢN MỚI (DRAFT v2) rồi sửa bước trên bản mới → 204.
	w, body = ca.do("POST", "/quy-trinh/"+itoaI(qtV1)+"/phien-ban-moi", map[string]any{})
	if w.Code != 201 {
		t.Fatalf("tạo phiên bản mới phải 201, nhận %d %v", w.Code, body)
	}
	qtV2 := int64(body["id"].(float64))
	// Lấy id bước tương ứng trên v2.
	_, detV2 := ca.do("GET", "/quy-trinh/"+itoaI(qtV2), nil)
	bsV2 := detV2["buoc"].([]any)
	buoc1V2 := int64(bsV2[0].(map[string]any)["id"].(float64))
	if w, _ := ca.do("PUT", "/quy-trinh/"+itoaI(qtV2)+"/buoc/"+itoaI(buoc1V2), map[string]any{
		"thuTu": 1, "ten": "Kiểm tra (v2)", "loaiBuoc": "CHECK", "cheDo": "ALL", "hanNgay": 7,
		"kieuPhanGiai": "USER", "nguoiDungId": u2ID,
	}); w.Code != 204 {
		t.Fatalf("sửa bước bản DRAFT v2 phải 204, nhận %d", w.Code)
	}
	// Bản v1 KHÔNG đổi: tên bước 1 vẫn "Kiểm tra", hạn 3.
	var tenV1 string
	var hanV1 int
	pool.QueryRow(ctx, "select ten, han_ngay from buoc_quy_trinh where id=$1", buoc1).Scan(&tenV1, &hanV1)
	if tenV1 != "Kiểm tra" || hanV1 != 3 {
		t.Fatalf("bản v1 phải bất biến, nhận ten=%q han=%d", tenV1, hanV1)
	}

	// 5) Gán quy trình (v1 ACTIVE) cho dự án; gán bản DRAFT v2 phải 409.
	b := dungDuLieuNghiepVu(t, pool, adminID)
	if w, _ := ca.do("PUT", "/du-an/"+itoaI(b.duAn)+"/quy-trinh", map[string]any{"quyTrinhId": qtV2}); w.Code != 409 {
		t.Fatalf("gán bản DRAFT cho dự án phải 409, nhận %d", w.Code)
	}
	if w, _ := ca.do("PUT", "/du-an/"+itoaI(b.duAn)+"/quy-trinh", map[string]any{"quyTrinhId": qtV1}); w.Code != 204 {
		t.Fatalf("gán bản ACTIVE cho dự án phải 204, nhận %d", w.Code)
	}

	// 6) Trình bộ → tạo thể hiện; theo dõi tiến trình.
	if w, body := ca.do("POST", "/bo-ho-so/"+itoaI(b.bo)+"/trinh", map[string]any{"mucDich": "KIEM_TRA"}); w.Code != 201 {
		t.Fatalf("trình bộ phải 201, nhận %d %v", w.Code, body)
	}
	w, prog := ca.do("GET", "/bo-ho-so/"+itoaI(b.bo)+"/the-hien", nil)
	if w.Code != 200 {
		t.Fatalf("theo dõi tiến trình phải 200, nhận %d %v", w.Code, prog)
	}
	rows := prog["rows"].([]any)
	if len(rows) != 1 {
		t.Fatalf("phải có 1 thể hiện, nhận %d", len(rows))
	}
	th := rows[0].(map[string]any)
	if th["trangThai"] != "RUNNING" {
		t.Fatalf("thể hiện phải RUNNING, nhận %v", th["trangThai"])
	}
	nv := th["nhiemVu"].([]any)
	if len(nv) != 1 {
		t.Fatalf("phải có 1 nhiệm vụ ở bước đầu, nhận %d", len(nv))
	}
	if int64(nv[0].(map[string]any)["nguoiXuLyId"].(float64)) != u2ID {
		t.Fatalf("nhiệm vụ phải giao cho u2, nhận %v", nv[0])
	}
}

package integration

import (
	"context"
	"net/http"
	"strconv"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"

	"edms/src/modules/phanquyen/phanquyen"
	"edms/src/modules/taikhoan/taikhoan"
	"edms/src/modules/tochuc/tochuc"
)

func itoaI(v int64) string { return strconv.FormatInt(v, 10) }

// dungStackToChuc lắp stack HTTP gồm tổ chức + tài khoản (phiên/CSRF) + phân quyền.
func dungStackToChuc(t *testing.T, pool *pgxpool.Pool) http.Handler {
	t.Helper()
	ctx := context.Background()
	tochucMod := tochuc.Moi(pool)
	pqMod := phanquyen.Moi(pool, tochucMod)
	tk := taikhoan.Moi(pool, khoaIT(), taikhoan.CauHinh{LaDev: true, CookieSecure: false, PhatHanh: "EDMS"})
	reg := pqMod.Registry()
	reg.DangKy(tochucMod)
	reg.DangKy(tk)
	if _, _, err := reg.DongBo(ctx); err != nil {
		t.Fatalf("đồng bộ quyền: %v", err)
	}
	pdp := pqMod.PDPCong()
	mux := http.NewServeMux()
	tochucMod.DangKyHTTP(mux, pdp)
	tk.DangKyHTTP(mux, pdp)
	h := tk.MiddlewareCSRF()(mux)
	h = tk.MiddlewarePhien()(h)
	return h
}

// TestToChucCRUDHTTP kiểm CRUD cây tổ chức qua HTTP trên PG THẬT: tạo (tính ltree), di chuyển
// nhánh (cập nhật ltree hậu duệ), CHỐNG VÒNG, kiểm quyền (thiếu quyền 403), ràng buộc ngừng.
func TestToChucCRUDHTTP(t *testing.T) {
	pool := moPool(t)
	ctx := context.Background()
	lc := loaiCapMau(t, ctx, pool)
	h := dungStackToChuc(t, pool)

	const mk = "ToChuc#Pass2026"
	adminID, adminTen := themNguoiMatKhau(t, pool, "NOI_BO", mk)
	capVaiTroPham(t, pool, adminID, "SYSTEM", nil,
		"PERM.VI.14.VIEW", "PERM.VI.14.CREATE", "PERM.VI.14.UPDATE", "PERM.VI.14.TOGGLE_ACTIVE")
	ca := dangNhap(t, h, adminTen, mk)

	// Người thiếu quyền (chỉ VIEW).
	noID, noTen := themNguoiMatKhau(t, pool, "NOI_BO", mk)
	capVaiTroPham(t, pool, noID, "SYSTEM", nil, "PERM.VI.14.VIEW")
	cNo := dangNhap(t, h, noTen, mk)

	// Nút gốc có sẵn (qua SQL) để làm cha hợp lệ.
	goc := themNut(t, ctx, pool, lc, nil)

	// 1) Tạo B dưới gốc.
	w, body := ca.do("POST", "/api/to-chuc", map[string]any{"ma": "CR_B_" + rnd(), "ten": "B", "loaiCapId": lc, "chaId": goc})
	if w.Code != 201 {
		t.Fatalf("tạo B phải 201, nhận %d %v", w.Code, body)
	}
	idB := int64(body["id"].(float64))

	// 2) Tạo C dưới B.
	w, body = ca.do("POST", "/api/to-chuc", map[string]any{"ma": "CR_C_" + rnd(), "ten": "C", "loaiCapId": lc, "chaId": idB})
	if w.Code != 201 {
		t.Fatalf("tạo C phải 201, nhận %d %v", w.Code, body)
	}
	idC := int64(body["id"].(float64))

	ddB, ddC := ltreeCua(t, ctx, pool, idB), ltreeCua(t, ctx, pool, idC)
	if !strings.HasPrefix(ddC, ddB+".") {
		t.Fatalf("C (%s) phải là hậu duệ B (%s)", ddC, ddB)
	}

	// 3) Thiếu quyền CREATE → 403.
	if w, _ := cNo.do("POST", "/api/to-chuc", map[string]any{"ma": "X_" + rnd(), "ten": "X", "loaiCapId": lc, "chaId": goc}); w.Code != 403 {
		t.Fatalf("thiếu quyền CREATE phải 403, nhận %d", w.Code)
	}

	// 4) Tạo D dưới gốc, rồi di chuyển B (kèm C) sang D.
	w, body = ca.do("POST", "/api/to-chuc", map[string]any{"ma": "CR_D_" + rnd(), "ten": "D", "loaiCapId": lc, "chaId": goc})
	if w.Code != 201 {
		t.Fatalf("tạo D phải 201, nhận %d %v", w.Code, body)
	}
	idD := int64(body["id"].(float64))

	// CHỐNG VÒNG: chuyển B vào C (hậu duệ) → 409.
	if w, _ := ca.do("POST", "/api/to-chuc/"+itoaI(idB)+"/di-chuyen", map[string]any{"chaMoiId": idC}); w.Code != 409 {
		t.Fatalf("chuyển vào hậu duệ phải 409, nhận %d", w.Code)
	}
	if ltreeCua(t, ctx, pool, idB) != ddB {
		t.Fatal("ltree B không được đổi khi di chuyển lỗi")
	}

	// Di chuyển hợp lệ B→D.
	if w, _ := ca.do("POST", "/api/to-chuc/"+itoaI(idB)+"/di-chuyen", map[string]any{"chaMoiId": idD}); w.Code != 204 {
		t.Fatalf("di chuyển hợp lệ phải 204, nhận %d", w.Code)
	}
	ddD := ltreeCua(t, ctx, pool, idD)
	newB, newC := ltreeCua(t, ctx, pool, idB), ltreeCua(t, ctx, pool, idC)
	if !strings.HasPrefix(newB, ddD+".") || !strings.HasPrefix(newC, newB+".") {
		t.Fatalf("ltree sau di chuyển sai: D=%s B=%s C=%s", ddD, newB, newC)
	}

	// 5) Sửa tên B.
	if w, _ := ca.do("PUT", "/api/to-chuc/"+itoaI(idB)+"", map[string]any{"ma": "CR_B2_" + rnd(), "ten": "B sửa", "loaiCapId": lc}); w.Code != 204 {
		t.Fatalf("sửa B phải 204, nhận %d", w.Code)
	}

	// 6) Ngừng C (lá, không ràng buộc) → 204; gắn người vào D rồi ngừng D → 409.
	if w, _ := ca.do("POST", "/api/to-chuc/"+itoaI(idC)+"/ngung", map[string]any{"active": false}); w.Code != 204 {
		t.Fatalf("ngừng C phải 204, nhận %d", w.Code)
	}
	nguoi := themNguoi(t, ctx, pool)
	pool.Exec(ctx, "insert into nguoi_dung_don_vi(nguoi_dung_id, don_vi_id, la_chinh) values($1,$2,true)", nguoi, idD)
	if w, _ := ca.do("POST", "/api/to-chuc/"+itoaI(idD)+"/ngung", map[string]any{"active": false}); w.Code != 409 {
		t.Fatalf("ngừng D còn người gắn phải 409, nhận %d", w.Code)
	}
}

func ltreeCua(t *testing.T, ctx context.Context, pool *pgxpool.Pool, id int64) string {
	t.Helper()
	var dd string
	if err := pool.QueryRow(ctx, "select duong_dan::text from don_vi_to_chuc where id=$1", id).Scan(&dd); err != nil {
		t.Fatalf("đọc ltree: %v", err)
	}
	return dd
}

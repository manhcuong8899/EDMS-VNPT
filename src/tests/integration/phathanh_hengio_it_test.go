package integration

import (
	"context"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

// boSanSangPhatHanh đưa một bộ về WAIT_ISSUE kèm thể hiện APPROVED (đủ điều kiện phát hành).
func boSanSangPhatHanh(t *testing.T, pool *pgxpool.Pool, b boiCanh, nguoiTrinhID int64) {
	t.Helper()
	ctx := context.Background()
	var qt int64
	pool.QueryRow(ctx, "insert into dinh_nghia_quy_trinh(ma, ten, phien_ban, trang_thai) values($1,$1,1,'ACTIVE') returning id", "QTP_"+rnd()).Scan(&qt)
	if _, err := pool.Exec(ctx, `
		insert into the_hien_quy_trinh(bo_ho_so_id, quy_trinh_id, vong, trang_thai, buoc_hien_tai, nguoi_trinh_id, finished_at)
		values($1,$2,1,'APPROVED',1,$3, now())`, b.bo, qt, nguoiTrinhID); err != nil {
		t.Fatalf("thể hiện APPROVED: %v", err)
	}
	if _, err := pool.Exec(ctx, "update bo_ho_so set trang_thai='WAIT_ISSUE' where id=$1", b.bo); err != nil {
		t.Fatalf("WAIT_ISSUE: %v", err)
	}
}

// TestHenPhatHanhVaChoToi kiểm trên PG THẬT qua HTTP: hẹn giờ phát hành (tạo tác vụ nền),
// phát hành cho tôi, xác nhận đã nhận, huỷ hẹn.
func TestHenPhatHanhVaChoToi(t *testing.T) {
	pool := moPool(t)
	ctx := context.Background()
	h := dungStackNV(t, pool)

	const mk = "PHHen#Pass2026"
	adminID, adminTen := themNguoiMatKhau(t, pool, "NOI_BO", mk)
	nhanID, nhanTen := themNguoiMatKhau(t, pool, "NOI_BO", mk)
	capVaiTroPham(t, pool, adminID, "SYSTEM", nil,
		"PERM.III.2.SCHEDULE_RELEASE", "PERM.III.2.CANCEL_SCHEDULE", "PERM.III.3.VIEW")
	capVaiTroPham(t, pool, nhanID, "SYSTEM", nil, "PERM.III.3.VIEW", "PERM.III.3.ACK_RECEIPT")
	ca := dangNhap(t, h, adminTen, mk)
	cn := dangNhap(t, h, nhanTen, mk)

	b := dungDuLieuNghiepVu(t, pool, adminID)
	boSanSangPhatHanh(t, pool, b, adminID)

	// Hẹn quá khứ → 400.
	past := time.Now().Add(-time.Hour).Format(time.RFC3339)
	if w, _ := ca.do("POST", "/bo-ho-so/"+itoaI(b.bo)+"/hen-phat-hanh", map[string]any{"henLuc": past, "nguoiNhan": []int64{nhanID}}); w.Code != 400 {
		t.Fatalf("hẹn quá khứ phải 400, nhận %d", w.Code)
	}

	// Hẹn tương lai → 201 + tác vụ nền PENDING.
	fut := time.Now().Add(2 * time.Hour).Format(time.RFC3339)
	w, body := ca.do("POST", "/bo-ho-so/"+itoaI(b.bo)+"/hen-phat-hanh", map[string]any{"henLuc": fut, "nguoiNhan": []int64{nhanID}})
	if w.Code != 201 {
		t.Fatalf("hẹn phát hành phải 201, nhận %d %v", w.Code, body)
	}
	phID := int64(body["id"].(float64))

	var tt string
	pool.QueryRow(ctx, "select trang_thai from phat_hanh where id=$1", phID).Scan(&tt)
	if tt != "SCHEDULED" {
		t.Fatalf("phiếu phải SCHEDULED, nhận %q", tt)
	}
	var soViec int
	pool.QueryRow(ctx, "select count(*) from hang_doi_tac_vu where loai='SCHEDULE_RELEASE' and trang_thai='PENDING' and khoa_chong_trung=$1", "SCHEDULE_RELEASE:"+itoaI(phID)).Scan(&soViec)
	if soViec != 1 {
		t.Fatalf("phải đặt 1 tác vụ nền SCHEDULE_RELEASE, nhận %d", soViec)
	}

	// Người nhận xem "phát hành cho tôi" → thấy phiếu, chưa xác nhận.
	w, cho := cn.do("POST", "/phat-hanh/cho-toi/tra-cuu", map[string]any{})
	if w.Code != 200 {
		t.Fatalf("phát hành cho tôi phải 200, nhận %d %v", w.Code, cho)
	}
	rows := cho["rows"].([]any)
	if len(rows) != 1 || rows[0].(map[string]any)["daXacNhan"].(bool) {
		t.Fatalf("phải thấy 1 phiếu chưa xác nhận, nhận %v", rows)
	}

	// Người KHÁC (admin) không phải người nhận → không thấy trong "cho tôi".
	w, choAdmin := ca.do("POST", "/phat-hanh/cho-toi/tra-cuu", map[string]any{})
	_ = w
	if len(choAdmin["rows"].([]any)) != 0 {
		t.Fatalf("admin không phải người nhận, không được thấy phiếu")
	}

	// Xác nhận đã nhận → 204; sau đó daXacNhan=true.
	if w, _ := cn.do("POST", "/phat-hanh/"+itoaI(phID)+"/xac-nhan-nhan", map[string]any{}); w.Code != 204 {
		t.Fatalf("xác nhận nhận phải 204, nhận %d", w.Code)
	}
	_, cho2 := cn.do("POST", "/phat-hanh/cho-toi/tra-cuu", map[string]any{})
	if !cho2["rows"].([]any)[0].(map[string]any)["daXacNhan"].(bool) {
		t.Fatal("sau xác nhận phải daXacNhan=true")
	}

	// Huỷ hẹn → 204; phiếu CANCELLED + tác vụ nền CANCELLED.
	if w, _ := ca.do("POST", "/phat-hanh/"+itoaI(phID)+"/huy-hen", map[string]any{}); w.Code != 204 {
		t.Fatalf("huỷ hẹn phải 204, nhận %d", w.Code)
	}
	pool.QueryRow(ctx, "select trang_thai from phat_hanh where id=$1", phID).Scan(&tt)
	if tt != "CANCELLED" {
		t.Fatalf("phiếu phải CANCELLED sau huỷ hẹn, nhận %q", tt)
	}
	var ttViec string
	pool.QueryRow(ctx, "select trang_thai from hang_doi_tac_vu where khoa_chong_trung=$1", "SCHEDULE_RELEASE:"+itoaI(phID)).Scan(&ttViec)
	if ttViec != "CANCELLED" {
		t.Fatalf("tác vụ nền phải CANCELLED, nhận %q", ttViec)
	}

	// Huỷ hẹn lần hai → 409 (không còn SCHEDULED).
	if w, _ := ca.do("POST", "/phat-hanh/"+itoaI(phID)+"/huy-hen", map[string]any{}); w.Code != 409 {
		t.Fatalf("huỷ hẹn phiếu đã huỷ phải 409, nhận %d", w.Code)
	}
}

package integration

import (
	"bufio"
	"context"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"edms/src/modules/binhluan/binhluan"
	"edms/src/modules/hethong/hethong"
	"edms/src/modules/hoso/hoso"
	"edms/src/modules/phanquyen/phanquyen"
	"edms/src/modules/phathanh/phathanh"
	"edms/src/modules/quytrinh/quytrinh"
	"edms/src/modules/taikhoan/taikhoan"
	"edms/src/modules/tep/tep"
	"edms/src/modules/thongbao/thongbao"
	"edms/src/modules/tochuc/tochuc"
	"edms/src/platform/sse"
)

// dungStackNV lắp ráp TOÀN BỘ stack HTTP gồm slice nghiệp vụ đợt 1 (quy trình + phát hành +
// bình luận + thông báo) — giống bootstrap. Trả handler đã bọc phiên thật + CSRF.
func dungStackNV(t *testing.T, pool *pgxpool.Pool) http.Handler {
	t.Helper()
	ctx := context.Background()
	tochucMod := tochuc.Moi(pool)
	pqMod := phanquyen.Moi(pool, tochucMod)
	khoa := khoaIT()
	tk := taikhoan.Moi(pool, khoa, taikhoan.CauHinh{LaDev: true, CookieSecure: false, PhatHanh: "EDMS"})
	ht := hethong.Moi(pool, true)
	tepMod, err := tep.Moi(pool, tep.CauHinh{ThuMucCucBo: t.TempDir()}, nil)
	if err != nil {
		t.Fatalf("lắp module tệp: %v", err)
	}
	hosoMod := hoso.Moi(pool, tepMod.DichVu(), khoa)
	pqMod.DatPhanGiaiThuMuc(hosoMod)

	hub := sse.HubMoi()
	tbMod := thongbao.Moi(pool, hub)
	qtMod := quytrinh.Moi(pool, tochucMod, tbMod)
	phMod := phathanh.Moi(pool, tbMod)
	blMod := binhluan.Moi(pool, hub, tbMod)

	reg := pqMod.Registry()
	reg.DangKy(tochucMod)
	reg.DangKy(tk)
	reg.DangKy(ht)
	reg.DangKy(hosoMod)
	reg.DangKy(qtMod)
	reg.DangKy(phMod)
	reg.DangKy(blMod)
	if _, _, err := reg.DongBo(ctx); err != nil {
		t.Fatalf("đồng bộ quyền: %v", err)
	}
	pdp := pqMod.PDPCong()
	mux := http.NewServeMux()
	tk.DangKyHTTP(mux, pdp)
	hosoMod.DangKyHTTP(mux, pdp)
	qtMod.DangKyHTTP(mux, pdp)
	phMod.DangKyHTTP(mux, pdp)
	blMod.DangKyHTTP(mux, pdp)
	tbMod.DangKyHTTP(mux)

	h := tk.MiddlewareCSRF()(mux)
	h = tk.MiddlewarePhien()(h)
	return h
}

// --- Trợ giúp dựng dữ liệu nghiệp vụ trực tiếp qua SQL ---

type boiCanh struct {
	duAn, thuMuc, bo, taiLieu, phienBan int64
	duongDan                            string
}

func dungDuLieuNghiepVu(t *testing.T, pool *pgxpool.Pool, nguoiLapID int64) boiCanh {
	t.Helper()
	ctx := context.Background()
	var b boiCanh
	if err := pool.QueryRow(ctx,
		"insert into du_an(ma, ten, created_by) values($1,$1,$2) returning id", "DA_"+rnd(), nguoiLapID).Scan(&b.duAn); err != nil {
		t.Fatalf("du_an: %v", err)
	}
	if err := pool.QueryRow(ctx,
		"insert into thu_muc(du_an_id, duong_dan, ten) values($1,$2::ltree,$3) returning id", b.duAn, "1", "Root").Scan(&b.thuMuc); err != nil {
		t.Fatalf("thu_muc: %v", err)
	}
	// duong_dan = chính id thư mục (gốc nhánh).
	if _, err := pool.Exec(ctx, "update thu_muc set duong_dan=id::text::ltree where id=$1", b.thuMuc); err != nil {
		t.Fatalf("cập nhật duong_dan: %v", err)
	}
	pool.QueryRow(ctx, "select duong_dan::text from thu_muc where id=$1", b.thuMuc).Scan(&b.duongDan)
	if err := pool.QueryRow(ctx,
		`insert into bo_ho_so(du_an_id, thu_muc_id, ma, ten, loai_ho_so, giai_doan, bo_mon, trang_thai, nguoi_lap_id)
		 values($1,$2,$3,$3,'BV','TK','KC','DRAFT',$4) returning id`,
		b.duAn, b.thuMuc, "BHS_"+rnd(), nguoiLapID).Scan(&b.bo); err != nil {
		t.Fatalf("bo_ho_so: %v", err)
	}
	if err := pool.QueryRow(ctx,
		"insert into tai_lieu(bo_ho_so_id, ma, ten, loai_tai_lieu) values($1,$2,$2,'BV') returning id",
		b.bo, "TL_"+rnd()).Scan(&b.taiLieu); err != nil {
		t.Fatalf("tai_lieu: %v", err)
	}
	var tep int64
	pool.QueryRow(ctx,
		`insert into tep_luu_tru(storage_key, ten_tep, duoi, content_type, dung_luong, sha256, trang_thai_quet, created_by)
		 values($1,'a.pdf','pdf','application/pdf',10,$2,'SACH',$3) returning id`,
		"sk_"+rnd(), strings.Repeat("a", 64), nguoiLapID).Scan(&tep)
	if err := pool.QueryRow(ctx,
		"insert into phien_ban_tai_lieu(tai_lieu_id, so_phien_ban, revision, tep_id, created_by) values($1,1,0,$2,$3) returning id",
		b.taiLieu, tep, nguoiLapID).Scan(&b.phienBan); err != nil {
		t.Fatalf("phien_ban: %v", err)
	}
	pool.Exec(ctx, "update tai_lieu set phien_ban_hien_tai_id=$2 where id=$1", b.taiLieu, b.phienBan)
	return b
}

// capQuyTrinh cấu hình 1 quy trình soạn→kiểm tra→phê duyệt→phát hành, kích hoạt, gắn mặc định
// cho dự án. buoc1 CHECK phân giải ROLE (thành viên dự án), buoc2 APPROVE phân giải USER.
func capQuyTrinh(t *testing.T, pool *pgxpool.Pool, b boiCanh, vaiTroKiemTra, nguoiPheDuyet int64) {
	t.Helper()
	ctx := context.Background()
	var qt, buoc1, buoc2 int64
	if err := pool.QueryRow(ctx,
		"insert into dinh_nghia_quy_trinh(ma, ten, phien_ban, trang_thai, trinh_lai_tu) values($1,$1,1,'DRAFT','RETURNED_STEP') returning id",
		"QT_"+rnd()).Scan(&qt); err != nil {
		t.Fatalf("dinh_nghia: %v", err)
	}
	pool.QueryRow(ctx,
		`insert into buoc_quy_trinh(quy_trinh_id, thu_tu, ten, loai_buoc, che_do, han_ngay, kieu_phan_giai, vai_tro_du_an_id)
		 values($1,1,'Kiểm tra','CHECK','ANY',3,'ROLE',$2) returning id`, qt, vaiTroKiemTra).Scan(&buoc1)
	pool.QueryRow(ctx,
		`insert into buoc_quy_trinh(quy_trinh_id, thu_tu, ten, loai_buoc, che_do, han_ngay, kieu_phan_giai, nguoi_dung_id)
		 values($1,2,'Phê duyệt','APPROVE','ANY',3,'USER',$2) returning id`, qt, nguoiPheDuyet).Scan(&buoc2)
	// Tuyến: start→buoc1, buoc1→buoc2 (PASS), buoc2→kết thúc (PASS); RETURN về người lập.
	pool.Exec(ctx, "insert into chuyen_tiep(quy_trinh_id, tu_buoc_id, den_buoc_id, ket_qua, dieu_kien) values($1,null,$2,'PASS','{}')", qt, buoc1)
	pool.Exec(ctx, "insert into chuyen_tiep(quy_trinh_id, tu_buoc_id, den_buoc_id, ket_qua, dieu_kien) values($1,$2,$3,'PASS','{}')", qt, buoc1, buoc2)
	pool.Exec(ctx, "insert into chuyen_tiep(quy_trinh_id, tu_buoc_id, den_buoc_id, ket_qua, dieu_kien) values($1,$2,null,'PASS','{}')", qt, buoc2)
	pool.Exec(ctx, "insert into chuyen_tiep(quy_trinh_id, tu_buoc_id, den_buoc_id, ket_qua, dieu_kien) values($1,$2,null,'RETURN','{}')", qt, buoc1)
	pool.Exec(ctx, "insert into chuyen_tiep(quy_trinh_id, tu_buoc_id, den_buoc_id, ket_qua, dieu_kien) values($1,$2,null,'RETURN','{}')", qt, buoc2)
	if _, err := pool.Exec(ctx, "update dinh_nghia_quy_trinh set trang_thai='ACTIVE' where id=$1", qt); err != nil {
		t.Fatalf("kích hoạt: %v", err)
	}
	if _, err := pool.Exec(ctx, "update du_an set quy_trinh_mac_dinh_id=$2 where id=$1", b.duAn, qt); err != nil {
		t.Fatalf("gắn quy trình dự án: %v", err)
	}
}

// nhiemVuMo lấy id nhiệm vụ OPEN của một người ở một thể hiện.
func nhiemVuMo(t *testing.T, pool *pgxpool.Pool, nguoiID int64) int64 {
	t.Helper()
	var id int64
	if err := pool.QueryRow(context.Background(),
		"select id from nhiem_vu where nguoi_xu_ly_id=$1 and trang_thai='OPEN' order by id desc limit 1", nguoiID).Scan(&id); err != nil {
		t.Fatalf("không tìm thấy nhiệm vụ OPEN của %d: %v", nguoiID, err)
	}
	return id
}

func TestLuongNghiepVuDayDu(t *testing.T) {
	pool := moPool(t)
	ctx := context.Background()
	h := dungStackNV(t, pool)

	// --- Người dùng + quyền (SYSTEM để tập trung vào tách bạch vai trò/sở hữu nhiệm vụ) ---
	const mk = "matkhau_manh_123"
	lapID, lapTen := themNguoiMatKhau(t, pool, "NOI_BO", mk)
	ktID, ktTen := themNguoiMatKhau(t, pool, "NOI_BO", mk)
	pdID, pdTen := themNguoiMatKhau(t, pool, "NOI_BO", mk)
	dmID, dmTen := themNguoiMatKhau(t, pool, "NOI_BO", mk) // đầu mối phát hành

	full := []string{
		"PERM.II.1.SUBMIT", "PERM.II.1.RESUBMIT", "PERM.II.3.OPEN_TASK", "PERM.II.3.APPROVE_PASS",
		"PERM.II.3.RETURN", "PERM.III.2.RELEASE", "PERM.III.1.PRECHECK_RELEASE",
		"PERM.II.6.COMMENT_ADD", "PERM.II.6.COMMENT_VIEW", "PERM.II.6.COMMENT_LIVE",
		"PERM.I.6.VIEW",
	}
	for _, uid := range []int64{lapID, ktID, pdID, dmID} {
		capVaiTroPham(t, pool, uid, "SYSTEM", nil, full...)
	}

	b := dungDuLieuNghiepVu(t, pool, lapID)

	// Vai trò dự án cho bước kiểm tra + gán nguoiKiemTra là thành viên.
	var vtKT int64
	pool.QueryRow(ctx, "insert into vai_tro_du_an(ma, ten) values($1,$1) returning id", "VTDA_"+rnd()).Scan(&vtKT)
	pool.Exec(ctx, "insert into thanh_vien_du_an(du_an_id, nguoi_dung_id, vai_tro_du_an_id) values($1,$2,$3)", b.duAn, ktID, vtKT)
	capQuyTrinh(t, pool, b, vtKT, pdID)

	cLap := dangNhap(t, h, lapTen, mk)
	cKT := dangNhap(t, h, ktTen, mk)
	cPD := dangNhap(t, h, pdTen, mk)
	cDM := dangNhap(t, h, dmTen, mk)

	// 1) Trình → ghim phiên bản ACTIVE + phân giải động người bước đầu (nguoiKiemTra qua ROLE).
	w, body := cLap.do("POST", itoaPath("/bo-ho-so/%d/trinh", b.bo), map[string]any{
		"mucDich": "KIEM_TRA", "phienBanIds": []int64{b.phienBan},
	})
	if w.Code != 201 {
		t.Fatalf("trình phải 201, nhận %d %v", w.Code, body)
	}
	var trangThaiBo string
	pool.QueryRow(ctx, "select trang_thai from bo_ho_so where id=$1", b.bo).Scan(&trangThaiBo)
	if trangThaiBo != "IN_REVIEW" {
		t.Fatalf("bộ phải IN_REVIEW sau khi trình, nhận %s", trangThaiBo)
	}
	task1 := nhiemVuMo(t, pool, ktID)

	// 2) SAI người: người lập không phải người được giao → 403.
	w, _ = cLap.do("POST", itoaPath("/nhiem-vu/%d/ket-luan", task1), map[string]any{"ketLuan": "PASS"})
	if w.Code != 403 {
		t.Fatalf("người KHÔNG được giao kết luận phải 403, nhận %d", w.Code)
	}

	// 3) ĐÚNG người kiểm tra → PASS → sang bước phê duyệt (phân giải USER=nguoiPheDuyet).
	w, body = cKT.do("POST", itoaPath("/nhiem-vu/%d/ket-luan", task1), map[string]any{"ketLuan": "PASS"})
	if w.Code != 200 || body["ketQua"] != "ADVANCED" {
		t.Fatalf("kiểm tra PASS phải ADVANCED, nhận %d %v", w.Code, body)
	}
	task2 := nhiemVuMo(t, pool, pdID)

	// 4) Người phê duyệt → PASS → APPROVED → bộ WAIT_ISSUE.
	w, body = cPD.do("POST", itoaPath("/nhiem-vu/%d/ket-luan", task2), map[string]any{"ketLuan": "PASS"})
	if w.Code != 200 || body["ketQua"] != "APPROVED" {
		t.Fatalf("phê duyệt PASS phải APPROVED, nhận %d %v", w.Code, body)
	}
	pool.QueryRow(ctx, "select trang_thai from bo_ho_so where id=$1", b.bo).Scan(&trangThaiBo)
	if trangThaiBo != "WAIT_ISSUE" {
		t.Fatalf("bộ phải WAIT_ISSUE sau phê duyệt, nhận %s", trangThaiBo)
	}

	// 5) Phát hành → khoá sửa + bộ ISSUED.
	w, body = cDM.do("POST", itoaPath("/bo-ho-so/%d/phat-hanh", b.bo), map[string]any{
		"phienBanIds": []int64{b.phienBan}, "nguoiNhan": []int64{lapID},
	})
	if w.Code != 201 {
		t.Fatalf("phát hành phải 201, nhận %d %v", w.Code, body)
	}
	var khoaBoi *int64
	pool.QueryRow(ctx, "select khoa_boi from tai_lieu where id=$1", b.taiLieu).Scan(&khoaBoi)
	if khoaBoi == nil {
		t.Fatal("phát hành phải KHOÁ SỬA tài liệu (khoa_boi != null)")
	}
	pool.QueryRow(ctx, "select trang_thai from bo_ho_so where id=$1", b.bo).Scan(&trangThaiBo)
	if trangThaiBo != "ISSUED" {
		t.Fatalf("bộ phải ISSUED sau phát hành, nhận %s", trangThaiBo)
	}

	// 6) Bình luận phát sự kiện SSE — mở kết nối SSE (nguoiLap) rồi đăng bình luận (nguoiKiemTra).
	srv := httptest.NewServer(h)
	defer srv.Close()
	suKien := moSSEVaDoi(t, srv.URL, itoaPath("/tai-lieu/%d/binh-luan/stream", b.taiLieu), cLap.cookies[cookiePhien], func() {
		w, body := cKT.do("POST", itoaPath("/tai-lieu/%d/binh-luan", b.taiLieu), map[string]any{
			"phienBanId": b.phienBan, "noiDung": "Xin xem lại chi tiết", "phamVi": "ALL",
		})
		if w.Code != 201 {
			t.Fatalf("thêm bình luận phải 201, nhận %d %v", w.Code, body)
		}
	})
	if !strings.Contains(suKien, "event: binh-luan") {
		t.Fatalf("SSE phải nhận sự kiện bình luận, nhận: %q", suKien)
	}

	// 7) Thiếu quyền xem → chặn bình luận + SSE. Người ngoài: quyền COMMENT nhưng phạm vi dự án KHÁC.
	ngoaiID, ngoaiTen := themNguoiMatKhau(t, pool, "NOI_BO", mk)
	var duAnKhac int64
	pool.QueryRow(ctx, "insert into du_an(ma, ten, created_by) values($1,$1,$2) returning id", "DAK_"+rnd(), ngoaiID).Scan(&duAnKhac)
	capVaiTroPham(t, pool, ngoaiID, "PROJECT", &duAnKhac,
		"PERM.II.6.COMMENT_ADD", "PERM.II.6.COMMENT_VIEW", "PERM.II.6.COMMENT_LIVE")
	cNgoai := dangNhap(t, h, ngoaiTen, mk)
	w, _ = cNgoai.do("POST", itoaPath("/tai-lieu/%d/binh-luan", b.taiLieu), map[string]any{
		"phienBanId": b.phienBan, "noiDung": "lén xem", "phamVi": "ALL",
	})
	if w.Code != 403 {
		t.Fatalf("người ngoài phạm vi thêm bình luận phải 403, nhận %d", w.Code)
	}
	// SSE của người ngoài phạm vi phải bị chặn (403, không nâng cấp stream).
	req, _ := http.NewRequest("GET", srv.URL+itoaPath("/tai-lieu/%d/binh-luan/stream", b.taiLieu), nil)
	req.Header.Set("Cookie", cookiePhien+"="+cNgoai.cookies[cookiePhien])
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatalf("gọi SSE ngoài phạm vi: %v", err)
	}
	resp.Body.Close()
	if resp.StatusCode != 403 {
		t.Fatalf("SSE ngoài phạm vi phải 403, nhận %d", resp.StatusCode)
	}
}

// moSSEVaDoi mở một kết nối SSE thật, chạy kichHoat() để phát sự kiện, rồi đọc tối đa vài
// dòng cho tới khi thấy "event:" hoặc hết hạn. Trả nội dung đã đọc.
func moSSEVaDoi(t *testing.T, base, path, cookiePhienVal string, kichHoat func()) string {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	req, _ := http.NewRequestWithContext(ctx, "GET", base+path, nil)
	req.Header.Set("Cookie", cookiePhien+"="+cookiePhienVal)
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatalf("mở SSE: %v", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != 200 {
		t.Fatalf("SSE phải 200 (đã xác thực + có quyền), nhận %d", resp.StatusCode)
	}
	// Headers đã nhận → thuê bao đã đăng ký; phát sự kiện.
	kichHoat()
	sc := bufio.NewScanner(resp.Body)
	var sb strings.Builder
	for sc.Scan() {
		line := sc.Text()
		sb.WriteString(line)
		sb.WriteString("\n")
		if strings.HasPrefix(line, "event:") {
			return sb.String()
		}
	}
	return sb.String()
}

func itoaPath(f string, id int64) string {
	return strings.Replace(f, "%d", itoa64(id), 1)
}

func itoa64(v int64) string {
	return strconv.FormatInt(v, 10)
}

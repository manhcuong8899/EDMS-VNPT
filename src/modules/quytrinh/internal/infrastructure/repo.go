// Package infrastructure hiện thực application.Repo bằng pgx cho máy quy trình.
// Tham số hoá tuyệt đối; thao tác máy trạng thái chạy trong MỘT giao dịch + nhật ký
// băm móc xích (DEV-01 §4/§5). Logic quyết định dùng hàm THUẦN ở domain.
package infrastructure

import (
	"context"
	"strconv"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"edms/src/modules/quytrinh/internal/application"
	"edms/src/modules/quytrinh/internal/domain"
	"edms/src/platform/audit"
	"edms/src/shared/errs"
)

func nullNeuRong(s string) any {
	if s == "" {
		return nil
	}
	return s
}

func itoa(v int64) string { return strconv.FormatInt(v, 10) }

func limitOffset(limit, offset int) string {
	return " limit " + strconv.Itoa(limit) + " offset " + strconv.Itoa(offset)
}

// Repo hiện thực application.Repo.
type Repo struct{ pool *pgxpool.Pool }

// New tạo repo.
func New(pool *pgxpool.Pool) *Repo { return &Repo{pool: pool} }

// ------------------------- CẤU HÌNH -------------------------

func (r *Repo) TaoDinhNghia(ctx context.Context, ma, ten, trinhLaiTu string) (int64, error) {
	var id int64
	err := r.pool.QueryRow(ctx, `
		insert into dinh_nghia_quy_trinh(ma, ten, phien_ban, trang_thai, trinh_lai_tu)
		values($1::text,$2,
			(select coalesce(max(phien_ban),0)+1 from dinh_nghia_quy_trinh where ma=$1::text),
			'DRAFT',$3)
		returning id`, ma, ten, trinhLaiTu).Scan(&id)
	return id, err
}

func (r *Repo) TaoBuoc(ctx context.Context, b domain.Buoc) (int64, error) {
	var id int64
	err := r.pool.QueryRow(ctx, `
		insert into buoc_quy_trinh(quy_trinh_id, thu_tu, ten, loai_buoc, che_do, han_ngay,
			kieu_phan_giai, vai_tro_du_an_id, nguoi_dung_id, chuc_danh_id, don_vi_id, quyen_ma, nguoi_du_phong_id)
		values($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13) returning id`,
		b.QuyTrinhID, b.ThuTu, b.Ten, b.LoaiBuoc, b.CheDo, b.HanNgay, b.KieuPhanGiai,
		b.VaiTroDuAnID, b.NguoiDungID, b.ChucDanhID, b.DonViID, b.QuyenMa, b.NguoiDuPhongID).Scan(&id)
	return id, err
}

func (r *Repo) TaoChuyenTiep(ctx context.Context, ct domain.ChuyenTiep) (int64, error) {
	var id int64
	err := r.pool.QueryRow(ctx, `
		insert into chuyen_tiep(quy_trinh_id, tu_buoc_id, den_buoc_id, ket_qua, dieu_kien)
		values($1,$2,$3,$4,'{}') returning id`,
		ct.QuyTrinhID, ct.TuBuocID, ct.DenBuocID, ct.KetQua).Scan(&id)
	return id, err
}

// KichHoat đặt định nghĩa thành ACTIVE; các bản ACTIVE khác cùng mã → INACTIVE (ux_qt_active).
func (r *Repo) KichHoat(ctx context.Context, id int64) error {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)
	var ma string
	if err := tx.QueryRow(ctx, "select ma from dinh_nghia_quy_trinh where id=$1", id).Scan(&ma); err != nil {
		if err == pgx.ErrNoRows {
			return errs.KhongTimThay("Không tìm thấy định nghĩa quy trình")
		}
		return err
	}
	if _, err := tx.Exec(ctx, "update dinh_nghia_quy_trinh set trang_thai='INACTIVE' where ma=$1 and trang_thai='ACTIVE' and id<>$2", ma, id); err != nil {
		return err
	}
	if _, err := tx.Exec(ctx, "update dinh_nghia_quy_trinh set trang_thai='ACTIVE' where id=$1", id); err != nil {
		return err
	}
	return tx.Commit(ctx)
}

func (r *Repo) LayDinhNghia(ctx context.Context, id int64) (*domain.DinhNghia, error) {
	return quetDinhNghia(r.pool.QueryRow(ctx, "select id, ma, ten, phien_ban, trang_thai, trinh_lai_tu, created_at from dinh_nghia_quy_trinh where id=$1", id))
}

func (r *Repo) DinhNghiaActive(ctx context.Context, ma string) (*domain.DinhNghia, error) {
	return quetDinhNghia(r.pool.QueryRow(ctx, "select id, ma, ten, phien_ban, trang_thai, trinh_lai_tu, created_at from dinh_nghia_quy_trinh where ma=$1 and trang_thai='ACTIVE'", ma))
}

func quetDinhNghia(row pgx.Row) (*domain.DinhNghia, error) {
	var d domain.DinhNghia
	err := row.Scan(&d.ID, &d.Ma, &d.Ten, &d.PhienBan, &d.TrangThai, &d.TrinhLaiTu, &d.CreatedAt)
	if err == pgx.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &d, nil
}

const cotBuoc = `id, quy_trinh_id, thu_tu, ten, loai_buoc, che_do, han_ngay, kieu_phan_giai,
	vai_tro_du_an_id, nguoi_dung_id, chuc_danh_id, don_vi_id, quyen_ma, nguoi_du_phong_id`

func quetBuoc(row pgx.Row) (domain.Buoc, error) {
	var b domain.Buoc
	err := row.Scan(&b.ID, &b.QuyTrinhID, &b.ThuTu, &b.Ten, &b.LoaiBuoc, &b.CheDo, &b.HanNgay,
		&b.KieuPhanGiai, &b.VaiTroDuAnID, &b.NguoiDungID, &b.ChucDanhID, &b.DonViID, &b.QuyenMa, &b.NguoiDuPhongID)
	return b, err
}

func (r *Repo) BuocCua(ctx context.Context, quyTrinhID int64) ([]domain.Buoc, error) {
	rows, err := r.pool.Query(ctx, "select "+cotBuoc+" from buoc_quy_trinh where quy_trinh_id=$1 order by thu_tu", quyTrinhID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []domain.Buoc
	for rows.Next() {
		b, err := quetBuoc(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, b)
	}
	return out, rows.Err()
}

func (r *Repo) ChuyenTiepCua(ctx context.Context, quyTrinhID int64) ([]domain.ChuyenTiep, error) {
	rows, err := r.pool.Query(ctx, "select id, quy_trinh_id, tu_buoc_id, den_buoc_id, ket_qua from chuyen_tiep where quy_trinh_id=$1", quyTrinhID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []domain.ChuyenTiep
	for rows.Next() {
		var c domain.ChuyenTiep
		if err := rows.Scan(&c.ID, &c.QuyTrinhID, &c.TuBuocID, &c.DenBuocID, &c.KetQua); err != nil {
			return nil, err
		}
		out = append(out, c)
	}
	return out, rows.Err()
}

// ------------------------- PHÂN GIẢI PHỤ TRỢ -------------------------

func (r *Repo) NguoiTheoVaiTroDuAn(ctx context.Context, duAnID, vaiTroDuAnID int64) ([]int64, error) {
	rows, err := r.pool.Query(ctx, "select nguoi_dung_id from thanh_vien_du_an where du_an_id=$1 and vai_tro_du_an_id=$2", duAnID, vaiTroDuAnID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	return gomID(rows)
}

func (r *Repo) LoaiViTriChucDanh(ctx context.Context, chucDanhID int64) (string, error) {
	var lv string
	err := r.pool.QueryRow(ctx, "select loai_vi_tri from chuc_danh where id=$1", chucDanhID).Scan(&lv)
	if err == pgx.ErrNoRows {
		return "", nil
	}
	return lv, err
}

// ------------------------- THỰC THI -------------------------

func (r *Repo) ThongTinBo(ctx context.Context, boHoSoID int64) (*application.ThongTinBo, error) {
	var t application.ThongTinBo
	t.BoHoSoID = boHoSoID
	err := r.pool.QueryRow(ctx, `
		select b.du_an_id, d.don_vi_id, b.nguoi_lap_id, b.trang_thai,
			coalesce((select max(vong) from the_hien_quy_trinh where bo_ho_so_id=b.id),0)
		from bo_ho_so b join du_an d on d.id=b.du_an_id
		where b.id=$1 and b.deleted_at is null`, boHoSoID).
		Scan(&t.DuAnID, &t.DuAnDonViID, &t.NguoiLapID, &t.TrangThai, &t.SoVongHienCo)
	if err == pgx.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &t, nil
}

// QuyTrinhApDung lấy định nghĩa ACTIVE áp dụng cho bộ: theo bo_ho_so.quy_trinh_id (mã) nếu
// có, nếu không theo du_an.quy_trinh_mac_dinh_id; luôn phân giải sang phiên bản ACTIVE hiện
// hành của MÃ đó để GHIM lúc trình (ADR-014).
func (r *Repo) QuyTrinhApDung(ctx context.Context, boHoSoID int64) (*domain.DinhNghia, error) {
	var ma *string
	err := r.pool.QueryRow(ctx, `
		select coalesce(q1.ma, q2.ma)
		from bo_ho_so b
		join du_an d on d.id = b.du_an_id
		left join dinh_nghia_quy_trinh q1 on q1.id = b.quy_trinh_id
		left join dinh_nghia_quy_trinh q2 on q2.id = d.quy_trinh_mac_dinh_id
		where b.id=$1`, boHoSoID).Scan(&ma)
	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, nil
		}
		return nil, err
	}
	if ma == nil {
		return nil, nil
	}
	return r.DinhNghiaActive(ctx, *ma)
}

// KhoiTao tạo thể hiện + nhiệm vụ bước đầu + chuyển bo_ho_so sang IN_REVIEW, một giao dịch.
func (r *Repo) KhoiTao(ctx context.Context, p application.KhoiTaoParams) (int64, error) {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return 0, err
	}
	defer tx.Rollback(ctx)

	var theHienID int64
	if err := tx.QueryRow(ctx, `
		insert into the_hien_quy_trinh(bo_ho_so_id, quy_trinh_id, vong, muc_dich, trang_thai, buoc_hien_tai, nguoi_trinh_id)
		values($1,$2,$3,$4,'RUNNING',$5,$6) returning id`,
		p.BoHoSoID, p.QuyTrinhID, p.Vong, nullNeuRong(p.MucDich), p.BuocDau.ThuTu, p.NguoiTrinhID).Scan(&theHienID); err != nil {
		return 0, err
	}
	for _, pbID := range p.PhienBanIDs {
		if _, err := tx.Exec(ctx, "insert into the_hien_tai_lieu(the_hien_id, phien_ban_tai_lieu_id) values($1,$2) on conflict do nothing", theHienID, pbID); err != nil {
			return 0, err
		}
	}
	if err := taoNhiemVu(ctx, tx, theHienID, p.BuocDau, p.Assignees); err != nil {
		return 0, err
	}
	if _, err := tx.Exec(ctx, "update bo_ho_so set trang_thai='IN_REVIEW', updated_at=now() where id=$1", p.BoHoSoID); err != nil {
		return 0, err
	}
	if _, err := audit.GhiThaoTac(ctx, tx, audit.BanGhiThaoTac{
		NguoiDungID: &p.NguoiTrinhID, TenDangNhap: p.TenDangNhap, HanhDong: "QT_TRINH",
		LoaiDoiTuong: "THE_HIEN_QUY_TRINH", IDDoiTuong: itoa(theHienID), IP: p.IP,
		GiaTriSau: map[string]any{"boHoSoId": p.BoHoSoID, "quyTrinhId": p.QuyTrinhID, "vong": p.Vong},
	}); err != nil {
		return 0, err
	}
	if err := tx.Commit(ctx); err != nil {
		return 0, err
	}
	return theHienID, nil
}

// taoNhiemVu chèn nhiệm vụ OPEN cho từng người xử lý của một bước.
func taoNhiemVu(ctx context.Context, tx pgx.Tx, theHienID int64, b domain.Buoc, assignees []int64) error {
	for _, nguoi := range assignees {
		if _, err := tx.Exec(ctx, `
			insert into nhiem_vu(the_hien_id, buoc_thu_tu, ten_buoc, che_do, nguoi_xu_ly_id, nguoi_goc_id,
				trang_thai, han_xu_ly)
			values($1,$2,$3,$4,$5,$5,'OPEN', current_date + $6::int)`,
			theHienID, b.ThuTu, b.Ten, b.CheDo, nguoi, b.HanNgay); err != nil {
			return err
		}
	}
	return nil
}

func (r *Repo) ChiTietNhiemVu(ctx context.Context, nhiemVuID int64) (*application.ChiTietNhiemVu, error) {
	var ct application.ChiTietNhiemVu
	var nv domain.NhiemVu
	nv.ID = nhiemVuID
	var loaiBuoc *string
	err := r.pool.QueryRow(ctx, `
		select n.the_hien_id, n.buoc_thu_tu, n.ten_buoc, n.che_do, n.nguoi_xu_ly_id, n.nguoi_goc_id,
			n.trang_thai, n.ket_luan,
			t.bo_ho_so_id, t.quy_trinh_id, t.nguoi_trinh_id, t.trang_thai,
			b.du_an_id, d.don_vi_id,
			(select bq.loai_buoc from buoc_quy_trinh bq where bq.quy_trinh_id=t.quy_trinh_id and bq.thu_tu=n.buoc_thu_tu)
		from nhiem_vu n
		join the_hien_quy_trinh t on t.id = n.the_hien_id
		join bo_ho_so b on b.id = t.bo_ho_so_id
		join du_an d on d.id = b.du_an_id
		where n.id=$1`, nhiemVuID).
		Scan(&nv.TheHienID, &nv.BuocThuTu, &nv.TenBuoc, &nv.CheDo, &nv.NguoiXuLyID, &nv.NguoiGocID,
			&nv.TrangThai, &nv.KetLuan,
			&ct.BoHoSoID, &ct.QuyTrinhID, &ct.NguoiTrinhID, &ct.TheHienTT,
			&ct.DuAnID, &ct.DuAnDonViID, &loaiBuoc)
	if err == pgx.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	if loaiBuoc != nil {
		ct.LoaiBuoc = *loaiBuoc
	}
	ct.NhiemVu = nv
	return &ct, nil
}

// KetLuan ghi kết luận + điều khiển máy trạng thái phê duyệt (SD-02 §2.3) trong một giao dịch.
func (r *Repo) KetLuan(ctx context.Context, p application.KetLuanParams, nguoiTrinhID *int64,
	phanGiaiKe func(ctx context.Context, b domain.Buoc) ([]int64, error)) (application.KetLuanKetQua, error) {

	var out application.KetLuanKetQua
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return out, err
	}
	defer tx.Rollback(ctx)

	// Khoá nhiệm vụ + thể hiện để tránh đua tranh khi tổng hợp bước.
	var nv domain.NhiemVu
	var quyTrinhID int64
	var theHienTT string
	err = tx.QueryRow(ctx, `
		select n.the_hien_id, n.buoc_thu_tu, n.che_do, n.nguoi_xu_ly_id, n.trang_thai,
			t.quy_trinh_id, t.trang_thai
		from nhiem_vu n join the_hien_quy_trinh t on t.id=n.the_hien_id
		where n.id=$1 for update of n, t`, p.NhiemVuID).
		Scan(&nv.TheHienID, &nv.BuocThuTu, &nv.CheDo, &nv.NguoiXuLyID, &nv.TrangThai, &quyTrinhID, &theHienTT)
	if err == pgx.ErrNoRows {
		return out, errs.KhongTimThay("Không tìm thấy nhiệm vụ")
	}
	if err != nil {
		return out, err
	}
	out.TheHienID = nv.TheHienID
	if nv.TrangThai != domain.NVOpen {
		return out, errs.Moi("NHIEM_VU_DA_XU_LY", 409, "Nhiệm vụ đã xử lý hoặc bị huỷ")
	}
	if theHienTT != domain.TheHienRunning {
		return out, errs.Moi("THE_HIEN_KHONG_CHAY", 409, "Thể hiện không ở trạng thái đang chạy")
	}
	if nv.NguoiXuLyID != p.NguoiXuLyID {
		return out, errs.PDPDeny("Chỉ người được giao mới kết luận")
	}

	if _, err := tx.Exec(ctx, `update nhiem_vu set trang_thai='DONE', ket_luan=$2, ma_ket_qua=$3,
		ghi_chu=$4, done_at=now() where id=$1`,
		p.NhiemVuID, p.KetLuan, nullNeuRong(p.MaKetQua), nullNeuRong(p.GhiChu)); err != nil {
		return out, err
	}

	// Tổng hợp kết quả bước theo che_do (chỉ tính nhiệm vụ còn hiệu lực OPEN/DONE).
	klDaCo, tong, err := tongHopBuoc(ctx, tx, nv.TheHienID, nv.BuocThuTu)
	if err != nil {
		return out, err
	}
	ketBuoc, xong := domain.KetQuaBuoc(nv.CheDo, klDaCo, tong)
	if !xong {
		out.Loai = application.KQWaiting
		return out, tx.Commit(ctx)
	}

	// Huỷ các nhiệm vụ OPEN còn lại của bước (ANY: người khác; RETURN: cả bước).
	if _, err := tx.Exec(ctx, "update nhiem_vu set trang_thai='CANCELLED' where the_hien_id=$1 and buoc_thu_tu=$2 and trang_thai='OPEN'", nv.TheHienID, nv.BuocThuTu); err != nil {
		return out, err
	}

	cts, err := r.ChuyenTiepCua(ctx, quyTrinhID)
	if err != nil {
		return out, err
	}
	buocHienID, err := buocIDTheoThuTu(ctx, tx, quyTrinhID, nv.BuocThuTu)
	if err != nil {
		return out, err
	}

	if ketBuoc == domain.BuocReturn {
		if err := traLai(ctx, tx, nv.TheHienID); err != nil {
			return out, err
		}
		out.Loai = application.KQReturned
		if nguoiTrinhID != nil {
			out.NguoiCanBao = []int64{*nguoiTrinhID}
		}
		if err := ghiNhatKyKetLuan(ctx, tx, p, nv.TheHienID, "QT_TRA_LAI"); err != nil {
			return out, err
		}
		return out, tx.Commit(ctx)
	}

	// PASS: tìm bước kế.
	denID, laKetThuc, tim := domain.BuocKeTiep(cts, &buocHienID, domain.BuocPass)
	if !tim {
		return out, errs.Moi("THIEU_TUYEN", 409, "Thiếu tuyến chuyển tiếp cho kết quả PASS")
	}
	if laKetThuc {
		if err := hoanTatApproved(ctx, tx, nv.TheHienID); err != nil {
			return out, err
		}
		out.Loai = application.KQApproved
		if nguoiTrinhID != nil {
			out.NguoiCanBao = []int64{*nguoiTrinhID}
		}
		if err := ghiNhatKyKetLuan(ctx, tx, p, nv.TheHienID, "QT_DUYET_XONG"); err != nil {
			return out, err
		}
		return out, tx.Commit(ctx)
	}

	// Sang bước kế: phân giải người (qua callback) + tạo nhiệm vụ.
	buocKe, err := r.buocTheoThuTuViaID(ctx, tx, *denID)
	if err != nil {
		return out, err
	}
	assignees, err := phanGiaiKe(ctx, buocKe)
	if err != nil {
		return out, err
	}
	if err := taoNhiemVu(ctx, tx, nv.TheHienID, buocKe, assignees); err != nil {
		return out, err
	}
	if _, err := tx.Exec(ctx, "update the_hien_quy_trinh set buoc_hien_tai=$2 where id=$1", nv.TheHienID, buocKe.ThuTu); err != nil {
		return out, err
	}
	out.Loai = application.KQAdvanced
	out.NguoiCanBao = assignees
	if err := ghiNhatKyKetLuan(ctx, tx, p, nv.TheHienID, "QT_CHUYEN_BUOC"); err != nil {
		return out, err
	}
	return out, tx.Commit(ctx)
}

func (r *Repo) buocTheoThuTuViaID(ctx context.Context, tx pgx.Tx, buocID int64) (domain.Buoc, error) {
	return quetBuoc(tx.QueryRow(ctx, "select "+cotBuoc+" from buoc_quy_trinh where id=$1", buocID))
}

func tongHopBuoc(ctx context.Context, tx pgx.Tx, theHienID int64, buocThuTu int) ([]string, int, error) {
	rows, err := tx.Query(ctx, "select trang_thai, ket_luan from nhiem_vu where the_hien_id=$1 and buoc_thu_tu=$2 and trang_thai in ('OPEN','DONE')", theHienID, buocThuTu)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()
	var kl []string
	tong := 0
	for rows.Next() {
		var tt string
		var k *string
		if err := rows.Scan(&tt, &k); err != nil {
			return nil, 0, err
		}
		tong++
		if tt == domain.NVDone && k != nil {
			kl = append(kl, *k)
		}
	}
	return kl, tong, rows.Err()
}

func buocIDTheoThuTu(ctx context.Context, tx pgx.Tx, quyTrinhID int64, thuTu int) (int64, error) {
	var id int64
	err := tx.QueryRow(ctx, "select id from buoc_quy_trinh where quy_trinh_id=$1 and thu_tu=$2", quyTrinhID, thuTu).Scan(&id)
	return id, err
}

func traLai(ctx context.Context, tx pgx.Tx, theHienID int64) error {
	if _, err := tx.Exec(ctx, "update the_hien_quy_trinh set trang_thai='RETURNED', finished_at=now() where id=$1", theHienID); err != nil {
		return err
	}
	if _, err := tx.Exec(ctx, "update nhiem_vu set trang_thai='CANCELLED' where the_hien_id=$1 and trang_thai='OPEN'", theHienID); err != nil {
		return err
	}
	_, err := tx.Exec(ctx, "update bo_ho_so set trang_thai='RETURNED', updated_at=now() where id=(select bo_ho_so_id from the_hien_quy_trinh where id=$1)", theHienID)
	return err
}

func hoanTatApproved(ctx context.Context, tx pgx.Tx, theHienID int64) error {
	if _, err := tx.Exec(ctx, "update the_hien_quy_trinh set trang_thai='APPROVED', finished_at=now() where id=$1", theHienID); err != nil {
		return err
	}
	_, err := tx.Exec(ctx, "update bo_ho_so set trang_thai='WAIT_ISSUE', updated_at=now() where id=(select bo_ho_so_id from the_hien_quy_trinh where id=$1)", theHienID)
	return err
}

func ghiNhatKyKetLuan(ctx context.Context, tx pgx.Tx, p application.KetLuanParams, theHienID int64, hanhDong string) error {
	uid := p.NguoiXuLyID
	_, err := audit.GhiThaoTac(ctx, tx, audit.BanGhiThaoTac{
		NguoiDungID: &uid, TenDangNhap: p.TenDangNhap, HanhDong: hanhDong,
		LoaiDoiTuong: "NHIEM_VU", IDDoiTuong: itoa(p.NhiemVuID), IP: p.IP,
		GiaTriSau: map[string]any{"ketLuan": p.KetLuan, "theHienId": theHienID},
	})
	return err
}

// ------------------------- UỶ QUYỀN -------------------------

func (r *Repo) TaoUyQuyen(ctx context.Context, tuNguoi, denNguoi int64, tuNgay, denNgay, lyDo string) (int64, error) {
	var id int64
	err := r.pool.QueryRow(ctx, `insert into uy_quyen(tu_nguoi, den_nguoi, tu_ngay, den_ngay, ly_do)
		values($1,$2,$3::date,$4::date,$5) returning id`, tuNguoi, denNguoi, tuNgay, denNgay, nullNeuRong(lyDo)).Scan(&id)
	return id, err
}

func (r *Repo) HuyUyQuyen(ctx context.Context, id, tuNguoi int64) error {
	ct, err := r.pool.Exec(ctx, "update uy_quyen set da_huy=true where id=$1 and tu_nguoi=$2 and da_huy=false", id, tuNguoi)
	if err != nil {
		return err
	}
	if ct.RowsAffected() == 0 {
		return errs.KhongTimThay("Không tìm thấy uỷ quyền để huỷ")
	}
	return nil
}

// ChuyenNguoiXuLy đổi người xử lý một nhiệm vụ OPEN (II.5.03) — giữ nguoi_goc_id.
func (r *Repo) ChuyenNguoiXuLy(ctx context.Context, nhiemVuID, nguoiMoi, boi int64) error {
	ct, err := r.pool.Exec(ctx, "update nhiem_vu set nguoi_xu_ly_id=$2 where id=$1 and trang_thai='OPEN'", nhiemVuID, nguoiMoi)
	if err != nil {
		return err
	}
	if ct.RowsAffected() == 0 {
		return errs.Moi("KHONG_CHUYEN_DUOC", 409, "Nhiệm vụ không mở hoặc không tồn tại")
	}
	_, err = audit.GhiThaoTac(ctx, r.pool, audit.BanGhiThaoTac{
		NguoiDungID: &boi, HanhDong: "QT_CHUYEN_NGUOI", LoaiDoiTuong: "NHIEM_VU", IDDoiTuong: itoa(nhiemVuID),
		GiaTriSau: map[string]any{"nguoiMoi": nguoiMoi},
	})
	return err
}

// BoTrongPhamVi kiểm bộ hồ sơ (qua thư mục) có nằm trong mảnh phạm vi FOLDER không (IDOR).
func (r *Repo) BoTrongPhamVi(ctx context.Context, boHoSoID int64, pvSQL string, pvArgs []any) (bool, error) {
	cond := "true"
	if pvSQL != "" {
		cond = pvSQL
	}
	args := append([]any{}, pvArgs...)
	args = append(args, boHoSoID)
	idPh := "$" + strconv.Itoa(len(args))
	sql := "select exists(select 1 from bo_ho_so join thu_muc on thu_muc.id=bo_ho_so.thu_muc_id where (" + cond + ") and bo_ho_so.id=" + idPh + ")"
	var ok bool
	if err := r.pool.QueryRow(ctx, sql, args...).Scan(&ok); err != nil {
		return false, err
	}
	return ok, nil
}

// ------------------------- LƯỚI -------------------------

const fromNhiemVu = `nhiem_vu
	join the_hien_quy_trinh t on t.id = nhiem_vu.the_hien_id
	join bo_ho_so b on b.id = t.bo_ho_so_id`

func (r *Repo) TraCuuNhiemVu(ctx context.Context, where, order string, args []any, limit, offset int) ([]map[string]any, int, error) {
	if where == "" {
		where = "true"
	}
	base := " from " + fromNhiemVu + " where (" + where + ")"
	var tong int
	if err := r.pool.QueryRow(ctx, "select count(*)"+base, args...).Scan(&tong); err != nil {
		return nil, 0, err
	}
	sql := `select nhiem_vu.id, nhiem_vu.ten_buoc, nhiem_vu.trang_thai, nhiem_vu.ket_luan,
		nhiem_vu.han_xu_ly, nhiem_vu.nguoi_xu_ly_id, b.id, b.ma, b.ten, b.trang_thai` + base
	if order != "" {
		sql += " order by " + order
	} else {
		sql += " order by nhiem_vu.han_xu_ly"
	}
	if limit > 0 {
		sql += limitOffset(limit, offset)
	}
	rows, err := r.pool.Query(ctx, sql, args...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()
	out := make([]map[string]any, 0)
	for rows.Next() {
		var id, nguoiXL, boID int64
		var tenBuoc, tt, boMa, boTen, boTT string
		var ketLuan *string
		var han time.Time
		if err := rows.Scan(&id, &tenBuoc, &tt, &ketLuan, &han, &nguoiXL, &boID, &boMa, &boTen, &boTT); err != nil {
			return nil, 0, err
		}
		out = append(out, map[string]any{
			"id": id, "tenBuoc": tenBuoc, "trangThai": tt, "ketLuan": ketLuan,
			"hanXuLy": han.Format("2006-01-02"), "nguoiXuLyId": nguoiXL,
			"boHoSo": map[string]any{"id": boID, "ma": boMa, "ten": boTen, "trangThai": boTT},
		})
	}
	return out, tong, rows.Err()
}

func gomID(rows pgx.Rows) ([]int64, error) {
	var out []int64
	for rows.Next() {
		var id int64
		if err := rows.Scan(&id); err != nil {
			return nil, err
		}
		out = append(out, id)
	}
	return out, rows.Err()
}

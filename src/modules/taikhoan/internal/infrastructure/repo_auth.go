package infrastructure

import (
	"context"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"edms/src/modules/taikhoan/internal/application"
	"edms/src/modules/taikhoan/internal/domain"
)

// --- OTP (ma_otp) ---

// OTPRepo hiện thực application.OTPRepo.
type OTPRepo struct{ pool *pgxpool.Pool }

// NewOTPRepo tạo repo.
func NewOTPRepo(pool *pgxpool.Pool) *OTPRepo { return &OTPRepo{pool: pool} }

func (r *OTPRepo) Luu(ctx context.Context, nguoiDungID int64, mucDich, codeBam, nguCanh string, hetHan time.Time) error {
	_, err := r.pool.Exec(ctx, `
		insert into ma_otp(id, nguoi_dung_id, muc_dich, code_hash, expires_at, ngu_canh_phien)
		values(gen_random_uuid(), $1, $2, $3, $4, $5)`,
		nguoiDungID, mucDich, codeBam, hetHan, nguCanh)
	return err
}

// XacThucNguyenTu đổi OTP sang ĐÃ DÙNG nguyên tử (chống đua tranh): chỉ cập nhật khi còn
// hiệu lực + băm + ngữ cảnh khớp. Trả ok nếu có đúng một bản ghi được đánh dấu.
func (r *OTPRepo) XacThucNguyenTu(ctx context.Context, nguoiDungID int64, mucDich, codeBam, nguCanh string, soLanToiDa int) (bool, error) {
	tag, err := r.pool.Exec(ctx, `
		update ma_otp set da_dung_luc = now(), so_lan_thu = so_lan_thu + 1
		where id = (
			select id from ma_otp
			where nguoi_dung_id=$1 and muc_dich=$2 and code_hash=$3 and ngu_canh_phien=$4
			  and da_dung_luc is null and expires_at > now() and so_lan_thu < $5
			order by expires_at desc limit 1)`,
		nguoiDungID, mucDich, codeBam, nguCanh, soLanToiDa)
	if err != nil {
		return false, err
	}
	return tag.RowsAffected() == 1, nil
}

func (r *OTPRepo) GhiThuSai(ctx context.Context, nguoiDungID int64, mucDich string) error {
	_, err := r.pool.Exec(ctx, `
		update ma_otp set so_lan_thu = so_lan_thu + 1
		where id = (
			select id from ma_otp
			where nguoi_dung_id=$1 and muc_dich=$2 and da_dung_luc is null and expires_at > now()
			order by expires_at desc limit 1)`, nguoiDungID, mucDich)
	return err
}

// --- Yếu tố 2FA (yeu_to_totp, khoa_passkey, ma_khoi_phuc_2yt) ---

// YeuToRepo hiện thực application.YeuToRepo.
type YeuToRepo struct{ pool *pgxpool.Pool }

// NewYeuToRepo tạo repo.
func NewYeuToRepo(pool *pgxpool.Pool) *YeuToRepo { return &YeuToRepo{pool: pool} }

func (r *YeuToRepo) GhiDanhTOTP(ctx context.Context, nguoiDungID int64, nhan *string, biMatMaHoa []byte, cfg domain.CauHinhTOTP) (int64, error) {
	var id int64
	err := r.pool.QueryRow(ctx, `
		insert into yeu_to_totp(nguoi_dung_id, nhan, bi_mat_ma_hoa, thuat_toan, so_chu_so, chu_ky_giay, da_kich_hoat)
		values($1,$2,$3,$4,$5,$6,false) returning id`,
		nguoiDungID, nhan, biMatMaHoa, cfg.ThuatToan, cfg.SoChuSo, cfg.ChuKyGiay).Scan(&id)
	return id, err
}

func (r *YeuToRepo) LayTOTP(ctx context.Context, yeuToID int64) (int64, []byte, domain.CauHinhTOTP, bool, error) {
	var uid int64
	var biMat []byte
	var cfg domain.CauHinhTOTP
	var daKichHoat bool
	err := r.pool.QueryRow(ctx,
		"select nguoi_dung_id, bi_mat_ma_hoa, thuat_toan, so_chu_so, chu_ky_giay, da_kich_hoat from yeu_to_totp where id=$1", yeuToID).
		Scan(&uid, &biMat, &cfg.ThuatToan, &cfg.SoChuSo, &cfg.ChuKyGiay, &daKichHoat)
	if err == pgx.ErrNoRows {
		return 0, nil, cfg, false, nil
	}
	return uid, biMat, cfg, daKichHoat, err
}

func (r *YeuToRepo) TOTPHieuLuc(ctx context.Context, nguoiDungID int64) ([]application.TOTPBiMat, error) {
	rows, err := r.pool.Query(ctx, `
		select id, bi_mat_ma_hoa, thuat_toan, so_chu_so, chu_ky_giay from yeu_to_totp
		where nguoi_dung_id=$1 and da_kich_hoat and thu_hoi_luc is null`, nguoiDungID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []application.TOTPBiMat
	for rows.Next() {
		var t application.TOTPBiMat
		if err := rows.Scan(&t.ID, &t.BiMatMaHoa, &t.Cfg.ThuatToan, &t.Cfg.SoChuSo, &t.Cfg.ChuKyGiay); err != nil {
			return nil, err
		}
		out = append(out, t)
	}
	return out, rows.Err()
}

func (r *YeuToRepo) KichHoatTOTP(ctx context.Context, yeuToID int64) error {
	_, err := r.pool.Exec(ctx, "update yeu_to_totp set da_kich_hoat=true, kich_hoat_luc=now() where id=$1 and thu_hoi_luc is null", yeuToID)
	return err
}

// ThuHoiYeuTo lọc UPDATE theo CHỦ SỞ HỮU (chống IDOR/M-1): chỉ thu hồi khi id thuộc
// nguoiDungID và còn hiệu lực. RowsAffected==0 → daThuHoi=false (sai chủ/không tồn tại).
func (r *YeuToRepo) ThuHoiYeuTo(ctx context.Context, yeuToID, nguoiDungID int64) (bool, error) {
	tag, err := r.pool.Exec(ctx,
		"update yeu_to_totp set thu_hoi_luc=now() where id=$1 and nguoi_dung_id=$2 and thu_hoi_luc is null",
		yeuToID, nguoiDungID)
	if err != nil {
		return false, err
	}
	return tag.RowsAffected() == 1, nil
}

// BuocTOTPNguyenTu đặt last_step=buoc CHỈ khi buoc lớn hơn last_step hiện tại (hoặc chưa
// có) — chống phát lại mã TOTP trong cửa sổ hiệu lực (m2). daDung=false nếu bước đã dùng.
func (r *YeuToRepo) BuocTOTPNguyenTu(ctx context.Context, yeuToID, buoc int64) (bool, error) {
	tag, err := r.pool.Exec(ctx,
		"update yeu_to_totp set last_step=$2 where id=$1 and (last_step is null or last_step < $2)",
		yeuToID, buoc)
	if err != nil {
		return false, err
	}
	return tag.RowsAffected() == 1, nil
}

func (r *YeuToRepo) LietKe(ctx context.Context, nguoiDungID int64) ([]domain.PhuongThuc2YT, error) {
	rows, err := r.pool.Query(ctx, `
		select id, 'TOTP'::text, nhan, da_kich_hoat, ghi_danh_luc from yeu_to_totp
		where nguoi_dung_id=$1 and thu_hoi_luc is null
		union all
		select id, 'PASSKEY'::text, ten_thiet_bi, true, ghi_danh_luc from khoa_passkey
		where nguoi_dung_id=$1 and thu_hoi_luc is null
		order by 5`, nguoiDungID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []domain.PhuongThuc2YT
	for rows.Next() {
		var p domain.PhuongThuc2YT
		if err := rows.Scan(&p.ID, &p.Loai, &p.Nhan, &p.DaKichHoat, &p.GhiDanhLuc); err != nil {
			return nil, err
		}
		out = append(out, p)
	}
	return out, rows.Err()
}

func (r *YeuToRepo) DemHieuLuc(ctx context.Context, nguoiDungID int64) (int, error) {
	var n int
	err := r.pool.QueryRow(ctx, `
		select (select count(*) from yeu_to_totp where nguoi_dung_id=$1 and da_kich_hoat and thu_hoi_luc is null)
		     + (select count(*) from khoa_passkey where nguoi_dung_id=$1 and thu_hoi_luc is null)`, nguoiDungID).Scan(&n)
	return n, err
}

func (r *YeuToRepo) LuuMaKhoiPhuc(ctx context.Context, nguoiDungID int64, bam []string) error {
	// Thu hồi mã khôi phục cũ chưa dùng (sinh bộ mới thay thế) rồi chèn mới — một giao dịch.
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)
	if _, err := tx.Exec(ctx, "update ma_khoi_phuc_2yt set da_dung_luc=now() where nguoi_dung_id=$1 and da_dung_luc is null", nguoiDungID); err != nil {
		return err
	}
	for _, b := range bam {
		if _, err := tx.Exec(ctx, "insert into ma_khoi_phuc_2yt(nguoi_dung_id, ma_hash) values($1,$2)", nguoiDungID, b); err != nil {
			return err
		}
	}
	return tx.Commit(ctx)
}

func (r *YeuToRepo) DungMaKhoiPhucNguyenTu(ctx context.Context, nguoiDungID int64, bam string) (bool, error) {
	tag, err := r.pool.Exec(ctx, `
		update ma_khoi_phuc_2yt set da_dung_luc=now()
		where id = (select id from ma_khoi_phuc_2yt
			where nguoi_dung_id=$1 and ma_hash=$2 and da_dung_luc is null limit 1)`, nguoiDungID, bam)
	if err != nil {
		return false, err
	}
	return tag.RowsAffected() == 1, nil
}

// --- Phiên (phien_lam_viec) ---

// PhienRepo hiện thực application.PhienRepo.
type PhienRepo struct{ pool *pgxpool.Pool }

// NewPhienRepo tạo repo.
func NewPhienRepo(pool *pgxpool.Pool) *PhienRepo { return &PhienRepo{pool: pool} }

func (r *PhienRepo) MoPhien(ctx context.Context, tokenBam string, nguoiDungID int64, ua, ip string) error {
	_, err := r.pool.Exec(ctx, `
		insert into phien_lam_viec(token_hash, nguoi_dung_id, ip, user_agent)
		values($1,$2,$3,$4)`, tokenBam, nguoiDungID, nullNeuRong(ip), nullNeuRong(ua))
	return err
}

func (r *PhienRepo) LayPhien(ctx context.Context, tokenBam string) (int64, time.Time, time.Time, bool, error) {
	var uid int64
	var created, lastSeen time.Time
	err := r.pool.QueryRow(ctx,
		"select nguoi_dung_id, created_at, last_seen_at from phien_lam_viec where token_hash=$1", tokenBam).
		Scan(&uid, &created, &lastSeen)
	if err == pgx.ErrNoRows {
		return 0, time.Time{}, time.Time{}, false, nil
	}
	if err != nil {
		return 0, time.Time{}, time.Time{}, false, err
	}
	return uid, created, lastSeen, true, nil
}

func (r *PhienRepo) ChamPhien(ctx context.Context, tokenBam string) error {
	_, err := r.pool.Exec(ctx, "update phien_lam_viec set last_seen_at=now() where token_hash=$1", tokenBam)
	return err
}

func (r *PhienRepo) DongPhien(ctx context.Context, tokenBam string) error {
	_, err := r.pool.Exec(ctx, "delete from phien_lam_viec where token_hash=$1", tokenBam)
	return err
}

func (r *PhienRepo) DongTheoNguoi(ctx context.Context, nguoiDungID int64) error {
	_, err := r.pool.Exec(ctx, "delete from phien_lam_viec where nguoi_dung_id=$1", nguoiDungID)
	return err
}

func (r *PhienRepo) DongTheoNguoiTru(ctx context.Context, nguoiDungID int64, giuBam string) error {
	_, err := r.pool.Exec(ctx,
		"delete from phien_lam_viec where nguoi_dung_id=$1 and token_hash<>$2", nguoiDungID, giuBam)
	return err
}

// --- Thách thức 2FA (lan_thu_2yt) — khoá thử sai + dùng-một-lần (H-1) ---

// ThachThucRepo hiện thực application.ThachThucRepo.
type ThachThucRepo struct{ pool *pgxpool.Pool }

// NewThachThucRepo tạo repo.
func NewThachThucRepo(pool *pgxpool.Pool) *ThachThucRepo { return &ThachThucRepo{pool: pool} }

// BatDauThu claims một lượt thử nguyên tử cho thách thức jti: UPSERT tăng so_lan_thu rồi
// trả choPhep=(chưa vô hiệu VÀ so_lan_thu<=soLanToiDa). Lần thử vượt ngưỡng → choPhep=false.
func (r *ThachThucRepo) BatDauThu(ctx context.Context, jti string, nguoiDungID int64, hetHan time.Time, soLanToiDa int) (bool, error) {
	var soLanThu int
	var voHieu bool
	err := r.pool.QueryRow(ctx, `
		insert into lan_thu_2yt(jti, nguoi_dung_id, so_lan_thu, het_han)
		values($1,$2,1,$3)
		on conflict(jti) do update set so_lan_thu = lan_thu_2yt.so_lan_thu + 1
		returning so_lan_thu, vo_hieu`, jti, nguoiDungID, hetHan).Scan(&soLanThu, &voHieu)
	if err != nil {
		return false, err
	}
	return !voHieu && soLanThu <= soLanToiDa, nil
}

// VoHieu huỷ thách thức (xác minh thành công) → tái dùng bị từ chối.
func (r *ThachThucRepo) VoHieu(ctx context.Context, jti string) error {
	_, err := r.pool.Exec(ctx, "update lan_thu_2yt set vo_hieu=true where jti=$1", jti)
	return err
}

func (r *PhienRepo) LietKeHoatDong(ctx context.Context, khongDungPhut int) ([]application.PhienTomTat, error) {
	rows, err := r.pool.Query(ctx, `
		select nguoi_dung_id, created_at, last_seen_at, ip, user_agent from phien_lam_viec
		where last_seen_at > now() - make_interval(mins => $1)
		order by last_seen_at desc`, khongDungPhut)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []application.PhienTomTat
	for rows.Next() {
		var p application.PhienTomTat
		if err := rows.Scan(&p.NguoiDungID, &p.CreatedAt, &p.LastSeen, &p.IP, &p.UserAgent); err != nil {
			return nil, err
		}
		out = append(out, p)
	}
	return out, rows.Err()
}

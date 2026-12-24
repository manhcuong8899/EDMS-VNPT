-- =====================================================================
-- EDMS — DỮ LIỆU DEMO (OPT-IN) — KHÔNG phải dữ liệu nền production.
-- =====================================================================
-- !!!!!!!!!!!!!!!!!!!!!!!!!!!!!!  CẢNH BÁO  !!!!!!!!!!!!!!!!!!!!!!!!!!!!!!
-- ĐÂY LÀ DỮ LIỆU TRÌNH DIỄN (DEMO). KHÔNG dùng cho môi trường thật.
--   * Mọi tài khoản demo (ten_dang_nhap LIKE 'demo.%') dùng CHUNG MỘT MẬT KHẨU
--     DEMO CÔNG KHAI: "Demo@12345" — hash argon2id do lệnh `seed-demo` sinh tại chỗ.
--   * HÃY XOÁ hoặc VÔ HIỆU HOÁ toàn bộ dữ liệu demo TRƯỚC KHI lên production.
--   * KHÔNG chứa PII/dữ liệu thật; tên đơn vị/người là GIẢ LẬP (Tập đoàn T&T mô phỏng).
-- Tệp này KHÔNG nằm trong danh sách migrate.ThuTuApDung → `migrate` KHÔNG tự nạp.
-- Chỉ nạp khi chạy TƯỜNG MINH: `edms seed-demo` (xem src/bootstrap/main.go).
-- Idempotent: ON CONFLICT DO NOTHING / NOT EXISTS → chạy lại không nhân đôi.
-- Vai trò NGHIỆP VỤ: dùng lại vai trò nền của V2 (NGUOI_LAP_HO_SO, NGUOI_KIEM_TRA,
--   NGUOI_PHE_DUYET, DAU_MOI_PHAT_HANH, QUAN_LY_DU_AN) — V2 đã có đủ quyền I/II/III.
-- =====================================================================

begin;

-- ---------------------------------------------------------------------
-- 1. CƠ CẤU TỔ CHỨC ĐA CẤP (giả lập) — ltree materialized path.
--    Tập đoàn → Tổng công ty → Công ty → Ban → Phòng. Dùng loại cấp của V2.
-- ---------------------------------------------------------------------
insert into don_vi_to_chuc(ma, ten, loai_cap_id, cha_id, duong_dan, la_phap_nhan)
  select 'DEMO.TD', 'Tap doan T&T (DEMO)', lc.id, null, '0', true
  from loai_cap_to_chuc lc where lc.ma='TAP_DOAN'
on conflict (ma) do nothing;

insert into don_vi_to_chuc(ma, ten, loai_cap_id, cha_id, duong_dan, la_phap_nhan)
  select 'DEMO.TCT', 'Tong cong ty Xay dung T&T (DEMO)', lc.id, cha.id, '0', true
  from loai_cap_to_chuc lc, don_vi_to_chuc cha
  where lc.ma='TONG_CONG_TY' and cha.ma='DEMO.TD'
on conflict (ma) do nothing;

insert into don_vi_to_chuc(ma, ten, loai_cap_id, cha_id, duong_dan, la_phap_nhan)
  select 'DEMO.CT', 'Cong ty CP Tu van Thiet ke T&T (DEMO)', lc.id, cha.id, '0', true
  from loai_cap_to_chuc lc, don_vi_to_chuc cha
  where lc.ma='CONG_TY' and cha.ma='DEMO.TCT'
on conflict (ma) do nothing;

insert into don_vi_to_chuc(ma, ten, loai_cap_id, cha_id, duong_dan)
  select 'DEMO.BAN-TK', 'Ban Thiet ke (DEMO)', lc.id, cha.id, '0'
  from loai_cap_to_chuc lc, don_vi_to_chuc cha
  where lc.ma='BAN' and cha.ma='DEMO.CT'
on conflict (ma) do nothing;

insert into don_vi_to_chuc(ma, ten, loai_cap_id, cha_id, duong_dan)
  select 'DEMO.PHONG-KT', 'Phong Kien truc (DEMO)', lc.id, cha.id, '0'
  from loai_cap_to_chuc lc, don_vi_to_chuc cha
  where lc.ma='PHONG' and cha.ma='DEMO.BAN-TK'
on conflict (ma) do nothing;

insert into don_vi_to_chuc(ma, ten, loai_cap_id, cha_id, duong_dan)
  select 'DEMO.PHONG-KC', 'Phong Ket cau (DEMO)', lc.id, cha.id, '0'
  from loai_cap_to_chuc lc, don_vi_to_chuc cha
  where lc.ma='PHONG' and cha.ma='DEMO.BAN-TK'
on conflict (ma) do nothing;

-- Tính lại ltree duong_dan cho toàn nhánh demo theo id (idempotent, chỉ chạm nút demo).
with recursive cay as (
  select id, id::text as path from don_vi_to_chuc where ma='DEMO.TD'
  union all
  select d.id, c.path || '.' || d.id
  from don_vi_to_chuc d join cay c on d.cha_id = c.id
)
update don_vi_to_chuc dv set duong_dan = cay.path::ltree
from cay where dv.id = cay.id and dv.duong_dan <> cay.path::ltree;

-- ---------------------------------------------------------------------
-- 2. TÀI KHOẢN DEMO (nguoi_dung) — mật khẩu đặt sau bằng lệnh seed-demo.
--    mat_khau_hash là sentinel KHÔNG xác thực được tới khi `seed-demo` sinh hash
--    argon2id của "Demo@12345" tại chỗ. phai_doi_mk=false; không khoá → đăng nhập nhanh.
--    2FA KHÔNG bắt buộc cho các tài khoản nghiệp vụ (vai trò nghiệp vụ không bật
--    bat_buoc_2yt). Riêng demo.admin mang vai trò quản trị → theo chính sách nền sẽ
--    cần ghi danh 2FA lần đầu (KHÔNG hạ bảo mật nền cho tài khoản quản trị).
-- ---------------------------------------------------------------------
insert into nguoi_dung(ten_dang_nhap, ho_ten, email, loai_tk, mat_khau_hash,
                       active, bi_khoa, phai_doi_mk)
values
  ('demo.admin',    'Quan tri Demo',          null, 'NOI_BO', '!DEMO_SET_AT_SEED_DISABLED', true, false, false),
  ('demo.cnda',     'Chu nhiem Du an Demo',   null, 'NOI_BO', '!DEMO_SET_AT_SEED_DISABLED', true, false, false),
  ('demo.ks',       'Ky su Thiet ke Demo',    null, 'NOI_BO', '!DEMO_SET_AT_SEED_DISABLED', true, false, false),
  ('demo.kiemtra',  'Nguoi Kiem tra Demo',    null, 'NOI_BO', '!DEMO_SET_AT_SEED_DISABLED', true, false, false),
  ('demo.phduyet',  'Nguoi Phe duyet Demo',   null, 'NOI_BO', '!DEMO_SET_AT_SEED_DISABLED', true, false, false),
  ('demo.phathanh', 'Dau moi Phat hanh Demo', null, 'NOI_BO', '!DEMO_SET_AT_SEED_DISABLED', true, false, false)
on conflict do nothing;

-- ---------------------------------------------------------------------
-- 3. GÁN NGƯỜI DÙNG VÀO ĐƠN VỊ + CHỨC DANH (nguoi_dung_don_vi).
--    Mỗi tài khoản một nút chính (la_chinh=true). Dùng chức danh nền của V2.
-- ---------------------------------------------------------------------
insert into nguoi_dung_don_vi(nguoi_dung_id, don_vi_id, chuc_danh_id, la_chinh)
  select nd.id, dv.id, cd.id, true
  from (values
    ('demo.admin',   'DEMO.TCT',      'GIAM_DOC'),
    ('demo.cnda',    'DEMO.BAN-TK',   'TRUONG_BAN'),
    ('demo.ks',      'DEMO.PHONG-KT', 'NHAN_VIEN'),
    ('demo.kiemtra', 'DEMO.PHONG-KT', 'TRUONG_PHONG'),
    ('demo.phduyet', 'DEMO.BAN-TK',   'PHO_GIAM_DOC'),
    ('demo.phathanh','DEMO.PHONG-KC', 'NHAN_VIEN')
  ) as m(ten, dv_ma, cd_ma)
  join nguoi_dung nd on nd.ten_dang_nhap = m.ten
  join don_vi_to_chuc dv on dv.ma = m.dv_ma
  join chuc_danh cd on cd.ma = m.cd_ma
on conflict do nothing;

-- ---------------------------------------------------------------------
-- 4. DỰ ÁN DEMO (du_an) — gắn đơn vị chủ trì DEMO.CT; người tạo demo.cnda.
-- ---------------------------------------------------------------------
insert into du_an(ma, ten, mo_ta, trang_thai, don_vi_id, created_by)
  select 'DEMO-PRJ-01', 'Du an Demo - Tru so T&T',
         'Du an mau khoi tao san de trai nghiem EDMS (DEMO).', 'ACTIVE', dv.id, nd.id
  from don_vi_to_chuc dv, nguoi_dung nd
  where dv.ma='DEMO.CT' and nd.ten_dang_nhap='demo.cnda'
on conflict (ma) do nothing;

-- 4.1. THÀNH VIÊN DỰ ÁN (thanh_vien_du_an) — gán vai trò dự án (V2: vai_tro_du_an).
insert into thanh_vien_du_an(du_an_id, nguoi_dung_id, vai_tro_du_an_id)
  select da.id, nd.id, vd.id
  from (values
    ('demo.cnda',    'QL_DU_AN'),
    ('demo.ks',      'NGUOI_LAP'),
    ('demo.kiemtra', 'NGUOI_KIEM_TRA'),
    ('demo.phduyet', 'NGUOI_PHE_DUYET'),
    ('demo.phathanh','DAU_MOI_PH')
  ) as m(ten, vd_ma)
  join du_an da on da.ma='DEMO-PRJ-01'
  join nguoi_dung nd on nd.ten_dang_nhap = m.ten
  join vai_tro_du_an vd on vd.ma = m.vd_ma
on conflict do nothing;

-- ---------------------------------------------------------------------
-- 5. GÁN VAI TRÒ (gan_vai_tro) — Lớp 2 phân quyền.
--    * Nghiệp vụ: gán theo PHẠM VI PROJECT = dự án demo (PDP cho phép thao tác
--      đối tượng thuộc dự án này). demo.admin: QUAN_TRI_HE_THONG phạm vi SYSTEM.
--    Dùng NOT EXISTS vì gan_vai_tro không có khoá tự nhiên (idempotent).
-- ---------------------------------------------------------------------
-- 5.1. Nghiệp vụ theo PROJECT scope.
insert into gan_vai_tro(loai_chu_the, nguoi_dung_id, vai_tro_id, scope_type, scope_id, ke_thua)
  select 'USER', nd.id, vt.id, 'PROJECT', da.id, true
  from (values
    ('demo.cnda',    'QUAN_LY_DU_AN'),
    ('demo.ks',      'NGUOI_LAP_HO_SO'),
    ('demo.kiemtra', 'NGUOI_KIEM_TRA'),
    ('demo.phduyet', 'NGUOI_PHE_DUYET'),
    ('demo.phathanh','DAU_MOI_PHAT_HANH')
  ) as m(ten, vt_ma)
  join nguoi_dung nd on nd.ten_dang_nhap = m.ten
  join vai_tro vt on vt.ma = m.vt_ma
  cross join du_an da
  where da.ma='DEMO-PRJ-01'
    and not exists (
      select 1 from gan_vai_tro g
      where g.nguoi_dung_id=nd.id and g.vai_tro_id=vt.id
        and g.scope_type='PROJECT' and g.scope_id=da.id);

-- 5.2. demo.admin: QUAN_TRI_HE_THONG phạm vi SYSTEM.
insert into gan_vai_tro(loai_chu_the, nguoi_dung_id, vai_tro_id, scope_type, ke_thua)
  select 'USER', nd.id, vt.id, 'SYSTEM', false
  from nguoi_dung nd, vai_tro vt
  where nd.ten_dang_nhap='demo.admin' and vt.ma='QUAN_TRI_HE_THONG'
    and not exists (
      select 1 from gan_vai_tro g
      where g.nguoi_dung_id=nd.id and g.vai_tro_id=vt.id and g.scope_type='SYSTEM');

-- ---------------------------------------------------------------------
-- 6. THƯ MỤC (thu_muc) — ltree; 1 thư mục gốc + 2 thư mục con theo bộ môn.
-- ---------------------------------------------------------------------
insert into thu_muc(du_an_id, cha_id, duong_dan, ten)
  select da.id, null, '0', 'Thiet ke co so'
  from du_an da where da.ma='DEMO-PRJ-01'
    and not exists (select 1 from thu_muc t where t.du_an_id=da.id and t.cha_id is null and t.ten='Thiet ke co so');

insert into thu_muc(du_an_id, cha_id, duong_dan, ten)
  select da.id, cha.id, '0', 'Kien truc'
  from du_an da
  join thu_muc cha on cha.du_an_id=da.id and cha.cha_id is null and cha.ten='Thiet ke co so'
  where da.ma='DEMO-PRJ-01'
    and not exists (select 1 from thu_muc t where t.du_an_id=da.id and t.cha_id=cha.id and t.ten='Kien truc');

insert into thu_muc(du_an_id, cha_id, duong_dan, ten)
  select da.id, cha.id, '0', 'Ket cau'
  from du_an da
  join thu_muc cha on cha.du_an_id=da.id and cha.cha_id is null and cha.ten='Thiet ke co so'
  where da.ma='DEMO-PRJ-01'
    and not exists (select 1 from thu_muc t where t.du_an_id=da.id and t.cha_id=cha.id and t.ten='Ket cau');

with recursive cay as (
  select t.id, t.id::text as path
  from thu_muc t join du_an da on da.id=t.du_an_id
  where da.ma='DEMO-PRJ-01' and t.cha_id is null
  union all
  select t.id, c.path || '.' || t.id
  from thu_muc t join cay c on t.cha_id = c.id
)
update thu_muc tm set duong_dan = cay.path::ltree
from cay where tm.id = cay.id and tm.duong_dan <> cay.path::ltree;

-- ---------------------------------------------------------------------
-- 7. BỘ HỒ SƠ (bo_ho_so) — 1 bộ hồ sơ trong thư mục Kiến trúc; người lập demo.ks.
-- ---------------------------------------------------------------------
insert into bo_ho_so(du_an_id, thu_muc_id, ma, ten, mo_ta, loai_ho_so, giai_doan, bo_mon,
                     trang_thai, nguoi_lap_id)
  select da.id, tm.id, 'DEMO-PRJ-01-KT-0001', 'Ho so Kien truc - Mat bang tong the',
         'Bo ho so mau (DEMO).', 'BANVE', 'TKCS', 'KT', 'DRAFT', nd.id
  from du_an da
  join thu_muc tm on tm.du_an_id=da.id and tm.ten='Kien truc'
  join nguoi_dung nd on nd.ten_dang_nhap='demo.ks'
  where da.ma='DEMO-PRJ-01'
on conflict (ma) do nothing;

-- ---------------------------------------------------------------------
-- 8. TÀI LIỆU + TỆP + PHIÊN BẢN — tệp lưu trữ là bản ghi tối thiểu (DEMO; không
--    có blob thật). storage_key/sha256 giả lập độ dài hợp lệ, trạng thái quét = SACH.
-- ---------------------------------------------------------------------
insert into tep_luu_tru(storage_key, ten_tep, duoi, content_type, dung_luong, sha256,
                        trang_thai_quet, created_by)
  select 'demo/DEMO-PRJ-01/mat-bang-tong-the.pdf', 'mat-bang-tong-the.pdf', 'pdf',
         'application/pdf', 102400,
         'demo000000000000000000000000000000000000000000000000000000000000',
         'SACH', nd.id
  from nguoi_dung nd where nd.ten_dang_nhap='demo.ks'
on conflict (storage_key) do nothing;

insert into tai_lieu(bo_ho_so_id, ma, ten, loai_tai_lieu)
  select bhs.id, 'DEMO-PRJ-01-KT-0001-TL01', 'Ban ve mat bang tong the', 'PDF'
  from bo_ho_so bhs where bhs.ma='DEMO-PRJ-01-KT-0001'
on conflict (ma) do nothing;

insert into phien_ban_tai_lieu(tai_lieu_id, so_phien_ban, revision, tep_id, ghi_chu, created_by)
  select tl.id, 1, 0, tep.id, 'Phien ban dau tien (DEMO).', nd.id
  from tai_lieu tl
  join tep_luu_tru tep on tep.storage_key='demo/DEMO-PRJ-01/mat-bang-tong-the.pdf'
  join nguoi_dung nd on nd.ten_dang_nhap='demo.ks'
  where tl.ma='DEMO-PRJ-01-KT-0001-TL01'
    and not exists (select 1 from phien_ban_tai_lieu v where v.tai_lieu_id=tl.id and v.so_phien_ban=1);

update tai_lieu tl set phien_ban_hien_tai_id = v.id
from phien_ban_tai_lieu v
where v.tai_lieu_id=tl.id and v.so_phien_ban=1
  and tl.ma='DEMO-PRJ-01-KT-0001-TL01'
  and tl.phien_ban_hien_tai_id is distinct from v.id;

-- ---------------------------------------------------------------------
-- 9. QUY TRÌNH MẪU (dinh_nghia_quy_trinh + buoc + chuyen_tiep), ACTIVE,
--    gán làm quy trình mặc định của dự án demo.
--    Luồng: Trình → Kiểm tra (CHECK) → Phê duyệt (APPROVE) → Chờ phát hành.
-- ---------------------------------------------------------------------
insert into dinh_nghia_quy_trinh(ma, ten, phien_ban, trang_thai, trinh_lai_tu)
values ('DEMO-QT-01', 'Quy trinh Demo - Soan/Kiem tra/Phe duyet/Phat hanh', 1, 'ACTIVE', 'RETURNED_STEP')
on conflict (ma, phien_ban) do nothing;

-- Bước 1: Kiểm tra (CHECK) — vai trò dự án Người kiểm tra; PERM xử lý bước.
insert into buoc_quy_trinh(quy_trinh_id, thu_tu, ten, loai_buoc, che_do, han_ngay,
                           kieu_phan_giai, vai_tro_du_an_id, quyen_ma)
  select qt.id, 1, 'Kiem tra ho so', 'CHECK', 'ANY', 3, 'ROLE', vd.id, 'PERM.II.3.APPROVE_PASS'
  from dinh_nghia_quy_trinh qt
  join vai_tro_du_an vd on vd.ma='NGUOI_KIEM_TRA'
  where qt.ma='DEMO-QT-01' and qt.phien_ban=1
on conflict (quy_trinh_id, thu_tu) do nothing;

-- Bước 2: Phê duyệt (APPROVE) — vai trò dự án Người phê duyệt.
insert into buoc_quy_trinh(quy_trinh_id, thu_tu, ten, loai_buoc, che_do, han_ngay,
                           kieu_phan_giai, vai_tro_du_an_id, quyen_ma)
  select qt.id, 2, 'Phe duyet ho so', 'APPROVE', 'ANY', 3, 'ROLE', vd.id, 'PERM.II.3.APPROVE_PASS'
  from dinh_nghia_quy_trinh qt
  join vai_tro_du_an vd on vd.ma='NGUOI_PHE_DUYET'
  where qt.ma='DEMO-QT-01' and qt.phien_ban=1
on conflict (quy_trinh_id, thu_tu) do nothing;

-- Chuyển tiếp (chuyen_tiep) — không có khoá tự nhiên → NOT EXISTS theo (tu,den,ket_qua).
-- 9.1. Bắt đầu → Bước 1 (PASS).
insert into chuyen_tiep(quy_trinh_id, tu_buoc_id, den_buoc_id, ket_qua)
  select qt.id, null, b1.id, 'PASS'
  from dinh_nghia_quy_trinh qt
  join buoc_quy_trinh b1 on b1.quy_trinh_id=qt.id and b1.thu_tu=1
  where qt.ma='DEMO-QT-01' and qt.phien_ban=1
    and not exists (select 1 from chuyen_tiep c where c.quy_trinh_id=qt.id
      and c.tu_buoc_id is null and c.den_buoc_id=b1.id and c.ket_qua='PASS');

-- 9.2. Bước 1 → Bước 2 (PASS).
insert into chuyen_tiep(quy_trinh_id, tu_buoc_id, den_buoc_id, ket_qua)
  select qt.id, b1.id, b2.id, 'PASS'
  from dinh_nghia_quy_trinh qt
  join buoc_quy_trinh b1 on b1.quy_trinh_id=qt.id and b1.thu_tu=1
  join buoc_quy_trinh b2 on b2.quy_trinh_id=qt.id and b2.thu_tu=2
  where qt.ma='DEMO-QT-01' and qt.phien_ban=1
    and not exists (select 1 from chuyen_tiep c where c.quy_trinh_id=qt.id
      and c.tu_buoc_id=b1.id and c.den_buoc_id=b2.id and c.ket_qua='PASS');

-- 9.3. Bước 1 → Trả lại người trình (RETURN, den=null).
insert into chuyen_tiep(quy_trinh_id, tu_buoc_id, den_buoc_id, ket_qua)
  select qt.id, b1.id, null, 'RETURN'
  from dinh_nghia_quy_trinh qt
  join buoc_quy_trinh b1 on b1.quy_trinh_id=qt.id and b1.thu_tu=1
  where qt.ma='DEMO-QT-01' and qt.phien_ban=1
    and not exists (select 1 from chuyen_tiep c where c.quy_trinh_id=qt.id
      and c.tu_buoc_id=b1.id and c.den_buoc_id is null and c.ket_qua='RETURN');

-- 9.4. Bước 2 → Kết thúc / chờ phát hành (PASS, den=null).
insert into chuyen_tiep(quy_trinh_id, tu_buoc_id, den_buoc_id, ket_qua)
  select qt.id, b2.id, null, 'PASS'
  from dinh_nghia_quy_trinh qt
  join buoc_quy_trinh b2 on b2.quy_trinh_id=qt.id and b2.thu_tu=2
  where qt.ma='DEMO-QT-01' and qt.phien_ban=1
    and not exists (select 1 from chuyen_tiep c where c.quy_trinh_id=qt.id
      and c.tu_buoc_id=b2.id and c.den_buoc_id is null and c.ket_qua='PASS');

-- 9.5. Bước 2 → Trả lại (RETURN, den=null).
insert into chuyen_tiep(quy_trinh_id, tu_buoc_id, den_buoc_id, ket_qua)
  select qt.id, b2.id, null, 'RETURN'
  from dinh_nghia_quy_trinh qt
  join buoc_quy_trinh b2 on b2.quy_trinh_id=qt.id and b2.thu_tu=2
  where qt.ma='DEMO-QT-01' and qt.phien_ban=1
    and not exists (select 1 from chuyen_tiep c where c.quy_trinh_id=qt.id
      and c.tu_buoc_id=b2.id and c.den_buoc_id is null and c.ket_qua='RETURN');

-- 9.6. Gán quy trình mặc định cho dự án + cho bộ hồ sơ demo.
update du_an da set quy_trinh_mac_dinh_id = qt.id
from dinh_nghia_quy_trinh qt
where qt.ma='DEMO-QT-01' and qt.phien_ban=1 and da.ma='DEMO-PRJ-01'
  and da.quy_trinh_mac_dinh_id is distinct from qt.id;

update bo_ho_so bhs set quy_trinh_id = qt.id
from dinh_nghia_quy_trinh qt
where qt.ma='DEMO-QT-01' and qt.phien_ban=1 and bhs.ma='DEMO-PRJ-01-KT-0001'
  and bhs.quy_trinh_id is distinct from qt.id;

-- ---------------------------------------------------------------------
-- 10. THÔNG BÁO MẪU (thong_bao) — nhẹ, cho tài khoản chủ nhiệm & kỹ sư.
-- ---------------------------------------------------------------------
insert into thong_bao(nguoi_dung_id, tieu_de, noi_dung, lien_ket)
  select nd.id, 'Chao mung den EDMS (DEMO)',
         'Du an Demo da san sang. Dang nhap bang tai khoan demo de trai nghiem.', '/du-an/DEMO-PRJ-01'
  from nguoi_dung nd where nd.ten_dang_nhap in ('demo.cnda','demo.ks')
    and not exists (select 1 from thong_bao t where t.nguoi_dung_id=nd.id
      and t.tieu_de='Chao mung den EDMS (DEMO)');

commit;

-- =====================================================================
-- HẾT DEMO. Tự kiểm nhanh (chạy tay sau seed-demo):
--   select count(*) from don_vi_to_chuc where ma like 'DEMO.%';     -- 6
--   select count(*) from nguoi_dung where ten_dang_nhap like 'demo.%'; -- 6
--   select count(*) from thanh_vien_du_an tv join du_an d on d.id=tv.du_an_id
--     where d.ma='DEMO-PRJ-01';                                      -- 5
--   select count(*) from buoc_quy_trinh b join dinh_nghia_quy_trinh q
--     on q.id=b.quy_trinh_id where q.ma='DEMO-QT-01';                -- 2
-- =====================================================================

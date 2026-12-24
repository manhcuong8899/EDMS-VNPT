-- =====================================================================
-- EDMS — ĐỢT 1 — Lược đồ khởi tạo CSDL (PostgreSQL 17)
-- Tài liệu thiết kế: SD-03-CSDL.md
-- Kế thừa và mở rộng V1__khoi_tao.sql / V2__du_lieu_nen.sql (bản Java cũ).
-- Bỏ phần riêng cho Java; đổi tên tiếng Việt không dấu; bổ sung:
--   mô hình tổ chức, RBAC động (registry quyền + gán vai trò theo phạm vi),
--   máy quy trình có phiên bản, bình luận/ý kiến, nhật ký băm móc xích, hàng đợi.
-- Quy ước: bảng/cột tiếng Việt không dấu, snake_case; khoá chính bigint identity;
--   thời điểm timestamptz; cột *_kd là bản bỏ dấu (sinh tự động) cho tra cứu DataGrid.
-- Mọi ràng buộc nghiệp vụ phức tạp (phân giải quyền/quy trình) đặt ở tầng ứng dụng
--   (ADR-002: không đặt quy tắc nghiệp vụ trong hàm/trigger CSDL để tránh lộ mã).
-- =====================================================================

-- ---------------------------------------------------------------------
-- 0. Phần mở rộng và hàm tiện ích
-- ---------------------------------------------------------------------
create extension if not exists ltree;       -- đường dẫn cây tổ chức/thư mục (materialized path)
create extension if not exists unaccent;    -- bỏ dấu tiếng Việt
create extension if not exists pg_trgm;      -- chỉ mục tra cứu gần đúng cho lưới

-- Hàm bỏ dấu IMMUTABLE (dùng được trong cột sinh + chỉ mục biểu thức).
-- Gọi unaccent dạng 2 tham số (chỉ rõ từ điển) để an toàn khi đánh dấu IMMUTABLE.
create or replace function f_khong_dau(txt text)
  returns text language sql immutable strict parallel safe as
$$ select lower(public.unaccent('public.unaccent', coalesce($1,''))) $$;

-- Chặn sửa/xoá bản ghi (dùng cho bảng nhật ký append-only).
create or replace function f_chan_sua_xoa() returns trigger language plpgsql as
$$ begin raise exception 'Ban ghi chi duoc ghi them, khong duoc sua/xoa'; end $$;

-- =====================================================================
-- 1. MÔ HÌNH TỔ CHỨC  (module `tochuc`) — nền cho SCOPE.ORG + quy trình động
--    REQ-51, REQ-59..64; UC-VI-07, UC-ORG-01; YC mục 7
-- =====================================================================

-- 1.1. Loại cấp tổ chức tuỳ biến (OrgUnitType) — Tập đoàn/Tổng công ty/Phòng…
create table loai_cap_to_chuc(
  id          bigint generated always as identity primary key,
  ma          varchar(40)  not null unique,
  ten         varchar(200) not null,
  thu_tu_cap  int          not null,                 -- thứ tự cấp trong cây (1 = cao nhất)
  cho_lam_goc boolean      not null default false,   -- có được làm nút gốc không
  active      boolean      not null default true
);

-- 1.2. Nút cây tổ chức (OrgUnit) — materialized path bằng ltree
create table don_vi_to_chuc(
  id             bigint generated always as identity primary key,
  ma             varchar(50)  not null unique,       -- mã duy nhất (BR-16)
  ten            varchar(300) not null,
  ten_kd         text generated always as (f_khong_dau(ten)) stored,
  loai_cap_id    bigint not null references loai_cap_to_chuc,
  cha_id         bigint references don_vi_to_chuc,
  duong_dan      ltree  not null,                     -- đường dẫn id tổ tiên (kế thừa SCOPE.ORG)
  la_phap_nhan   boolean not null default false,      -- đa pháp nhân (CH-S2-08)
  thu_tu         int not null default 0,
  active         boolean not null default true,
  created_at     timestamptz not null default now(),
  updated_at     timestamptz not null default now(),
  check (cha_id is null or cha_id <> id)              -- chống tự trỏ (chống vòng cơ bản; vòng sâu kiểm ở app)
);
create index ix_dvtc_cha  on don_vi_to_chuc(cha_id);
create index ix_dvtc_path on don_vi_to_chuc using gist(duong_dan);   -- lọc theo nhánh (tiền tố)
create index ix_dvtc_ten  on don_vi_to_chuc using gin(ten_kd gin_trgm_ops);

-- 1.3. Chức danh/vị trí (OrgPosition) — danh mục dùng cho quy trình động
create table chuc_danh(
  id          bigint generated always as identity primary key,
  ma          varchar(50) not null unique,
  ten         varchar(200) not null,
  loai_vi_tri varchar(20) not null default 'KHAC'    -- TRUONG_DON_VI / TRUONG_PHONG / NHAN_VIEN / KHAC (phân giải người)
    check(loai_vi_tri in ('TRUONG_DON_VI','PHO_DON_VI','TRUONG_PHONG','NHAN_VIEN','KHAC')),
  active      boolean not null default true
);

-- 1.4. Người dùng thuộc nút tổ chức (UserOrgMembership) — nhiều nút, một nút chính
--      (bảng nguoi_dung định nghĩa ở mục 2.1; membership tạo sau mục 2.1 — xem cuối mục 2.2)

-- =====================================================================
-- 2. TÀI KHOẢN & RBAC ĐỘNG  (module `phanquyen`)
--    REQ-04..13, REQ-60,61; UC-VII-01/03, UC-SEC-01, UC-ORG-01; BR-06..09
-- =====================================================================

-- 2.1. Tài khoản người dùng (kế thừa app_user)
create table nguoi_dung(
  id            bigint generated always as identity primary key,
  ten_dang_nhap varchar(100) not null,
  ho_ten        varchar(200) not null,
  ho_ten_kd     text generated always as (f_khong_dau(ho_ten)) stored,
  email         varchar(200),
  loai_tk       varchar(10) not null check(loai_tk in ('NOI_BO','DOI_TAC')),  -- INTERNAL/PARTNER
  mat_khau_hash varchar(200) not null,
  active        boolean not null default true,
  so_lan_sai    int not null default 0,
  bi_khoa       boolean not null default false,
  phai_doi_mk   boolean not null default true,
  ngon_ngu      varchar(5) not null default 'vi',
  created_at    timestamptz not null default now(),
  updated_at    timestamptz not null default now()
);
create unique index ux_nd_ten_dang_nhap on nguoi_dung(lower(ten_dang_nhap));
create unique index ux_nd_email on nguoi_dung(lower(email)) where email is not null;
create index ix_nd_hoten on nguoi_dung using gin(ho_ten_kd gin_trgm_ops);

-- 2.2. Nhóm người dùng (VII.2) — gán quyền tập thể
create table nhom_nguoi_dung(
  id     bigint generated always as identity primary key,
  ma     varchar(50) not null unique,
  ten    varchar(200) not null,
  active boolean not null default true
);
create table nhom_thanh_vien(
  nhom_id      bigint not null references nhom_nguoi_dung on delete cascade,
  nguoi_dung_id bigint not null references nguoi_dung on delete cascade,
  primary key(nhom_id, nguoi_dung_id)
);

-- 1.4 (đặt ở đây vì phụ thuộc nguoi_dung ở 2.1). UserOrgMembership — nhiều nút, một nút chính
create table nguoi_dung_don_vi(
  id           bigint generated always as identity primary key,
  nguoi_dung_id bigint not null references nguoi_dung on delete cascade,
  don_vi_id    bigint not null references don_vi_to_chuc,
  chuc_danh_id bigint references chuc_danh,
  la_chinh     boolean not null default false,        -- nút chính (BR-18)
  hieu_luc_tu  date,
  hieu_luc_den date,
  unique(nguoi_dung_id, don_vi_id, chuc_danh_id)
);
create index ix_ndv_don_vi on nguoi_dung_don_vi(don_vi_id);
create index ix_ndv_nguoi  on nguoi_dung_don_vi(nguoi_dung_id);
create unique index ux_ndv_chinh on nguoi_dung_don_vi(nguoi_dung_id) where la_chinh;

-- 2.3. Danh mục QUYỀN (registry) — mỗi module tự khai báo khi khởi động (REQ-09)
create table quyen(
  ma            varchar(80) primary key,              -- PERM.<Phân hệ>.<Thao tác>
  phan_he       varchar(20) not null,                 -- I, II, VII, VI.14…
  nhom          varchar(40),                          -- nhóm HS-02
  thao_tac      varchar(40) not null,                 -- VIEW/CREATE/RELEASE/IMPORT_EXCEL…
  mo_ta         varchar(300) not null,
  module        varchar(40) not null,                 -- module khai báo quyền này
  con_khai_bao  boolean not null default true,        -- false khi module gỡ quyền (UC-VII-03 E1)
  updated_at    timestamptz not null default now()
);

-- 2.4. Vai trò và quyền của vai trò
create table vai_tro(
  id     bigint generated always as identity primary key,
  ma     varchar(50) not null unique,
  ten    varchar(200) not null,
  he_thong boolean not null default false,            -- vai trò lõi, không cho xoá
  bat_buoc_2yt boolean not null default false,        -- chính sách: vai trò quản trị buộc có yếu tố thứ hai (ADR-009 F-03)
  mo_ta  varchar(500),
  active boolean not null default true
);
create table vai_tro_quyen(
  vai_tro_id bigint not null references vai_tro on delete cascade,
  quyen_ma   varchar(80) not null references quyen,
  primary key(vai_tro_id, quyen_ma)
);

-- 2.5. Gán vai trò theo PHẠM VI dữ liệu (RoleAssignment + DataScope) — Lớp 2
--   principal = người dùng HOẶC nhóm; scope_type ∈ SYSTEM/ORG/PROJECT/FOLDER/DOCSET/DOC
create table gan_vai_tro(
  id            bigint generated always as identity primary key,
  loai_chu_the  varchar(6) not null check(loai_chu_the in ('USER','GROUP')),
  nguoi_dung_id bigint references nguoi_dung on delete cascade,
  nhom_id       bigint references nhom_nguoi_dung on delete cascade,
  vai_tro_id    bigint not null references vai_tro,
  scope_type    varchar(10) not null check(scope_type in ('SYSTEM','ORG','PROJECT','FOLDER','DOCSET','DOC')),
  scope_id      bigint,                                -- null khi SYSTEM; id nút/dự án/thư mục… tuỳ loại
  ke_thua       boolean not null default true,         -- includeDescendants (BR-17): ORG/FOLDER kế thừa nhánh
  hieu_luc_tu   date,
  hieu_luc_den  date,
  created_by    bigint references nguoi_dung,
  created_at    timestamptz not null default now(),
  -- đúng một chủ thể theo loại
  check ((loai_chu_the='USER'  and nguoi_dung_id is not null and nhom_id is null)
      or (loai_chu_the='GROUP' and nhom_id is not null and nguoi_dung_id is null)),
  -- SYSTEM không có scope_id, các loại khác bắt buộc có
  check ((scope_type='SYSTEM' and scope_id is null) or (scope_type<>'SYSTEM' and scope_id is not null))
);
create index ix_gvt_nguoi on gan_vai_tro(nguoi_dung_id) where loai_chu_the='USER';
create index ix_gvt_nhom  on gan_vai_tro(nhom_id) where loai_chu_the='GROUP';
create index ix_gvt_scope on gan_vai_tro(scope_type, scope_id);

-- 2.6. Phiên làm việc & OTP (VIII.1; BR-13)
create table phien_lam_viec(
  token_hash   char(64) primary key,
  nguoi_dung_id bigint not null references nguoi_dung on delete cascade,
  created_at   timestamptz not null default now(),
  last_seen_at timestamptz not null default now(),
  ip           varchar(64),
  user_agent   varchar(300)
);
create index ix_phien_nguoi on phien_lam_viec(nguoi_dung_id);
create table ma_otp(
  id           uuid primary key,
  nguoi_dung_id bigint not null references nguoi_dung on delete cascade,
  muc_dich     varchar(10) not null default 'LOGIN'      -- LOGIN (OTP email đối tác) / 2FA (bù khi chưa có TOTP)
    check(muc_dich in ('LOGIN','2FA','RESET')),
  code_hash    char(64) not null,
  expires_at   timestamptz not null,
  so_lan_thu   int not null default 0,
  da_dung_luc  timestamptz,                               -- F-S2-02: dùng MỘT LẦN (xác thực nguyên tử: UPDATE … WHERE da_dung_luc IS NULL RETURNING)
  ngu_canh_phien char(64) not null                        -- F-S2-02: băm ngữ cảnh/thách thức đăng nhập — gắn OTP với đúng phiên yêu cầu
);
create index ix_otp_nguoi on ma_otp(nguoi_dung_id) where da_dung_luc is null;

-- 2.7. YẾU TỐ XÁC THỰC THỨ HAI (2FA) — ADR-009 F-03 (bắt buộc cho admin + đăng nhập Internet)
--      Cho phép NHIỀU yếu tố/người dùng. Bí mật TOTP lưu dạng MÃ HOÁ (KEK ngoài CSDL — OpenBao,
--      SD-05 §2.2), KHÔNG lưu rõ; passkey chỉ lưu khoá CÔNG KHAI (không có bí mật để lộ).
create table yeu_to_totp(
  id            bigint generated always as identity primary key,
  nguoi_dung_id bigint not null references nguoi_dung on delete cascade,
  nhan          varchar(100),                             -- nhãn thiết bị người dùng tự đặt
  bi_mat_ma_hoa bytea not null,                           -- bí mật TOTP đã mã hoá bằng KEK (AEAD); không lưu rõ/không HMAC khoá cứng
  thuat_toan    varchar(10) not null default 'SHA1',
  so_chu_so     int not null default 6,
  chu_ky_giay   int not null default 30,
  da_kich_hoat  boolean not null default false,           -- true sau khi ghi danh + xác minh mã đầu tiên
  ghi_danh_luc  timestamptz not null default now(),
  kich_hoat_luc timestamptz,
  thu_hoi_luc   timestamptz
);
create index ix_totp_nguoi on yeu_to_totp(nguoi_dung_id) where thu_hoi_luc is null;

create table khoa_passkey(                                 -- WebAuthn/passkey — chỉ khoá công khai
  id            bigint generated always as identity primary key,
  nguoi_dung_id bigint not null references nguoi_dung on delete cascade,
  credential_id bytea not null unique,                     -- id thông tin xác thực (nhị phân)
  public_key    bytea not null,                            -- khoá công khai COSE
  sign_count    bigint not null default 0,                 -- bộ đếm chống nhân bản
  aaguid        uuid,
  ten_thiet_bi  varchar(200),
  ghi_danh_luc  timestamptz not null default now(),
  dung_gan_nhat timestamptz,
  thu_hoi_luc   timestamptz
);
create index ix_passkey_nguoi on khoa_passkey(nguoi_dung_id) where thu_hoi_luc is null;

create table ma_khoi_phuc_2yt(                             -- mã khôi phục 2FA, dùng một lần (lưu băm)
  id            bigint generated always as identity primary key,
  nguoi_dung_id bigint not null references nguoi_dung on delete cascade,
  ma_hash       char(64) not null,
  da_dung_luc   timestamptz,
  created_at    timestamptz not null default now()
);
create index ix_makp_nguoi on ma_khoi_phuc_2yt(nguoi_dung_id) where da_dung_luc is null;

-- =====================================================================
-- 3. DANH MỤC DÙNG CHUNG & THAM SỐ  (module `danhmuc` / `platform`)
--    REQ-48..50, REQ-54; UC-VI-01..11, UC-VII-05
-- =====================================================================
create table tham_so(
  khoa        varchar(80) primary key,
  gia_tri     varchar(2000) not null,
  mo_ta       varchar(400) not null,
  nhom        varchar(80) not null,
  kieu        varchar(10) not null,                    -- INT/TEXT/BOOL/JSON
  updated_at  timestamptz,
  updated_by  bigint references nguoi_dung
);
create table danh_muc(
  id      bigint generated always as identity primary key,
  loai    varchar(40) not null,                        -- STAGE/DISCIPLINE/DOSSIER_TYPE/PURPOSE/REVIEW_RESULT…
  ma      varchar(60) not null,
  ten     varchar(300) not null,
  ten_kd  text generated always as (f_khong_dau(ten)) stored,
  cha_id  bigint references danh_muc,
  active  boolean not null default true,
  thu_tu  int not null default 0,
  thuoc_tinh jsonb not null default '{}',
  unique(loai, ma)
);
create index ix_danhmuc_loai on danh_muc(loai, active);
create table ngay_le(
  ngay    date primary key,
  ten     varchar(200) not null,
  lam_viec boolean not null default false
);
create table mau_cau_truc(
  id     bigint generated always as identity primary key,
  ma     varchar(50) not null unique,
  ten    varchar(200) not null,
  cay    jsonb not null,                               -- cây thư mục + quyền/quy trình mặc định
  active boolean not null default true
);
create table bo_dem_ma(                                 -- sinh mã định danh (BR-01)
  khoa  varchar(200) primary key,
  gia_tri bigint not null
);

-- =====================================================================
-- 4. DỰ ÁN / HỒ SƠ / TÀI LIỆU  (module `hoso` / `tailieu`)
--    REQ-13, REQ-16..29; UC-I-01..11
-- =====================================================================
create table du_an(
  id            bigint generated always as identity primary key,
  ma            varchar(50) not null unique,
  ten           varchar(300) not null,
  ten_kd        text generated always as (f_khong_dau(ten)) stored,
  mo_ta         varchar(2000),
  trang_thai    varchar(15) not null default 'ACTIVE'
    check(trang_thai in ('PREPARING','ACTIVE','PAUSED','CLOSED')),
  don_vi_id     bigint references don_vi_to_chuc,       -- gắn nút tổ chức (CH-S2-09)
  quy_trinh_mac_dinh_id bigint,                         -- FK đặt sau khi có dinh_nghia_quy_trinh
  cho_binh_luan boolean not null default true,
  bat_xac_nhan  boolean not null default true,
  created_by    bigint not null references nguoi_dung,
  created_at    timestamptz not null default now()
);
create index ix_duan_ten on du_an using gin(ten_kd gin_trgm_ops);
create index ix_duan_org on du_an(don_vi_id);

-- Vai trò dự án (VII.8) — danh mục vai trò cấp phát trong dự án
create table vai_tro_du_an(
  id     bigint generated always as identity primary key,
  ma     varchar(30) not null unique,
  ten    varchar(200) not null,
  active boolean not null default true
);
create table thanh_vien_du_an(
  du_an_id     bigint not null references du_an on delete cascade,
  nguoi_dung_id bigint not null references nguoi_dung on delete cascade,
  vai_tro_du_an_id bigint not null references vai_tro_du_an,
  primary key(du_an_id, nguoi_dung_id, vai_tro_du_an_id)
);
create index ix_tvda_nguoi on thanh_vien_du_an(nguoi_dung_id);

create table thu_muc(
  id          bigint generated always as identity primary key,
  du_an_id    bigint not null references du_an,
  cha_id      bigint references thu_muc,
  duong_dan   ltree not null,                           -- materialized path (kế thừa SCOPE.FOLDER)
  ten         varchar(200) not null,
  ten_kd      text generated always as (f_khong_dau(ten)) stored,
  thu_tu      int not null default 0,
  ke_thua_quyen boolean not null default true,          -- ngắt/khôi phục kế thừa (UC-I-04)
  deleted_at  timestamptz,
  deleted_by  bigint references nguoi_dung
);
create index ix_thumuc_duan on thu_muc(du_an_id);
create index ix_thumuc_path on thu_muc using gist(duong_dan);

-- Phân quyền thư mục/bộ hồ sơ (mức quyền thư mục) — UC-I-04
create table thu_muc_quyen(
  id           bigint generated always as identity primary key,
  thu_muc_id   bigint not null references thu_muc on delete cascade,
  loai_chu_the varchar(6) not null check(loai_chu_the in ('USER','GROUP','ROLE')),
  chu_the      varchar(80) not null,                    -- id người dùng/nhóm hoặc mã vai trò dự án
  muc_quyen    varchar(10) not null check(muc_quyen in ('NONE','VIEW','COMMENT','EDIT','MANAGE')),
  unique(thu_muc_id, loai_chu_the, chu_the)
);

create table bo_ho_so(
  id           bigint generated always as identity primary key,
  du_an_id     bigint not null references du_an,
  thu_muc_id   bigint not null references thu_muc,
  ma           varchar(150) not null unique,
  ten          varchar(300) not null,
  ten_kd       text generated always as (f_khong_dau(ten)) stored,
  mo_ta        varchar(2000),
  loai_ho_so   varchar(50) not null,
  giai_doan    varchar(50) not null,
  bo_mon       varchar(50) not null,
  trang_thai   varchar(20) not null default 'DRAFT'
    check(trang_thai in ('DRAFT','IN_REVIEW','RETURNED','WAIT_ISSUE','ISSUED','REVOKED')),
  revision     int not null default 0,
  da_tung_phat_hanh boolean not null default false,
  nguoi_lap_id bigint not null references nguoi_dung,
  quy_trinh_id bigint,                                   -- FK đặt sau
  created_at   timestamptz not null default now(),
  updated_at   timestamptz not null default now(),
  deleted_at   timestamptz,
  deleted_by   bigint references nguoi_dung
);
create index ix_bhs_thumuc on bo_ho_so(thu_muc_id);
create index ix_bhs_duan   on bo_ho_so(du_an_id, trang_thai);
create index ix_bhs_ten    on bo_ho_so using gin(ten_kd gin_trgm_ops);

create table tep_luu_tru(                                -- siêu dữ liệu tệp trên SeaweedFS (ADR-006)
  id          bigint generated always as identity primary key,
  storage_key varchar(200) not null unique,
  ten_tep     varchar(300) not null,
  duoi        varchar(20) not null,
  content_type varchar(150) not null,
  dung_luong  bigint not null,
  sha256      char(64) not null,                         -- BR-14
  trang_thai_quet varchar(15) not null,                 -- quét mã độc
  created_by  bigint not null references nguoi_dung,
  created_at  timestamptz not null default now()
);
create table phien_tai_len(                              -- tải tệp tới 2 GB theo phần (REQ-21)
  id            uuid primary key,
  nguoi_dung_id bigint not null references nguoi_dung,
  ten_tep       varchar(300) not null,
  dung_luong    bigint not null,
  kich_thuoc_phan int not null,
  created_at    timestamptz not null default now(),
  tep_hoan_tat_id bigint references tep_luu_tru
);

create table tai_lieu(
  id            bigint generated always as identity primary key,
  bo_ho_so_id   bigint not null references bo_ho_so,
  ma            varchar(180) not null unique,
  ten           varchar(300) not null,
  ten_kd        text generated always as (f_khong_dau(ten)) stored,
  loai_tai_lieu varchar(50) not null,
  phien_ban_hien_tai_id bigint,                          -- FK đặt sau
  khoa_boi      bigint references nguoi_dung,            -- check-out (UC-I-08)
  khoa_luc      timestamptz,
  created_at    timestamptz not null default now(),
  deleted_at    timestamptz,
  deleted_by    bigint references nguoi_dung
);
create index ix_tl_bhs on tai_lieu(bo_ho_so_id);
create index ix_tl_ten on tai_lieu using gin(ten_kd gin_trgm_ops);

create table phien_ban_tai_lieu(
  id          bigint generated always as identity primary key,
  tai_lieu_id bigint not null references tai_lieu,
  so_phien_ban int not null,
  revision    int not null,
  tep_id      bigint not null references tep_luu_tru,
  ghi_chu     varchar(1000),
  created_by  bigint not null references nguoi_dung,
  created_at  timestamptz not null default now(),
  unique(tai_lieu_id, so_phien_ban)
);
alter table tai_lieu add foreign key(phien_ban_hien_tai_id) references phien_ban_tai_lieu;

create table ban_chuyen_doi(                             -- rendition để xem trực tuyến (UC-I-10, IX.4)
  tep_id        bigint primary key references tep_luu_tru,
  trang_thai    varchar(12) not null
    check(trang_thai in ('PENDING','RUNNING','SUBMITTED','READY','FAILED','UNSUPPORTED')),
  loai          varchar(10),
  storage_key   varchar(200),
  so_trang      int,
  bo_chuyen     varchar(20),
  so_lan_thu    int not null default 0,
  loi           varchar(1000),
  chay_lai_luc  timestamptz not null default now(),
  updated_at    timestamptz not null default now()
);
create index ix_rendition_queue on ban_chuyen_doi(trang_thai, chay_lai_luc);

-- =====================================================================
-- 5. MÁY QUY TRÌNH TỰ XÂY, CÓ PHIÊN BẢN  (module `quytrinh`) — ADR-014
--    REQ-33, REQ-46,47, REQ-62; UC-II-01..03, UC-IV-01..03, UC-ORG-01
-- =====================================================================

-- 5.1. Định nghĩa quy trình + PHIÊN BẢN (ghim cho hồ sơ đang chạy)
create table dinh_nghia_quy_trinh(
  id          bigint generated always as identity primary key,
  ma          varchar(50) not null,
  ten         varchar(200) not null,
  phien_ban   int not null default 1,                   -- sửa luồng → tạo phiên bản mới
  trang_thai  varchar(10) not null default 'DRAFT'
    check(trang_thai in ('DRAFT','ACTIVE','INACTIVE')),
  trinh_lai_tu varchar(20) not null default 'RETURNED_STEP'
    check(trinh_lai_tu in ('RETURNED_STEP','START')),
  created_at  timestamptz not null default now(),
  unique(ma, phien_ban)
);
-- chỉ một phiên bản ACTIVE cho mỗi mã quy trình
create unique index ux_qt_active on dinh_nghia_quy_trinh(ma) where trang_thai='ACTIVE';

-- 5.2. Bước quy trình — gắn vai trò/PERM + QUY TẮC PHÂN GIẢI NGƯỜI theo tổ chức
create table buoc_quy_trinh(
  id            bigint generated always as identity primary key,
  quy_trinh_id  bigint not null references dinh_nghia_quy_trinh on delete cascade,
  thu_tu        int not null,
  ten           varchar(200) not null,
  loai_buoc     varchar(12) not null default 'CHECK'    -- CHECK (kiểm tra) / APPROVE (phê duyệt)
    check(loai_buoc in ('CHECK','APPROVE')),
  che_do        varchar(5) not null default 'ANY' check(che_do in ('ANY','ALL')),
  han_ngay      int not null check(han_ngay > 0),
  -- Quy tắc phân giải người thực hiện (UC-ORG-01): đọc mô hình tổ chức tại runtime
  kieu_phan_giai varchar(20) not null default 'ROLE'
    check(kieu_phan_giai in ('ROLE','USER','ORG_POSITION','REL_TO_SUBMITTER','PROJECT_ORG')),
  vai_tro_du_an_id bigint references vai_tro_du_an,       -- khi kieu=ROLE
  nguoi_dung_id bigint references nguoi_dung,             -- khi kieu=USER (gán cứng, hạn chế dùng)
  chuc_danh_id  bigint references chuc_danh,              -- khi kieu=ORG_POSITION/REL/PROJECT_ORG
  don_vi_id     bigint references don_vi_to_chuc,         -- khi kieu=ORG_POSITION (nút cụ thể)
  quyen_ma      varchar(80) references quyen,             -- PERM yêu cầu để xử lý bước
  nguoi_du_phong_id bigint references nguoi_dung,         -- người dự phòng khi phân giải rỗng (E1)
  unique(quy_trinh_id, thu_tu)
);

-- 5.3. Chuyển tiếp giữa các bước (sequence flow + điều kiện)
create table chuyen_tiep(
  id          bigint generated always as identity primary key,
  quy_trinh_id bigint not null references dinh_nghia_quy_trinh on delete cascade,
  tu_buoc_id  bigint references buoc_quy_trinh,           -- null = điểm bắt đầu
  den_buoc_id bigint references buoc_quy_trinh,           -- null = kết thúc (chờ phát hành)
  ket_qua     varchar(12) not null check(ket_qua in ('PASS','RETURN')),
  dieu_kien   jsonb not null default '{}'
);

-- 5.4. Thể hiện quy trình (instance) — GHIM phiên bản định nghĩa lúc khởi tạo
create table the_hien_quy_trinh(
  id            bigint generated always as identity primary key,
  bo_ho_so_id   bigint not null references bo_ho_so,
  quy_trinh_id  bigint not null references dinh_nghia_quy_trinh, -- ghim đúng phiên bản (ADR-014)
  vong          int not null,                             -- số lần trình (round)
  muc_dich      varchar(50),
  trang_thai    varchar(12) not null default 'RUNNING'
    check(trang_thai in ('RUNNING','RETURNED','APPROVED','WITHDRAWN')),
  buoc_hien_tai int not null,
  nguoi_trinh_id bigint not null references nguoi_dung,
  submitted_at  timestamptz not null default now(),
  finished_at   timestamptz,
  unique(bo_ho_so_id, vong)
);
create unique index ux_thqt_running on the_hien_quy_trinh(bo_ho_so_id) where trang_thai='RUNNING';
create table the_hien_tai_lieu(                           -- phiên bản tài liệu đưa vào vòng trình
  the_hien_id bigint not null references the_hien_quy_trinh on delete cascade,
  phien_ban_tai_lieu_id bigint not null references phien_ban_tai_lieu,
  primary key(the_hien_id, phien_ban_tai_lieu_id)
);

-- 5.5. Công việc/nhiệm vụ giao cho người xử lý (Việc của tôi)
create table nhiem_vu(
  id            bigint generated always as identity primary key,
  the_hien_id   bigint not null references the_hien_quy_trinh,
  buoc_thu_tu   int not null,
  ten_buoc      varchar(200) not null,
  che_do        varchar(5) not null,
  nguoi_xu_ly_id bigint not null references nguoi_dung,   -- phân giải từ UC-ORG-01
  nguoi_goc_id  bigint not null references nguoi_dung,    -- trước uỷ quyền
  trang_thai    varchar(10) not null default 'OPEN'
    check(trang_thai in ('OPEN','DONE','CANCELLED')),
  ket_luan      varchar(12) check(ket_luan in ('PASS','PASS_NOTE','RETURN')),
  ma_ket_qua    varchar(50),                              -- mã kết quả kiểm tra (VI.19)
  ghi_chu       varchar(2000),
  han_xu_ly     date not null,
  created_at    timestamptz not null default now(),
  done_at       timestamptz,
  nhac_luc      timestamptz
);
create index ix_nv_nguoi on nhiem_vu(nguoi_xu_ly_id, trang_thai);
create index ix_nv_thuchien on nhiem_vu(the_hien_id);

-- 5.6. Uỷ quyền/điều phối (II.5)
create table uy_quyen(
  id        bigint generated always as identity primary key,
  tu_nguoi  bigint not null references nguoi_dung,
  den_nguoi bigint not null references nguoi_dung,
  tu_ngay   date not null,
  den_ngay  date not null,
  ly_do     varchar(500),
  da_huy    boolean not null default false,
  check(den_ngay >= tu_ngay),
  check(tu_nguoi <> den_nguoi)
);

-- Đặt FK quy trình mặc định sau khi có bảng
alter table du_an    add foreign key(quy_trinh_mac_dinh_id) references dinh_nghia_quy_trinh;
alter table bo_ho_so add foreign key(quy_trinh_id)          references dinh_nghia_quy_trinh;

-- =====================================================================
-- 6. BÌNH LUẬN & Ý KIẾN  (module `binhluan`) — tách khỏi tệp, gắn phiên bản
--    REQ-34..38; UC-II-04, UC-II-06; ADR-001, ADR-005
-- =====================================================================
create table binh_luan(
  id            bigint generated always as identity primary key,
  tai_lieu_id   bigint not null references tai_lieu,
  phien_ban_id  bigint not null references phien_ban_tai_lieu,  -- gắn phiên bản (REQ-37)
  cha_id        bigint references binh_luan,              -- trả lời
  loai          varchar(12) not null,                    -- TEXT/PIN/AREA…
  noi_dung      varchar(4000) not null,
  trich_dan     varchar(2000),
  neo           jsonb,                                    -- toạ độ ghim/vùng
  pham_vi       varchar(10) not null                     -- phạm vi nhìn thấy (REQ-38, kiểm ở máy chủ)
    check(pham_vi in ('INTERNAL','GROUP','ALL')),
  trang_thai    varchar(10) not null default 'OPEN'
    check(trang_thai in ('OPEN','ANSWERED','CLOSED')),
  nguoi_tao_id  bigint not null references nguoi_dung,
  nguoi_xu_ly_id bigint references nguoi_dung,
  han_xu_ly     date,
  created_at    timestamptz not null default now(),
  updated_at    timestamptz,
  deleted_at    timestamptz
);
create index ix_bl_tailieu on binh_luan(tai_lieu_id);
create index ix_bl_cha on binh_luan(cha_id);
create table binh_luan_nhom_nhin(                         -- phạm vi GROUP: danh sách người được thấy
  binh_luan_id bigint not null references binh_luan on delete cascade,
  nguoi_dung_id bigint not null references nguoi_dung on delete cascade,
  primary key(binh_luan_id, nguoi_dung_id)
);
create table binh_luan_nhac(                              -- nhắc tên @ (II.6.04)
  binh_luan_id bigint not null references binh_luan on delete cascade,
  nguoi_dung_id bigint not null references nguoi_dung on delete cascade,
  primary key(binh_luan_id, nguoi_dung_id)
);
create table binh_luan_dinh_kem(
  binh_luan_id bigint not null references binh_luan on delete cascade,
  tep_id bigint not null references tep_luu_tru,
  primary key(binh_luan_id, tep_id)
);

-- Ý kiến kiểm tra chính thức (thẩm định — II.4), có thể chuyển từ bình luận
create table y_kien_kiem_tra(
  id            bigint generated always as identity primary key,
  bo_ho_so_id   bigint not null references bo_ho_so,
  the_hien_id   bigint not null references the_hien_quy_trinh,
  phien_ban_tai_lieu_id bigint references phien_ban_tai_lieu,
  muc_do        varchar(10) not null check(muc_do in ('MUST_FIX','NOTE')),
  noi_dung      varchar(4000) not null,
  ma_ket_qua    varchar(50),                              -- VI.19
  neo           jsonb,
  trang_thai    varchar(10) not null default 'OPEN'
    check(trang_thai in ('OPEN','ANSWERED','CLOSED')),
  nguoi_tao_id  bigint not null references nguoi_dung,
  created_at    timestamptz not null default now(),
  phan_hoi      varchar(4000),
  tu_binh_luan_id bigint unique references binh_luan      -- chuyển từ bình luận (II.6.12)
);
create index ix_ykien_bhs on y_kien_kiem_tra(bo_ho_so_id, trang_thai);

-- =====================================================================
-- 7. PHÁT HÀNH  (module `hoso`) — UC-III; REQ-40..45
-- =====================================================================
create table phat_hanh(
  id          bigint generated always as identity primary key,
  so_phieu    varchar(100) unique,
  bo_ho_so_id bigint not null references bo_ho_so,
  du_an_id    bigint not null references du_an,
  the_hien_id bigint not null references the_hien_quy_trinh,
  revision    int not null,
  muc_dich    varchar(50) not null,
  ghi_chu     varchar(2000),
  trang_thai  varchar(12) not null
    check(trang_thai in ('SCHEDULED','PROCESSING','EFFECTIVE','SUPERSEDED','REVOKED','CANCELLED')),
  created_by  bigint not null references nguoi_dung,
  created_at  timestamptz not null default now(),
  hen_luc     timestamptz,
  phat_hanh_luc timestamptz,
  ly_do_huy   varchar(1000)
);
create unique index ux_ph_effective on phat_hanh(bo_ho_so_id) where trang_thai='EFFECTIVE';
create table phat_hanh_tai_lieu(
  phat_hanh_id bigint not null references phat_hanh on delete cascade,
  phien_ban_tai_lieu_id bigint not null references phien_ban_tai_lieu,
  storage_key_dong_dau varchar(200),                      -- bản đã đóng dấu
  primary key(phat_hanh_id, phien_ban_tai_lieu_id)
);
create table phat_hanh_nguoi_nhan(
  phat_hanh_id bigint not null references phat_hanh on delete cascade,
  nguoi_dung_id bigint not null references nguoi_dung,
  xem_luc     timestamptz,
  xac_nhan_luc timestamptz,                               -- xác nhận đã nhận (III.3)
  nhac_luc    timestamptz,
  primary key(phat_hanh_id, nguoi_dung_id)
);
create index ix_phnn_nguoi on phat_hanh_nguoi_nhan(nguoi_dung_id);

-- =====================================================================
-- 8. THÔNG BÁO TRONG ỨNG DỤNG  (X.1.07) — UC-VIII-02
-- =====================================================================
create table thong_bao(
  id          bigint generated always as identity primary key,
  nguoi_dung_id bigint not null references nguoi_dung on delete cascade,
  tieu_de     varchar(300) not null,
  noi_dung    varchar(1000),
  lien_ket    varchar(300),
  created_at  timestamptz not null default now(),
  doc_luc     timestamptz
);
create index ix_tb_nguoi on thong_bao(nguoi_dung_id, doc_luc, created_at desc);

-- =====================================================================
-- 9. NHẬT KÝ BĂM MÓC XÍCH  (append-only) — ADR-004 F-02; REQ-53; BR-10
--    Mỗi bản ghi băm (bam) = hash(nội dung + bam bản ghi trước) → chống sửa lịch sử.
--    Giá trị băm do tầng ứng dụng tính (ADR-002: không đặt nghiệp vụ trong trigger).
-- =====================================================================
create table nhat_ky_thao_tac(
  id          bigint generated always as identity primary key,
  thoi_diem   timestamptz not null default now(),
  nguoi_dung_id bigint,
  ten_dang_nhap varchar(100),
  hanh_dong   varchar(60) not null,
  loai_doi_tuong varchar(40),
  id_doi_tuong varchar(60),
  du_an_id    bigint,
  gia_tri_truoc jsonb,                                    -- giá trị trước (BR-10)
  gia_tri_sau   jsonb,                                    -- giá trị sau
  ip          varchar(64),
  bam_truoc   char(64),                                   -- băm bản ghi liền trước (móc xích)
  bam         char(64) not null                           -- băm bản ghi này
);
create index ix_nktt_thoidiem on nhat_ky_thao_tac(thoi_diem desc);
create index ix_nktt_doituong on nhat_ky_thao_tac(loai_doi_tuong, id_doi_tuong);
create trigger tg_nktt_chan_sua before update or delete on nhat_ky_thao_tac
  for each row execute function f_chan_sua_xoa();
create trigger tg_nktt_chan_truncate before truncate on nhat_ky_thao_tac
  for each statement execute function f_chan_sua_xoa();

create table nhat_ky_truy_cap(                            -- đăng nhập/đăng xuất (X.1.02)
  id          bigint generated always as identity primary key,
  thoi_diem   timestamptz not null default now(),
  nguoi_dung_id bigint,
  ten_dang_nhap varchar(100),
  hanh_dong   varchar(40) not null,                       -- LOGIN/LOGOUT/LOGIN_FAIL/OTP…
  ip          varchar(64),
  user_agent  varchar(300),
  bam_truoc   char(64),
  bam         char(64) not null
);
create index ix_nktc_thoidiem on nhat_ky_truy_cap(thoi_diem desc);
create trigger tg_nktc_chan_sua before update or delete on nhat_ky_truy_cap
  for each row execute function f_chan_sua_xoa();
create trigger tg_nktc_chan_truncate before truncate on nhat_ky_truy_cap
  for each statement execute function f_chan_sua_xoa();

-- 9.1. NEO (anchor) + CHỮ KÝ TSA của nhật ký — kiểm toàn vẹn ĐỘC LẬP với quản trị viên khách hàng
--      (ADR-004 F-02; F-S2-05). Lưu băm gốc của khoảng bản ghi + token dấu thời gian TSA (RFC 3161)
--      và/hoặc bằng chứng neo ra kho chỉ-ghi-thêm bên ngoài. AuditVerifier đối chiếu chuỗi băm tính
--      lại với các neo đã lưu/truy xuất ngoài → phát hiện giả mạo mà "tính lại chuỗi" đơn thuần bỏ sót.
--      Bảng cũng append-only (chống xoá neo).
create table neo_nhat_ky(
  id            bigint generated always as identity primary key,
  bang          varchar(20) not null
    check(bang in ('nhat_ky_thao_tac','nhat_ky_truy_cap')),
  tu_id         bigint not null,                           -- id bản ghi đầu khoảng được neo
  den_id        bigint not null,                           -- id bản ghi cuối khoảng được neo
  so_ban_ghi    bigint not null,
  bam_goc       char(64) not null,                         -- băm gốc chuỗi (băm của bản ghi cuối / gốc Merkle)
  thoi_diem_neo timestamptz not null default now(),
  nguon_neo     varchar(40) not null,                      -- TSA / S3_WORM_EXTERNAL / NHA_CUNG_CAP …
  chu_ky_tsa    bytea,                                     -- token dấu thời gian TSA (RFC 3161), nếu có
  bang_chung    jsonb not null default '{}',               -- mã tham chiếu/biên nhận neo ngoài (không chứa bí mật)
  nguoi_tao_id  bigint references nguoi_dung
);
create index ix_neo_bang on neo_nhat_ky(bang, den_id desc);
create trigger tg_neo_chan_sua before update or delete on neo_nhat_ky
  for each row execute function f_chan_sua_xoa();
create trigger tg_neo_chan_truncate before truncate on neo_nhat_ky
  for each statement execute function f_chan_sua_xoa();

-- =====================================================================
-- 10. HÀNG ĐỢI TÁC VỤ TRÊN BẢNG  (ADR-008) — FOR UPDATE SKIP LOCKED
--     REQ-57, REQ-N06; chỉ chứa mã tham chiếu (F-08), không chứa bí mật/PII rõ.
-- =====================================================================
create table hang_doi_tac_vu(
  id            bigint generated always as identity primary key,
  loai          varchar(40) not null,                     -- CONVERT/OCR/SCAN/STAMP_PDF/EMAIL/EXPORT/SCHEDULE_RELEASE/REMIND
  khoa_chong_trung varchar(200) unique,                   -- chống tạo trùng việc
  tham_chieu    jsonb not null default '{}',              -- CHỈ mã tham chiếu (id đối tượng)
  trang_thai    varchar(12) not null default 'PENDING'
    check(trang_thai in ('PENDING','RUNNING','DONE','FAILED','CANCELLED')),
  so_lan_thu    int not null default 0,
  so_lan_toi_da int not null default 5,
  uu_tien       int not null default 100,
  chay_luc      timestamptz not null default now(),       -- thời điểm được phép chạy (hẹn giờ/thử lại)
  giu_den       timestamptz,                              -- hạn giữ việc (worker gia hạn)
  worker_id     varchar(80),
  loi_gan_nhat  varchar(1000),
  created_at    timestamptz not null default now(),
  updated_at    timestamptz not null default now()
);
-- Chỉ mục lấy việc: lọc theo loại + trạng thái + thời điểm chạy
create index ix_hdtv_lay_viec on hang_doi_tac_vu(loai, trang_thai, chay_luc)
  where trang_thai in ('PENDING','RUNNING');

-- =====================================================================
-- HẾT LƯỢC ĐỒ ĐỢT 1
-- =====================================================================

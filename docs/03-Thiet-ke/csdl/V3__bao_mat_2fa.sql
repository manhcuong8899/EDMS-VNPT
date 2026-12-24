-- V3 — Cứng hoá bảo mật xác minh 2FA (bổ sung sau rà soát bảo mật vòng 2).
-- Phụ trợ:
--   * Chống phát lại TOTP trong cửa sổ (one-time theo BƯỚC): yeu_to_totp.last_step.
--   * Thách thức 2FA DÙNG-MỘT-LẦN + giới hạn số lần thử theo thách thức: lan_thu_2yt.
-- Idempotent (if not exists) để áp lại an toàn.

-- m2: bước TOTP đã dùng gần nhất của mỗi yếu tố (từ chối bước <= bước đã dùng).
alter table yeu_to_totp add column if not exists last_step bigint;

-- H-1: theo dõi số lần thử theo TỪNG thách thức (jti) để khoá/huỷ thách thức bị dò.
--      vo_hieu=true khi đã dùng thành công hoặc vượt số lần thử cho phép → tái dùng bị từ chối.
create table if not exists lan_thu_2yt(
  jti           text primary key,
  nguoi_dung_id bigint not null references nguoi_dung on delete cascade,
  so_lan_thu    int not null default 0,
  vo_hieu       boolean not null default false,
  het_han       timestamptz not null,
  created_at    timestamptz not null default now()
);
create index if not exists ix_lan_thu_2yt_hethan on lan_thu_2yt(het_han);

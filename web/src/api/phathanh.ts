// Lớp gọi API module Phát hành (phân hệ III) — khớp phathanh/module.go thật.
// Số phiếu / Revision sinh ở MÁY CHỦ; client KHÔNG gửi (chống Mass Assignment). Mọi thao tác
// GHI qua api.* (tự gắn CSRF). Kiểm quyền + phạm vi FOLDER THẬT ở máy chủ (chống IDOR/BOLA).
import { api } from './client';
import { EP } from './endpoints';

/** Hàng sổ phát hành trả về từ POST /phat-hanh/tra-cuu (repo.TraSoPhatHanh). */
export interface PhatHanhRow {
  id: number;
  soPhieu: string | null;
  revision: number;
  mucDich: string;
  trangThai: string;
  phatHanhLuc: string | null;
  boHoSo: { ma: string; ten: string };
}

/** Đầu vào phát hành ngay — khớp handler.PhatHanh (trường client được phép). */
export interface PhatHanhInput {
  mucDich?: string;
  ghiChu?: string;
  phienBanIds?: number[];
  nguoiNhan?: number[];
}

/** Đầu vào hẹn giờ phát hành — khớp handler.HenPhatHanh (henLuc theo RFC3339). */
export interface HenPhatHanhInput {
  henLuc: string;
  mucDich?: string;
  ghiChu?: string;
  phienBanIds?: number[];
  nguoiNhan?: number[];
}

/** Hàng "Phát hành cho tôi" (POST /phat-hanh/cho-toi/tra-cuu). */
export interface PhatHanhChoToiRow {
  id: number;
  soPhieu: string | null;
  revision: number;
  mucDich: string;
  trangThai: string;
  phatHanhLuc: string | null;
  xacNhanLuc: string | null;
  daXacNhan: boolean;
  boHoSo: { ma: string; ten: string };
}

/** Kiểm điều kiện phát hành của một bộ hồ sơ (III.1.02). */
export const kiemDieuKienPhatHanh = (boHoSoId: number) =>
  api.post<{ duDieuKien: boolean }>(EP.phKiemDieuKien(boHoSoId));

/** Phát hành ngay (III.2.01) — máy chủ đánh số + khoá sửa. */
export const phatHanh = (boHoSoId: number, d: PhatHanhInput) =>
  api.post<{ id: number }>(EP.phPhatHanh(boHoSoId), d);

/** Hẹn giờ phát hành một bộ hồ sơ đã duyệt (III.2.02) — máy chủ chạy đúng giờ hẹn. */
export const henPhatHanh = (boHoSoId: number, d: HenPhatHanhInput) =>
  api.post<{ id: number }>(EP.phHenPhatHanh(boHoSoId), d);

/** Huỷ một phiếu đã hẹn giờ (III.2.03 — chỉ phiếu SCHEDULED). */
export const huyHenPhatHanh = (phatHanhId: number) => api.post<void>(EP.phHuyHen(phatHanhId));

/** Huỷ hiệu lực một phiếu phát hành (III.2.05 — thu hồi/đình chỉ). */
export const huyHieuLuc = (phatHanhId: number, lyDo: string) =>
  api.post<void>(EP.phHuyHieuLuc(phatHanhId), { lyDo });

/** Người nhận xác nhận đã nhận hồ sơ (III.3.03 — chỉ của chính mình). */
export const xacNhanDaNhan = (phatHanhId: number) => api.post<void>(EP.phXacNhanNhan(phatHanhId));

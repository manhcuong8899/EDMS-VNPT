// Kiểu TS cho module Hồ sơ / Dự án / Tài liệu (I.*). Bám ĐÚNG JSON của backend thật
// (src/modules/hoso/internal/presentation/dto.go). Không đoán theo openapi.

/** Dự án (duAnDTO). */
export interface DuAnRow {
  id: number;
  ma: string;
  ten: string;
  moTa: string | null;
  trangThai: string;
  donViId: number | null;
  choBinhLuan: boolean;
  batXacNhan: boolean;
}

/** DTO ghi dự án (chỉ trường được phép đặt — chống Mass Assignment). */
export interface DuAnGhi {
  ma: string;
  ten: string;
  moTa?: string | null;
  donViId?: number | null;
  choBinhLuan?: boolean;
  batXacNhan?: boolean;
}

/** Nút cây thư mục (thuMucDTO) — duongDan là ltree. */
export interface ThuMucRow {
  id: number;
  duAnId: number;
  chaId: number | null;
  duongDan: string;
  ten: string;
  thuTu: number;
  keThuaQuyen: boolean;
}

export interface ThuMucGhi {
  duAnId: number;
  chaId?: number | null;
  ten: string;
  thuTu?: number;
}

/** Bộ hồ sơ (boHoSoDTO). */
export interface BoHoSoRow {
  id: number;
  duAnId: number;
  thuMucId: number;
  ma: string;
  ten: string;
  moTa: string | null;
  loaiHoSo: string;
  giaiDoan: string;
  boMon: string;
  trangThai: string;
  revision: number;
}

export interface BoHoSoGhi {
  duAnId: number;
  thuMucId: number;
  ma: string;
  ten: string;
  moTa?: string | null;
  loaiHoSo: string;
  giaiDoan: string;
  boMon: string;
}

/** Tài liệu (taiLieuDTO). */
export interface TaiLieuRow {
  id: number;
  boHoSoId: number;
  ma: string;
  ten: string;
  loaiTaiLieu: string;
  phienBanHienTaiId: number | null;
  khoaBoi: number | null;
}

export interface TaiLieuGhi {
  boHoSoId: number;
  ma: string;
  ten: string;
  loaiTaiLieu: string;
  tepId?: number | null;
}

/** Phiên bản (phienBanDTO). */
export interface PhienBanRow {
  id: number;
  taiLieuId: number;
  soPhienBan: number;
  revision: number;
  tepId: number | null;
  ghiChu: string | null;
  createdAt: string;
}

/** Kết quả mở phiên tải lên (tep BatDau). */
export interface PhienTaiLen {
  phienId: string;
  soPhan: number;
}

/** Kết quả hoàn tất tải lên (tep HoanTat). */
export interface KetQuaTaiLen {
  tepId: number;
  sha256: string;
  loaiTep: string;
  /** Trạng thái quét mã độc: "CHUA_QUET" | "SACH" | ... (BoQuet). */
  trangThaiQuet: string;
}

/** URL ký tải xuống (URLTai). */
export interface URLTaiXuong {
  url: string;
  hetHanLuc: string;
}

/** Kết quả nhập Excel tài liệu (dry-run) — chung dạng KetQuaNhap. */
export interface KetQuaNhapTaiLieu {
  tongDong: number;
  hopLe: number;
  daGhi: number;
  dryRun: boolean;
  loi: { dong: number; cot: string; ly: string }[];
}

/** Bao gói kết quả lưới .../tra-cuu. */
export interface KetQuaLuoi<T> {
  rows: T[];
  tongSo: number;
}

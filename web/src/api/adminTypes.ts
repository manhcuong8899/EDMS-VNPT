// Kiểu DTO quản trị — khớp JSON backend thật (taikhoan/admin_handler.go, hethong/handler.go,
// tochuc/handler.go, phanquyen/handler.go). Chỉ các trường dùng ở UI đợt quản trị.

/** Kết quả lưới chung { rows, tongSo }. */
export interface KetQuaLuoi<T> {
  rows: T[];
  tongSo: number;
}

/** Dòng người dùng (nguoiDungDTO). */
export interface NguoiDungRow {
  id: number;
  tenDangNhap: string;
  hoTen: string;
  email: string | null;
  loaiTk: string;
  active: boolean;
  biKhoa: boolean;
  phaiDoiMk: boolean;
  ngonNgu: string;
}

/** DTO ghi người dùng (nguoiDungGhiDTO — chống Mass Assignment). */
export interface NguoiDungGhi {
  tenDangNhap: string;
  hoTen: string;
  email?: string | null;
  loaiTk: 'NOI_BO' | 'DOI_TAC';
  active?: boolean;
  ngonNgu?: string;
}

export interface NhomRow {
  id: number;
  ma: string;
  ten: string;
  active: boolean;
}

export interface VaiTroRow {
  id: number;
  ma: string;
  ten: string;
  heThong: boolean;
  batBuoc2yt: boolean;
  moTa: string | null;
  active: boolean;
}

/** Chi tiết vai trò (XemVaiTro) — gồm danh sách mã quyền đã gán. */
export interface VaiTroChiTiet extends VaiTroRow {
  quyen: string[];
}

/** Mục danh mục quyền (registry /api/quyen → rows). */
export interface QuyenRow {
  ma: string;
  phanHe: string;
  nhom: string;
  thaoTac: string;
  moTa: string;
  module: string;
}

export interface ThamSoRow {
  khoa: string;
  giaTri: string;
  moTa: string;
  nhom: string;
  kieu: string;
}

export interface DanhMucRow {
  id: number;
  loai: string;
  ma: string;
  ten: string;
  chaId: number | null;
  active: boolean;
  thuTu: number;
  thuocTinh: unknown;
}

export interface DanhMucGhi {
  loai: string;
  ma: string;
  ten: string;
  chaId?: number | null;
  active?: boolean;
  thuTu?: number;
  thuocTinh?: unknown;
}

/** Gán vai trò theo phạm vi (ganVaiTroGhiDTO). */
export interface GanVaiTroGhi {
  loaiChuThe: 'USER' | 'GROUP';
  nguoiDungId?: number | null;
  nhomId?: number | null;
  vaiTroId: number;
  scopeType: string; // SYSTEM | ORG | PROJECT | FOLDER | DOC
  scopeId?: number | null;
  keThua?: boolean;
  hieuLucTu?: string | null;
  hieuLucDen?: string | null;
}

/** Quyền hiệu lực của người dùng (QuyenHieuLuc). */
export interface QuyenHieuLuc {
  quyen: string[];
  phamVi: { vaiTro: string; scopeType: string; scopeId: number | null; keThua: boolean }[];
}

/** Nút cây tổ chức (nutDTO). */
export interface NutToChuc {
  id: number;
  ma: string;
  ten: string;
  loaiCapId: number;
  chaId: number | null;
  duongDan: string;
  laPhapNhan: boolean;
  active: boolean;
}

/** Kết quả nhập Excel tổ chức (KetQuaNhap). */
export interface KetQuaNhapToChuc {
  tongDong: number;
  hopLe: number;
  daGhi: number;
  dryRun: boolean;
  loi: { dong: number; cot: string; ly: string }[];
}

/** Kết quả kiểm toàn vẹn chuỗi băm (KiemToanVen). */
export interface KetQuaKiemToan {
  toanVen: boolean;
  soBanGhi: number;
  viTriLech: number;
  lyDo: string;
}

export interface TaoNguoiDungKetQua {
  nguoiDung: NguoiDungRow;
  matKhauTam_dev?: string;
}

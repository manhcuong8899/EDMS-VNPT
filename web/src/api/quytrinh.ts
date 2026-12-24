// Lớp gọi API module Quy trình (máy quy trình tự xây — ADR-014). Khớp quytrinh/module.go thật.
// - Cấu hình định nghĩa (IV): tạo định nghĩa + thêm bước + thêm chuyển tiếp + kích hoạt.
// - Trình / xử lý (II): trình bộ hồ sơ, việc của tôi (qua LuoiServer), mở + kết luận nhiệm vụ.
// - Uỷ quyền / điều phối (II.5).
// Mọi thao tác GHI qua api.* (tự gắn CSRF double-submit). Kiểm quyền THẬT luôn ở máy chủ.
import { api } from './client';
import { EP } from './endpoints';

// ----------------------- Kiểu dữ liệu -----------------------

/** Kiểu phân giải người thực hiện cho một bước (buoc_quy_trinh.kieu_phan_giai). */
export type KieuPhanGiai =
  | 'ROLE'
  | 'USER'
  | 'ORG_POSITION'
  | 'REL_TO_SUBMITTER'
  | 'PROJECT_ORG';

export type LoaiBuoc = 'CHECK' | 'APPROVE';
export type CheDoBuoc = 'ANY' | 'ALL';
export type KetQuaTuyen = 'PASS' | 'RETURN';
export type KetLuanNhiemVu = 'PASS' | 'PASS_NOTE' | 'RETURN';

/** DTO tạo định nghĩa quy trình (chỉ trường client được phép gửi). */
export interface TaoDinhNghiaInput {
  ma: string;
  ten: string;
  /** RETURNED_STEP (mặc định) | START. */
  trinhLaiTu?: 'RETURNED_STEP' | 'START';
}

/** DTO thêm một bước — khớp handler.ThemBuoc. Chỉ gửi trường tương ứng kiểu phân giải. */
export interface ThemBuocInput {
  thuTu: number;
  ten: string;
  loaiBuoc: LoaiBuoc;
  cheDo: CheDoBuoc;
  hanNgay: number;
  kieuPhanGiai: KieuPhanGiai;
  vaiTroDuAnId?: number | null;
  nguoiDungId?: number | null;
  chucDanhId?: number | null;
  donViId?: number | null;
  quyenMa?: string | null;
  nguoiDuPhongId?: number | null;
}

/** DTO thêm một tuyến chuyển tiếp — khớp handler.ThemChuyenTiep. */
export interface ThemChuyenTiepInput {
  /** null = từ điểm bắt đầu. */
  tuBuocId?: number | null;
  /** null = kết thúc (chờ phát hành). */
  denBuocId?: number | null;
  ketQua: KetQuaTuyen;
}

/** Hàng nhiệm vụ trả về từ POST /nhiem-vu/tra-cuu (repo.TraCuuNhiemVu). */
export interface NhiemVuRow {
  id: number;
  tenBuoc: string;
  trangThai: 'OPEN' | 'DONE' | 'CANCELLED';
  ketLuan: string | null;
  hanXuLy: string;
  nguoiXuLyId: number;
  boHoSo: { id: number; ma: string; ten: string; trangThai: string };
}

/** Chi tiết nhiệm vụ (GET /nhiem-vu/{id}) — handler.MoNhiemVu. */
export interface NhiemVuChiTiet {
  id: number;
  tenBuoc: string;
  trangThai: string;
  boHoSoId: number;
  theHienId: number;
  /** Loại bước (nay máy chủ trả) — quyết định nhãn hành động (kiểm tra/phê duyệt). */
  loaiBuoc?: LoaiBuoc;
  cheDo?: CheDoBuoc;
  buocThuTu?: number;
}

/** Đầu vào kết luận nhiệm vụ — khớp handler.KetLuan. */
export interface KetLuanInput {
  ketLuan: KetLuanNhiemVu;
  maKetQua?: string;
  ghiChu?: string;
}

/** Trạng thái một định nghĩa quy trình. */
export type TrangThaiDinhNghia = 'DRAFT' | 'ACTIVE' | 'RETIRED';

/** Hàng danh sách định nghĩa (POST /quy-trinh/tra-cuu). */
export interface DinhNghiaRow {
  id: number;
  ma: string;
  ten: string;
  phienBan: number;
  trangThai: TrangThaiDinhNghia;
  trinhLaiTu: 'RETURNED_STEP' | 'START';
  createdAt?: string;
}

/** Một bước trong chi tiết định nghĩa (GET /quy-trinh/{id}). */
export interface BuocChiTiet {
  id: number;
  thuTu: number;
  ten: string;
  loaiBuoc: LoaiBuoc;
  cheDo: CheDoBuoc;
  hanNgay: number;
  kieuPhanGiai: KieuPhanGiai;
  vaiTroDuAnId: number | null;
  nguoiDungId: number | null;
  chucDanhId: number | null;
  donViId: number | null;
  quyenMa: string | null;
  nguoiDuPhongId: number | null;
}

/** Một tuyến chuyển tiếp trong chi tiết định nghĩa. */
export interface ChuyenTiepChiTiet {
  id: number;
  tuBuocId: number | null;
  denBuocId: number | null;
  ketQua: KetQuaTuyen;
}

/** Chi tiết định nghĩa quy trình (GET /quy-trinh/{id}). */
export interface ChiTietDinhNghia {
  dinhNghia: DinhNghiaRow;
  buoc: BuocChiTiet[];
  chuyenTiep: ChuyenTiepChiTiet[];
}

/** Một nhiệm vụ trong tiến trình thể hiện (GET /bo-ho-so/{id}/the-hien). */
export interface TheHienNhiemVu {
  id: number;
  buocThuTu: number;
  tenBuoc: string;
  trangThai: 'OPEN' | 'DONE' | 'CANCELLED';
  nguoiXuLyId: number;
  ketLuan: string | null;
}

/** Một thể hiện (vòng trình) của bộ hồ sơ. */
export interface TheHienRow {
  id: number;
  quyTrinhId: number;
  vong: number;
  mucDich: string | null;
  trangThai: string;
  buocHienTai: number;
  nguoiTrinhId: number;
  nhiemVu: TheHienNhiemVu[];
}

// ----------------------- Cấu hình định nghĩa (IV) -----------------------

export const taoDinhNghia = (d: TaoDinhNghiaInput) =>
  api.post<{ id: number }>(EP.qtTaoDinhNghia, d);

/** Danh sách định nghĩa quy trình qua lưới (IV.1.01). */
export const traCuuDinhNghia = (body: unknown) =>
  api.post<{ rows: DinhNghiaRow[]; tongSo: number }>(EP.qtTraCuu, body);

/** Chi tiết định nghĩa + bước + chuyển tiếp (IV.1 — tải lại/sửa). */
export const chiTietDinhNghia = (id: number) => api.get<ChiTietDinhNghia>(EP.qtChiTiet(id));

export const themBuoc = (quyTrinhId: number, d: ThemBuocInput) =>
  api.post<{ id: number }>(EP.qtThemBuoc(quyTrinhId), d);

/** Sửa một bước (IV.2.02 — chỉ DRAFT; máy chủ chặn khi ACTIVE). */
export const suaBuoc = (quyTrinhId: number, buocId: number, d: ThemBuocInput) =>
  api.put<void>(EP.qtSuaBuoc(quyTrinhId, buocId), d);

/** Xoá một bước (IV.2.03 — chỉ DRAFT). */
export const xoaBuoc = (quyTrinhId: number, buocId: number) =>
  api.del<void>(EP.qtXoaBuoc(quyTrinhId, buocId));

export const themChuyenTiep = (quyTrinhId: number, d: ThemChuyenTiepInput) =>
  api.post<{ id: number }>(EP.qtThemChuyenTiep(quyTrinhId), d);

/** Xoá một tuyến chuyển tiếp (chỉ DRAFT). */
export const xoaChuyenTiep = (quyTrinhId: number, ctId: number) =>
  api.del<void>(EP.qtXoaChuyenTiep(quyTrinhId, ctId));

/** Tạo phiên bản mới (DRAFT) để sửa một quy trình đã kích hoạt (IV.1.03). */
export const nhanBanDinhNghia = (quyTrinhId: number) =>
  api.post<{ id: number }>(EP.qtPhienBanMoi(quyTrinhId));

export const kichHoat = (quyTrinhId: number) => api.post<void>(EP.qtKichHoat(quyTrinhId));

// ----------------------- Gán quy trình (IV.3) + theo dõi (II.2) -----------------------

/** Gán quy trình ACTIVE làm mặc định cho một dự án (IV.3). */
export const ganQuyTrinhDuAn = (duAnId: number, quyTrinhId: number) =>
  api.put<void>(EP.qtGanDuAn(duAnId), { quyTrinhId });

/** Gán quy trình ACTIVE cho một bộ hồ sơ (IV.3). */
export const ganQuyTrinhBo = (boHoSoId: number, quyTrinhId: number) =>
  api.put<void>(EP.qtGanBo(boHoSoId), { quyTrinhId });

/** Tiến trình các thể hiện của một bộ hồ sơ (II.2 — theo dõi ai đang xử lý). */
export const tienTrinhBo = (boHoSoId: number) =>
  api.get<{ rows: TheHienRow[] }>(EP.qtTheHienBo(boHoSoId));

// ----------------------- Trình / trình lại (II.1) -----------------------

export const trinhHoSo = (boHoSoId: number, d: { mucDich?: string; phienBanIds?: number[] }) =>
  api.post<{ theHienId: number }>(EP.qtTrinh(boHoSoId), d);

export const trinhLaiHoSo = (boHoSoId: number, d: { mucDich?: string; phienBanIds?: number[] }) =>
  api.post<{ theHienId: number }>(EP.qtTrinhLai(boHoSoId), d);

// ----------------------- Nhiệm vụ (II.2/II.3) -----------------------

export const moNhiemVu = (id: number) => api.get<NhiemVuChiTiet>(EP.qtMoNhiemVu(id));

export const ketLuanNhiemVu = (id: number, d: KetLuanInput) =>
  api.post<{ ketQua: string; theHienId: number }>(EP.qtKetLuan(id), d);

// ----------------------- Uỷ quyền / điều phối (II.5) -----------------------

export const taoUyQuyen = (d: { denNguoi: number; tuNgay: string; denNgay: string; lyDo?: string }) =>
  api.post<{ id: number }>(EP.qtTaoUyQuyen, d);

export const huyUyQuyen = (id: number) => api.del<void>(EP.qtHuyUyQuyen(id));

export const chuyenNguoiXuLy = (nhiemVuId: number, nguoiMoi: number) =>
  api.post<void>(EP.qtChuyenNguoi(nhiemVuId), { nguoiMoi });

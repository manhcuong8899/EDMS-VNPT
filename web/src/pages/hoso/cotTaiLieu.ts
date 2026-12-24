// Định nghĩa cột lưới TÀI LIỆU (I.6) — KHỚP whitelist cột + toán tử của backend
// (src/modules/hoso/internal/presentation/grids.go: LuoiTaiLieu). Tách phần ánh xạ loại lọc
// thành dữ liệu thuần để kiểm thử đơn vị "lưới tài liệu ánh xạ lọc cột đúng".
//
// Backend whitelist (LuoiTaiLieu.Cols):
//   ma          text  (contains/equals/startsWith)
//   ten         text  (contains/equals)  — bỏ dấu
//   loaiTaiLieu set   (in)               → cần danh mục options (chưa có endpoint → hiển thị)
//   boHoSoId    number(eq)
// → cột nào gửi toán tử ngoài whitelist sẽ bị máy chủ từ chối, nên chỉ bật lọc đúng loại.

export type LoaiLocCot = 'text' | 'number' | 'date' | 'set' | 'none';

export interface AnhXaCotTaiLieu {
  field: string;
  tieuDe: string;
  loaiLoc: LoaiLocCot;
}

/** Ánh xạ loại lọc theo cột — PHẢI khớp whitelist backend để không bị từ chối. */
export const COT_TAI_LIEU: AnhXaCotTaiLieu[] = [
  { field: 'ma', tieuDe: 'Mã tài liệu', loaiLoc: 'text' },
  { field: 'ten', tieuDe: 'Tên tài liệu', loaiLoc: 'text' },
  // loaiTaiLieu là 'set' ở backend nhưng cần danh mục options; chưa có endpoint danh mục loại
  // tài liệu cho FE → hiển thị, chưa bật lọc (tránh gửi toán tử không whitelist).
  { field: 'loaiTaiLieu', tieuDe: 'Loại tài liệu', loaiLoc: 'none' },
  { field: 'boHoSoId', tieuDe: 'Bộ hồ sơ', loaiLoc: 'number' },
  { field: 'phienBanHienTaiId', tieuDe: 'Phiên bản', loaiLoc: 'none' },
  { field: 'khoaBoi', tieuDe: 'Khoá sửa', loaiLoc: 'none' },
];

/** Tập field + loại lọc có thể lọc được ở máy chủ (phục vụ kiểm thử khớp whitelist). */
export const LOC_TAI_LIEU_HOP_LE: Record<string, LoaiLocCot> = {
  ma: 'text',
  ten: 'text',
  boHoSoId: 'number',
};

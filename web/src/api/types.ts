// Kiểu TS cho các DTO dùng ở đợt 1. Sinh THỦ CÔNG để khớp hợp đồng backend thật
// (src/modules/taikhoan/internal/presentation/dto.go + openapi.yaml). Khi OpenAPI ổn định
// có thể thay bằng openapi-typescript. Mọi tên trường bám đúng JSON của backend.

/** Trạng thái kết quả đăng nhập (domain.TrangThai*). */
export type TrangThaiDangNhap =
  | 'DA_DANG_NHAP'
  | 'CAN_OTP'
  | 'CAN_2YT'
  | 'GHI_DANH_2YT'
  | 'PHAI_DOI_MK';

/** Phương thức yếu tố thứ hai (domain.PT2YT*). */
export type PhuongThuc2YT = 'TOTP' | 'PASSKEY' | 'RECOVERY';

/** Người dùng (nguoiDungDTO). */
export interface NguoiDung {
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

/** Kết quả đăng nhập bước 1 / xác minh (ketQuaDangNhapDTO). */
export interface KetQuaDangNhap {
  trangThai: TrangThaiDangNhap;
  canOTP: boolean;
  can2yt: boolean;
  phuongThuc2yt?: PhuongThuc2YT[];
  ghiDanh2yt: boolean;
  thachThuc?: string;
  phaiDoiMk: boolean;
  nguoiDung?: NguoiDung | null;
}

/** Danh tính phiên hiện tại (GET /auth/phien-hien-tai → DanhTinhPhien). */
export interface DanhTinhPhien {
  nguoiDung: NguoiDung | null;
  csrfToken: string;
  /** Tập mã PERM.* hiệu lực (tóm tắt Lớp 1). Có thể vắng ở backend cũ. */
  quyen?: string[];
}

/** Bắt đầu ghi danh TOTP (POST /xac-thuc/2yt/ghi-danh). */
export interface GhiDanhTOTP {
  yeuToId: number;
  otpauthUri: string;
}

/** Xác nhận ghi danh TOTP (POST /xac-thuc/2yt/ghi-danh/xac-nhan). */
export interface XacNhanGhiDanh {
  maKhoiPhuc: string[];
}

/** Một yếu tố thứ hai đã ghi danh (GET /xac-thuc/2yt). */
export interface YeuTo2YT {
  id: number;
  loai: string;
  nhan: string | null;
  daKichHoat: boolean;
  ghiDanhLuc: string;
}

/** Mô tả một mục trong danh mục quyền (GET /api/quyen → MoTaQuyen). */
export interface MoTaQuyen {
  ma: string;
  phanHe?: string;
  nhom?: string;
  ten?: string;
  moTa?: string;
}

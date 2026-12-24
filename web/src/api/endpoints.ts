// Đường dẫn endpoint — khớp ĐÚNG backend thật (src/modules/*/.../module.go DangKyHTTP).
// LƯU Ý lệch so với openapi.yaml (server url /api/v1): backend hiện đăng ký auth ở GỐC
// (/auth, /xac-thuc) còn danh mục quyền ở /api/quyen. Giữ nguyên theo mã nguồn thật.
export const EP = {
  // Xác thực & phiên (taikhoan — không có tiền tố /api)
  dangNhap: '/auth/dang-nhap',
  otpYeuCau: '/auth/otp/yeu-cau',
  otpXacThuc: '/auth/otp/xac-thuc',
  xacMinh2yt: '/xac-thuc/2yt/xac-minh',
  ghiDanh2yt: '/xac-thuc/2yt/ghi-danh',
  ghiDanh2ytXacNhan: '/xac-thuc/2yt/ghi-danh/xac-nhan',
  lietKe2yt: '/xac-thuc/2yt',
  thuHoi2yt: (id: number) => `/xac-thuc/2yt/${id}`,
  dangXuat: '/auth/dang-xuat',
  phienHienTai: '/auth/phien-hien-tai',
  doiMatKhau: '/auth/doi-mat-khau',
  quenMatKhau: '/auth/quen-mat-khau',

  // Danh mục quyền (phanquyen — có tiền tố /api)
  danhMucQuyen: '/api/quyen',

  // --- Quản trị tài khoản (VII.1) — taikhoan/module.go (gốc, không tiền tố /api) ---
  ndTraCuu: '/nguoi-dung/tra-cuu',
  ndXuat: '/nguoi-dung/xuat',
  ndTao: '/nguoi-dung',
  ndXem: (id: number) => `/nguoi-dung/${id}`,
  ndCapNhat: (id: number) => `/nguoi-dung/${id}`,
  ndKhoaMo: (id: number) => `/nguoi-dung/${id}/khoa-mo`,
  ndDatLaiMatKhau: (id: number) => `/nguoi-dung/${id}/dat-lai-mat-khau`,
  ndDongPhien: (id: number) => `/nguoi-dung/${id}/dong-phien`,
  ndQuyenHieuLuc: (id: number) => `/nguoi-dung/${id}/quyen-hieu-luc`,

  // Nhóm người dùng (VII.2)
  nhomTraCuu: '/nhom/tra-cuu',
  nhomTao: '/nhom',
  nhomSua: (id: number) => `/nhom/${id}`,
  nhomXoa: (id: number) => `/nhom/${id}`,
  nhomThemThanhVien: (id: number) => `/nhom/${id}/thanh-vien`,
  nhomGoThanhVien: (id: number) => `/nhom/${id}/thanh-vien`,

  // --- Quản trị hệ thống (VII.3/4/5, VI.8) — hethong/module.go (gốc) ---
  vaiTroTraCuu: '/vai-tro/tra-cuu',
  vaiTroTao: '/vai-tro',
  vaiTroXem: (id: number) => `/vai-tro/${id}`,
  vaiTroSua: (id: number) => `/vai-tro/${id}`,
  vaiTroXoa: (id: number) => `/vai-tro/${id}`,
  vaiTroDatQuyen: (id: number) => `/vai-tro/${id}/quyen`,

  ganVaiTro: '/gan-vai-tro',
  thuVaiTro: (id: number) => `/gan-vai-tro/${id}`,

  thamSoTraCuu: '/tham-so/tra-cuu',
  thamSoCapNhat: (khoa: string) => `/tham-so/${encodeURIComponent(khoa)}`,

  danhMucTraCuu: '/danh-muc/tra-cuu',
  danhMucTao: '/danh-muc',
  danhMucSua: (id: number) => `/danh-muc/${id}`,
  danhMucXoa: (id: number) => `/danh-muc/${id}`,

  nhatKyThaoTac: '/nhat-ky/thao-tac/tra-cuu',
  nhatKyTruyCap: '/nhat-ky/truy-cap/tra-cuu',
  kiemToanVen: '/nhat-ky/kiem-toan-ven',

  // --- Cơ cấu tổ chức (VI.14) — tochuc/module.go (có tiền tố /api) ---
  toChucCay: '/api/to-chuc/cay',
  toChucXuat: '/api/to-chuc/xuat',
  toChucMau: '/api/to-chuc/mau',
  toChucNhap: '/api/to-chuc/nhap',
} as const;

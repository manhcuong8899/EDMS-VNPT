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
} as const;

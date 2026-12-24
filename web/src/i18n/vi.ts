// Chuỗi hiển thị tiếng Việt (vi-VN). Tập trung để dễ dịch/đối soát. Đợt 1 mặc định vi-VN;
// en-US bổ sung ở slice sau (AntD có sẵn gói en_US).
export const vi = {
  tenHeThong: 'EDMS',
  tenDayDu: 'Hệ thống quản lý tài liệu',

  // Đăng nhập
  dangNhap: 'Đăng nhập',
  tenDangNhap: 'Tên đăng nhập',
  matKhau: 'Mật khẩu',
  nhapTenDangNhap: 'Nhập tên đăng nhập',
  nhapMatKhau: 'Nhập mật khẩu',
  quenMatKhau: 'Quên mật khẩu?',
  tiepTuc: 'Tiếp tục',
  dangXuat: 'Đăng xuất',

  // 2FA
  xacThucHaiYeuTo: 'Xác thực hai yếu tố',
  nhapMaTOTP: 'Nhập mã 6 số từ ứng dụng xác thực',
  maXacThuc: 'Mã xác thực',
  maKhoiPhuc: 'Mã khôi phục',
  dungMaKhoiPhuc: 'Dùng mã khôi phục',
  dungUngDung: 'Dùng ứng dụng xác thực',
  ghiDanhTOTP: 'Thiết lập xác thực hai yếu tố',
  ghiDanhHuongDan:
    'Quét mã QR bằng ứng dụng xác thực (Google Authenticator, Microsoft Authenticator…) rồi nhập mã để xác minh.',
  khoaBiMat: 'Khoá bí mật',
  xacMinh: 'Xác minh',
  luuMaKhoiPhuc: 'Lưu các mã khôi phục sau. Mỗi mã dùng một lần khi mất thiết bị xác thực.',
  daHieu: 'Tôi đã lưu, tiếp tục',

  // OTP
  xacThucOTP: 'Xác thực OTP',
  otpHuongDan: 'Mã OTP đã được gửi tới email đăng ký. Nhập mã để tiếp tục.',
  guiLaiOTP: 'Gửi lại mã',

  // Đổi mật khẩu
  doiMatKhau: 'Đổi mật khẩu',
  doiMatKhauLanDau: 'Bạn cần đổi mật khẩu trước khi tiếp tục.',
  matKhauCu: 'Mật khẩu hiện tại',
  matKhauMoi: 'Mật khẩu mới',
  nhapLaiMatKhauMoi: 'Nhập lại mật khẩu mới',
  khongKhopMatKhau: 'Mật khẩu nhập lại không khớp.',

  // Bố cục / điều hướng
  trangLamViec: 'Trang làm việc',
  thongBao: 'Thông báo',
  taiKhoan: 'Tài khoản',
  thongTinCaNhan: 'Thông tin cá nhân',
  menuChinh: 'Menu chính',

  // Thông báo chung
  thanhCong: 'Thành công',
  loi: 'Lỗi',
  thuLai: 'Thử lại',
  dangXuLy: 'Đang xử lý…',
  chuaCoQuyen: 'Bạn không đủ quyền truy cập mục này.',
  khongTimThayTrang: 'Không tìm thấy trang.',
  vePTrangChu: 'Về trang chủ',
  offlineTitle: 'Mất kết nối mạng',
  offlineMoTa: 'Không có kết nối tới máy chủ. Vui lòng kiểm tra mạng và thử lại.',
  banMoi: 'Đã có phiên bản mới',
  capNhatNgay: 'Cập nhật ngay',
} as const;

export type ChuoiVi = typeof vi;

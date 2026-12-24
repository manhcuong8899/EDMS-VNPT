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
  // CRUD trực tiếp trên cây (VI.14.02/03/04 + TOGGLE_ACTIVE).
  toChucTao: '/api/to-chuc',
  toChucSua: (id: number) => `/api/to-chuc/${id}`,
  toChucDiChuyen: (id: number) => `/api/to-chuc/${id}/di-chuyen`,
  toChucNgung: (id: number) => `/api/to-chuc/${id}/ngung`,

  // --- Hồ sơ / Dự án / Tài liệu (I.*) — hoso/module.go (gốc, không tiền tố /api) ---
  // Dự án (I.1).
  daTraCuu: '/du-an/tra-cuu',
  daXuat: '/du-an/xuat',
  daTao: '/du-an',
  daXem: (id: number) => `/du-an/${id}`,
  daCapNhat: (id: number) => `/du-an/${id}`,
  daTrangThai: (id: number) => `/du-an/${id}/trang-thai`,
  daCayThuMuc: (id: number) => `/du-an/${id}/cay-thu-muc`,

  // Thư mục (I.3/I.4).
  thuMucTao: '/thu-muc',
  thuMucSua: (id: number) => `/thu-muc/${id}`,
  thuMucXoa: (id: number) => `/thu-muc/${id}`,
  thuMucKeThua: (id: number) => `/thu-muc/${id}/ke-thua-quyen`,

  // Bộ hồ sơ (I.5).
  bhsTraCuu: '/bo-ho-so/tra-cuu',
  bhsXuat: '/bo-ho-so/xuat',
  bhsTao: '/bo-ho-so',
  bhsXem: (id: number) => `/bo-ho-so/${id}`,
  bhsCapNhat: (id: number) => `/bo-ho-so/${id}`,
  bhsXoa: (id: number) => `/bo-ho-so/${id}`,

  // Tài liệu (I.6/I.7).
  tlTraCuu: '/tai-lieu/tra-cuu',
  tlXuat: '/tai-lieu/xuat',
  tlMau: '/tai-lieu/mau',
  tlNhap: '/tai-lieu/nhap',
  tlTao: '/tai-lieu',
  tlXem: (id: number) => `/tai-lieu/${id}`,
  tlCapNhat: (id: number) => `/tai-lieu/${id}`,
  tlXoa: (id: number) => `/tai-lieu/${id}`,
  tlPhienBan: (id: number) => `/tai-lieu/${id}/phien-ban`,
  tlKhoa: (id: number) => `/tai-lieu/${id}/khoa`,
  tlURLTai: (id: number) => `/tai-lieu/${id}/url-tai`,
  tlTaiXuong: (id: number) => `/tai-lieu/${id}/tai-xuong`,

  // --- Tệp: tải lên theo phần (tep/module.go, gốc) ---
  tepBatDau: '/tai-len',
  tepGuiPhan: (phienId: string, so: number) => `/tai-len/${phienId}/phan/${so}`,
  tepHoanTat: (phienId: string) => `/tai-len/${phienId}/hoan-tat`,

  // --- Bình luận & ý kiến (II.4/II.6) — binhluan/module.go (gốc) ---
  blThem: (taiLieuId: number) => `/tai-lieu/${taiLieuId}/binh-luan`,
  blDanhSach: (taiLieuId: number) => `/tai-lieu/${taiLieuId}/binh-luan`,
  blStream: (taiLieuId: number) => `/tai-lieu/${taiLieuId}/binh-luan/stream`,
  blSua: (id: number) => `/binh-luan/${id}`,
  blXoa: (id: number) => `/binh-luan/${id}`,
  blDongMo: (id: number) => `/binh-luan/${id}/dong-mo`,
  ykThem: (boHoSoId: number) => `/bo-ho-so/${boHoSoId}/y-kien`,
  ykDongMo: (id: number) => `/y-kien/${id}/dong-mo`,

  // --- Quy trình (II.* trình/xử lý + IV.* cấu hình) — quytrinh/module.go (gốc) ---
  // Cấu hình định nghĩa (IV).
  qtTaoDinhNghia: '/quy-trinh',
  qtTraCuu: '/quy-trinh/tra-cuu',
  qtChiTiet: (id: number) => `/quy-trinh/${id}`,
  qtThemBuoc: (id: number) => `/quy-trinh/${id}/buoc`,
  qtSuaBuoc: (id: number, buocId: number) => `/quy-trinh/${id}/buoc/${buocId}`,
  qtXoaBuoc: (id: number, buocId: number) => `/quy-trinh/${id}/buoc/${buocId}`,
  qtThemChuyenTiep: (id: number) => `/quy-trinh/${id}/chuyen-tiep`,
  qtXoaChuyenTiep: (id: number, ctId: number) => `/quy-trinh/${id}/chuyen-tiep/${ctId}`,
  qtPhienBanMoi: (id: number) => `/quy-trinh/${id}/phien-ban-moi`,
  qtKichHoat: (id: number) => `/quy-trinh/${id}/kich-hoat`,
  // Gán quy trình cho dự án / bộ hồ sơ (IV.3) + theo dõi tiến trình (II.2).
  qtGanDuAn: (id: number) => `/du-an/${id}/quy-trinh`,
  qtGanBo: (id: number) => `/bo-ho-so/${id}/quy-trinh`,
  qtTheHienBo: (id: number) => `/bo-ho-so/${id}/the-hien`,
  // Trình / trình lại (II.1).
  qtTrinh: (boHoSoId: number) => `/bo-ho-so/${boHoSoId}/trinh`,
  qtTrinhLai: (boHoSoId: number) => `/bo-ho-so/${boHoSoId}/trinh-lai`,
  // Việc của tôi + nhiệm vụ (II.2/II.3).
  qtNhiemVuTraCuu: '/nhiem-vu/tra-cuu',
  qtMoNhiemVu: (id: number) => `/nhiem-vu/${id}`,
  qtKetLuan: (id: number) => `/nhiem-vu/${id}/ket-luan`,
  // Uỷ quyền / điều phối (II.5).
  qtTaoUyQuyen: '/uy-quyen',
  qtHuyUyQuyen: (id: number) => `/uy-quyen/${id}`,
  qtChuyenNguoi: (id: number) => `/nhiem-vu/${id}/chuyen-nguoi`,

  // --- Phát hành (III.*) — phathanh/module.go (gốc) ---
  phKiemDieuKien: (boHoSoId: number) => `/bo-ho-so/${boHoSoId}/kiem-dieu-kien-phat-hanh`,
  phPhatHanh: (boHoSoId: number) => `/bo-ho-so/${boHoSoId}/phat-hanh`,
  phHenPhatHanh: (boHoSoId: number) => `/bo-ho-so/${boHoSoId}/hen-phat-hanh`,
  phHuyHen: (id: number) => `/phat-hanh/${id}/huy-hen`,
  phHuyHieuLuc: (id: number) => `/phat-hanh/${id}/huy-hieu-luc`,
  phXacNhan: (id: number) => `/phat-hanh/${id}/xac-nhan`,
  phXacNhanNhan: (id: number) => `/phat-hanh/${id}/xac-nhan-nhan`,
  phTraCuu: '/phat-hanh/tra-cuu',
  phChoToiTraCuu: '/phat-hanh/cho-toi/tra-cuu',
  phXuat: '/phat-hanh/xuat',

  // --- Thông báo (X.1.07) — thongbao/module.go (gốc) ---
  tbDanhSach: '/thong-bao',
  tbDanhDauDoc: (id: number) => `/thong-bao/${id}/doc`,
  tbDanhDauDocHet: '/thong-bao/doc-het',
  tbStream: '/thong-bao/stream',
} as const;

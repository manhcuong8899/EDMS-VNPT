// Định tuyến ứng dụng. Route công khai: /login. Mọi route khác được bảo vệ (ProtectedRoute).
// Màn hình quản trị TÁCH MÃ THEO TUYẾN (React.lazy) để giảm kích thước chunk ban đầu.
import { Suspense, lazy } from 'react';
import { BrowserRouter, Routes, Route, Navigate } from 'react-router-dom';
import { AuthProvider } from './auth/AuthContext';
import { ProtectedRoute } from './auth/ProtectedRoute';
import { AppShell } from './layout/AppShell';
import { LoginPage } from './pages/LoginPage';
import { DashboardPage } from './pages/DashboardPage';
import { ChangePasswordPage } from './pages/ChangePasswordPage';
import { PlaceholderPage } from './pages/PlaceholderPage';
import { NotFoundPage } from './pages/NotFoundPage';
import { Spin } from './components/ui';

const NguoiDungPage = lazy(() =>
  import('./pages/admin/NguoiDungPage').then((m) => ({ default: m.NguoiDungPage })),
);
const NhomPage = lazy(() => import('./pages/admin/NhomPage').then((m) => ({ default: m.NhomPage })));
const VaiTroPage = lazy(() =>
  import('./pages/admin/VaiTroPage').then((m) => ({ default: m.VaiTroPage })),
);
const ToChucPage = lazy(() =>
  import('./pages/admin/ToChucPage').then((m) => ({ default: m.ToChucPage })),
);
const DanhMucPage = lazy(() =>
  import('./pages/admin/DanhMucPage').then((m) => ({ default: m.DanhMucPage })),
);
const ThamSoPage = lazy(() =>
  import('./pages/admin/ThamSoPage').then((m) => ({ default: m.ThamSoPage })),
);
const NhatKyPage = lazy(() =>
  import('./pages/admin/NhatKyPage').then((m) => ({ default: m.NhatKyPage })),
);

// Hồ sơ / Dự án / Tài liệu — TÁCH MÃ THEO TUYẾN (AG Grid + pdf.js vào chunk riêng).
const DuAnPage = lazy(() => import('./pages/hoso/DuAnPage').then((m) => ({ default: m.DuAnPage })));
const DuAnChiTietPage = lazy(() =>
  import('./pages/hoso/DuAnChiTietPage').then((m) => ({ default: m.DuAnChiTietPage })),
);
const BoHoSoPage = lazy(() =>
  import('./pages/hoso/BoHoSoPage').then((m) => ({ default: m.BoHoSoPage })),
);
const TaiLieuPage = lazy(() =>
  import('./pages/hoso/TaiLieuPage').then((m) => ({ default: m.TaiLieuPage })),
);
const TaiLieuChiTietPage = lazy(() =>
  import('./pages/hoso/TaiLieuChiTietPage').then((m) => ({ default: m.TaiLieuChiTietPage })),
);

// Quy trình (nhiệm vụ / trình / cấu hình luồng) + Phát hành + Thông báo — TÁCH MÃ THEO TUYẾN.
const NhiemVuPage = lazy(() =>
  import('./pages/quytrinh/NhiemVuPage').then((m) => ({ default: m.NhiemVuPage })),
);
const TrinhHoSoPage = lazy(() =>
  import('./pages/quytrinh/TrinhHoSoPage').then((m) => ({ default: m.TrinhHoSoPage })),
);
const CauHinhLuongPage = lazy(() =>
  import('./pages/quytrinh/CauHinhLuongPage').then((m) => ({ default: m.CauHinhLuongPage })),
);
const PhatHanhPage = lazy(() =>
  import('./pages/phathanh/PhatHanhPage').then((m) => ({ default: m.PhatHanhPage })),
);
const ThongBaoPage = lazy(() =>
  import('./pages/thongbao/ThongBaoPage').then((m) => ({ default: m.ThongBaoPage })),
);

function KhiTai() {
  return (
    <div style={{ display: 'flex', justifyContent: 'center', padding: 48 }}>
      <Spin size="large" aria-label="Đang tải" />
    </div>
  );
}

export default function App() {
  return (
    <BrowserRouter>
      <AuthProvider>
        <a href="#noi-dung" className="bo-qua-den-noi-dung">
          Bỏ qua tới nội dung chính
        </a>
        <Routes>
          <Route path="/login" element={<LoginPage />} />
          {/* Đổi mật khẩu đứng riêng (dùng cho cả luồng buộc đổi lần đầu) */}
          <Route element={<ProtectedRoute />}>
            <Route path="/doi-mat-khau" element={<ChangePasswordPage />} />
          </Route>
          <Route element={<ProtectedRoute />}>
            <Route element={<AppShell />}>
              <Route index element={<DashboardPage />} />
              <Route
                path="/viec-cua-toi"
                element={
                  <Suspense fallback={<KhiTai />}>
                    <NhiemVuPage />
                  </Suspense>
                }
              />
              <Route
                path="/thong-bao"
                element={
                  <Suspense fallback={<KhiTai />}>
                    <ThongBaoPage />
                  </Suspense>
                }
              />
              <Route path="/ca-nhan" element={<PlaceholderPage ten="Thông tin cá nhân" />} />
              <Route
                path="/ho-so/du-an"
                element={
                  <Suspense fallback={<KhiTai />}>
                    <DuAnPage />
                  </Suspense>
                }
              />
              <Route
                path="/ho-so/du-an/:id"
                element={
                  <Suspense fallback={<KhiTai />}>
                    <DuAnChiTietPage />
                  </Suspense>
                }
              />
              <Route
                path="/ho-so/tai-lieu"
                element={
                  <Suspense fallback={<KhiTai />}>
                    <TaiLieuPage />
                  </Suspense>
                }
              />
              <Route
                path="/ho-so/tai-lieu/:id"
                element={
                  <Suspense fallback={<KhiTai />}>
                    <TaiLieuChiTietPage />
                  </Suspense>
                }
              />
              <Route
                path="/ho-so/bo-ho-so"
                element={
                  <Suspense fallback={<KhiTai />}>
                    <BoHoSoPage />
                  </Suspense>
                }
              />
              <Route
                path="/quy-trinh/trinh"
                element={
                  <Suspense fallback={<KhiTai />}>
                    <TrinhHoSoPage />
                  </Suspense>
                }
              />
              <Route
                path="/quy-trinh/cau-hinh"
                element={
                  <Suspense fallback={<KhiTai />}>
                    <CauHinhLuongPage />
                  </Suspense>
                }
              />
              <Route
                path="/quy-trinh/phat-hanh"
                element={
                  <Suspense fallback={<KhiTai />}>
                    <PhatHanhPage />
                  </Suspense>
                }
              />
              <Route
                path="/quan-tri/nguoi-dung"
                element={
                  <Suspense fallback={<KhiTai />}>
                    <NguoiDungPage />
                  </Suspense>
                }
              />
              <Route
                path="/quan-tri/nhom"
                element={
                  <Suspense fallback={<KhiTai />}>
                    <NhomPage />
                  </Suspense>
                }
              />
              <Route
                path="/quan-tri/vai-tro"
                element={
                  <Suspense fallback={<KhiTai />}>
                    <VaiTroPage />
                  </Suspense>
                }
              />
              <Route
                path="/quan-tri/to-chuc"
                element={
                  <Suspense fallback={<KhiTai />}>
                    <ToChucPage />
                  </Suspense>
                }
              />
              <Route
                path="/quan-tri/danh-muc"
                element={
                  <Suspense fallback={<KhiTai />}>
                    <DanhMucPage />
                  </Suspense>
                }
              />
              <Route
                path="/quan-tri/nhat-ky"
                element={
                  <Suspense fallback={<KhiTai />}>
                    <NhatKyPage />
                  </Suspense>
                }
              />
              <Route
                path="/quan-tri/tham-so"
                element={
                  <Suspense fallback={<KhiTai />}>
                    <ThamSoPage />
                  </Suspense>
                }
              />
              <Route path="*" element={<NotFoundPage />} />
            </Route>
          </Route>
          <Route path="*" element={<Navigate to="/" replace />} />
        </Routes>
      </AuthProvider>
    </BrowserRouter>
  );
}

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
              <Route path="/viec-cua-toi" element={<PlaceholderPage ten="Việc của tôi" />} />
              <Route path="/thong-bao" element={<PlaceholderPage ten="Thông báo" />} />
              <Route path="/ca-nhan" element={<PlaceholderPage ten="Thông tin cá nhân" />} />
              <Route path="/ho-so/du-an" element={<PlaceholderPage ten="Dự án" />} />
              <Route path="/ho-so/tai-lieu" element={<PlaceholderPage ten="Tài liệu" />} />
              <Route path="/ho-so/bo-ho-so" element={<PlaceholderPage ten="Bộ hồ sơ" />} />
              <Route path="/quy-trinh/trinh-duyet" element={<PlaceholderPage ten="Trình & duyệt" />} />
              <Route path="/quy-trinh/phat-hanh" element={<PlaceholderPage ten="Phát hành" />} />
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

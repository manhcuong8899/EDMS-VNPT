// Định tuyến ứng dụng. Route công khai: /login. Mọi route khác được bảo vệ (ProtectedRoute).
import { BrowserRouter, Routes, Route, Navigate } from 'react-router-dom';
import { AuthProvider } from './auth/AuthContext';
import { ProtectedRoute } from './auth/ProtectedRoute';
import { AppShell } from './layout/AppShell';
import { LoginPage } from './pages/LoginPage';
import { DashboardPage } from './pages/DashboardPage';
import { ChangePasswordPage } from './pages/ChangePasswordPage';
import { PlaceholderPage } from './pages/PlaceholderPage';
import { NotFoundPage } from './pages/NotFoundPage';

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
              <Route path="/quan-tri/nguoi-dung" element={<PlaceholderPage ten="Người dùng" />} />
              <Route path="/quan-tri/nhom" element={<PlaceholderPage ten="Nhóm người dùng" />} />
              <Route path="/quan-tri/vai-tro" element={<PlaceholderPage ten="Vai trò & quyền" />} />
              <Route path="/quan-tri/to-chuc" element={<PlaceholderPage ten="Cơ cấu tổ chức" />} />
              <Route path="/quan-tri/nhat-ky" element={<PlaceholderPage ten="Nhật ký" />} />
              <Route path="/quan-tri/tham-so" element={<PlaceholderPage ten="Tham số hệ thống" />} />
              <Route path="*" element={<NotFoundPage />} />
            </Route>
          </Route>
          <Route path="*" element={<Navigate to="/" replace />} />
        </Routes>
      </AuthProvider>
    </BrowserRouter>
  );
}

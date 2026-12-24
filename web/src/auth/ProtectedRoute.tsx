// Route được bảo vệ: chưa đăng nhập → /login (giữ lại đích để quay lại).
// Buộc đổi mật khẩu lần đầu (phaiDoiMk) → /doi-mat-khau.
import { Navigate, Outlet, useLocation } from 'react-router-dom';
import { Spin } from 'antd';
import { useAuth } from './AuthContext';

export function ProtectedRoute() {
  const { dangTai, daDangNhap, nguoiDung } = useAuth();
  const loc = useLocation();

  if (dangTai) {
    return (
      <div
        role="status"
        aria-live="polite"
        style={{ display: 'grid', placeItems: 'center', minHeight: '100vh' }}
      >
        <Spin size="large" tip="Đang tải phiên…">
          <div style={{ padding: 32 }} />
        </Spin>
      </div>
    );
  }

  if (!daDangNhap) {
    return <Navigate to="/login" replace state={{ tu: loc.pathname }} />;
  }

  // Buộc đổi mật khẩu lần đầu (tài khoản quantri): chặn mọi trang khác.
  if (nguoiDung?.phaiDoiMk && loc.pathname !== '/doi-mat-khau') {
    return <Navigate to="/doi-mat-khau" replace />;
  }

  return <Outlet />;
}

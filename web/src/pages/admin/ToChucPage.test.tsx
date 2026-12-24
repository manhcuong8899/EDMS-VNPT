// Kiểm thử thành phần: cây tổ chức render + thao tác (mở nhập Excel) + xử lý lỗi 403.
import { describe, it, expect, vi, beforeEach, afterEach } from 'vitest';
import { render, screen, cleanup } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { ConfigProvider, App as AntApp } from 'antd';
import type { ReactNode } from 'react';
import { ApiError } from '../../api/client';

// Giả lập quyền: có đủ quyền xem/nhập/xuất.
vi.mock('../../auth/AuthContext', () => ({
  useAuth: () => ({ co: () => true }),
}));

// Giả lập lớp API quản trị.
const cayToChuc = vi.fn();
const nhapToChuc = vi.fn();
vi.mock('../../api/admin', () => ({
  cayToChuc: (...a: unknown[]) => cayToChuc(...a),
  nhapToChuc: (...a: unknown[]) => nhapToChuc(...a),
}));

import { ToChucPage } from './ToChucPage';

function Wrap({ children }: { children: ReactNode }) {
  return (
    <ConfigProvider>
      <AntApp>{children}</AntApp>
    </ConfigProvider>
  );
}

beforeEach(() => {
  Object.defineProperty(window, 'matchMedia', {
    writable: true,
    value: () => ({ matches: false, addEventListener: () => {}, removeEventListener: () => {} }),
  });
});
afterEach(() => {
  cleanup();
  vi.clearAllMocks();
});

describe('ToChucPage — cây tổ chức render + thao tác', () => {
  it('render các nút đơn vị từ cây trả về', async () => {
    cayToChuc.mockResolvedValue({
      rows: [
        { id: 1, ma: 'TCT', ten: 'Tổng công ty', loaiCapId: 1, chaId: null, duongDan: '', laPhapNhan: true, active: true },
        { id: 2, ma: 'CN1', ten: 'Chi nhánh 1', loaiCapId: 2, chaId: 1, duongDan: '', laPhapNhan: false, active: true },
      ],
      tongSo: 2,
    });
    render(<ToChucPage />, { wrapper: Wrap });
    expect(await screen.findByText('Tổng công ty')).toBeInTheDocument();
    expect(screen.getByText('Chi nhánh 1')).toBeInTheDocument();
  });

  it('bấm "Nhập Excel" mở hộp thoại nhập', async () => {
    cayToChuc.mockResolvedValue({ rows: [], tongSo: 0 });
    render(<ToChucPage />, { wrapper: Wrap });
    await screen.findByText(/Chưa có đơn vị/);
    await userEvent.click(screen.getByRole('button', { name: /Nhập Excel/ }));
    expect(await screen.findByText('Nhập cơ cấu tổ chức từ Excel')).toBeInTheDocument();
  });

  it('lỗi 403 khi tải cây → hiện thông báo không đủ quyền', async () => {
    cayToChuc.mockRejectedValue(
      new ApiError({ status: 403, maLoi: 'PDP_DENY', detail: 'Bạn không đủ quyền thực hiện thao tác này.' }),
    );
    render(<ToChucPage />, { wrapper: Wrap });
    expect(await screen.findByText(/không đủ quyền/i)).toBeInTheDocument();
  });
});

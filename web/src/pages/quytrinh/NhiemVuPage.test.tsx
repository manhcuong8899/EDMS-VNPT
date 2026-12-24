// Kiểm thử thành phần: mở nhiệm vụ → hành động bước HIỂN THỊ theo quyền (ẩn khi thiếu).
// Dùng biến thể di động của LuoiServer (CardList) để tránh render AG Grid trong jsdom.
import { describe, it, expect, vi, beforeEach, afterEach } from 'vitest';
import { render, screen, cleanup, waitFor } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { ConfigProvider, App as AntApp } from 'antd';
import type { ReactNode } from 'react';

// Giả lập quyền: điều khiển theo từng test.
let coQuyenTest: (q: string) => boolean = () => true;
vi.mock('../../auth/AuthContext', () => ({
  useAuth: () => ({ co: (ds?: string[]) => (ds ? ds.some((q) => coQuyenTest(q)) : true) }),
}));

// Giả lập lớp API quy trình (chỉ các hàm — kiểu là type-only nên không cần).
const moNhiemVu = vi.fn();
const ketLuanNhiemVu = vi.fn();
const taoUyQuyen = vi.fn();
vi.mock('../../api/quytrinh', () => ({
  moNhiemVu: (...a: unknown[]) => moNhiemVu(...a),
  ketLuanNhiemVu: (...a: unknown[]) => ketLuanNhiemVu(...a),
  taoUyQuyen: (...a: unknown[]) => taoUyQuyen(...a),
}));

import { NhiemVuPage } from './NhiemVuPage';

function Wrap({ children }: { children: ReactNode }) {
  return (
    <ConfigProvider>
      <AntApp>{children}</AntApp>
    </ConfigProvider>
  );
}

const ROW = {
  id: 7,
  tenBuoc: 'Kiểm tra thiết kế',
  trangThai: 'OPEN',
  ketLuan: null,
  hanXuLy: '2026-12-31',
  nguoiXuLyId: 2,
  boHoSo: { id: 3, ma: 'BHS-001', ten: 'Bộ hồ sơ A', trangThai: 'IN_REVIEW' },
};

function stubFetchLuoi() {
  vi.stubGlobal(
    'fetch',
    vi.fn(async () =>
      ({
        ok: true,
        status: 200,
        headers: { get: () => 'application/json' },
        json: async () => ({ rows: [ROW], tongSo: 1 }),
      }) as unknown as Response,
    ),
  );
}

beforeEach(() => {
  coQuyenTest = () => true;
  // Ép biến thể di động (CardList) để không dùng AG Grid.
  Object.defineProperty(window, 'matchMedia', {
    writable: true,
    value: () => ({ matches: true, addEventListener: () => {}, removeEventListener: () => {} }),
  });
  moNhiemVu.mockResolvedValue({ id: 7, tenBuoc: 'Kiểm tra thiết kế', trangThai: 'OPEN', boHoSoId: 3, theHienId: 1 });
});
afterEach(() => {
  cleanup();
  vi.clearAllMocks();
  vi.unstubAllGlobals();
});

describe('NhiemVuPage — mở nhiệm vụ + hành động theo quyền', () => {
  it('đủ quyền → hiện cả 3 hành động (Phê duyệt / Đạt kèm ý kiến / Trả lại)', async () => {
    const user = userEvent.setup({ delay: null, pointerEventsCheck: 0 });
    stubFetchLuoi();
    render(<NhiemVuPage />, { wrapper: Wrap });
    const card = await screen.findByText('Kiểm tra thiết kế');
    await user.click(card);
    await waitFor(() => expect(moNhiemVu).toHaveBeenCalledWith(7));
    expect(await screen.findByRole('button', { name: 'Phê duyệt' })).toBeInTheDocument();
    expect(screen.getByRole('button', { name: 'Đạt kèm ý kiến' })).toBeInTheDocument();
    expect(screen.getByRole('button', { name: 'Trả lại' })).toBeInTheDocument();
  }, 20000);

  it('thiếu quyền RETURN → ẩn nút Trả lại', async () => {
    const user = userEvent.setup({ delay: null, pointerEventsCheck: 0 });
    coQuyenTest = (q: string) => q !== 'PERM.II.3.RETURN';
    stubFetchLuoi();
    render(<NhiemVuPage />, { wrapper: Wrap });
    const card = await screen.findByText('Kiểm tra thiết kế');
    await user.click(card);
    await waitFor(() => expect(moNhiemVu).toHaveBeenCalledWith(7));
    expect(await screen.findByRole('button', { name: 'Phê duyệt' })).toBeInTheDocument();
    expect(screen.queryByRole('button', { name: 'Trả lại' })).not.toBeInTheDocument();
  }, 20000);
});

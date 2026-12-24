// Kiểm thử thành phần: khung bình luận ẩn/hiện nút theo quyền (máy chủ vẫn chặn thật).
import { describe, it, expect, vi, beforeEach, afterEach } from 'vitest';
import { render, screen, cleanup, waitFor } from '@testing-library/react';
import { ConfigProvider, App as AntApp } from 'antd';
import type { ReactNode } from 'react';

// Quyền cấu hình được giữa các test.
let QUYEN = new Set<string>();
vi.mock('../../auth/AuthContext', () => ({
  useAuth: () => ({
    co: (yc?: string[]) => !yc || yc.length === 0 || yc.some((q) => QUYEN.has(q)),
    nguoiDung: { id: 9 },
  }),
}));

const danhSachBinhLuan = vi.fn();
const moLuongBinhLuan = vi.fn((..._a: unknown[]) => () => {});
vi.mock('../../api/binhluan', () => ({
  danhSachBinhLuan: (...a: unknown[]) => danhSachBinhLuan(...a),
  moLuongBinhLuan: (...a: unknown[]) => moLuongBinhLuan(...a),
  themBinhLuan: vi.fn(),
  suaBinhLuan: vi.fn(),
  xoaBinhLuan: vi.fn(),
  dongMoBinhLuan: vi.fn(),
}));

import { KhungBinhLuan } from './KhungBinhLuan';

function Wrap({ children }: { children: ReactNode }) {
  return (
    <ConfigProvider>
      <AntApp>{children}</AntApp>
    </ConfigProvider>
  );
}

const BINH_LUAN_CUA_TOI = {
  id: 1,
  phienBanId: 3,
  chaId: null,
  loai: 'TEXT',
  noiDung: 'Góp ý của tôi',
  phamVi: 'ALL',
  trangThai: 'OPEN',
  nguoiTaoId: 9,
  createdAt: '2026-01-01T00:00:00Z',
};

beforeEach(() => {
  danhSachBinhLuan.mockResolvedValue({ rows: [BINH_LUAN_CUA_TOI], tongSo: 1 });
});
afterEach(() => {
  cleanup();
  vi.clearAllMocks();
});

describe('KhungBinhLuan — ẩn nút theo quyền', () => {
  it('đủ quyền → có ô gửi + nút Sửa/Xoá bình luận của mình', async () => {
    QUYEN = new Set([
      'PERM.II.6.COMMENT_VIEW',
      'PERM.II.6.COMMENT_ADD',
      'PERM.II.6.COMMENT_EDIT',
      'PERM.II.6.COMMENT_DELETE',
    ]);
    render(<KhungBinhLuan taiLieuId={7} phienBanId={3} nguoiDungId={9} />, { wrapper: Wrap });
    expect(await screen.findByText('Góp ý của tôi')).toBeInTheDocument();
    expect(screen.getByRole('button', { name: /Gửi/ })).toBeInTheDocument();
    expect(screen.getByRole('button', { name: 'Sửa bình luận' })).toBeInTheDocument();
    expect(screen.getByRole('button', { name: 'Xoá bình luận' })).toBeInTheDocument();
  });

  it('chỉ quyền xem → KHÔNG có ô gửi, KHÔNG có nút sửa/xoá', async () => {
    QUYEN = new Set(['PERM.II.6.COMMENT_VIEW']);
    render(<KhungBinhLuan taiLieuId={7} phienBanId={3} nguoiDungId={9} />, { wrapper: Wrap });
    await waitFor(() => expect(screen.getByText('Góp ý của tôi')).toBeInTheDocument());
    expect(screen.queryByRole('button', { name: /Gửi/ })).toBeNull();
    expect(screen.queryByRole('button', { name: 'Sửa bình luận' })).toBeNull();
    expect(screen.queryByRole('button', { name: 'Xoá bình luận' })).toBeNull();
  });

  it('không mở SSE khi thiếu quyền COMMENT_LIVE', async () => {
    QUYEN = new Set(['PERM.II.6.COMMENT_VIEW']);
    render(<KhungBinhLuan taiLieuId={7} phienBanId={3} nguoiDungId={9} />, { wrapper: Wrap });
    await waitFor(() => expect(screen.getByText('Góp ý của tôi')).toBeInTheDocument());
    expect(moLuongBinhLuan).not.toHaveBeenCalled();
  });
});

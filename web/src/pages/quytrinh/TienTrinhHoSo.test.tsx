// Kiểm thử thành phần: TienTrinhHoSo render các thể hiện + nhiệm vụ (ai đang xử lý + trạng thái).
import { describe, it, expect, vi, beforeEach, afterEach } from 'vitest';
import { render, screen, cleanup } from '@testing-library/react';
import { ConfigProvider, App as AntApp } from 'antd';
import type { ReactNode } from 'react';

const tienTrinhBo = vi.fn();
vi.mock('../../api/quytrinh', () => ({
  tienTrinhBo: (...a: unknown[]) => tienTrinhBo(...a),
}));

import { TienTrinhHoSo } from './TienTrinhHoSo';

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

describe('TienTrinhHoSo — render tiến trình', () => {
  it('hiện vòng + bước + người xử lý từ dữ liệu trả về', async () => {
    tienTrinhBo.mockResolvedValue({
      rows: [
        {
          id: 1,
          quyTrinhId: 3,
          vong: 1,
          mucDich: 'Trình duyệt thiết kế',
          trangThai: 'RUNNING',
          buocHienTai: 1,
          nguoiTrinhId: 2,
          nhiemVu: [
            { id: 10, buocThuTu: 1, tenBuoc: 'Kiểm tra bản vẽ', trangThai: 'OPEN', nguoiXuLyId: 5, ketLuan: null },
          ],
        },
      ],
    });
    render(<TienTrinhHoSo boHoSoId={8} />, { wrapper: Wrap });
    expect(await screen.findByText('Kiểm tra bản vẽ')).toBeInTheDocument();
    expect(screen.getByText('Trình duyệt thiết kế')).toBeInTheDocument();
    expect(screen.getByText('#5')).toBeInTheDocument();
    expect(tienTrinhBo).toHaveBeenCalledWith(8);
  });

  it('bộ chưa trình → hiện thông báo rỗng', async () => {
    tienTrinhBo.mockResolvedValue({ rows: [] });
    render(<TienTrinhHoSo boHoSoId={9} />, { wrapper: Wrap });
    expect(await screen.findByText(/chưa được trình/i)).toBeInTheDocument();
  });
});

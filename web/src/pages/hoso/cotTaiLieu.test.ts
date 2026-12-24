import { describe, it, expect } from 'vitest';
import { agFilterToLocModel } from '../../components/grid';
import { COT_TAI_LIEU, LOC_TAI_LIEU_HOP_LE } from './cotTaiLieu';

// Whitelist cột + toán tử của backend (grids.go: LuoiTaiLieu). Lưới FE PHẢI khớp để không bị
// máy chủ từ chối (400) khi gửi toán tử ngoài whitelist.
const WHITELIST: Record<string, string[]> = {
  ma: ['contains', 'equals', 'startsWith'],
  ten: ['contains', 'equals'],
  loaiTaiLieu: ['in'],
  boHoSoId: ['eq'],
};

describe('COT_TAI_LIEU — ánh xạ loại lọc khớp whitelist backend', () => {
  it('ma/ten là lọc văn bản, boHoSoId là lọc số', () => {
    const theoField = Object.fromEntries(COT_TAI_LIEU.map((c) => [c.field, c.loaiLoc]));
    expect(theoField.ma).toBe('text');
    expect(theoField.ten).toBe('text');
    expect(theoField.boHoSoId).toBe('number');
  });

  it('chỉ bật lọc cho cột có trong whitelist (ma/ten/boHoSoId)', () => {
    for (const [field, loai] of Object.entries(LOC_TAI_LIEU_HOP_LE)) {
      expect(WHITELIST[field]).toBeTruthy();
      if (loai === 'text') expect(WHITELIST[field]).toContain('contains');
      if (loai === 'number') expect(WHITELIST[field]).toContain('eq');
    }
  });

  it('filterModel AG Grid của lưới tài liệu ánh xạ đúng toán tử backend', () => {
    const loc = agFilterToLocModel({
      ma: { filterType: 'text', type: 'startsWith', filter: 'DWG' },
      ten: { filterType: 'text', type: 'contains', filter: 'mặt bằng' },
      boHoSoId: { filterType: 'number', type: 'equals', filter: 12 },
    });
    expect(loc.ma).toEqual({ loai: 'text', toanTu: 'startsWith', gia_tri: 'DWG' });
    expect(loc.ten).toEqual({ loai: 'text', toanTu: 'contains', gia_tri: 'mặt bằng' });
    // number 'equals' → 'eq' (khớp whitelist boHoSoId).
    expect(loc.boHoSoId).toEqual({ loai: 'number', toanTu: 'eq', gia_tri: 12 });
    expect(WHITELIST.ma).toContain(loc.ma.toanTu!);
    expect(WHITELIST.boHoSoId).toContain(loc.boHoSoId.toanTu!);
  });
});

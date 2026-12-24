import { describe, it, expect } from 'vitest';
import { agFilterToLocModel, agSortToSapModel, gopLocSet } from './anhXa';

describe('agFilterToLocModel — ánh xạ filterModel AG Grid → YeuCauLuoi (whitelist backend)', () => {
  it('lọc văn bản contains giữ nguyên toán tử', () => {
    const r = agFilterToLocModel({
      ho_ten: { filterType: 'text', type: 'contains', filter: 'Nguyễn' },
    });
    expect(r.ho_ten).toEqual({ loai: 'text', toanTu: 'contains', gia_tri: 'Nguyễn' });
  });

  it('đổi toán tử số: lessThanOrEqual → le, greaterThan → gt', () => {
    const r = agFilterToLocModel({
      tuoi: { filterType: 'number', type: 'lessThanOrEqual', filter: 30 },
      diem: { filterType: 'number', type: 'greaterThan', filter: 5 },
    });
    expect(r.tuoi).toEqual({ loai: 'number', toanTu: 'le', gia_tri: 30 });
    expect(r.diem).toEqual({ loai: 'number', toanTu: 'gt', gia_tri: 5 });
  });

  it('số inRange → gia_tri + gia_tri_den', () => {
    const r = agFilterToLocModel({
      diem: { filterType: 'number', type: 'inRange', filter: 1, filterTo: 10 },
    });
    expect(r.diem).toEqual({ loai: 'number', toanTu: 'inRange', gia_tri: 1, gia_tri_den: 10 });
  });

  it('ngày inRange dùng dateFrom/dateTo', () => {
    const r = agFilterToLocModel({
      thoi_diem: {
        filterType: 'date',
        type: 'inRange',
        dateFrom: '2026-01-01 00:00:00',
        dateTo: '2026-12-31 00:00:00',
      },
    });
    expect(r.thoi_diem).toEqual({
      loai: 'date',
      toanTu: 'inRange',
      gia_tri: '2026-01-01 00:00:00',
      gia_tri_den: '2026-12-31 00:00:00',
    });
  });

  it('tổ hợp 2 điều kiện (operator + conditions) → noi/dieuKien1/dieuKien2', () => {
    const r = agFilterToLocModel({
      ho_ten: {
        filterType: 'text',
        operator: 'OR',
        conditions: [
          { filterType: 'text', type: 'startsWith', filter: 'A' },
          { filterType: 'text', type: 'endsWith', filter: 'Z' },
        ],
      },
    });
    expect(r.ho_ten).toEqual({
      noi: 'OR',
      loai: 'text',
      dieuKien1: { loai: 'text', toanTu: 'startsWith', gia_tri: 'A' },
      dieuKien2: { loai: 'text', toanTu: 'endsWith', gia_tri: 'Z' },
    });
  });

  it('bỏ qua toán tử văn bản ngoài whitelist (vd blank)', () => {
    const r = agFilterToLocModel({ ho_ten: { filterType: 'text', type: 'blank' } });
    expect(r.ho_ten).toBeUndefined();
  });

  it('bỏ qua điều kiện thiếu giá trị', () => {
    const r = agFilterToLocModel({ ho_ten: { filterType: 'text', type: 'contains', filter: '' } });
    expect(r.ho_ten).toBeUndefined();
  });

  it('set filter → toán tử in với mảng giá trị', () => {
    const r = agFilterToLocModel({
      active: { filterType: 'set', values: [true, false] },
    });
    expect(r.active).toEqual({ loai: 'set', toanTu: 'in', gia_tri: [true, false] });
  });

  it('filterModel rỗng → {}', () => {
    expect(agFilterToLocModel(null)).toEqual({});
    expect(agFilterToLocModel({})).toEqual({});
  });
});

describe('agSortToSapModel — ánh xạ trạng thái cột → sapModel', () => {
  it('giữ cột có sort theo thứ tự sortIndex', () => {
    const r = agSortToSapModel([
      { colId: 'ho_ten', sort: 'asc', sortIndex: 1 },
      { colId: 'ten_dang_nhap', sort: 'desc', sortIndex: 0 },
      { colId: 'loai_tk', sort: null },
    ]);
    expect(r).toEqual([
      { cot: 'ten_dang_nhap', chieu: 'desc' },
      { cot: 'ho_ten', chieu: 'asc' },
    ]);
  });

  it('không cột nào sort → []', () => {
    expect(agSortToSapModel([{ colId: 'x', sort: null }])).toEqual([]);
    expect(agSortToSapModel(null)).toEqual([]);
  });
});

describe('gopLocSet — gộp lọc set ngoài lưới', () => {
  it('thêm lọc in khi có giá trị, bỏ khi rỗng', () => {
    const base = { ho_ten: { loai: 'text', toanTu: 'contains', gia_tri: 'a' } };
    const r = gopLocSet(base, { loai_tk: ['NOI_BO'], active: [] });
    expect(r.loai_tk).toEqual({ loai: 'set', toanTu: 'in', gia_tri: ['NOI_BO'] });
    expect(r.active).toBeUndefined();
    expect(r.ho_ten).toEqual(base.ho_ten);
  });
});

import { describe, it, expect } from 'vitest';
import { dungCayThuMuc, moiIdThuMuc } from './cayThuMuc';
import type { ThuMucRow } from '../../api/hosoTypes';

function tm(id: number, chaId: number | null, ten: string, thuTu = 0): ThuMucRow {
  return { id, duAnId: 1, chaId, duongDan: '', ten, thuTu, keThuaQuyen: true };
}

describe('dungCayThuMuc — dựng cây từ danh sách phẳng ltree', () => {
  it('lồng theo chaId và sắp theo thuTu', () => {
    const cay = dungCayThuMuc([
      tm(1, null, 'Gốc', 0),
      tm(3, 1, 'Con B', 2),
      tm(2, 1, 'Con A', 1),
      tm(4, 2, 'Cháu', 0),
    ]);
    expect(cay).toHaveLength(1);
    expect(cay[0].id).toBe(1);
    expect(cay[0].con.map((n) => n.ten)).toEqual(['Con A', 'Con B']);
    expect(cay[0].con[0].con[0].ten).toBe('Cháu');
  });

  it('coi là gốc khi cha không có trong tập (nhánh được cấp phạm vi)', () => {
    const cay = dungCayThuMuc([tm(5, 99, 'Nhánh con được cấp', 0)]);
    expect(cay).toHaveLength(1);
    expect(cay[0].id).toBe(5);
  });

  it('moiIdThuMuc thu thập toàn bộ id (mở hết cây)', () => {
    const cay = dungCayThuMuc([tm(1, null, 'G'), tm(2, 1, 'C'), tm(3, 2, 'CC')]);
    expect(moiIdThuMuc(cay).sort()).toEqual([1, 2, 3]);
  });
});

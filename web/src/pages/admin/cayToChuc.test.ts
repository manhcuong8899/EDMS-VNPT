import { describe, it, expect } from 'vitest';
import { dungCay, moiKey } from './cayToChuc';
import type { NutToChuc } from '../../api/adminTypes';

const nut = (id: number, ma: string, chaId: number | null): NutToChuc => ({
  id,
  ma,
  ten: `Đơn vị ${ma}`,
  loaiCapId: 1,
  chaId,
  duongDan: '',
  laPhapNhan: false,
  active: true,
});

describe('dungCay — dựng cây đơn vị từ danh sách phẳng', () => {
  it('gắn con vào cha theo chaId; nút không cha là gốc', () => {
    const cay = dungCay([nut(1, 'TCT', null), nut(2, 'CN1', 1), nut(3, 'CN2', 1), nut(4, 'P1', 2)]);
    expect(cay).toHaveLength(1);
    expect(cay[0].ma).toBe('TCT');
    expect(cay[0].children.map((c) => c.ma)).toEqual(['CN1', 'CN2']);
    expect(cay[0].children[0].children[0].ma).toBe('P1');
  });

  it('nút mồ côi (cha không có trong tập) thành gốc', () => {
    const cay = dungCay([nut(2, 'CN1', 99)]);
    expect(cay).toHaveLength(1);
    expect(cay[0].ma).toBe('CN1');
  });

  it('moiKey trả mọi id để mở rộng toàn cây', () => {
    const cay = dungCay([nut(1, 'A', null), nut(2, 'B', 1)]);
    expect(moiKey(cay).sort()).toEqual([1, 2]);
  });
});

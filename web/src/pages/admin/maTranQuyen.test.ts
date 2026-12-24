import { describe, it, expect } from 'vitest';
import { dungMaTran, datQuyen, datHang, coThayDoi } from './maTranQuyen';
import type { QuyenRow } from '../../api/adminTypes';

const DS: QuyenRow[] = [
  { ma: 'PERM.VII.1.VIEW', phanHe: 'VII', nhom: 'VII.1', thaoTac: 'VIEW', moTa: 'Tài khoản — Xem', module: 'taikhoan' },
  { ma: 'PERM.VII.1.CREATE', phanHe: 'VII', nhom: 'VII.1', thaoTac: 'CREATE', moTa: 'Tài khoản — Tạo', module: 'taikhoan' },
  { ma: 'PERM.VII.2.VIEW', phanHe: 'VII', nhom: 'VII.2', thaoTac: 'VIEW', moTa: 'Nhóm — Xem', module: 'taikhoan' },
];

describe('dungMaTran — nhóm quyền theo nhom × thaoTac', () => {
  it('gộp thành 2 hàng (VII.1, VII.2) và cột VIEW trước CREATE', () => {
    const m = dungMaTran(DS);
    expect(m.dong.map((d) => d.nhom)).toEqual(['VII.1', 'VII.2']);
    expect(m.thaoTacs).toEqual(['VIEW', 'CREATE']);
    expect(m.dong[0].theoThaoTac).toEqual({
      VIEW: 'PERM.VII.1.VIEW',
      CREATE: 'PERM.VII.1.CREATE',
    });
    expect(m.dong[0].nhan).toBe('Tài khoản');
  });
});

describe('datQuyen — tích/bỏ ô ma trận (bất biến)', () => {
  it('tích thêm mã', () => {
    const r = datQuyen(new Set(['A']), 'B', true);
    expect([...r].sort()).toEqual(['A', 'B']);
  });
  it('bỏ mã', () => {
    const r = datQuyen(new Set(['A', 'B']), 'B', false);
    expect([...r]).toEqual(['A']);
  });
  it('không đổi tập gốc', () => {
    const goc = new Set(['A']);
    datQuyen(goc, 'B', true);
    expect([...goc]).toEqual(['A']);
  });
});

describe('datHang — tích/bỏ cả hàng', () => {
  it('tích cả hàng thêm mọi thao tác', () => {
    const m = dungMaTran(DS);
    const r = datHang(new Set(), m.dong[0], true);
    expect([...r].sort()).toEqual(['PERM.VII.1.CREATE', 'PERM.VII.1.VIEW']);
  });
  it('bỏ cả hàng gỡ mọi thao tác', () => {
    const m = dungMaTran(DS);
    const r = datHang(new Set(['PERM.VII.1.VIEW', 'PERM.VII.1.CREATE', 'PERM.VII.2.VIEW']), m.dong[0], false);
    expect([...r]).toEqual(['PERM.VII.2.VIEW']);
  });
});

describe('coThayDoi', () => {
  it('phát hiện khác tập', () => {
    expect(coThayDoi(new Set(['A']), new Set(['A', 'B']))).toBe(true);
    expect(coThayDoi(new Set(['A', 'B']), new Set(['A', 'B']))).toBe(false);
    expect(coThayDoi(new Set(['A']), new Set(['B']))).toBe(true);
  });
});

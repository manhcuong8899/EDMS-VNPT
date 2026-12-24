import { describe, it, expect } from 'vitest';
import { hanhDongTheoBuoc, hanhDongChoPhep } from './hanhDongBuoc';

describe('hanhDongTheoBuoc — hành động theo loại bước', () => {
  it('bước APPROVE: PASS nhãn "Phê duyệt", đủ 3 hành động', () => {
    const hd = hanhDongTheoBuoc('APPROVE');
    expect(hd.map((h) => h.ketLuan)).toEqual(['PASS', 'PASS_NOTE', 'RETURN']);
    expect(hd[0].nhan).toBe('Phê duyệt');
  });

  it('bước CHECK: PASS nhãn "Kiểm tra đạt"', () => {
    const hd = hanhDongTheoBuoc('CHECK');
    expect(hd[0].nhan).toBe('Kiểm tra đạt');
  });

  it('RETURN yêu cầu PERM.II.3.RETURN; PASS yêu cầu PERM.II.3.APPROVE_PASS', () => {
    const hd = hanhDongTheoBuoc('APPROVE');
    const pass = hd.find((h) => h.ketLuan === 'PASS')!;
    const ret = hd.find((h) => h.ketLuan === 'RETURN')!;
    expect(pass.quyen).toBe('PERM.II.3.APPROVE_PASS');
    expect(ret.quyen).toBe('PERM.II.3.RETURN');
    expect(ret.batBuocYKien).toBe(true);
  });
});

describe('hanhDongChoPhep — ẩn theo quyền + trạng thái bước', () => {
  it('nhiệm vụ không OPEN → không có hành động nào (ẩn theo bước)', () => {
    const co = () => true;
    expect(hanhDongChoPhep('APPROVE', 'DONE', co)).toEqual([]);
    expect(hanhDongChoPhep('APPROVE', 'CANCELLED', co)).toEqual([]);
  });

  it('chỉ có quyền APPROVE_PASS → ẩn nút Trả lại', () => {
    const co = (q: string) => q === 'PERM.II.3.APPROVE_PASS';
    const hd = hanhDongChoPhep('APPROVE', 'OPEN', co);
    expect(hd.map((h) => h.ketLuan)).toEqual(['PASS', 'PASS_NOTE']);
    expect(hd.find((h) => h.ketLuan === 'RETURN')).toBeUndefined();
  });

  it('chỉ có quyền RETURN → chỉ còn nút Trả lại', () => {
    const co = (q: string) => q === 'PERM.II.3.RETURN';
    const hd = hanhDongChoPhep('APPROVE', 'OPEN', co);
    expect(hd.map((h) => h.ketLuan)).toEqual(['RETURN']);
  });

  it('không có quyền nào → rỗng dù OPEN', () => {
    expect(hanhDongChoPhep('APPROVE', 'OPEN', () => false)).toEqual([]);
  });
});

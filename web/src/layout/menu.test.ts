import { describe, it, expect } from 'vitest';
import { locMenuTheoQuyen, MENU } from './menu';
import { dungTapQuyen } from '../auth/permissions';

describe('locMenuTheoQuyen — ẩn mục thiếu quyền', () => {
  it('không có quyền → chỉ còn mục không yêu cầu quyền (Trang làm việc)', () => {
    const r = locMenuTheoQuyen(MENU, dungTapQuyen([]));
    const keys = r.map((m) => m.key);
    expect(keys).toContain('dashboard');
    expect(keys).not.toContain('quan-tri');
    expect(keys).not.toContain('viec-cua-toi');
  });

  it('có PERM.VII.1.VIEW → hiện nhóm Quản trị với mục Người dùng, ẩn mục khác', () => {
    const r = locMenuTheoQuyen(MENU, dungTapQuyen(['PERM.VII.1.VIEW']));
    const quanTri = r.find((m) => m.key === 'quan-tri');
    expect(quanTri).toBeDefined();
    const conKeys = quanTri!.con!.map((c) => c.key);
    expect(conKeys).toEqual(['nguoi-dung']);
  });

  it('nhóm cha bị ẩn khi mọi con thiếu quyền', () => {
    const r = locMenuTheoQuyen(MENU, dungTapQuyen(['PERM.KHONG.TON.TAI']));
    expect(r.find((m) => m.key === 'ho-so')).toBeUndefined();
    expect(r.find((m) => m.key === 'quan-tri')).toBeUndefined();
  });

  it('vai-tro hiện khi có BẤT KỲ quyền yêu cầu nào (OR)', () => {
    const r = locMenuTheoQuyen(MENU, dungTapQuyen(['PERM.VII.8.VIEW']));
    const quanTri = r.find((m) => m.key === 'quan-tri');
    expect(quanTri?.con?.map((c) => c.key)).toContain('vai-tro');
  });

  it('không làm biến đổi MENU gốc', () => {
    const truoc = JSON.stringify(MENU);
    locMenuTheoQuyen(MENU, dungTapQuyen(['PERM.VII.1.VIEW']));
    expect(JSON.stringify(MENU)).toBe(truoc);
  });
});

import { describe, it, expect } from 'vitest';
import { tinhQuyenBinhLuan } from './quyen';

/** co giả: cho phép các quyền trong tập. */
function coVoi(tap: string[]) {
  const s = new Set(tap);
  return (yeuCau?: string[]) => !yeuCau || yeuCau.length === 0 || yeuCau.some((q) => s.has(q));
}

describe('tinhQuyenBinhLuan — suy cờ nút theo quyền (ẩn/hiện UI)', () => {
  it('đủ quyền → mọi cờ bật', () => {
    const q = tinhQuyenBinhLuan(
      coVoi([
        'PERM.II.6.COMMENT_VIEW',
        'PERM.II.6.COMMENT_ADD',
        'PERM.II.6.COMMENT_EDIT',
        'PERM.II.6.COMMENT_DELETE',
        'PERM.II.6.COMMENT_CLOSE',
        'PERM.II.6.COMMENT_LIVE',
      ]),
    );
    expect(q).toEqual({ xem: true, them: true, sua: true, xoa: true, dongMo: true, tructiep: true });
  });

  it('chỉ COMMENT_VIEW → ẩn thêm/sửa/xoá/đóng/trực tiếp', () => {
    const q = tinhQuyenBinhLuan(coVoi(['PERM.II.6.COMMENT_VIEW']));
    expect(q).toEqual({
      xem: true,
      them: false,
      sua: false,
      xoa: false,
      dongMo: false,
      tructiep: false,
    });
  });
});

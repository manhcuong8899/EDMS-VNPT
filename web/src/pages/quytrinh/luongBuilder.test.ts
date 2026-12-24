import { describe, it, expect } from 'vitest';
import {
  dungPayloadBuoc,
  dungTuyenTuyenTinh,
  kiemTraLuong,
  sapXepBuoc,
  type BuocSoan,
} from './luongBuilder';

function buoc(p: Partial<BuocSoan>): BuocSoan {
  return {
    tempId: p.tempId ?? 't1',
    thuTu: p.thuTu ?? 1,
    ten: p.ten ?? 'Bước',
    loaiBuoc: p.loaiBuoc ?? 'CHECK',
    cheDo: p.cheDo ?? 'ANY',
    hanNgay: p.hanNgay ?? 3,
    kieuPhanGiai: p.kieuPhanGiai ?? 'ROLE',
    vaiTroDuAnId: p.vaiTroDuAnId ?? null,
    nguoiDungId: p.nguoiDungId ?? null,
    chucDanhId: p.chucDanhId ?? null,
    donViId: p.donViId ?? null,
    quyenMa: p.quyenMa ?? null,
    nguoiDuPhongId: p.nguoiDuPhongId ?? null,
  };
}

describe('dungPayloadBuoc — làm sạch trường theo kiểu phân giải (chống Mass Assignment)', () => {
  it('ROLE: giữ vaiTroDuAnId, bỏ các trường định danh khác', () => {
    const p = dungPayloadBuoc(buoc({ kieuPhanGiai: 'ROLE', vaiTroDuAnId: 9, nguoiDungId: 5, chucDanhId: 7 }));
    expect(p.vaiTroDuAnId).toBe(9);
    expect(p.nguoiDungId).toBeNull();
    expect(p.chucDanhId).toBeNull();
    expect(p.donViId).toBeNull();
  });

  it('USER: chỉ giữ nguoiDungId', () => {
    const p = dungPayloadBuoc(buoc({ kieuPhanGiai: 'USER', nguoiDungId: 12, vaiTroDuAnId: 3 }));
    expect(p.nguoiDungId).toBe(12);
    expect(p.vaiTroDuAnId).toBeNull();
  });

  it('ORG_POSITION: giữ chucDanhId + donViId', () => {
    const p = dungPayloadBuoc(buoc({ kieuPhanGiai: 'ORG_POSITION', chucDanhId: 4, donViId: 2, nguoiDungId: 1 }));
    expect(p.chucDanhId).toBe(4);
    expect(p.donViId).toBe(2);
    expect(p.nguoiDungId).toBeNull();
  });

  it('nguoiDuPhongId luôn giữ; tên được trim', () => {
    const p = dungPayloadBuoc(buoc({ ten: '  Kiểm tra  ', nguoiDuPhongId: 8 }));
    expect(p.ten).toBe('Kiểm tra');
    expect(p.nguoiDuPhongId).toBe(8);
  });
});

describe('dungTuyenTuyenTinh — dựng tuyến PASS tuần tự', () => {
  it('3 bước → bắt đầu→b1, b1→b2, b2→b3, b3→kết thúc', () => {
    const t = dungTuyenTuyenTinh([10, 20, 30]);
    expect(t).toEqual([
      { tuBuocId: null, denBuocId: 10, ketQua: 'PASS' },
      { tuBuocId: 10, denBuocId: 20, ketQua: 'PASS' },
      { tuBuocId: 20, denBuocId: 30, ketQua: 'PASS' },
      { tuBuocId: 30, denBuocId: null, ketQua: 'PASS' },
    ]);
  });

  it('1 bước → bắt đầu→b1, b1→kết thúc', () => {
    expect(dungTuyenTuyenTinh([5])).toEqual([
      { tuBuocId: null, denBuocId: 5, ketQua: 'PASS' },
      { tuBuocId: 5, denBuocId: null, ketQua: 'PASS' },
    ]);
  });

  it('rỗng → không có tuyến', () => {
    expect(dungTuyenTuyenTinh([])).toEqual([]);
  });
});

describe('kiemTraLuong — kiểm hợp lệ', () => {
  it('luồng hợp lệ ROLE đủ vai trò', () => {
    const kq = kiemTraLuong([buoc({ kieuPhanGiai: 'ROLE', vaiTroDuAnId: 1 })]);
    expect(kq.hopLe).toBe(true);
    expect(kq.loi).toEqual([]);
  });

  it('rỗng → báo lỗi', () => {
    expect(kiemTraLuong([]).hopLe).toBe(false);
  });

  it('thiếu trường phân giải (USER không có nguoiDungId) → lỗi', () => {
    const kq = kiemTraLuong([buoc({ kieuPhanGiai: 'USER' })]);
    expect(kq.hopLe).toBe(false);
    expect(kq.loi.some((l) => l.includes('người thực hiện'))).toBe(true);
  });

  it('trùng thứ tự → lỗi', () => {
    const kq = kiemTraLuong([
      buoc({ tempId: 'a', thuTu: 1, vaiTroDuAnId: 1 }),
      buoc({ tempId: 'b', thuTu: 1, vaiTroDuAnId: 2 }),
    ]);
    expect(kq.loi.some((l) => l.includes('Trùng thứ tự'))).toBe(true);
  });
});

describe('sapXepBuoc — theo thứ tự tăng dần, không đột biến gốc', () => {
  it('sắp đúng và giữ nguyên mảng gốc', () => {
    const goc = [buoc({ tempId: 'a', thuTu: 3 }), buoc({ tempId: 'b', thuTu: 1 })];
    const sx = sapXepBuoc(goc);
    expect(sx.map((b) => b.tempId)).toEqual(['b', 'a']);
    expect(goc.map((b) => b.tempId)).toEqual(['a', 'b']);
  });
});

// Dựng cây thư mục (ltree) từ danh sách phẳng trả về bởi GET /du-an/{id}/cay-thu-muc.
// LOGIC THUẦN để kiểm thử đơn vị (không phụ thuộc UI).
import type { ThuMucRow } from '../../api/hosoTypes';

export interface NutThuMuc {
  id: number;
  ten: string;
  thuTu: number;
  chaId: number | null;
  con: NutThuMuc[];
}

/** Dựng cây theo chaId; sắp con theo thuTu rồi tên. Bỏ qua tham chiếu cha không tồn tại (gốc). */
export function dungCayThuMuc(rows: ThuMucRow[]): NutThuMuc[] {
  const map = new Map<number, NutThuMuc>();
  for (const r of rows) {
    map.set(r.id, { id: r.id, ten: r.ten, thuTu: r.thuTu, chaId: r.chaId, con: [] });
  }
  const goc: NutThuMuc[] = [];
  for (const nut of map.values()) {
    if (nut.chaId != null && map.has(nut.chaId)) {
      map.get(nut.chaId)!.con.push(nut);
    } else {
      goc.push(nut);
    }
  }
  const sapXep = (ds: NutThuMuc[]) => {
    ds.sort((a, b) => a.thuTu - b.thuTu || a.ten.localeCompare(b.ten, 'vi'));
    ds.forEach((n) => sapXep(n.con));
  };
  sapXep(goc);
  return goc;
}

/** Thu thập mọi id (để mở hết cây mặc định). */
export function moiIdThuMuc(cay: NutThuMuc[]): number[] {
  const out: number[] = [];
  const di = (ds: NutThuMuc[]) => ds.forEach((n) => {
    out.push(n.id);
    di(n.con);
  });
  di(cay);
  return out;
}

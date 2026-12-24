// Dựng cây đơn vị (AntD Tree) từ danh sách nút phẳng (ltree). Logic thuần để kiểm thử.
import type { NutToChuc } from '../../api/adminTypes';

export interface NutCay {
  key: number;
  title: string;
  ma: string;
  active: boolean;
  laPhapNhan: boolean;
  chaId: number | null;
  loaiCapId: number;
  children: NutCay[];
}

/** Chuyển danh sách phẳng → rừng cây theo chaId (giữ thứ tự đầu vào). Nút mồ côi thành gốc. */
export function dungCay(nuts: NutToChuc[]): NutCay[] {
  const map = new Map<number, NutCay>();
  for (const n of nuts) {
    map.set(n.id, {
      key: n.id,
      title: n.ten,
      ma: n.ma,
      active: n.active,
      laPhapNhan: n.laPhapNhan,
      chaId: n.chaId,
      loaiCapId: n.loaiCapId,
      children: [],
    });
  }
  const goc: NutCay[] = [];
  for (const n of nuts) {
    const nut = map.get(n.id)!;
    const cha = n.chaId != null ? map.get(n.chaId) : undefined;
    if (cha) cha.children.push(nut);
    else goc.push(nut);
  }
  return goc;
}

/** Thu thập mọi key (id) để mở rộng toàn bộ cây. */
export function moiKey(cay: NutCay[]): number[] {
  const out: number[] = [];
  const di = (ns: NutCay[]) => {
    for (const n of ns) {
      out.push(n.key);
      di(n.children);
    }
  };
  di(cay);
  return out;
}

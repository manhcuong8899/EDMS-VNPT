// Logic thuần cho TRÌNH SOẠN MA TRẬN QUYỀN (vai trò × quyền). Nhóm quyền theo phân hệ/chức
// năng (nhom) × thao tác (thaoTac) lấy từ /api/quyen. Tách khỏi React để kiểm thử đơn vị.
import type { QuyenRow } from '../../api/adminTypes';

export interface DongMaTran {
  phanHe: string;
  nhom: string;
  /** Nhãn hiển thị (mô tả rút gọn của nhóm). */
  nhan: string;
  /** thaoTac → mã quyền (PERM.*). Chỉ các thao tác có khai báo cho nhóm này. */
  theoThaoTac: Record<string, string>;
}

export interface MaTran {
  /** Các cột thao tác (hợp các thaoTac xuất hiện), theo thứ tự ưu tiên. */
  thaoTacs: string[];
  dong: DongMaTran[];
}

// Thứ tự ưu tiên cột thao tác (các thao tác phổ biến trước; còn lại xếp theo bảng chữ).
const UU_TIEN = [
  'VIEW',
  'CREATE',
  'UPDATE',
  'DELETE',
  'TOGGLE_ACTIVE',
  'TOGGLE_ACCOUNT',
  'IMPORT_EXCEL',
  'EXPORT_EXCEL',
];

function nhanNhom(rows: QuyenRow[]): string {
  // Lấy phần mô tả trước dấu "—" của bất kỳ quyền nào trong nhóm.
  for (const r of rows) {
    const i = r.moTa?.indexOf('—') ?? -1;
    if (i > 0) return r.moTa.slice(0, i).trim();
  }
  return rows[0]?.nhom ?? '';
}

/** Dựng ma trận từ danh mục quyền. */
export function dungMaTran(ds: QuyenRow[]): MaTran {
  const theoNhom = new Map<string, QuyenRow[]>();
  const tapThaoTac = new Set<string>();
  for (const q of ds) {
    tapThaoTac.add(q.thaoTac);
    const key = `${q.phanHe}|${q.nhom}`;
    const arr = theoNhom.get(key) ?? [];
    arr.push(q);
    theoNhom.set(key, arr);
  }
  const thaoTacs = Array.from(tapThaoTac).sort((a, b) => {
    const ia = UU_TIEN.indexOf(a);
    const ib = UU_TIEN.indexOf(b);
    if (ia !== -1 || ib !== -1) return (ia === -1 ? 999 : ia) - (ib === -1 ? 999 : ib);
    return a.localeCompare(b);
  });
  const dong: DongMaTran[] = Array.from(theoNhom.entries())
    .map(([key, rows]) => {
      const [phanHe, nhom] = key.split('|');
      const theoThaoTac: Record<string, string> = {};
      for (const r of rows) theoThaoTac[r.thaoTac] = r.ma;
      return { phanHe, nhom, nhan: nhanNhom(rows), theoThaoTac };
    })
    .sort((a, b) => a.nhom.localeCompare(b.nhom, undefined, { numeric: true }));
  return { thaoTacs, dong };
}

/** Tích/bỏ một mã quyền trong tập đang chọn → trả TẬP MỚI (bất biến). */
export function datQuyen(dangChon: ReadonlySet<string>, ma: string, bat: boolean): Set<string> {
  const ra = new Set(dangChon);
  if (bat) ra.add(ma);
  else ra.delete(ma);
  return ra;
}

/** Tích/bỏ toàn bộ một hàng (mọi thao tác của nhóm). */
export function datHang(
  dangChon: ReadonlySet<string>,
  dong: DongMaTran,
  bat: boolean,
): Set<string> {
  const ra = new Set(dangChon);
  for (const ma of Object.values(dong.theoThaoTac)) {
    if (bat) ra.add(ma);
    else ra.delete(ma);
  }
  return ra;
}

/** Tính thay đổi so với tập gốc (để biết có cần lưu không). */
export function coThayDoi(goc: ReadonlySet<string>, hienTai: ReadonlySet<string>): boolean {
  if (goc.size !== hienTai.size) return true;
  for (const m of hienTai) if (!goc.has(m)) return true;
  return false;
}

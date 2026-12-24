// Ánh xạ filterModel/sortModel của AG Grid → hợp đồng YeuCauLuoi của backend
// (src/shared/grid/grid.go). LOGIC THUẦN (không phụ thuộc React/DOM) để kiểm thử đơn vị.
//
// Backend whitelist toán tử theo loại:
//   text:   contains notContains equals notEqual startsWith endsWith
//   number: eq ne lt le gt ge inRange
//   date:   eq ne lt le gt ge inRange
//   set:    in
// → toán tử số/ngày của AG Grid phải đổi tên (lessThan→lt…); toán tử văn bản giữ nguyên.

export interface LocCot {
  loai?: string;
  toanTu?: string;
  gia_tri?: unknown;
  gia_tri_den?: unknown;
  noi?: 'AND' | 'OR';
  dieuKien1?: LocCot;
  dieuKien2?: LocCot;
}

export interface SapCot {
  cot: string;
  chieu: 'asc' | 'desc';
}

export interface YeuCauLuoi {
  trang?: number;
  kichThuoc?: number;
  locModel?: Record<string, LocCot>;
  sapModel?: SapCot[];
  tuKhoa?: string;
}

/** Một điều kiện đơn của AG Grid (text/number/date). */
interface DieuKienAg {
  filterType?: string; // 'text' | 'number' | 'date' | 'set'
  type?: string; // tên toán tử AG Grid
  filter?: unknown; // giá trị
  filterTo?: unknown; // cận trên (inRange số)
  dateFrom?: string | null;
  dateTo?: string | null;
  values?: unknown[]; // set filter
}

/** Mục filterModel của AG Grid: hoặc điều kiện đơn, hoặc tổ hợp operator + conditions[]. */
interface MucLocAg extends DieuKienAg {
  operator?: 'AND' | 'OR';
  condition1?: DieuKienAg;
  condition2?: DieuKienAg;
  conditions?: DieuKienAg[];
}

const OP_SO_NGAY: Record<string, string> = {
  equals: 'eq',
  notEqual: 'ne',
  lessThan: 'lt',
  lessThanOrEqual: 'le',
  greaterThan: 'gt',
  greaterThanOrEqual: 'ge',
  inRange: 'inRange',
};

const OP_TEXT = new Set([
  'contains',
  'notContains',
  'equals',
  'notEqual',
  'startsWith',
  'endsWith',
]);

/** Đổi một điều kiện đơn AG Grid → LocCot backend (null nếu không hỗ trợ). */
function dieuKien(d: DieuKienAg): LocCot | null {
  const ft = d.filterType ?? 'text';
  if (ft === 'text') {
    if (!d.type || !OP_TEXT.has(d.type)) return null;
    if (d.filter == null || d.filter === '') return null;
    return { loai: 'text', toanTu: d.type, gia_tri: d.filter };
  }
  if (ft === 'number') {
    const op = d.type ? OP_SO_NGAY[d.type] : undefined;
    if (!op) return null;
    if (op === 'inRange') {
      if (d.filter == null || d.filterTo == null) return null;
      return { loai: 'number', toanTu: 'inRange', gia_tri: d.filter, gia_tri_den: d.filterTo };
    }
    if (d.filter == null) return null;
    return { loai: 'number', toanTu: op, gia_tri: d.filter };
  }
  if (ft === 'date') {
    const op = d.type ? OP_SO_NGAY[d.type] : undefined;
    if (!op) return null;
    if (op === 'inRange') {
      if (!d.dateFrom || !d.dateTo) return null;
      return { loai: 'date', toanTu: 'inRange', gia_tri: d.dateFrom, gia_tri_den: d.dateTo };
    }
    if (!d.dateFrom) return null;
    return { loai: 'date', toanTu: op, gia_tri: d.dateFrom };
  }
  if (ft === 'set') {
    const vals = d.values ?? (Array.isArray(d.filter) ? (d.filter as unknown[]) : undefined);
    if (!vals) return null;
    return { loai: 'set', toanTu: 'in', gia_tri: vals };
  }
  return null;
}

/** Ánh xạ filterModel AG Grid (api.getFilterModel()) → locModel backend. */
export function agFilterToLocModel(
  filterModel: Record<string, MucLocAg> | null | undefined,
): Record<string, LocCot> {
  const out: Record<string, LocCot> = {};
  if (!filterModel) return out;
  for (const [cot, muc] of Object.entries(filterModel)) {
    if (!muc) continue;
    // Tổ hợp 2 điều kiện (AG Grid: operator + conditions[] hoặc condition1/condition2).
    const conds = muc.conditions ?? [muc.condition1, muc.condition2].filter(Boolean) as DieuKienAg[];
    if (muc.operator && conds && conds.length >= 2) {
      const d1 = dieuKien(conds[0]);
      const d2 = dieuKien(conds[1]);
      if (d1 && d2) {
        out[cot] = { noi: muc.operator, dieuKien1: d1, dieuKien2: d2, loai: d1.loai };
        continue;
      }
      const chiMot = d1 ?? d2;
      if (chiMot) out[cot] = chiMot;
      continue;
    }
    const lc = dieuKien(muc);
    if (lc) out[cot] = lc;
  }
  return out;
}

/** Trạng thái cột AG Grid (api.getColumnState()) — chỉ phần cần cho sắp xếp. */
export interface TrangThaiCotAg {
  colId: string;
  sort?: 'asc' | 'desc' | null;
  sortIndex?: number | null;
}

/** Ánh xạ trạng thái cột AG Grid → sapModel backend (giữ thứ tự sortIndex). */
export function agSortToSapModel(colState: TrangThaiCotAg[] | null | undefined): SapCot[] {
  if (!colState) return [];
  return colState
    .filter((c) => c.sort === 'asc' || c.sort === 'desc')
    .sort((a, b) => (a.sortIndex ?? 0) - (b.sortIndex ?? 0))
    .map((c) => ({ cot: c.colId, chieu: c.sort as 'asc' | 'desc' }));
}

/** Gộp bộ lọc CỐ ĐỊNH (vd phạm vi duAnId/thuMucId) đè lên locModel đã dựng từ lưới. */
export function gopLocCoDinh(
  loc: Record<string, LocCot>,
  coDinh?: Record<string, LocCot>,
): Record<string, LocCot> {
  if (!coDinh) return loc;
  return { ...loc, ...coDinh };
}

/** Gộp lọc theo cột (set) ngoài lưới vào locModel (vd các ô Select loại 'set'). */
export function gopLocSet(
  loc: Record<string, LocCot>,
  locSet: Record<string, unknown[]>,
): Record<string, LocCot> {
  const out = { ...loc };
  for (const [cot, vals] of Object.entries(locSet)) {
    if (vals && vals.length > 0) out[cot] = { loai: 'set', toanTu: 'in', gia_tri: vals };
    else delete out[cot];
  }
  return out;
}

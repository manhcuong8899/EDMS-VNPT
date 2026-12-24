// Logic THUẦN cho trình soạn luồng quy trình (admin cấu hình trên UI — KHÔNG hard-code).
// Dựng payload bước (làm sạch trường theo kiểu phân giải — chống Mass Assignment) + dựng
// tuyến chuyển tiếp tuyến tính (start → b1 → … → bn → kết thúc). Kiểm thử độc lập, không React.
import type {
  CheDoBuoc,
  KieuPhanGiai,
  LoaiBuoc,
  ThemBuocInput,
  ThemChuyenTiepInput,
} from '../../api/quytrinh';

/** Một bước đang soạn trên UI (chưa gửi — có tempId để nối tuyến cục bộ). */
export interface BuocSoan {
  tempId: string;
  thuTu: number;
  ten: string;
  loaiBuoc: LoaiBuoc;
  cheDo: CheDoBuoc;
  hanNgay: number;
  kieuPhanGiai: KieuPhanGiai;
  vaiTroDuAnId?: number | null;
  nguoiDungId?: number | null;
  chucDanhId?: number | null;
  donViId?: number | null;
  quyenMa?: string | null;
  nguoiDuPhongId?: number | null;
}

/** Trường định danh bắt buộc theo từng kiểu phân giải (để kiểm hợp lệ + làm sạch). */
export const TRUONG_THEO_KIEU: Record<KieuPhanGiai, (keyof BuocSoan)[]> = {
  ROLE: ['vaiTroDuAnId'],
  USER: ['nguoiDungId'],
  ORG_POSITION: ['chucDanhId', 'donViId'],
  REL_TO_SUBMITTER: ['chucDanhId'],
  PROJECT_ORG: ['chucDanhId'],
};

/**
 * Dựng payload ThemBuoc — CHỈ giữ trường định danh khớp kiểu phân giải, các trường khác đặt
 * null (danh sách trường được phép — chống Mass Assignment, BR). nguoiDuPhongId luôn giữ.
 */
export function dungPayloadBuoc(b: BuocSoan): ThemBuocInput {
  const giu = new Set<keyof BuocSoan>(TRUONG_THEO_KIEU[b.kieuPhanGiai] ?? []);
  const lay = (k: keyof BuocSoan): number | null =>
    giu.has(k) ? ((b[k] as number | null | undefined) ?? null) : null;
  return {
    thuTu: b.thuTu,
    ten: b.ten.trim(),
    loaiBuoc: b.loaiBuoc,
    cheDo: b.cheDo,
    hanNgay: b.hanNgay,
    kieuPhanGiai: b.kieuPhanGiai,
    vaiTroDuAnId: lay('vaiTroDuAnId'),
    nguoiDungId: lay('nguoiDungId'),
    chucDanhId: lay('chucDanhId'),
    donViId: lay('donViId'),
    quyenMa: b.quyenMa?.trim() ? b.quyenMa.trim() : null,
    nguoiDuPhongId: b.nguoiDuPhongId ?? null,
  };
}

/**
 * Dựng tuyến chuyển tiếp TUYẾN TÍNH cho một danh sách ID bước ĐÃ TẠO (đúng thứ tự):
 *   null → b1 (bắt đầu), b1 → b2, …, b(n-1) → bn, bn → null (kết thúc), tất cả ketQua=PASS.
 * Trả rỗng khi không có bước. Dùng khi admin chọn luồng tuần tự mặc định.
 */
export function dungTuyenTuyenTinh(buocIds: number[]): ThemChuyenTiepInput[] {
  if (buocIds.length === 0) return [];
  const out: ThemChuyenTiepInput[] = [];
  out.push({ tuBuocId: null, denBuocId: buocIds[0], ketQua: 'PASS' });
  for (let i = 0; i < buocIds.length - 1; i++) {
    out.push({ tuBuocId: buocIds[i], denBuocId: buocIds[i + 1], ketQua: 'PASS' });
  }
  out.push({ tuBuocId: buocIds[buocIds.length - 1], denBuocId: null, ketQua: 'PASS' });
  return out;
}

/** Kết quả kiểm hợp lệ của một luồng đang soạn. */
export interface KetQuaKiemLuong {
  hopLe: boolean;
  loi: string[];
}

/** Kiểm hợp lệ luồng trước khi lưu: có bước, tên bước, thứ tự duy nhất, đủ trường phân giải. */
export function kiemTraLuong(buoc: BuocSoan[]): KetQuaKiemLuong {
  const loi: string[] = [];
  if (buoc.length === 0) loi.push('Luồng phải có ít nhất một bước.');
  const thuTuDaCo = new Set<number>();
  for (const b of buoc) {
    if (!b.ten.trim()) loi.push(`Bước thứ tự ${b.thuTu}: thiếu tên.`);
    if (b.hanNgay <= 0) loi.push(`Bước "${b.ten || b.thuTu}": hạn ngày phải lớn hơn 0.`);
    if (thuTuDaCo.has(b.thuTu)) loi.push(`Trùng thứ tự bước ${b.thuTu}.`);
    thuTuDaCo.add(b.thuTu);
    const canh = TRUONG_THEO_KIEU[b.kieuPhanGiai] ?? [];
    for (const truong of canh) {
      if (b[truong] == null) {
        loi.push(`Bước "${b.ten || b.thuTu}": thiếu cấu hình người thực hiện (${String(truong)}).`);
      }
    }
  }
  return { hopLe: loi.length === 0, loi };
}

/** Sắp xếp bước theo thứ tự tăng dần (phục vụ hiển thị + dựng tuyến). */
export function sapXepBuoc(buoc: BuocSoan[]): BuocSoan[] {
  return [...buoc].sort((a, b) => a.thuTu - b.thuTu);
}

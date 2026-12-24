// Logic THUẦN: xác định hành động được phép trên một nhiệm vụ theo LOẠI BƯỚC + QUYỀN.
// Chỉ để ẩn/hiện nút trên UI — máy chủ VẪN kiểm quyền (PERM) + chủ sở hữu nhiệm vụ (BR-06/07).
// Ánh xạ PERM theo handler.KetLuan: PASS/PASS_NOTE ⇒ PERM.II.3.APPROVE_PASS; RETURN ⇒ PERM.II.3.RETURN.
import type { KetLuanNhiemVu, LoaiBuoc } from '../../api/quytrinh';

export interface HanhDongBuoc {
  /** Mã kết luận gửi lên máy chủ. */
  ketLuan: KetLuanNhiemVu;
  /** Nhãn hiển thị (theo loại bước). */
  nhan: string;
  /** Quyền PERM yêu cầu (máy chủ kiểm thật). */
  quyen: string;
  /** Kiểu nút (primary cho hành động thuận; danger cho trả lại). */
  loai: 'primary' | 'default' | 'danger';
  /** Bắt buộc nhập ý kiến khi gửi. */
  batBuocYKien: boolean;
}

/** Tất cả hành động khả dĩ của một bước theo loại (chưa lọc quyền). */
export function hanhDongTheoBuoc(loaiBuoc: LoaiBuoc): HanhDongBuoc[] {
  const dong = loaiBuoc === 'APPROVE' ? 'Phê duyệt' : 'Kiểm tra đạt';
  return [
    {
      ketLuan: 'PASS',
      nhan: dong,
      quyen: 'PERM.II.3.APPROVE_PASS',
      loai: 'primary',
      batBuocYKien: false,
    },
    {
      ketLuan: 'PASS_NOTE',
      nhan: 'Đạt kèm ý kiến',
      quyen: 'PERM.II.3.APPROVE_PASS',
      loai: 'default',
      batBuocYKien: true,
    },
    {
      ketLuan: 'RETURN',
      nhan: 'Trả lại',
      quyen: 'PERM.II.3.RETURN',
      loai: 'danger',
      batBuocYKien: true,
    },
  ];
}

/**
 * Lọc hành động theo tập quyền của người dùng (ẩn khi thiếu quyền). `co` trả true nếu có quyền.
 * Nhiệm vụ không ở trạng thái OPEN ⇒ không có hành động nào.
 */
export function hanhDongChoPhep(
  loaiBuoc: LoaiBuoc,
  trangThaiNhiemVu: string,
  co: (quyen: string) => boolean,
): HanhDongBuoc[] {
  if (trangThaiNhiemVu !== 'OPEN') return [];
  return hanhDongTheoBuoc(loaiBuoc).filter((h) => co(h.quyen));
}

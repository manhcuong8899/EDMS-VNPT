// Cấu hình menu điều hướng theo phân hệ (BA-03 §1.2). Mỗi mục khai báo quyền yêu cầu
// (PERM.* — BA-04). Menu lọc theo quyền máy chủ trả về: ẩn mục không có quyền.
// LƯU Ý: ẩn menu KHÔNG phải bảo mật — kiểm quyền thật ở máy chủ (BA-03 §1.3).
import { coQuyen, type TapQuyen } from '../auth/permissions';

export interface MucMenu {
  key: string;
  /** Đường dẫn route; nhóm cha không có path. */
  path?: string;
  nhan: string;
  /** Tên icon AntD (ánh xạ ở component); để chuỗi để tách khỏi phụ thuộc UI. */
  icon?: string;
  /** Quyền yêu cầu (bất kỳ). Rỗng/không có = luôn hiện (vd trang cá nhân SELF). */
  quyen?: string[];
  con?: MucMenu[];
}

// Cây menu đợt 1. Nhiều trang là placeholder ở slice này (route tồn tại, nội dung sau).
export const MENU: MucMenu[] = [
  { key: 'dashboard', path: '/', nhan: 'Trang làm việc', icon: 'dashboard' },
  { key: 'viec-cua-toi', path: '/viec-cua-toi', nhan: 'Việc của tôi', icon: 'profile', quyen: ['PERM.II.2.VIEW'] },
  {
    key: 'ho-so',
    nhan: 'Hồ sơ dự án',
    icon: 'folder',
    con: [
      { key: 'du-an', path: '/ho-so/du-an', nhan: 'Dự án', quyen: ['PERM.I.1.VIEW'] },
      { key: 'tai-lieu', path: '/ho-so/tai-lieu', nhan: 'Tài liệu', quyen: ['PERM.I.6.VIEW'] },
      { key: 'bo-ho-so', path: '/ho-so/bo-ho-so', nhan: 'Bộ hồ sơ', quyen: ['PERM.I.5.VIEW'] },
    ],
  },
  {
    key: 'quy-trinh',
    nhan: 'Kiểm tra – Phê duyệt',
    icon: 'audit',
    con: [
      { key: 'trinh', path: '/quy-trinh/trinh', nhan: 'Trình hồ sơ', quyen: ['PERM.II.1.SUBMIT', 'PERM.II.1.RESUBMIT'] },
      { key: 'cau-hinh-luong', path: '/quy-trinh/cau-hinh', nhan: 'Cấu hình luồng', quyen: ['PERM.IV.1.VIEW', 'PERM.IV.1.CREATE', 'PERM.IV.1.UPDATE'] },
      { key: 'phat-hanh', path: '/quy-trinh/phat-hanh', nhan: 'Phát hành', quyen: ['PERM.III.1.VIEW', 'PERM.III.3.VIEW', 'PERM.III.4.VIEW'] },
    ],
  },
  {
    key: 'quan-tri',
    nhan: 'Quản trị',
    icon: 'setting',
    con: [
      { key: 'nguoi-dung', path: '/quan-tri/nguoi-dung', nhan: 'Người dùng', quyen: ['PERM.VII.1.VIEW'] },
      { key: 'nhom', path: '/quan-tri/nhom', nhan: 'Nhóm người dùng', quyen: ['PERM.VII.2.VIEW'] },
      { key: 'vai-tro', path: '/quan-tri/vai-tro', nhan: 'Vai trò & quyền', quyen: ['PERM.VII.3.VIEW', 'PERM.VII.8.VIEW'] },
      { key: 'to-chuc', path: '/quan-tri/to-chuc', nhan: 'Cơ cấu tổ chức', quyen: ['PERM.VI.14.VIEW'] },
      { key: 'danh-muc', path: '/quan-tri/danh-muc', nhan: 'Danh mục dùng chung', quyen: ['PERM.VI.8.VIEW'] },
      { key: 'nhat-ky', path: '/quan-tri/nhat-ky', nhan: 'Nhật ký', quyen: ['PERM.VII.4.VIEW'] },
      { key: 'tham-so', path: '/quan-tri/tham-so', nhan: 'Tham số hệ thống', quyen: ['PERM.VII.5.VIEW'] },
    ],
  },
];

/**
 * Lọc menu theo tập quyền: giữ mục lá nếu có quyền (hoặc không yêu cầu quyền);
 * giữ mục cha nếu còn ít nhất một con hiển thị.
 */
export function locMenuTheoQuyen(muc: MucMenu[], tap: TapQuyen): MucMenu[] {
  const out: MucMenu[] = [];
  for (const m of muc) {
    if (m.con && m.con.length > 0) {
      const con = locMenuTheoQuyen(m.con, tap);
      if (con.length > 0) out.push({ ...m, con });
    } else if (coQuyen(tap, m.quyen)) {
      out.push({ ...m });
    }
  }
  return out;
}

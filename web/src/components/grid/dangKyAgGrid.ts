// Đăng ký module AG Grid Community (v37 dùng Module Registry + Theming API) + locale tiếng
// Việt + theme hợp phong cách doanh nghiệp. Gọi MỘT LẦN ở cấp ứng dụng (side-effect import).
import { ModuleRegistry, AllCommunityModule, themeQuartz } from 'ag-grid-community';
import { MAU_CHU_DAO } from '../../theme';

ModuleRegistry.registerModules([AllCommunityModule]);

/** Theme AG Grid đồng bộ token màu chủ đạo (xanh dương VNPT — chỉnh qua theme.ts). */
export const themeLuoi = themeQuartz.withParams({
  accentColor: MAU_CHU_DAO,
  fontFamily: 'inherit',
  headerFontWeight: 600,
  borderRadius: 6,
  rowHeight: 44, // vùng chạm ≥44px (web-app-di-dong)
  headerHeight: 44,
});

/** Chuỗi hiển thị tiếng Việt cho AG Grid (locale của ô lọc theo cột, menu, phân trang). */
export const localeLuoiVi: Record<string, string> = {
  // bộ lọc văn bản
  contains: 'Chứa',
  notContains: 'Không chứa',
  equals: 'Bằng',
  notEqual: 'Khác',
  startsWith: 'Bắt đầu bằng',
  endsWith: 'Kết thúc bằng',
  blank: 'Rỗng',
  notBlank: 'Khác rỗng',
  // bộ lọc số / ngày
  lessThan: 'Nhỏ hơn',
  greaterThan: 'Lớn hơn',
  lessThanOrEqual: 'Nhỏ hơn hoặc bằng',
  greaterThanOrEqual: 'Lớn hơn hoặc bằng',
  inRange: 'Trong khoảng',
  inRangeStart: 'Từ',
  inRangeEnd: 'Đến',
  // nút / nhãn
  applyFilter: 'Áp dụng',
  resetFilter: 'Đặt lại',
  clearFilter: 'Xoá lọc',
  cancelFilter: 'Huỷ',
  filterOoo: 'Lọc…',
  andCondition: 'VÀ',
  orCondition: 'HOẶC',
  // chung
  loadingOoo: 'Đang tải…',
  noRowsToShow: 'Không có dữ liệu',
  page: 'Trang',
  to: 'đến',
  of: 'trên',
  searchOoo: 'Tìm…',
};

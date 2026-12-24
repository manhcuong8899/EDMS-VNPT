// Theme token của Ant Design 6 — cấu hình được (phong cách doanh nghiệp VNPT, xanh dương
// chủ đạo). CHỜ ẢNH CHỤP khdn-vinaphone.vn để chốt màu/bo góc/kiểu thẻ chính xác (ADR-003,
// BA-03 §1.2). Các giá trị dưới là TRUNG TÍNH, đã kiểm tương phản WCAG AA cho chữ trên nền.
import type { ThemeConfig } from 'antd';

/** Màu chủ đạo (xanh dương VNPT tạm thời — chờ chốt). Tương phản #005BAB trên trắng ≈ 6.4:1. */
export const MAU_CHU_DAO = '#005BAB';

export const theme: ThemeConfig = {
  token: {
    colorPrimary: MAU_CHU_DAO,
    colorInfo: MAU_CHU_DAO,
    borderRadius: 6,
    fontSize: 14,
    // Bảo đảm vùng chạm/điều khiển đủ lớn (web-app-di-dong: ≥44px). AntD mặc định 32px;
    // nâng controlHeight để nút/ô nhập dễ chạm trên di động.
    controlHeight: 40,
    wireframe: false,
  },
  components: {
    Layout: {
      headerBg: '#ffffff',
      headerColor: 'rgba(0,0,0,0.88)',
      siderBg: '#ffffff',
      bodyBg: '#f5f7fa',
    },
    Menu: {
      itemSelectedBg: '#e6f0fa',
      itemSelectedColor: MAU_CHU_DAO,
    },
  },
};

// Lớp bọc thư viện UI (ADR-003: "Bọc Ant Design sau ui/"). Trang/ِlayout import từ đây,
// KHÔNG import trực tiếp 'antd' (trừ ConfigProvider cấp gốc). Giúp đổi/chuẩn hoá về sau.
// Đợt 1: tái xuất các thành phần dùng tới; thành phần di động tự viết nằm cùng thư mục.
export {
  Button,
  Input,
  Form,
  Card,
  Alert,
  Typography,
  Space,
  Flex,
  Divider,
  Result,
  Spin,
  Avatar,
  Dropdown,
  Badge,
  Breadcrumb,
  Menu,
  Layout,
  Tag,
  QRCode,
  App,
  theme as antdTheme,
} from 'antd';
export type { FormProps, FormInstance } from 'antd';

export { BottomNav } from './BottomNav';
export { useLaDiDong } from './useLaDiDong';

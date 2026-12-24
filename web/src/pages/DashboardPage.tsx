// MH-02: Trang làm việc (khung rỗng + placeholder khu vực). Nội dung số liệu ở slice sau.
import { Card, Typography, Space, Flex } from '../components/ui';
import { useAuth } from '../auth/AuthContext';

const { Title, Text } = Typography;

const KHU_VUC = [
  { ten: 'Việc của tôi', mo: 'Hồ sơ cần xử lý, đã xử lý, hồ sơ tôi lập (II.2)' },
  { ten: 'Quản trị', mo: 'Người dùng, nhóm, vai trò & quyền, tổ chức (VII)' },
  { ten: 'Hồ sơ', mo: 'Dự án, tài liệu, bộ hồ sơ (I)' },
  { ten: 'Quy trình', mo: 'Trình, duyệt, phát hành (II/III)' },
];

export function DashboardPage() {
  const { nguoiDung } = useAuth();
  return (
    <Space direction="vertical" size="large" style={{ width: '100%' }}>
      <div>
        <Title level={3} style={{ marginBottom: 4 }}>
          Xin chào, {nguoiDung?.hoTen ?? nguoiDung?.tenDangNhap}
        </Title>
        <Text type="secondary">
          Khung giao diện đợt 1. Các khu vực dưới là placeholder, sẽ hoàn thiện ở các slice sau.
        </Text>
      </div>
      <Flex wrap gap={16}>
        {KHU_VUC.map((k) => (
          <Card key={k.ten} title={k.ten} style={{ flex: '1 1 260px', minWidth: 240 }}>
            <Text type="secondary">{k.mo}</Text>
          </Card>
        ))}
      </Flex>
    </Space>
  );
}

// Trang giữ chỗ cho các màn hình chưa hiện thực ở slice này (route tồn tại, nội dung sau).
import { Result, Typography } from '../components/ui';

export function PlaceholderPage({ ten }: { ten: string }) {
  return (
    <Result
      status="info"
      title={ten}
      subTitle="Màn hình này thuộc các slice sau (lưới AG Grid, trình xem, duyệt…). Khung điều hướng đã sẵn sàng."
      extra={<Typography.Text type="secondary">EDMS — đợt 1</Typography.Text>}
    />
  );
}

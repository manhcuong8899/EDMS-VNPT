// Nhánh OTP đối tác (CAN_OTP): nhập mã OTP gửi qua email, có nút gửi lại.
import { useState } from 'react';
import { Form, Input, Button, Alert, Space, Typography } from '../../components/ui';
import * as authApi from '../../api/auth';
import { ApiError } from '../../api/client';
import { vi } from '../../i18n';

const { Text } = Typography;

export function NhapOTP({
  tenDangNhap,
  onXong,
  onQuayLai,
  onThongBao,
}: {
  tenDangNhap: string;
  onXong: () => Promise<void>;
  onQuayLai: () => void;
  onThongBao: (m: string) => void;
}) {
  const [dangGui, setDangGui] = useState(false);
  const [loi, setLoi] = useState<string | null>(null);

  async function nop(gt: { code: string }) {
    setLoi(null);
    setDangGui(true);
    try {
      await authApi.xacThucOTP(tenDangNhap, gt.code.trim());
      await onXong();
    } catch (e) {
      setLoi(
        e instanceof ApiError
          ? e.maLoi === 'OTP_SAI'
            ? 'Mã OTP không đúng hoặc đã hết hạn.'
            : e.detail
          : 'Không kết nối được máy chủ.',
      );
      setDangGui(false);
    }
  }

  async function guiLai() {
    try {
      await authApi.yeuCauOTP(tenDangNhap);
      onThongBao('Đã gửi lại mã OTP.');
    } catch (e) {
      setLoi(e instanceof ApiError ? e.detail : 'Không gửi lại được mã.');
    }
  }

  return (
    <Space direction="vertical" size="middle" style={{ width: '100%' }}>
      <div>
        <Text strong>{vi.xacThucOTP}</Text>
        <br />
        <Text type="secondary">{vi.otpHuongDan}</Text>
      </div>
      {loi && <Alert type="error" showIcon message={loi} role="alert" />}
      <Form layout="vertical" onFinish={nop} disabled={dangGui}>
        <Form.Item label={vi.maXacThuc} name="code" rules={[{ required: true, message: vi.maXacThuc }]}>
          <Input
            size="large"
            autoFocus
            inputMode="numeric"
            autoComplete="one-time-code"
            placeholder="000000"
            aria-label={vi.maXacThuc}
          />
        </Form.Item>
        <Button type="primary" htmlType="submit" size="large" block loading={dangGui}>
          {vi.xacMinh}
        </Button>
      </Form>
      <Space>
        <Button type="link" onClick={guiLai}>
          {vi.guiLaiOTP}
        </Button>
        <Button type="link" onClick={onQuayLai}>
          Quay lại
        </Button>
      </Space>
    </Space>
  );
}

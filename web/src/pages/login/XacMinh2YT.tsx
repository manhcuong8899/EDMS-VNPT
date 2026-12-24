// Bước 2 — xác minh yếu tố thứ hai (TOTP hoặc mã khôi phục).
import { useState } from 'react';
import { Form, Input, Button, Alert, Space, Typography } from '../../components/ui';
import * as authApi from '../../api/auth';
import { ApiError } from '../../api/client';
import type { PhuongThuc2YT } from '../../api/types';
import { vi } from '../../i18n';

const { Text } = Typography;

export function XacMinh2YT({
  thachThuc,
  phuongThuc,
  onXong,
  onQuayLai,
}: {
  thachThuc: string;
  phuongThuc: PhuongThuc2YT[];
  onXong: () => Promise<void>;
  onQuayLai: () => void;
}) {
  const coTOTP = phuongThuc.includes('TOTP');
  const [dungKhoiPhuc, setDungKhoiPhuc] = useState(!coTOTP);
  const [dangGui, setDangGui] = useState(false);
  const [loi, setLoi] = useState<string | null>(null);

  async function nop(gt: { code: string }) {
    setLoi(null);
    setDangGui(true);
    try {
      const pt: PhuongThuc2YT = dungKhoiPhuc ? 'RECOVERY' : 'TOTP';
      await authApi.xacMinh2YT(thachThuc, pt, gt.code.trim());
      await onXong();
    } catch (e) {
      setLoi(e instanceof ApiError ? thongBao(e) : 'Không kết nối được máy chủ.');
      setDangGui(false);
    }
  }

  return (
    <Space direction="vertical" size="middle" style={{ width: '100%' }}>
      <div>
        <Text strong>{vi.xacThucHaiYeuTo}</Text>
        <br />
        <Text type="secondary">{dungKhoiPhuc ? vi.maKhoiPhuc : vi.nhapMaTOTP}</Text>
      </div>
      {loi && <Alert type="error" showIcon message={loi} role="alert" />}
      <Form layout="vertical" onFinish={nop} disabled={dangGui}>
        <Form.Item
          label={dungKhoiPhuc ? vi.maKhoiPhuc : vi.maXacThuc}
          name="code"
          rules={[{ required: true, message: vi.maXacThuc }]}
        >
          <Input
            size="large"
            autoFocus
            autoComplete="one-time-code"
            inputMode={dungKhoiPhuc ? 'text' : 'numeric'}
            placeholder={dungKhoiPhuc ? 'XXXX-XXXX' : '000000'}
            aria-label={vi.maXacThuc}
          />
        </Form.Item>
        <Button type="primary" htmlType="submit" size="large" block loading={dangGui}>
          {vi.xacMinh}
        </Button>
      </Form>
      <Space>
        {coTOTP && (
          <Button type="link" onClick={() => setDungKhoiPhuc((v) => !v)}>
            {dungKhoiPhuc ? vi.dungUngDung : vi.dungMaKhoiPhuc}
          </Button>
        )}
        <Button type="link" onClick={onQuayLai}>
          Quay lại
        </Button>
      </Space>
    </Space>
  );
}

function thongBao(e: ApiError): string {
  switch (e.maLoi) {
    case 'YEU_TO_THU_HAI_SAI':
      return 'Mã xác thực không đúng. Kiểm tra lại đồng hồ thiết bị hoặc dùng mã khôi phục.';
    case 'THACH_THUC_SAI':
      return 'Phiên đăng nhập đã hết hạn. Vui lòng đăng nhập lại.';
    case 'TAI_KHOAN_KHOA':
      return 'Tài khoản bị khoá do nhập sai nhiều lần. Liên hệ quản trị.';
    default:
      return e.detail;
  }
}

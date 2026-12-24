// MH-04 (phần đổi mật khẩu) + buộc đổi lần đầu (tài khoản quantri). Một cột.
import { useState } from 'react';
import { useNavigate } from 'react-router-dom';
import { Card, Form, Input, Button, Alert, Typography, Space, App } from '../components/ui';
import { useAuth } from '../auth/AuthContext';
import * as authApi from '../api/auth';
import { ApiError } from '../api/client';
import { vi } from '../i18n';

const { Title, Text } = Typography;

export function ChangePasswordPage() {
  const { nguoiDung, taiLaiPhien } = useAuth();
  const nav = useNavigate();
  const { message } = App.useApp();
  const [dangGui, setDangGui] = useState(false);
  const [loi, setLoi] = useState<string | null>(null);
  const [form] = Form.useForm();

  const batBuoc = nguoiDung?.phaiDoiMk ?? false;

  async function nop(gt: { matKhauCu: string; matKhauMoi: string; nhapLai: string }) {
    setLoi(null);
    setDangGui(true);
    try {
      await authApi.doiMatKhau(gt.matKhauCu, gt.matKhauMoi);
      await taiLaiPhien();
      message.success('Đổi mật khẩu thành công.');
      nav('/', { replace: true });
    } catch (e) {
      if (e instanceof ApiError) {
        const theoTruong = e.loiTheoTruong();
        if (Object.keys(theoTruong).length > 0) {
          form.setFields(
            Object.entries(theoTruong).map(([name, msg]) => ({ name, errors: [msg] })),
          );
        } else {
          setLoi(e.maLoi === 'MAT_KHAU_YEU' ? e.detail : e.detail);
        }
      } else {
        setLoi('Không kết nối được máy chủ.');
      }
      setDangGui(false);
    }
  }

  return (
    <div style={{ maxWidth: 440, margin: batBuoc ? '0 auto' : 0, paddingTop: batBuoc ? 48 : 0 }}>
      <Card>
        <Space direction="vertical" size="large" style={{ width: '100%' }}>
          <div>
            <Title level={4} style={{ marginBottom: 4 }}>
              {vi.doiMatKhau}
            </Title>
            {batBuoc && <Text type="warning">{vi.doiMatKhauLanDau}</Text>}
          </div>
          {loi && <Alert type="error" showIcon message={loi} role="alert" />}
          <Form form={form} layout="vertical" onFinish={nop} disabled={dangGui} requiredMark="optional">
            <Form.Item
              label={vi.matKhauCu}
              name="matKhauCu"
              rules={[{ required: true, message: vi.matKhauCu }]}
            >
              <Input.Password size="large" autoComplete="current-password" aria-label={vi.matKhauCu} />
            </Form.Item>
            <Form.Item
              label={vi.matKhauMoi}
              name="matKhauMoi"
              rules={[{ required: true, message: vi.matKhauMoi }, { min: 10, message: 'Tối thiểu 10 ký tự.' }]}
            >
              <Input.Password size="large" autoComplete="new-password" aria-label={vi.matKhauMoi} />
            </Form.Item>
            <Form.Item
              label={vi.nhapLaiMatKhauMoi}
              name="nhapLai"
              dependencies={['matKhauMoi']}
              rules={[
                { required: true, message: vi.nhapLaiMatKhauMoi },
                ({ getFieldValue }) => ({
                  validator(_, value) {
                    if (!value || getFieldValue('matKhauMoi') === value) return Promise.resolve();
                    return Promise.reject(new Error(vi.khongKhopMatKhau));
                  },
                }),
              ]}
            >
              <Input.Password size="large" autoComplete="new-password" aria-label={vi.nhapLaiMatKhauMoi} />
            </Form.Item>
            <Button type="primary" htmlType="submit" size="large" block loading={dangGui}>
              {vi.doiMatKhau}
            </Button>
          </Form>
        </Space>
      </Card>
    </div>
  );
}

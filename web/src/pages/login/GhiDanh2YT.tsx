// Luồng GHI_DANH_2YT: hướng dẫn ghi danh TOTP (QR + khoá), nhập mã xác minh, nhận mã khôi phục.
import { useEffect, useState } from 'react';
import { Form, Input, Button, Alert, Space, Typography, QRCode, Card } from '../../components/ui';
import * as authApi from '../../api/auth';
import { ApiError } from '../../api/client';
import { vi } from '../../i18n';

const { Text, Paragraph } = Typography;

type Giai = 'TAI_QR' | 'NHAP_MA' | 'MA_KHOI_PHUC';

export function GhiDanh2YT({
  thachThuc,
  onXong,
  onQuayLai,
}: {
  thachThuc: string;
  onXong: () => Promise<void>;
  onQuayLai: () => void;
}) {
  const [giai, setGiai] = useState<Giai>('TAI_QR');
  const [otpauth, setOtpauth] = useState('');
  const [yeuToId, setYeuToId] = useState<number | null>(null);
  const [maKhoiPhuc, setMaKhoiPhuc] = useState<string[]>([]);
  const [loi, setLoi] = useState<string | null>(null);
  const [dangGui, setDangGui] = useState(false);

  useEffect(() => {
    let huy = false;
    (async () => {
      try {
        const kq = await authApi.batDauGhiDanhTOTP({ thachThuc });
        if (huy) return;
        setOtpauth(kq.otpauthUri);
        setYeuToId(kq.yeuToId);
        setGiai('NHAP_MA');
      } catch (e) {
        if (!huy) setLoi(e instanceof ApiError ? e.detail : 'Không khởi tạo được ghi danh 2FA.');
      }
    })();
    return () => {
      huy = true;
    };
  }, [thachThuc]);

  const biMat = tachBiMat(otpauth);

  async function xacNhan(gt: { code: string }) {
    if (yeuToId == null) return;
    setLoi(null);
    setDangGui(true);
    try {
      const kq = await authApi.xacNhanGhiDanhTOTP({ yeuToId, code: gt.code.trim(), thachThuc });
      setMaKhoiPhuc(kq.maKhoiPhuc ?? []);
      setGiai('MA_KHOI_PHUC');
    } catch (e) {
      setLoi(
        e instanceof ApiError
          ? e.maLoi === 'YEU_TO_THU_HAI_SAI'
            ? 'Mã không đúng. Nhập lại mã hiện tại trên ứng dụng.'
            : e.detail
          : 'Không kết nối được máy chủ.',
      );
    } finally {
      setDangGui(false);
    }
  }

  if (giai === 'MA_KHOI_PHUC') {
    return (
      <Space direction="vertical" size="middle" style={{ width: '100%' }}>
        <Text strong>{vi.maKhoiPhuc}</Text>
        <Alert type="warning" showIcon message={vi.luuMaKhoiPhuc} />
        <Card size="small">
          <Space direction="vertical" size={4}>
            {maKhoiPhuc.map((m) => (
              <Text key={m} code copyable style={{ fontSize: 15 }}>
                {m}
              </Text>
            ))}
          </Space>
        </Card>
        <Button type="primary" size="large" block onClick={() => void onXong()}>
          {vi.daHieu}
        </Button>
      </Space>
    );
  }

  return (
    <Space direction="vertical" size="middle" style={{ width: '100%' }}>
      <Text strong>{vi.ghiDanhTOTP}</Text>
      <Paragraph type="secondary" style={{ marginBottom: 0 }}>
        {vi.ghiDanhHuongDan}
      </Paragraph>
      {loi && <Alert type="error" showIcon message={loi} role="alert" />}
      {otpauth ? (
        <>
          <div style={{ display: 'grid', placeItems: 'center' }}>
            <QRCode value={otpauth} aria-label="Mã QR ghi danh TOTP" />
          </div>
          {biMat && (
            <Text>
              {vi.khoaBiMat}: <Text code copyable>{biMat}</Text>
            </Text>
          )}
          <Form layout="vertical" onFinish={xacNhan} disabled={dangGui}>
            <Form.Item
              label={vi.maXacThuc}
              name="code"
              rules={[{ required: true, message: vi.maXacThuc }]}
            >
              <Input
                size="large"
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
        </>
      ) : (
        <Text type="secondary">{vi.dangXuLy}</Text>
      )}
      <Button type="link" onClick={onQuayLai}>
        Quay lại
      </Button>
    </Space>
  );
}

/** Lấy tham số secret từ otpauth URI để hiện khoá nhập tay. */
function tachBiMat(uri: string): string | null {
  if (!uri) return null;
  try {
    const u = new URL(uri);
    return u.searchParams.get('secret');
  } catch {
    const m = /[?&]secret=([^&]+)/.exec(uri);
    return m ? decodeURIComponent(m[1]) : null;
  }
}

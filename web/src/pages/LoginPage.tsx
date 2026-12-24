// MH-01: Đăng nhập 2 bước/2FA. Một cột, trường lớn, nút ≥44px (web-app-di-dong).
import { useState } from 'react';
import { useNavigate, useLocation } from 'react-router-dom';
import { Card, Form, Input, Button, Alert, Typography, Space, App } from '../components/ui';
import { useAuth } from '../auth/AuthContext';
import { buocTiepTheo, type BuocDangNhap } from '../auth/loginFlow';
import * as authApi from '../api/auth';
import { ApiError } from '../api/client';
import { vi } from '../i18n';
import { XacMinh2YT } from './login/XacMinh2YT';
import { GhiDanh2YT } from './login/GhiDanh2YT';
import { NhapOTP } from './login/NhapOTP';

const { Title, Text } = Typography;

export function LoginPage() {
  const { taiLaiPhien } = useAuth();
  const nav = useNavigate();
  const loc = useLocation();
  const { message } = App.useApp();
  const [buoc, setBuoc] = useState<BuocDangNhap>({ loai: 'NHAP_TAI_KHOAN' });
  const [dangGui, setDangGui] = useState(false);
  const [loiChung, setLoiChung] = useState<string | null>(null);

  const dichTu = (loc.state as { tu?: string } | null)?.tu ?? '/';

  async function hoanTatPhienMo() {
    await taiLaiPhien();
    nav(dichTu, { replace: true });
  }

  async function nopTaiKhoan(gt: { tenDangNhap: string; matKhau: string }) {
    setLoiChung(null);
    setDangGui(true);
    try {
      const kq = await authApi.dangNhap(gt.tenDangNhap.trim(), gt.matKhau);
      const b = buocTiepTheo(kq, gt.tenDangNhap.trim());
      if (b.loai === 'DA_XONG' || b.loai === 'DOI_MAT_KHAU') {
        await hoanTatPhienMo();
        return;
      }
      if (b.loai === 'NHAP_OTP') {
        try {
          await authApi.yeuCauOTP(b.tenDangNhap);
        } catch {
          /* vẫn chuyển bước nhập OTP */
        }
      }
      setBuoc(b);
    } catch (e) {
      setLoiChung(e instanceof ApiError ? thongBaoDangNhap(e) : 'Không kết nối được máy chủ.');
    } finally {
      setDangGui(false);
    }
  }

  function quayLai() {
    setBuoc({ loai: 'NHAP_TAI_KHOAN' });
    setLoiChung(null);
  }

  return (
    <div
      style={{
        minHeight: '100vh',
        display: 'grid',
        placeItems: 'center',
        padding: 16,
        paddingTop: 'max(16px, env(safe-area-inset-top))',
        background: '#f0f5fb',
      }}
    >
      <Card style={{ width: '100%', maxWidth: 420 }}>
        <Space direction="vertical" size="large" style={{ width: '100%' }}>
          <div style={{ textAlign: 'center' }}>
            <Title level={3} style={{ color: '#005BAB', marginBottom: 0 }}>
              {vi.tenHeThong}
            </Title>
            <Text type="secondary">{vi.tenDayDu}</Text>
          </div>

          {loiChung && (
            <Alert type="error" showIcon message={loiChung} role="alert" closable onClose={() => setLoiChung(null)} />
          )}

          {buoc.loai === 'NHAP_TAI_KHOAN' && (
            <Form layout="vertical" onFinish={nopTaiKhoan} requiredMark="optional" disabled={dangGui}>
              <Form.Item
                label={vi.tenDangNhap}
                name="tenDangNhap"
                rules={[{ required: true, message: vi.nhapTenDangNhap }]}
              >
                <Input
                  size="large"
                  autoComplete="username"
                  autoCapitalize="none"
                  autoCorrect="off"
                  inputMode="text"
                  placeholder={vi.nhapTenDangNhap}
                  aria-label={vi.tenDangNhap}
                />
              </Form.Item>
              <Form.Item
                label={vi.matKhau}
                name="matKhau"
                rules={[{ required: true, message: vi.nhapMatKhau }]}
              >
                <Input.Password
                  size="large"
                  autoComplete="current-password"
                  placeholder={vi.nhapMatKhau}
                  aria-label={vi.matKhau}
                />
              </Form.Item>
              <Button type="primary" htmlType="submit" size="large" block loading={dangGui}>
                {vi.tiepTuc}
              </Button>
            </Form>
          )}

          {buoc.loai === 'XAC_MINH_2YT' && (
            <XacMinh2YT
              thachThuc={buoc.thachThuc}
              phuongThuc={buoc.phuongThuc}
              onXong={hoanTatPhienMo}
              onQuayLai={quayLai}
            />
          )}

          {buoc.loai === 'GHI_DANH_2YT' && (
            <GhiDanh2YT thachThuc={buoc.thachThuc} onXong={hoanTatPhienMo} onQuayLai={quayLai} />
          )}

          {buoc.loai === 'NHAP_OTP' && (
            <NhapOTP
              tenDangNhap={buoc.tenDangNhap}
              onXong={hoanTatPhienMo}
              onQuayLai={quayLai}
              onThongBao={(m) => message.success(m)}
            />
          )}
        </Space>
      </Card>
    </div>
  );
}

function thongBaoDangNhap(e: ApiError): string {
  switch (e.maLoi) {
    case 'TAI_KHOAN_KHOA':
      return 'Tài khoản đang bị khoá hoặc chưa kích hoạt. Liên hệ quản trị để mở khoá.';
    case 'XAC_THUC_THAT_BAI':
      return 'Tên đăng nhập hoặc mật khẩu không đúng. Lưu ý: khoá tạm thời sau nhiều lần sai.';
    default:
      return e.detail;
  }
}

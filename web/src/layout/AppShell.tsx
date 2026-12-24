// Khung ứng dụng (App Shell): máy tính = sider trái + header + breadcrumb;
// di động = header gọn + BottomNav (web-app-di-dong §6). Menu lọc theo quyền.
import { useCallback, useEffect, useMemo, useState } from 'react';
import { Link, Outlet, useLocation, useNavigate } from 'react-router-dom';
import {
  DashboardOutlined,
  ProfileOutlined,
  FolderOutlined,
  AuditOutlined,
  SettingOutlined,
  BellOutlined,
  UserOutlined,
  LogoutOutlined,
  AppstoreOutlined,
} from '@ant-design/icons';
import type { ReactNode } from 'react';
import {
  Layout,
  Menu,
  Breadcrumb,
  Dropdown,
  Avatar,
  Badge,
  Button,
  Space,
  Typography,
  BottomNav,
  useLaDiDong,
} from '../components/ui';
import { useAuth } from '../auth/AuthContext';
import { MENU, locMenuTheoQuyen, type MucMenu } from './menu';
import { danhSachThongBao, moLuongThongBao } from '../api/thongbao';
import { vi } from '../i18n';

const { Header, Sider, Content } = Layout;

const ICON: Record<string, ReactNode> = {
  dashboard: <DashboardOutlined />,
  profile: <ProfileOutlined />,
  folder: <FolderOutlined />,
  audit: <AuditOutlined />,
  setting: <SettingOutlined />,
};

type ItemMenu = NonNullable<Parameters<typeof Menu>[0]['items']>[number];

function sangAntMenu(muc: MucMenu[]): ItemMenu[] {
  return muc.map((m) => {
    if (m.con && m.con.length > 0) {
      return {
        key: m.key,
        label: m.nhan,
        icon: m.icon ? ICON[m.icon] : undefined,
        children: sangAntMenu(m.con),
      } as ItemMenu;
    }
    return {
      key: m.path ?? m.key,
      label: <Link to={m.path ?? '/'}>{m.nhan}</Link>,
      icon: m.icon ? ICON[m.icon] : undefined,
    } as ItemMenu;
  });
}

export function AppShell() {
  const { nguoiDung, quyen, dangXuat } = useAuth();
  const laDiDong = useLaDiDong();
  const loc = useLocation();
  const nav = useNavigate();

  const menuLoc = useMemo(() => locMenuTheoQuyen(MENU, quyen), [quyen]);
  const itemsMenu = useMemo(() => sangAntMenu(menuLoc), [menuLoc]);

  // Số thông báo chưa đọc trên chuông: nạp ban đầu + cập nhật tức thời qua SSE (fallback im lặng).
  const [soThongBao, setSoThongBao] = useState(0);
  const napSoThongBao = useCallback(async () => {
    try {
      const kq = await danhSachThongBao(true);
      setSoThongBao(kq?.tongSo ?? 0);
    } catch {
      // bỏ qua lỗi — không chặn khung
    }
  }, []);
  useEffect(() => {
    void napSoThongBao();
    const dong = moLuongThongBao({ onThongBao: () => void napSoThongBao() });
    return dong;
  }, [napSoThongBao]);

  const navDuoi = useMemo(
    () =>
      [
        { key: 'dashboard', path: '/', nhan: vi.trangLamViec, icon: <DashboardOutlined /> },
        { key: 'viec', path: '/viec-cua-toi', nhan: 'Việc', icon: <ProfileOutlined /> },
        { key: 'thongbao', path: '/thong-bao', nhan: vi.thongBao, icon: <BellOutlined /> },
        { key: 'taikhoan', path: '/ca-nhan', nhan: vi.taiKhoan, icon: <UserOutlined /> },
      ].filter(Boolean),
    [],
  );

  const menuTaiKhoan = {
    items: [
      { key: 'ca-nhan', label: vi.thongTinCaNhan, icon: <UserOutlined /> },
      { key: 'doi-mat-khau', label: vi.doiMatKhau },
      { type: 'divider' as const },
      { key: 'dang-xuat', label: vi.dangXuat, icon: <LogoutOutlined />, danger: true },
    ],
    onClick: ({ key }: { key: string }) => {
      if (key === 'dang-xuat') void dangXuat();
      else nav('/' + key);
    },
  };

  const header = (
    <Header
      style={{
        display: 'flex',
        alignItems: 'center',
        justifyContent: 'space-between',
        padding: '0 16px',
        borderBottom: '1px solid #e8e8e8',
        paddingTop: 'env(safe-area-inset-top)',
      }}
    >
      <Link to="/" style={{ display: 'flex', alignItems: 'center', gap: 8 }} aria-label={vi.tenHeThong}>
        <AppstoreOutlined style={{ fontSize: 22, color: '#005BAB' }} aria-hidden />
        <Typography.Text strong style={{ fontSize: 18, color: '#005BAB' }}>
          {vi.tenHeThong}
        </Typography.Text>
      </Link>
      <Space size="middle">
        <Badge count={soThongBao} showZero={false}>
          <Button
            type="text"
            aria-label={vi.thongBao}
            icon={<BellOutlined style={{ fontSize: 18 }} />}
            onClick={() => nav('/thong-bao')}
          />
        </Badge>
        <Dropdown menu={menuTaiKhoan} trigger={['click']}>
          <Button type="text" style={{ height: 'auto', padding: 4 }} aria-label={vi.taiKhoan}>
            <Space>
              <Avatar size="small" icon={<UserOutlined />} />
              {!laDiDong && <span>{nguoiDung?.hoTen ?? nguoiDung?.tenDangNhap}</span>}
            </Space>
          </Button>
        </Dropdown>
      </Space>
    </Header>
  );

  // Breadcrumb đơn giản từ path (slice sau map nhãn theo route).
  const breadcrumb = (
    <Breadcrumb
      style={{ margin: '12px 0' }}
      items={[
        { title: <Link to="/">{vi.trangLamViec}</Link> },
        ...(loc.pathname !== '/'
          ? [{ title: loc.pathname.split('/').filter(Boolean).join(' / ') }]
          : []),
      ]}
    />
  );

  if (laDiDong) {
    return (
      <Layout style={{ minHeight: '100vh' }}>
        {header}
        <Content style={{ padding: 16, paddingBottom: 72 }}>
          <main id="noi-dung">
            <Outlet />
          </main>
        </Content>
        <BottomNav muc={navDuoi} />
      </Layout>
    );
  }

  return (
    <Layout style={{ minHeight: '100vh' }}>
      {header}
      <Layout>
        <Sider width={248} breakpoint="lg" collapsedWidth={0} theme="light">
          <nav aria-label={vi.menuChinh}>
            <Menu
              mode="inline"
              selectedKeys={[loc.pathname]}
              defaultOpenKeys={menuLoc.filter((m) => m.con).map((m) => m.key)}
              items={itemsMenu}
              style={{ borderInlineEnd: 0, height: '100%' }}
            />
          </nav>
        </Sider>
        <Content style={{ padding: '0 24px 24px' }}>
          {breadcrumb}
          <main id="noi-dung">
            <Outlet />
          </main>
        </Content>
      </Layout>
    </Layout>
  );
}

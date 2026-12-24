// Thanh điều hướng dưới cho biến thể di động (web-app-di-dong: BottomNav). Vùng chạm ≥44px,
// tôn trọng safe-area (notch). Chỉ hiện ≤ 5 mục chính; phần còn lại ở menu "Thêm".
import { Link, useLocation } from 'react-router-dom';
import type { ReactNode } from 'react';

export interface MucNavDuoi {
  key: string;
  path: string;
  nhan: string;
  icon: ReactNode;
}

export function BottomNav({ muc }: { muc: MucNavDuoi[] }) {
  const loc = useLocation();
  return (
    <nav
      aria-label="Điều hướng chính"
      style={{
        position: 'fixed',
        left: 0,
        right: 0,
        bottom: 0,
        zIndex: 100,
        display: 'flex',
        justifyContent: 'space-around',
        background: '#fff',
        borderTop: '1px solid #e8e8e8',
        paddingBottom: 'env(safe-area-inset-bottom)',
      }}
    >
      {muc.map((m) => {
        const chon = loc.pathname === m.path;
        return (
          <Link
            key={m.key}
            to={m.path}
            aria-current={chon ? 'page' : undefined}
            style={{
              flex: 1,
              minHeight: 56,
              display: 'flex',
              flexDirection: 'column',
              alignItems: 'center',
              justifyContent: 'center',
              gap: 2,
              fontSize: 12,
              color: chon ? '#005BAB' : 'rgba(0,0,0,0.65)',
              textDecoration: 'none',
            }}
          >
            <span aria-hidden style={{ fontSize: 20, lineHeight: 1 }}>
              {m.icon}
            </span>
            <span>{m.nhan}</span>
          </Link>
        );
      })}
    </nav>
  );
}

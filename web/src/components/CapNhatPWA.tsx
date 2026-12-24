// Thông báo có bản mới (PWA) + nhắc khi mất mạng. Dùng virtual:pwa-register/react.
// Không tự tải lại khi người dùng đang thao tác — chỉ hiện nút "Cập nhật ngay".
import { useRegisterSW } from 'virtual:pwa-register/react';
import { App } from '../components/ui';
import { useEffect } from 'react';
import { vi } from '../i18n';

export function CapNhatPWA() {
  const { notification } = App.useApp();
  const {
    needRefresh: [canLamMoi, setCanLamMoi],
    updateServiceWorker,
  } = useRegisterSW();

  useEffect(() => {
    if (!canLamMoi) return;
    const key = 'pwa-cap-nhat';
    notification.info({
      key,
      message: vi.banMoi,
      duration: 0,
      btn: (
        <button
          type="button"
          onClick={() => {
            void updateServiceWorker(true);
            setCanLamMoi(false);
            notification.destroy(key);
          }}
          style={{
            border: 'none',
            background: '#005BAB',
            color: '#fff',
            padding: '6px 14px',
            borderRadius: 6,
            minHeight: 36,
            cursor: 'pointer',
          }}
        >
          {vi.capNhatNgay}
        </button>
      ),
    });
  }, [canLamMoi, notification, setCanLamMoi, updateServiceWorker]);

  return null;
}

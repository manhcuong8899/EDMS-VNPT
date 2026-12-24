// Ngữ cảnh phiên: giữ danh tính + tập quyền trong bộ nhớ (KHÔNG lưu token — phiên ở cookie
// __Host-). Tải danh tính qua GET /auth/phien-hien-tai; 401 → coi như chưa đăng nhập.
import {
  createContext,
  useCallback,
  useContext,
  useEffect,
  useMemo,
  useRef,
  useState,
  type ReactNode,
} from 'react';
import { phienHienTai, dangXuat as apiDangXuat } from '../api/auth';
import { dangKyXuLy401, ApiError } from '../api/client';
import type { NguoiDung } from '../api/types';
import { dungTapQuyen, coQuyen, type TapQuyen } from './permissions';

interface TrangThaiAuth {
  dangTai: boolean;
  nguoiDung: NguoiDung | null;
  quyen: TapQuyen;
}

interface GiaTriAuth extends TrangThaiAuth {
  daDangNhap: boolean;
  /** Tải lại danh tính từ máy chủ (sau đăng nhập/đổi mật khẩu). */
  taiLaiPhien: () => Promise<void>;
  /** Đăng xuất: gọi API + xoá trạng thái cục bộ. */
  dangXuat: () => Promise<void>;
  /** Kiểm quyền (chỉ để ẩn/hiện UI). */
  co: (yeuCau?: string[]) => boolean;
}

const Ctx = createContext<GiaTriAuth | null>(null);

export function AuthProvider({ children }: { children: ReactNode }) {
  const [tt, setTt] = useState<TrangThaiAuth>({
    dangTai: true,
    nguoiDung: null,
    quyen: dungTapQuyen([]),
  });
  const daGan401 = useRef(false);

  const taiLaiPhien = useCallback(async () => {
    try {
      const dt = await phienHienTai();
      setTt({
        dangTai: false,
        nguoiDung: dt.nguoiDung,
        quyen: dungTapQuyen(dt.quyen),
      });
    } catch (e) {
      if (e instanceof ApiError && e.status === 401) {
        setTt({ dangTai: false, nguoiDung: null, quyen: dungTapQuyen([]) });
        return;
      }
      // Lỗi khác (mạng/máy chủ): dừng tải, coi chưa đăng nhập để không kẹt màn hình.
      setTt({ dangTai: false, nguoiDung: null, quyen: dungTapQuyen([]) });
    }
  }, []);

  const dangXuat = useCallback(async () => {
    try {
      await apiDangXuat();
    } catch {
      // bỏ qua lỗi đăng xuất — vẫn xoá trạng thái cục bộ
    }
    setTt({ dangTai: false, nguoiDung: null, quyen: dungTapQuyen([]) });
  }, []);

  // Đăng ký xử lý 401 toàn cục: về trạng thái chưa đăng nhập (ProtectedRoute điều hướng).
  useEffect(() => {
    if (daGan401.current) return;
    daGan401.current = true;
    dangKyXuLy401(() => {
      setTt({ dangTai: false, nguoiDung: null, quyen: dungTapQuyen([]) });
    });
    return () => dangKyXuLy401(null);
  }, []);

  useEffect(() => {
    void taiLaiPhien();
  }, [taiLaiPhien]);

  const giaTri = useMemo<GiaTriAuth>(
    () => ({
      ...tt,
      daDangNhap: tt.nguoiDung !== null,
      taiLaiPhien,
      dangXuat,
      co: (yeuCau) => coQuyen(tt.quyen, yeuCau),
    }),
    [tt, taiLaiPhien, dangXuat],
  );

  return <Ctx.Provider value={giaTri}>{children}</Ctx.Provider>;
}

// eslint-disable-next-line react-refresh/only-export-components -- hook đi kèm provider
export function useAuth(): GiaTriAuth {
  const v = useContext(Ctx);
  if (!v) throw new Error('useAuth phải dùng trong <AuthProvider>');
  return v;
}

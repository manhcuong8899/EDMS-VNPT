// Chọn biến thể di động bằng media query (web-app-di-dong: adaptive, không chỉ responsive).
import { useEffect, useState } from 'react';

const NGUONG_DI_DONG = '(max-width: 767px)';

export function useLaDiDong(): boolean {
  const [laDiDong, setLaDiDong] = useState<boolean>(() =>
    typeof window !== 'undefined' && 'matchMedia' in window
      ? window.matchMedia(NGUONG_DI_DONG).matches
      : false,
  );

  useEffect(() => {
    if (typeof window === 'undefined' || !('matchMedia' in window)) return;
    const mql = window.matchMedia(NGUONG_DI_DONG);
    const xuLy = (e: MediaQueryListEvent) => setLaDiDong(e.matches);
    setLaDiDong(mql.matches);
    mql.addEventListener('change', xuLy);
    return () => mql.removeEventListener('change', xuLy);
  }, []);

  return laDiDong;
}

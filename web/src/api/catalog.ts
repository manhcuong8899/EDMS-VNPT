// Danh mục quyền (registry) — phục vụ hiển thị/ánh xạ menu theo quyền.
import { api } from './client';
import { EP } from './endpoints';
import type { MoTaQuyen } from './types';

/** Lấy danh mục quyền. Có thể lọc theo phân hệ. */
export function danhMucQuyen(phanHe?: string): Promise<MoTaQuyen[]> {
  return api.get<MoTaQuyen[]>(EP.danhMucQuyen, {
    query: phanHe ? { phanHe } : undefined,
  });
}

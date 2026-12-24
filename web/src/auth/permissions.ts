// Tiện ích kiểm quyền phía client — CHỈ để ẩn/hiện giao diện. Kiểm quyền thật luôn ở máy chủ
// (BA-03 §1.3; BR-06/07). KHÔNG đặt quy tắc nghiệp vụ ở đây.

/** Tập quyền hiệu lực (mã PERM.*). */
export type TapQuyen = ReadonlySet<string>;

export function dungTapQuyen(ds: string[] | undefined): TapQuyen {
  return new Set(ds ?? []);
}

/** Có bất kỳ quyền nào trong danh sách yêu cầu không. Rỗng = không yêu cầu quyền (hiện). */
export function coQuyen(tap: TapQuyen, yeuCau?: string[]): boolean {
  if (!yeuCau || yeuCau.length === 0) return true;
  return yeuCau.some((q) => tap.has(q));
}

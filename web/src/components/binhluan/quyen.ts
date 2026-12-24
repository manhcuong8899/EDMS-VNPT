// Suy ra cờ hiển thị nút của khung bình luận từ tập quyền (CHỈ ẩn/hiện UI — máy chủ vẫn chặn
// thật, BA-03 §1.3). Thuần hoá để kiểm thử đơn vị "ẩn nút theo quyền".
export interface QuyenBinhLuan {
  xem: boolean;
  them: boolean;
  sua: boolean;
  xoa: boolean;
  dongMo: boolean;
  tructiep: boolean; // nhận SSE
}

/** co: hàm kiểm quyền (AuthContext.co) — trả true nếu có bất kỳ quyền trong danh sách. */
export function tinhQuyenBinhLuan(co: (q?: string[]) => boolean): QuyenBinhLuan {
  return {
    xem: co(['PERM.II.6.COMMENT_VIEW']),
    them: co(['PERM.II.6.COMMENT_ADD']),
    sua: co(['PERM.II.6.COMMENT_EDIT']),
    xoa: co(['PERM.II.6.COMMENT_DELETE']),
    dongMo: co(['PERM.II.6.COMMENT_CLOSE']),
    tructiep: co(['PERM.II.6.COMMENT_LIVE']),
  };
}

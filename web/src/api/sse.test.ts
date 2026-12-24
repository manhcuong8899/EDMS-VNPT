import { describe, it, expect, vi } from 'vitest';
import { tachKhoiSSE, tachBuffer, docLuongSSE, type SuKienSSE } from './sse';

describe('tachKhoiSSE — phân tích một khối sự kiện SSE', () => {
  it('phân tích event + data (sự kiện binh-luan)', () => {
    const sk = tachKhoiSSE('event: binh-luan\nid: 42\ndata: {"id":42,"taiLieuId":7}');
    expect(sk).toEqual({ event: 'binh-luan', id: '42', data: '{"id":42,"taiLieuId":7}' });
  });

  it('bỏ qua dòng nhịp tim/bình luận (bắt đầu bằng ":")', () => {
    expect(tachKhoiSSE(': tim')).toBeNull();
    expect(tachKhoiSSE(': ket noi')).toBeNull();
  });

  it('gộp nhiều dòng data thành một chuỗi (ngăn bằng \\n)', () => {
    const sk = tachKhoiSSE('data: dong1\ndata: dong2');
    expect(sk?.data).toBe('dong1\ndong2');
  });
});

describe('tachBuffer — tách khối trọn + phần dư', () => {
  it('giữ lại phần chưa trọn sau "\\n\\n" cuối', () => {
    const { khoi, du } = tachBuffer('a\n\nb\n\nphan-du');
    expect(khoi).toEqual(['a', 'b']);
    expect(du).toBe('phan-du');
  });
});

describe('docLuongSSE — đọc stream + cập nhật state qua callback', () => {
  function readerGia(chunks: string[]): ReadableStreamDefaultReader<Uint8Array> {
    const enc = new TextEncoder();
    let i = 0;
    return {
      read: async () => {
        if (i < chunks.length) return { value: enc.encode(chunks[i++]), done: false };
        return { value: undefined, done: true };
      },
    } as unknown as ReadableStreamDefaultReader<Uint8Array>;
  }

  it('nhận sự kiện binh-luan dù bị chia nhỏ qua nhiều chunk → cập nhật state', async () => {
    const nhan: SuKienSSE[] = [];
    // Sự kiện bị cắt giữa chừng giữa 2 chunk + có nhịp tim xen giữa.
    const reader = readerGia([
      ': ket noi\n\nevent: binh-luan\ndata: {"id":1,',
      '"taiLieuId":9,"phamVi":"ALL"}\n\n: tim\n\n',
      'event: binh-luan\ndata: {"id":2,"taiLieuId":9}\n\n',
    ]);
    await docLuongSSE(reader, (sk) => nhan.push(sk));

    expect(nhan).toHaveLength(2);
    expect(nhan[0].event).toBe('binh-luan');
    expect(JSON.parse(nhan[0].data)).toEqual({ id: 1, taiLieuId: 9, phamVi: 'ALL' });
    expect(JSON.parse(nhan[1].data)).toEqual({ id: 2, taiLieuId: 9 });
  });

  it('bỏ qua khối chỉ có nhịp tim (không gọi callback)', async () => {
    const cb = vi.fn();
    await docLuongSSE(readerGia([': tim\n\n: tim\n\n']), cb);
    expect(cb).not.toHaveBeenCalled();
  });
});

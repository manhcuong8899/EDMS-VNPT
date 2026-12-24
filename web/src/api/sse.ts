// Client SSE (Server-Sent Events) dùng fetch-stream để nhận cookie __Host- (same-origin) +
// kiểm Origin ở máy chủ. Backend đẩy `event: binh-luan` (src/platform/sse/serve.go). Tách
// phần PHÂN TÍCH thành hàm thuần để kiểm thử đơn vị không cần mạng.

/** Một sự kiện SSE đã phân tích. */
export interface SuKienSSE {
  event?: string;
  id?: string;
  data: string;
}

/**
 * Phân tích MỘT khối sự kiện (các dòng giữa 2 dòng trống). Bỏ qua dòng bình luận/nhịp tim
 * (bắt đầu bằng ':'). Trả null nếu khối không chứa trường nào (vd chỉ heartbeat).
 */
export function tachKhoiSSE(khoi: string): SuKienSSE | null {
  let event: string | undefined;
  let id: string | undefined;
  const dataLines: string[] = [];
  let coTruong = false;
  for (const raw of khoi.split('\n')) {
    const line = raw.replace(/\r$/, '');
    if (line === '' || line.startsWith(':')) continue; // trống / nhịp tim
    const idx = line.indexOf(':');
    const field = idx < 0 ? line : line.slice(0, idx);
    let val = idx < 0 ? '' : line.slice(idx + 1);
    if (val.startsWith(' ')) val = val.slice(1);
    if (field === 'event') {
      event = val;
      coTruong = true;
    } else if (field === 'id') {
      id = val;
      coTruong = true;
    } else if (field === 'data') {
      dataLines.push(val);
      coTruong = true;
    }
  }
  if (!coTruong) return null;
  return { event, id, data: dataLines.join('\n') };
}

/** Tách buffer thô theo ranh giới "\n\n" → các khối trọn + phần dư chưa trọn. */
export function tachBuffer(buffer: string): { khoi: string[]; du: string } {
  const parts = buffer.split('\n\n');
  const du = parts.pop() ?? '';
  return { khoi: parts, du };
}

/**
 * Đọc một ReadableStream SSE tới hết, gọi onSuKien cho mỗi sự kiện. Thuần hoá để test với
 * reader giả. Không tự kết nối lại (việc đó ở ketNoiSSE).
 */
export async function docLuongSSE(
  reader: ReadableStreamDefaultReader<Uint8Array>,
  onSuKien: (sk: SuKienSSE) => void,
): Promise<void> {
  const dec = new TextDecoder();
  let buffer = '';
  for (;;) {
    const { value, done } = await reader.read();
    if (value) buffer += dec.decode(value, { stream: true });
    const { khoi, du } = tachBuffer(buffer);
    buffer = du;
    for (const k of khoi) {
      const sk = tachKhoiSSE(k);
      if (sk) onSuKien(sk);
    }
    if (done) break;
  }
}

export interface TuyChonLuong {
  onSuKien: (sk: SuKienSSE) => void;
  onMo?: () => void;
  onLoi?: (e: unknown) => void;
  /** fetch tiêm vào (test). Mặc định global fetch. */
  fetchFn?: typeof fetch;
}

/**
 * Mở kết nối SSE tới url, tự kết nối lại với backoff khi rớt (trừ khi bị huỷ). Trả hàm dọn
 * dẹp (huỷ fetch + ngừng kết nối lại).
 */
export function ketNoiSSE(url: string, opts: TuyChonLuong): () => void {
  const ctrl = new AbortController();
  const fetchFn = opts.fetchFn ?? fetch;
  let dung = false;
  void (async () => {
    let delay = 1000;
    while (!dung) {
      try {
        const res = await fetchFn(url, {
          credentials: 'include',
          headers: { Accept: 'text/event-stream' },
          signal: ctrl.signal,
        });
        if (!res.ok || !res.body) throw new Error('SSE HTTP ' + res.status);
        opts.onMo?.();
        delay = 1000;
        await docLuongSSE(res.body.getReader(), opts.onSuKien);
      } catch (e) {
        if (dung) break;
        opts.onLoi?.(e);
      }
      if (dung) break;
      await new Promise((r) => setTimeout(r, delay));
      delay = Math.min(delay * 2, 15000);
    }
  })();
  return () => {
    dung = true;
    ctrl.abort();
  };
}

// Phân tích lỗi RFC 9457 (application/problem+json) của backend thành đối tượng dùng ở UI.

/** Một vi phạm trường (problem.viPham[]). */
export interface ViPhamTruong {
  truong: string;
  ly: string;
}

/** Lỗi API đã chuẩn hoá. */
export class ApiError extends Error {
  readonly status: number;
  /** Mã lỗi nghiệp vụ (problem.maLoi), vd XAC_THUC_THAT_BAI, CSRF_SAI. */
  readonly maLoi: string;
  /** Mô tả (problem.detail / title). */
  readonly detail: string;
  readonly viPham: ViPhamTruong[];
  /** Giây chờ lại khi 429 (từ header Retry-After), nếu có. */
  readonly retryAfter?: number;

  constructor(opts: {
    status: number;
    maLoi: string;
    detail: string;
    viPham?: ViPhamTruong[];
    retryAfter?: number;
  }) {
    super(opts.detail || opts.maLoi || `Lỗi ${opts.status}`);
    this.name = 'ApiError';
    this.status = opts.status;
    this.maLoi = opts.maLoi;
    this.detail = opts.detail;
    this.viPham = opts.viPham ?? [];
    this.retryAfter = opts.retryAfter;
  }

  /** Lỗi theo trường dạng { tenTruong: lýDo } để map vào Form của AntD. */
  loiTheoTruong(): Record<string, string> {
    const out: Record<string, string> = {};
    for (const v of this.viPham) out[v.truong] = v.ly;
    return out;
  }
}

interface ProblemJSON {
  status?: number;
  title?: string;
  detail?: string;
  maLoi?: string;
  viPham?: ViPhamTruong[];
}

/** Dựng ApiError từ Response (đọc body problem+json nếu có). */
export async function tuResponse(res: Response): Promise<ApiError> {
  let body: ProblemJSON = {};
  const ct = res.headers.get('content-type') ?? '';
  if (ct.includes('json')) {
    try {
      body = (await res.json()) as ProblemJSON;
    } catch {
      // thân rỗng/hỏng — giữ mặc định
    }
  }
  const retryHeader = res.headers.get('retry-after');
  const retryAfter = retryHeader && /^\d+$/.test(retryHeader) ? Number(retryHeader) : undefined;
  return new ApiError({
    status: body.status ?? res.status,
    maLoi: body.maLoi ?? `HTTP_${res.status}`,
    detail: body.detail || body.title || thongBaoMacDinh(res.status),
    viPham: body.viPham,
    retryAfter,
  });
}

function thongBaoMacDinh(status: number): string {
  switch (status) {
    case 401:
      return 'Phiên đăng nhập đã hết hoặc chưa đăng nhập.';
    case 403:
      return 'Bạn không đủ quyền thực hiện thao tác này.';
    case 404:
      return 'Không tìm thấy dữ liệu.';
    case 422:
      return 'Dữ liệu không hợp lệ.';
    case 429:
      return 'Bạn thao tác quá nhanh. Vui lòng thử lại sau giây lát.';
    case 503:
      return 'Hệ thống đang bận hoặc hết thời gian xử lý.';
    default:
      return status >= 500 ? 'Lỗi máy chủ. Vui lòng thử lại sau.' : 'Yêu cầu không hợp lệ.';
  }
}

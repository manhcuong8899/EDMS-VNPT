// Lưới AG Grid Community dùng chung — chế độ "server-side": LỌC + SẮP XẾP ngay trên từng cột
// (ánh xạ filterModel AG Grid → whitelist backend), phân trang + tra cứu bỏ dấu gọi
// POST .../tra-cuu theo hợp đồng YeuCauLuoi. Trạng thái tải/lỗi/rỗng; Xuất Excel; cấu hình
// cột theo quyền; biến thể di động (thẻ) qua useLaDiDong.
import {
  forwardRef,
  useCallback,
  useEffect,
  useImperativeHandle,
  useMemo,
  useRef,
  useState,
  type ReactNode,
} from 'react';
import { AgGridReact } from 'ag-grid-react';
import type {
  ColDef,
  GridApi,
  GridReadyEvent,
  ITextFilterParams,
} from 'ag-grid-community';
import { DownloadOutlined, ReloadOutlined, SearchOutlined } from '@ant-design/icons';
import {
  Alert,
  Button,
  Input,
  Select,
  Space,
  Pagination,
  Flex,
  Empty,
  Spin,
  Card,
  Typography,
  useLaDiDong,
} from '../ui';
import { api, ApiError } from '../../api/client';
import { themeLuoi, localeLuoiVi } from './dangKyAgGrid';
import {
  agFilterToLocModel,
  agSortToSapModel,
  gopLocCoDinh,
  gopLocSet,
  type LocCot,
  type YeuCauLuoi,
} from './anhXa';

export interface CotLuoi<T = Record<string, unknown>> {
  field: string;
  tieuDe: string;
  /** Loại ô lọc trên cột. 'set' hiển thị ở thanh lọc ngoài lưới (dropdown). Mặc định 'text'. */
  loaiLoc?: 'text' | 'number' | 'date' | 'set' | 'none';
  tuyChonSet?: { value: string | number | boolean; label: string }[];
  /** Hàm hiển thị ô (trả chuỗi/ReactNode). */
  render?: (row: T) => ReactNode;
  rong?: number;
  flex?: number;
  /** Ẩn cột khi thiếu quyền (cấu hình cột theo quyền). */
  an?: boolean;
}

export interface LuoiServerProps<T = Record<string, unknown>> {
  /** Đường dẫn POST .../tra-cuu (lấy từ module.go thật). */
  tracuu: string;
  cot: CotLuoi<T>[];
  /** Đường dẫn POST .../xuat (Xuất Excel); ẩn nút nếu không truyền hoặc thiếu quyền. */
  xuat?: string;
  coQuyenXuat?: boolean;
  tenTepXuat?: string;
  /** Hiện ô tra cứu nhanh (bỏ dấu) — map vào tuKhoa. */
  coTuKhoa?: boolean;
  kichThuoc?: number;
  thaoTac?: ReactNode;
  onRowClick?: (row: T) => void;
  getRowId?: (row: T) => string;
  /** Đổi giá trị để buộc tải lại (vd sau khi tạo/sửa). */
  lamMoiToken?: unknown;
  /** Bộ lọc CỐ ĐỊNH luôn áp (vd { thuMucId: {loai:'number',toanTu:'eq',gia_tri:5} }). */
  locCoDinh?: Record<string, LocCot>;
  'aria-label'?: string;
}

export interface LuoiServerRef {
  taiLai: () => void;
}

const boDau = (s: string) =>
  s.normalize('NFD').replace(/[\u0300-\u036f]/g, '').replace(/đ/g, 'd').replace(/Đ/g, 'D').toLowerCase();

// textMatcher bỏ dấu để lọc client KHỚP hành vi bỏ dấu của máy chủ (tránh ẩn dòng hợp lệ).
const textMatcherBoDau: ITextFilterParams['textMatcher'] = ({ filterOption, value, filterText }) => {
  const v = boDau(String(value ?? ''));
  const f = boDau(String(filterText ?? ''));
  if (!f) return true;
  switch (filterOption) {
    case 'contains':
      return v.includes(f);
    case 'notContains':
      return !v.includes(f);
    case 'equals':
      return v === f;
    case 'notEqual':
      return v !== f;
    case 'startsWith':
      return v.startsWith(f);
    case 'endsWith':
      return v.endsWith(f);
    default:
      return true;
  }
};

interface KetQuaTraCuu<T> {
  rows: T[];
  tongSo: number;
}

function oCua<T>(row: T, field: string): unknown {
  return (row as Record<string, unknown>)[field];
}

function LuoiServerBase<T extends object>(
  props: LuoiServerProps<T>,
  ref: React.Ref<LuoiServerRef>,
) {
  const {
    tracuu,
    cot,
    xuat,
    coQuyenXuat,
    tenTepXuat = 'du-lieu.xlsx',
    coTuKhoa = true,
    kichThuoc = 25,
    thaoTac,
    onRowClick,
    getRowId,
    lamMoiToken,
    locCoDinh,
  } = props;
  const laDiDong = useLaDiDong();
  const gridApi = useRef<GridApi<T> | null>(null);
  const [rows, setRows] = useState<T[]>([]);
  const [tongSo, setTongSo] = useState(0);
  const [trang, setTrang] = useState(1);
  const [coTrang, setCoTrang] = useState(kichThuoc);
  const [tuKhoa, setTuKhoa] = useState('');
  const [tuKhoaTam, setTuKhoaTam] = useState('');
  const [locSet, setLocSet] = useState<Record<string, unknown[]>>({});
  const [dangTai, setDangTai] = useState(false);
  const [loi, setLoi] = useState<string | null>(null);
  const [dangXuat, setDangXuat] = useState(false);

  const cotHienThi = useMemo(() => cot.filter((c) => !c.an), [cot]);
  const cotSet = useMemo(() => cotHienThi.filter((c) => c.loaiLoc === 'set'), [cotHienThi]);

  const taiDuLieu = useCallback(async () => {
    setDangTai(true);
    setLoi(null);
    try {
      const locAg = agFilterToLocModel(gridApi.current?.getFilterModel() as Record<string, unknown> as never);
      const sap = agSortToSapModel(gridApi.current?.getColumnState() as never);
      const locModel: Record<string, LocCot> = gopLocCoDinh(
        gopLocSet(locAg, locSet as Record<string, unknown[]>),
        locCoDinh,
      );
      const yc: YeuCauLuoi = {
        trang,
        kichThuoc: coTrang,
        tuKhoa: tuKhoa || undefined,
        locModel: Object.keys(locModel).length ? locModel : undefined,
        sapModel: sap.length ? sap : undefined,
      };
      const kq = await api.post<KetQuaTraCuu<T>>(tracuu, yc);
      setRows(kq?.rows ?? []);
      setTongSo(kq?.tongSo ?? 0);
    } catch (e) {
      const msg = e instanceof ApiError ? e.detail : 'Không tải được dữ liệu.';
      setLoi(msg);
      setRows([]);
      setTongSo(0);
    } finally {
      setDangTai(false);
    }
  }, [tracuu, trang, coTrang, tuKhoa, locSet, locCoDinh]);

  useEffect(() => {
    void taiDuLieu();
  }, [taiDuLieu, lamMoiToken]);

  useImperativeHandle(ref, () => ({ taiLai: () => void taiDuLieu() }), [taiDuLieu]);

  const colDefs = useMemo<ColDef<T>[]>(() => {
    return cotHienThi.map((c) => {
      const base: ColDef<T> = {
        field: c.field as never,
        headerName: c.tieuDe,
        width: c.rong,
        flex: c.flex ?? (c.rong ? undefined : 1),
        minWidth: 120,
        sortable: c.loaiLoc !== 'none',
      };
      if (c.render) {
        base.cellRenderer = (p: { data?: T }) => (p.data ? c.render!(p.data) : null);
      }
      if (c.loaiLoc === 'number') {
        base.filter = 'agNumberColumnFilter';
        base.floatingFilter = true;
      } else if (c.loaiLoc === 'date') {
        base.filter = 'agDateColumnFilter';
        base.floatingFilter = true;
      } else if (c.loaiLoc === 'set' || c.loaiLoc === 'none') {
        base.filter = false;
        base.sortable = c.loaiLoc !== 'none';
      } else {
        base.filter = 'agTextColumnFilter';
        base.floatingFilter = true;
        base.filterParams = { textMatcher: textMatcherBoDau } as ITextFilterParams;
      }
      return base;
    });
  }, [cotHienThi]);

  const onGridReady = (e: GridReadyEvent<T>) => {
    gridApi.current = e.api;
  };

  const doiLoc = () => {
    setTrang(1);
    void taiDuLieu();
  };

  const timKiem = () => {
    setTuKhoa(tuKhoaTam.trim());
    setTrang(1);
  };

  const xuatExcel = async () => {
    if (!xuat) return;
    setDangXuat(true);
    try {
      const locAg = agFilterToLocModel(gridApi.current?.getFilterModel() as never);
      const sap = agSortToSapModel(gridApi.current?.getColumnState() as never);
      const locModel = gopLocCoDinh(gopLocSet(locAg, locSet as Record<string, unknown[]>), locCoDinh);
      const res = await fetch(
        (import.meta.env?.VITE_API_BASE_URL ?? '') + xuat,
        {
          method: 'POST',
          credentials: 'include',
          headers: layHeaderXuat(),
          body: JSON.stringify({
            tuKhoa: tuKhoa || undefined,
            locModel: Object.keys(locModel).length ? locModel : undefined,
            sapModel: sap.length ? sap : undefined,
          }),
        },
      );
      if (!res.ok) throw new Error('xuat_that_bai');
      const blob = await res.blob();
      taiXuongBlob(blob, tenTepXuat);
    } catch {
      setLoi('Xuất Excel thất bại.');
    } finally {
      setDangXuat(false);
    }
  };

  const thanhCongCu = (
    <Flex gap={8} wrap align="center" justify="space-between" style={{ marginBottom: 12 }}>
      <Space wrap size={8}>
        {coTuKhoa && (
          <Input
            allowClear
            prefix={<SearchOutlined />}
            placeholder="Tra cứu nhanh (bỏ dấu)…"
            value={tuKhoaTam}
            onChange={(e) => setTuKhoaTam(e.target.value)}
            onPressEnter={timKiem}
            onClear={() => {
              setTuKhoaTam('');
              setTuKhoa('');
              setTrang(1);
            }}
            style={{ width: laDiDong ? 180 : 240 }}
            aria-label="Tra cứu nhanh"
          />
        )}
        {cotSet.map((c) => (
          <Select
            key={c.field}
            mode="multiple"
            allowClear
            placeholder={c.tieuDe}
            style={{ minWidth: 150 }}
            value={(locSet[c.field] as (string | number)[]) ?? []}
            options={c.tuyChonSet as { value: string | number; label: string }[]}
            onChange={(v) => {
              setLocSet((p) => ({ ...p, [c.field]: v as unknown[] }));
              setTrang(1);
            }}
            maxTagCount="responsive"
            aria-label={`Lọc theo ${c.tieuDe}`}
          />
        ))}
      </Space>
      <Space wrap size={8}>
        {thaoTac}
        <Button icon={<ReloadOutlined />} onClick={() => void taiDuLieu()} aria-label="Tải lại">
          {!laDiDong && 'Tải lại'}
        </Button>
        {xuat && coQuyenXuat && (
          <Button
            icon={<DownloadOutlined />}
            loading={dangXuat}
            onClick={() => void xuatExcel()}
            aria-label="Xuất Excel"
          >
            {!laDiDong && 'Xuất Excel'}
          </Button>
        )}
      </Space>
    </Flex>
  );

  const phanTrang = (
    <Flex justify="flex-end" style={{ marginTop: 12 }}>
      <Pagination
        current={trang}
        pageSize={coTrang}
        total={tongSo}
        showSizeChanger
        pageSizeOptions={[10, 25, 50, 100]}
        size={laDiDong ? 'small' : undefined}
        showTotal={(t) => `Tổng ${t} dòng`}
        onChange={(p, ps) => {
          setTrang(p);
          setCoTrang(ps);
        }}
      />
    </Flex>
  );

  // Biến thể di động: danh sách thẻ (CardList) thay cho lưới ngang.
  if (laDiDong) {
    return (
      <div>
        {thanhCongCu}
        {loi && <Alert type="error" showIcon message={loi} style={{ marginBottom: 12 }} />}
        <Spin spinning={dangTai}>
          {rows.length === 0 && !dangTai ? (
            <Empty description="Không có dữ liệu" />
          ) : (
            <Space direction="vertical" size={8} style={{ width: '100%' }}>
              {rows.map((row, i) => (
                <Card
                  key={getRowId ? getRowId(row) : i}
                  size="small"
                  hoverable={!!onRowClick}
                  onClick={() => onRowClick?.(row)}
                  style={{ minHeight: 44 }}
                >
                  {cotHienThi.map((c) => (
                    <Flex key={c.field} justify="space-between" gap={8} style={{ padding: '2px 0' }}>
                      <Typography.Text type="secondary" style={{ flexShrink: 0 }}>
                        {c.tieuDe}
                      </Typography.Text>
                      <span style={{ textAlign: 'right' }}>
                        {c.render ? c.render(row) : String(oCua(row, c.field) ?? '')}
                      </span>
                    </Flex>
                  ))}
                </Card>
              ))}
            </Space>
          )}
        </Spin>
        {phanTrang}
      </div>
    );
  }

  return (
    <div>
      {thanhCongCu}
      {loi && <Alert type="error" showIcon message={loi} style={{ marginBottom: 12 }} />}
      <div style={{ width: '100%', height: 'calc(100vh - 320px)', minHeight: 360 }}>
        <AgGridReact<T>
          theme={themeLuoi}
          localeText={localeLuoiVi}
          columnDefs={colDefs}
          rowData={rows}
          onGridReady={onGridReady}
          onFilterChanged={doiLoc}
          onSortChanged={doiLoc}
          loading={dangTai}
          getRowId={getRowId ? (p) => getRowId(p.data) : undefined}
          onRowClicked={(e) => e.data && onRowClick?.(e.data)}
          suppressCellFocus
          overlayNoRowsTemplate={'<span style="padding:16px">Không có dữ liệu</span>'}
          defaultColDef={{ resizable: true, suppressHeaderMenuButton: true }}
        />
      </div>
      {phanTrang}
    </div>
  );
}

function layHeaderXuat(): Record<string, string> {
  const h: Record<string, string> = { 'Content-Type': 'application/json' };
  const m = (typeof document !== 'undefined' ? document.cookie : '').match(/__Host-edms_csrf=([^;]+)/);
  if (m) h['X-CSRF-Token'] = decodeURIComponent(m[1]);
  return h;
}

function taiXuongBlob(blob: Blob, ten: string) {
  const url = URL.createObjectURL(blob);
  const a = document.createElement('a');
  a.href = url;
  a.download = ten;
  document.body.appendChild(a);
  a.click();
  a.remove();
  URL.revokeObjectURL(url);
}

export const LuoiServer = forwardRef(LuoiServerBase) as <T extends object>(
  props: LuoiServerProps<T> & { ref?: React.Ref<LuoiServerRef> },
) => ReturnType<typeof LuoiServerBase>;

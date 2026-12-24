// MH Bộ hồ sơ (I.5): lưới tra cứu toàn hệ (LuoiServer → POST /bo-ho-so/tra-cuu) lọc/sắp trên
// cột + lọc trạng thái + xuất Excel. Áp data-scope ở máy chủ.
import { Tag, Typography } from '../../components/ui';
import { LuoiServer, type CotLuoi } from '../../components/grid';
import { EP } from '../../api/endpoints';
import type { BoHoSoRow } from '../../api/hosoTypes';
import { useAuth } from '../../auth/AuthContext';

const TRANG_THAI_BHS: { value: string; label: string; color: string }[] = [
  { value: 'DRAFT', label: 'Nháp', color: 'default' },
  { value: 'IN_REVIEW', label: 'Đang kiểm tra', color: 'blue' },
  { value: 'RETURNED', label: 'Trả lại', color: 'orange' },
  { value: 'WAIT_ISSUE', label: 'Chờ phát hành', color: 'gold' },
  { value: 'ISSUED', label: 'Đã phát hành', color: 'green' },
  { value: 'REVOKED', label: 'Thu hồi', color: 'red' },
];

export function BoHoSoPage() {
  const { co } = useAuth();
  const coXuat = co(['PERM.I.5.EXPORT_EXCEL']);

  const cot: CotLuoi<BoHoSoRow>[] = [
    { field: 'ma', tieuDe: 'Mã bộ hồ sơ', loaiLoc: 'text', render: (r) => r.ma },
    { field: 'ten', tieuDe: 'Tên bộ hồ sơ', loaiLoc: 'text', render: (r) => r.ten },
    { field: 'loaiHoSo', tieuDe: 'Loại hồ sơ', loaiLoc: 'none' },
    { field: 'giaiDoan', tieuDe: 'Giai đoạn', loaiLoc: 'none' },
    { field: 'boMon', tieuDe: 'Bộ môn', loaiLoc: 'none' },
    {
      field: 'trangThai',
      tieuDe: 'Trạng thái',
      loaiLoc: 'set',
      tuyChonSet: TRANG_THAI_BHS.map((x) => ({ value: x.value, label: x.label })),
      render: (r) => {
        const m = TRANG_THAI_BHS.find((x) => x.value === r.trangThai);
        return <Tag color={m?.color}>{m?.label ?? r.trangThai}</Tag>;
      },
    },
  ];

  return (
    <div>
      <Typography.Title level={3}>Bộ hồ sơ</Typography.Title>
      <LuoiServer<BoHoSoRow>
        tracuu={EP.bhsTraCuu}
        cot={cot}
        xuat={EP.bhsXuat}
        coQuyenXuat={coXuat}
        tenTepXuat="bo-ho-so.xlsx"
        getRowId={(r) => String(r.id)}
        aria-label="Danh sách bộ hồ sơ"
      />
    </div>
  );
}

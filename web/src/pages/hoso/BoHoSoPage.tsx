// MH Bộ hồ sơ (I.5): lưới tra cứu toàn hệ (LuoiServer → POST /bo-ho-so/tra-cuu) lọc/sắp trên
// cột + lọc trạng thái + xuất Excel. Áp data-scope ở máy chủ. Mỗi dòng: gán quy trình (IV.3) +
// theo dõi tiến trình (II.2) — nút ẩn theo quyền; máy chủ VẪN chặn.
import { useState } from 'react';
import { Button, Space, Tag, Typography } from '../../components/ui';
import { NodeIndexOutlined, EyeOutlined } from '@ant-design/icons';
import { LuoiServer, type CotLuoi } from '../../components/grid';
import { EP } from '../../api/endpoints';
import type { BoHoSoRow } from '../../api/hosoTypes';
import { GanQuyTrinhModal } from '../quytrinh/GanQuyTrinh';
import { TienTrinhModal } from '../quytrinh/TienTrinhHoSo';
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
  const coGan = co(['PERM.IV.3.UPDATE']);
  const coTheoDoi = co(['PERM.II.2.TRACK']);
  const [ganBo, setGanBo] = useState<BoHoSoRow | null>(null);
  const [tienTrinh, setTienTrinh] = useState<BoHoSoRow | null>(null);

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
    {
      field: '__thaoTac',
      tieuDe: 'Thao tác',
      loaiLoc: 'none',
      rong: 180,
      an: !coGan && !coTheoDoi,
      render: (r) => (
        <Space>
          {coGan && (
            <Button
              size="small"
              icon={<NodeIndexOutlined />}
              onClick={() => setGanBo(r)}
              aria-label={`Gán quy trình cho ${r.ma}`}
            >
              Gán quy trình
            </Button>
          )}
          {coTheoDoi && (
            <Button
              size="small"
              icon={<EyeOutlined />}
              onClick={() => setTienTrinh(r)}
              aria-label={`Xem tiến trình ${r.ma}`}
            >
              Tiến trình
            </Button>
          )}
        </Space>
      ),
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
      <GanQuyTrinhModal
        doiTuong="bo"
        id={ganBo?.id ?? null}
        ten={ganBo ? `${ganBo.ma} — ${ganBo.ten}` : undefined}
        onDong={() => setGanBo(null)}
      />
      <TienTrinhModal
        boHoSoId={tienTrinh?.id ?? null}
        nhan={tienTrinh ? `${tienTrinh.ma} — ${tienTrinh.ten}` : undefined}
        onDong={() => setTienTrinh(null)}
      />
    </div>
  );
}

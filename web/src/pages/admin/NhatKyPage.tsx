// MH Nhật ký + Kiểm toàn vẹn (VII.4): lưới nhật ký thao tác/truy cập (lọc theo cột) + nút
// Kiểm toàn vẹn chuỗi băm (AuditVerifier) hiển thị Đạt/điểm lệch.
import { useState } from 'react';
import {
  Button,
  Tabs,
  Typography,
  Modal,
  Alert,
  Descriptions,
  Space,
  App,
} from '../../components/ui';
import { SafetyOutlined } from '@ant-design/icons';
import { LuoiServer, type CotLuoi } from '../../components/grid';
import { EP } from '../../api/endpoints';
import { ApiError } from '../../api/client';
import { kiemToanVen } from '../../api/admin';
import type { KetQuaKiemToan } from '../../api/adminTypes';
import { useAuth } from '../../auth/AuthContext';

type Dong = Record<string, unknown>;

const s = (v: unknown) => (v == null ? '' : String(v));

const COT_THAO_TAC: CotLuoi<Dong>[] = [
  { field: 'thoi_diem', tieuDe: 'Thời điểm', loaiLoc: 'date', render: (r) => s(r.thoi_diem ?? r.thoiDiem) },
  { field: 'ten_dang_nhap', tieuDe: 'Người dùng', loaiLoc: 'text', render: (r) => s(r.ten_dang_nhap ?? r.tenDangNhap) },
  { field: 'hanh_dong', tieuDe: 'Hành động', loaiLoc: 'text', render: (r) => s(r.hanh_dong ?? r.hanhDong) },
  { field: 'loai_doi_tuong', tieuDe: 'Loại đối tượng', loaiLoc: 'text', render: (r) => s(r.loai_doi_tuong ?? r.loaiDoiTuong) },
];

const COT_TRUY_CAP: CotLuoi<Dong>[] = [
  { field: 'thoi_diem', tieuDe: 'Thời điểm', loaiLoc: 'date', render: (r) => s(r.thoi_diem ?? r.thoiDiem) },
  { field: 'ten_dang_nhap', tieuDe: 'Người dùng', loaiLoc: 'text', render: (r) => s(r.ten_dang_nhap ?? r.tenDangNhap) },
  { field: 'hanh_dong', tieuDe: 'Hành động', loaiLoc: 'text', render: (r) => s(r.hanh_dong ?? r.hanhDong) },
];

export function NhatKyPage() {
  const { co } = useAuth();
  const { message } = App.useApp();
  const [kiem, setKiem] = useState<KetQuaKiemToan | null>(null);
  const [dangKiem, setDangKiem] = useState(false);
  const [moKiem, setMoKiem] = useState(false);

  const coXuat = co(['PERM.VII.4.EXPORT_EXCEL']);

  const chayKiem = async () => {
    setDangKiem(true);
    setMoKiem(true);
    setKiem(null);
    try {
      const kq = await kiemToanVen();
      setKiem(kq);
    } catch (e) {
      message.error(e instanceof ApiError ? e.detail : 'Kiểm toàn vẹn thất bại');
      setMoKiem(false);
    } finally {
      setDangKiem(false);
    }
  };

  const nutKiem = (
    <Button type="primary" icon={<SafetyOutlined />} loading={dangKiem} onClick={() => void chayKiem()}>
      Kiểm toàn vẹn
    </Button>
  );

  return (
    <div>
      <Typography.Title level={3}>Nhật ký hệ thống</Typography.Title>
      <Tabs
        items={[
          {
            key: 'thao-tac',
            label: 'Nhật ký thao tác',
            children: (
              <LuoiServer<Dong>
                tracuu={EP.nhatKyThaoTac}
                cot={COT_THAO_TAC}
                coQuyenXuat={coXuat}
                coTuKhoa={false}
                thaoTac={nutKiem}
                aria-label="Nhật ký thao tác"
              />
            ),
          },
          {
            key: 'truy-cap',
            label: 'Nhật ký truy cập',
            children: (
              <LuoiServer<Dong>
                tracuu={EP.nhatKyTruyCap}
                cot={COT_TRUY_CAP}
                coTuKhoa={false}
                aria-label="Nhật ký truy cập"
              />
            ),
          },
        ]}
      />

      <Modal
        title="Kết quả kiểm toàn vẹn chuỗi băm"
        open={moKiem}
        onCancel={() => setMoKiem(false)}
        footer={[
          <Button key="dong" onClick={() => setMoKiem(false)}>
            Đóng
          </Button>,
        ]}
        confirmLoading={dangKiem}
        destroyOnHidden
      >
        {!kiem ? (
          <Typography.Text>Đang kiểm tra…</Typography.Text>
        ) : (
          <Space direction="vertical" style={{ width: '100%' }}>
            <Alert
              type={kiem.toanVen ? 'success' : 'error'}
              showIcon
              message={kiem.toanVen ? 'ĐẠT — chuỗi băm toàn vẹn' : 'KHÔNG ĐẠT — phát hiện điểm lệch'}
            />
            <Descriptions column={1} bordered size="small">
              <Descriptions.Item label="Số bản ghi">{kiem.soBanGhi}</Descriptions.Item>
              {!kiem.toanVen && (
                <>
                  <Descriptions.Item label="Vị trí lệch">{kiem.viTriLech}</Descriptions.Item>
                  <Descriptions.Item label="Lý do">{kiem.lyDo}</Descriptions.Item>
                </>
              )}
            </Descriptions>
          </Space>
        )}
      </Modal>
    </div>
  );
}

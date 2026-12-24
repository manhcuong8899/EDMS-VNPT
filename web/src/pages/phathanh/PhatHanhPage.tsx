// MH Phát hành (phân hệ III): Tab "Chờ phát hành" (bộ hồ sơ WAIT_ISSUE sau khi duyệt → phát
// hành ngay, máy chủ đánh số phiếu + khoá sửa) và Tab "Sổ phát hành" (lưới + xuất Excel + thu
// hồi/đình chỉ). Số phiếu/Revision do MÁY CHỦ sinh — client không gửi. Quyền + phạm vi FOLDER
// kiểm THẬT ở máy chủ (chống IDOR/BOLA). Biến thể di động dùng sẵn trong LuoiServer.
import { useRef, useState, type ReactNode } from 'react';
import {
  Button,
  Tabs,
  Tag,
  Typography,
  Modal,
  Form,
  Input,
  Alert,
  Space,
  DatePicker,
  Popconfirm,
  App,
} from '../../components/ui';
import { SendOutlined, StopOutlined, ClockCircleOutlined, CheckOutlined } from '@ant-design/icons';
import { LuoiServer, type CotLuoi, type LuoiServerRef } from '../../components/grid';
import { EP } from '../../api/endpoints';
import { ApiError } from '../../api/client';
import {
  kiemDieuKienPhatHanh,
  phatHanh,
  henPhatHanh,
  huyHenPhatHanh,
  huyHieuLuc,
  xacNhanDaNhan,
  type PhatHanhRow,
  type PhatHanhChoToiRow,
} from '../../api/phathanh';
import type { BoHoSoRow } from '../../api/hosoTypes';
import { useAuth } from '../../auth/AuthContext';

const TT_PHAT_HANH: Record<string, { label: string; color: string }> = {
  SCHEDULED: { label: 'Hẹn giờ', color: 'blue' },
  RELEASED: { label: 'Đã phát hành', color: 'green' },
  REVOKED: { label: 'Đã thu hồi', color: 'red' },
};

export function PhatHanhPage() {
  const { co } = useAuth();
  const coCho = co(['PERM.III.1.VIEW']);
  const coSo = co(['PERM.III.4.VIEW']);
  const coChoToi = co(['PERM.III.3.VIEW']);

  const items = [
    coCho && { key: 'cho', label: 'Chờ phát hành', children: <TabChoPhatHanh /> },
    coSo && { key: 'so', label: 'Sổ phát hành', children: <TabSoPhatHanh /> },
    coChoToi && { key: 'choToi', label: 'Phát hành cho tôi', children: <TabPhatHanhChoToi /> },
  ].filter(Boolean) as { key: string; label: string; children: ReactNode }[];

  return (
    <div>
      <Typography.Title level={3}>Phát hành</Typography.Title>
      {items.length > 0 ? (
        <Tabs items={items} />
      ) : (
        <Alert type="warning" showIcon message="Bạn không đủ quyền xem phát hành." />
      )}
    </div>
  );
}

function TabChoPhatHanh() {
  const { co } = useAuth();
  const { message } = App.useApp();
  const luoiRef = useRef<LuoiServerRef>(null);
  const [chon, setChon] = useState<BoHoSoRow | null>(null);
  const [mucDich, setMucDich] = useState('');
  const [ghiChu, setGhiChu] = useState('');
  const [dangGui, setDangGui] = useState(false);
  const [dangHen, setDangHen] = useState(false);
  const [dangKiem, setDangKiem] = useState(false);
  const [kiemOk, setKiemOk] = useState<boolean | null>(null);
  const [henLuc, setHenLuc] = useState<string | null>(null);
  const coPhatHanh = co(['PERM.III.2.RELEASE']);
  const coHen = co(['PERM.III.2.SCHEDULE_RELEASE']);

  const moPhatHanh = (r: BoHoSoRow) => {
    setChon(r);
    setMucDich('');
    setGhiChu('');
    setKiemOk(null);
    setHenLuc(null);
  };

  const hen = async () => {
    if (!chon) return;
    if (!henLuc) {
      message.warning('Chọn thời điểm hẹn phát hành.');
      return;
    }
    setDangHen(true);
    try {
      await henPhatHanh(chon.id, {
        henLuc,
        mucDich: mucDich.trim() || undefined,
        ghiChu: ghiChu.trim() || undefined,
      });
      message.success('Đã hẹn giờ phát hành.');
      setChon(null);
      luoiRef.current?.taiLai();
    } catch (e) {
      message.error(e instanceof ApiError ? e.detail : 'Hẹn phát hành thất bại.');
    } finally {
      setDangHen(false);
    }
  };

  const kiem = async () => {
    if (!chon) return;
    setDangKiem(true);
    try {
      const kq = await kiemDieuKienPhatHanh(chon.id);
      setKiemOk(kq.duDieuKien);
      message.success('Đủ điều kiện phát hành.');
    } catch (e) {
      setKiemOk(false);
      message.error(e instanceof ApiError ? e.detail : 'Chưa đủ điều kiện phát hành.');
    } finally {
      setDangKiem(false);
    }
  };

  const gui = async () => {
    if (!chon) return;
    setDangGui(true);
    try {
      await phatHanh(chon.id, { mucDich: mucDich.trim() || undefined, ghiChu: ghiChu.trim() || undefined });
      message.success('Đã phát hành (máy chủ đã đánh số và khoá sửa).');
      setChon(null);
      luoiRef.current?.taiLai();
    } catch (e) {
      message.error(e instanceof ApiError ? e.detail : 'Phát hành thất bại.');
    } finally {
      setDangGui(false);
    }
  };

  const cot: CotLuoi<BoHoSoRow>[] = [
    { field: 'ma', tieuDe: 'Mã bộ hồ sơ', loaiLoc: 'text', render: (r) => r.ma },
    { field: 'ten', tieuDe: 'Tên bộ hồ sơ', loaiLoc: 'text', render: (r) => r.ten },
    { field: 'revision', tieuDe: 'Revision', loaiLoc: 'number', render: (r) => r.revision },
    {
      field: '__thaoTac',
      tieuDe: 'Thao tác',
      loaiLoc: 'none',
      rong: 150,
      an: !coPhatHanh,
      render: (r) => (
        <Button size="small" type="primary" icon={<SendOutlined />} onClick={() => moPhatHanh(r)}>
          Phát hành
        </Button>
      ),
    },
  ];

  return (
    <>
      <LuoiServer<BoHoSoRow>
        ref={luoiRef}
        tracuu={EP.bhsTraCuu}
        cot={cot}
        getRowId={(r) => String(r.id)}
        locCoDinh={{ trangThai: { loai: 'set', toanTu: 'in', gia_tri: ['WAIT_ISSUE'] } }}
        aria-label="Bộ hồ sơ chờ phát hành"
      />
      <Modal
        title="Phát hành bộ hồ sơ"
        open={!!chon}
        onCancel={() => setChon(null)}
        footer={null}
        destroyOnHidden
      >
        {chon && (
          <>
            <Alert type="info" showIcon style={{ marginBottom: 12 }} message={`${chon.ma} — ${chon.ten}`} />
            {kiemOk === true && (
              <Alert type="success" showIcon style={{ marginBottom: 12 }} message="Đủ điều kiện phát hành." />
            )}
            <Form layout="vertical">
              <Form.Item label="Mục đích (tuỳ chọn)">
                <Input value={mucDich} onChange={(e) => setMucDich(e.target.value)} maxLength={50} aria-label="Mục đích phát hành" />
              </Form.Item>
              <Form.Item label="Ghi chú (tuỳ chọn)">
                <Input.TextArea value={ghiChu} onChange={(e) => setGhiChu(e.target.value)} rows={2} maxLength={2000} aria-label="Ghi chú phát hành" />
              </Form.Item>
              {coHen && (
                <Form.Item label="Hẹn giờ phát hành (tuỳ chọn)">
                  <DatePicker
                    showTime
                    style={{ width: '100%' }}
                    aria-label="Thời điểm hẹn phát hành"
                    onChange={(d) => setHenLuc(d ? d.toISOString() : null)}
                  />
                </Form.Item>
              )}
              <Space wrap>
                <Button loading={dangKiem} onClick={() => void kiem()}>
                  Kiểm điều kiện
                </Button>
                <Button type="primary" loading={dangGui} disabled={!coPhatHanh} onClick={() => void gui()}>
                  Phát hành ngay
                </Button>
                {coHen && (
                  <Button
                    icon={<ClockCircleOutlined />}
                    loading={dangHen}
                    disabled={!henLuc}
                    onClick={() => void hen()}
                  >
                    Hẹn giờ phát hành
                  </Button>
                )}
              </Space>
            </Form>
          </>
        )}
      </Modal>
    </>
  );
}

function TabSoPhatHanh() {
  const { co } = useAuth();
  const { message } = App.useApp();
  const luoiRef = useRef<LuoiServerRef>(null);
  const [thuHoi, setThuHoi] = useState<PhatHanhRow | null>(null);
  const [lyDo, setLyDo] = useState('');
  const [dangThuHoi, setDangThuHoi] = useState(false);
  const coXuat = co(['PERM.III.4.EXPORT_EXCEL']);
  const coThuHoi = co(['PERM.III.2.REVOKE_RELEASE']);
  const coHuyHen = co(['PERM.III.2.CANCEL_SCHEDULE']);

  const huyHen = async (r: PhatHanhRow) => {
    try {
      await huyHenPhatHanh(r.id);
      message.success('Đã huỷ phiếu hẹn giờ.');
      luoiRef.current?.taiLai();
    } catch (e) {
      message.error(e instanceof ApiError ? e.detail : 'Huỷ hẹn thất bại.');
    }
  };

  const guiThuHoi = async () => {
    if (!thuHoi) return;
    if (!lyDo.trim()) {
      message.warning('Nhập lý do thu hồi.');
      return;
    }
    setDangThuHoi(true);
    try {
      await huyHieuLuc(thuHoi.id, lyDo.trim());
      message.success('Đã thu hồi hiệu lực phiếu phát hành.');
      setThuHoi(null);
      setLyDo('');
      luoiRef.current?.taiLai();
    } catch (e) {
      message.error(e instanceof ApiError ? e.detail : 'Thu hồi thất bại.');
    } finally {
      setDangThuHoi(false);
    }
  };

  const cot: CotLuoi<PhatHanhRow>[] = [
    { field: 'soPhieu', tieuDe: 'Số phiếu', loaiLoc: 'text', render: (r) => r.soPhieu ?? '—' },
    { field: 'boHoSoMa', tieuDe: 'Mã bộ hồ sơ', loaiLoc: 'text', render: (r) => r.boHoSo.ma },
    { field: 'revision', tieuDe: 'Revision', loaiLoc: 'number', render: (r) => r.revision },
    { field: 'mucDich', tieuDe: 'Mục đích', loaiLoc: 'set', render: (r) => r.mucDich },
    { field: 'phatHanhLuc', tieuDe: 'Thời điểm phát hành', loaiLoc: 'date', render: (r) => r.phatHanhLuc ?? '—' },
    {
      field: 'trangThai',
      tieuDe: 'Trạng thái',
      loaiLoc: 'set',
      tuyChonSet: Object.entries(TT_PHAT_HANH).map(([value, m]) => ({ value, label: m.label })),
      render: (r) => {
        const m = TT_PHAT_HANH[r.trangThai];
        return <Tag color={m?.color}>{m?.label ?? r.trangThai}</Tag>;
      },
    },
    {
      field: '__thaoTac',
      tieuDe: 'Thao tác',
      loaiLoc: 'none',
      rong: 160,
      an: !coThuHoi && !coHuyHen,
      render: (r) => {
        if (r.trangThai === 'SCHEDULED') {
          return coHuyHen ? (
            <Popconfirm title="Huỷ phiếu hẹn giờ này?" onConfirm={() => void huyHen(r)}>
              <Button size="small" icon={<StopOutlined />} aria-label="Huỷ hẹn">
                Huỷ hẹn
              </Button>
            </Popconfirm>
          ) : null;
        }
        if (r.trangThai === 'REVOKED') return null;
        return coThuHoi ? (
          <Button size="small" danger icon={<StopOutlined />} onClick={() => setThuHoi(r)}>
            Thu hồi
          </Button>
        ) : null;
      },
    },
  ];

  return (
    <>
      <LuoiServer<PhatHanhRow>
        ref={luoiRef}
        tracuu={EP.phTraCuu}
        cot={cot}
        xuat={EP.phXuat}
        coQuyenXuat={coXuat}
        tenTepXuat="so-phat-hanh.xlsx"
        getRowId={(r) => String(r.id)}
        aria-label="Sổ phát hành"
      />
      <Modal
        title="Thu hồi hiệu lực phiếu phát hành"
        open={!!thuHoi}
        onCancel={() => setThuHoi(null)}
        onOk={() => void guiThuHoi()}
        confirmLoading={dangThuHoi}
        okText="Thu hồi"
        okButtonProps={{ danger: true }}
        cancelText="Huỷ"
        destroyOnHidden
      >
        <Alert type="warning" showIcon style={{ marginBottom: 12 }} message={`Số phiếu: ${thuHoi?.soPhieu ?? '—'}`} />
        <Form layout="vertical">
          <Form.Item label="Lý do thu hồi" required>
            <Input.TextArea value={lyDo} onChange={(e) => setLyDo(e.target.value)} rows={3} maxLength={1000} aria-label="Lý do thu hồi" />
          </Form.Item>
        </Form>
      </Modal>
    </>
  );
}

// ===== Tab "Phát hành cho tôi" (III.3): phiếu phát hành có người nhận là tôi + xác nhận đã nhận =====
function TabPhatHanhChoToi() {
  const { co } = useAuth();
  const { message } = App.useApp();
  const luoiRef = useRef<LuoiServerRef>(null);
  const coXacNhan = co(['PERM.III.3.ACK_RECEIPT']);

  const xacNhan = async (r: PhatHanhChoToiRow) => {
    try {
      await xacNhanDaNhan(r.id);
      message.success('Đã xác nhận nhận hồ sơ.');
      luoiRef.current?.taiLai();
    } catch (e) {
      message.error(e instanceof ApiError ? e.detail : 'Xác nhận thất bại.');
    }
  };

  const cot: CotLuoi<PhatHanhChoToiRow>[] = [
    { field: 'soPhieu', tieuDe: 'Số phiếu', loaiLoc: 'text', render: (r) => r.soPhieu ?? '—' },
    { field: 'boHoSoMa', tieuDe: 'Mã bộ hồ sơ', loaiLoc: 'text', render: (r) => r.boHoSo.ma },
    { field: 'revision', tieuDe: 'Revision', loaiLoc: 'number', render: (r) => r.revision },
    { field: 'phatHanhLuc', tieuDe: 'Thời điểm phát hành', loaiLoc: 'date', render: (r) => r.phatHanhLuc ?? '—' },
    {
      field: 'daXacNhan',
      tieuDe: 'Xác nhận nhận',
      loaiLoc: 'none',
      render: (r) =>
        r.daXacNhan ? (
          <Tag color="green">Đã xác nhận</Tag>
        ) : (
          <Tag color="orange">Chưa xác nhận</Tag>
        ),
    },
    {
      field: '__thaoTac',
      tieuDe: 'Thao tác',
      loaiLoc: 'none',
      rong: 150,
      an: !coXacNhan,
      render: (r) =>
        r.daXacNhan ? null : (
          <Popconfirm title="Xác nhận đã nhận hồ sơ này?" onConfirm={() => void xacNhan(r)}>
            <Button size="small" type="primary" icon={<CheckOutlined />} aria-label="Xác nhận đã nhận">
              Xác nhận đã nhận
            </Button>
          </Popconfirm>
        ),
    },
  ];

  return (
    <LuoiServer<PhatHanhChoToiRow>
      ref={luoiRef}
      tracuu={EP.phChoToiTraCuu}
      cot={cot}
      getRowId={(r) => String(r.id)}
      aria-label="Phát hành cho tôi"
    />
  );
}

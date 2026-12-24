// MH Cấu hình luồng quy trình (IV.1/IV.2 — admin): quản lý ĐỊNH NGHĨA QUY TRÌNH.
// - Tab "Danh sách định nghĩa": lưới (POST /quy-trinh/tra-cuu) → mở 1 định nghĩa để xem/sửa bước +
//   chuyển tiếp (chỉ DRAFT); tạo phiên bản mới khi đã kích hoạt; kích hoạt.
// - Tab "Tạo mới": trình soạn tạo định nghĩa mới (tạo → thêm bước → thêm tuyến → kích hoạt).
// Admin TỰ cấu hình trên UI (không hard-code). Kiểm quyền THẬT ở máy chủ.
import { useMemo, useRef, useState } from 'react';
import {
  Button,
  Typography,
  Form,
  Input,
  InputNumber,
  Select,
  Modal,
  Table,
  Tabs,
  Space,
  Tag,
  Alert,
  Card,
  Switch,
  Popconfirm,
  App,
} from '../../components/ui';
import { PlusOutlined, DeleteOutlined, EditOutlined, SaveOutlined, FolderOpenOutlined } from '@ant-design/icons';
import { LuoiServer, type CotLuoi, type LuoiServerRef } from '../../components/grid';
import { EP } from '../../api/endpoints';
import { ApiError } from '../../api/client';
import {
  taoDinhNghia,
  themBuoc,
  themChuyenTiep,
  kichHoat,
  type KieuPhanGiai,
  type DinhNghiaRow,
} from '../../api/quytrinh';
import {
  dungPayloadBuoc,
  dungTuyenTuyenTinh,
  kiemTraLuong,
  sapXepBuoc,
  type BuocSoan,
} from './luongBuilder';
import { DinhNghiaChiTietModal } from './DinhNghiaChiTiet';
import { useAuth } from '../../auth/AuthContext';

const TT_DINH_NGHIA: { value: string; label: string; color: string }[] = [
  { value: 'DRAFT', label: 'Bản nháp', color: 'default' },
  { value: 'ACTIVE', label: 'Đang hiệu lực', color: 'green' },
  { value: 'RETIRED', label: 'Ngừng', color: 'red' },
];

const KIEU_PHAN_GIAI: { value: KieuPhanGiai; label: string }[] = [
  { value: 'ROLE', label: 'Vai trò dự án' },
  { value: 'USER', label: 'Chỉ định người cụ thể' },
  { value: 'ORG_POSITION', label: 'Chức danh tại đơn vị' },
  { value: 'REL_TO_SUBMITTER', label: 'Quan hệ với người trình' },
  { value: 'PROJECT_ORG', label: 'Chức danh tại đơn vị của dự án' },
];

const LOAI_BUOC = [
  { value: 'CHECK', label: 'Kiểm tra / Thẩm định' },
  { value: 'APPROVE', label: 'Phê duyệt' },
];

function khoaTempId(): string {
  return 'tmp-' + Math.random().toString(36).slice(2, 10);
}

export function CauHinhLuongPage() {
  const { co } = useAuth();
  const coXem = co(['PERM.IV.1.VIEW']);
  const coTao = co(['PERM.IV.1.CREATE']);

  const items = [
    coXem && { key: 'ds', label: 'Danh sách định nghĩa', children: <DanhSachTab /> },
    coTao && { key: 'moi', label: 'Tạo mới', children: <SoanMoiTab /> },
  ].filter(Boolean) as { key: string; label: string; children: React.ReactNode }[];

  return (
    <div>
      <Typography.Title level={3}>Cấu hình luồng quy trình</Typography.Title>
      {items.length > 0 ? (
        <Tabs items={items} />
      ) : (
        <Alert type="warning" showIcon message="Bạn không đủ quyền cấu hình quy trình." />
      )}
    </div>
  );
}

// ===== Tab Danh sách định nghĩa (IV.1) =====
function DanhSachTab() {
  const { co } = useAuth();
  const luoiRef = useRef<LuoiServerRef>(null);
  const [moId, setMoId] = useState<number | null>(null);

  const cot: CotLuoi<DinhNghiaRow>[] = [
    { field: 'ma', tieuDe: 'Mã', loaiLoc: 'text', render: (r) => r.ma },
    { field: 'ten', tieuDe: 'Tên quy trình', loaiLoc: 'text', render: (r) => r.ten },
    { field: 'phienBan', tieuDe: 'Phiên bản', loaiLoc: 'number', render: (r) => `v${r.phienBan}` },
    {
      field: 'trangThai',
      tieuDe: 'Trạng thái',
      loaiLoc: 'set',
      tuyChonSet: TT_DINH_NGHIA.map((x) => ({ value: x.value, label: x.label })),
      render: (r) => {
        const m = TT_DINH_NGHIA.find((x) => x.value === r.trangThai);
        return <Tag color={m?.color}>{m?.label ?? r.trangThai}</Tag>;
      },
    },
    {
      field: '__thaoTac',
      tieuDe: 'Thao tác',
      loaiLoc: 'none',
      rong: 110,
      render: (r) => (
        <Button size="small" icon={<FolderOpenOutlined />} onClick={() => setMoId(r.id)}>
          Mở
        </Button>
      ),
    },
  ];

  return (
    <>
      <LuoiServer<DinhNghiaRow>
        ref={luoiRef}
        tracuu={EP.qtTraCuu}
        cot={cot}
        getRowId={(r) => String(r.id)}
        onRowClick={(r) => setMoId(r.id)}
        aria-label="Danh sách định nghĩa quy trình"
      />
      <DinhNghiaChiTietModal
        id={moId}
        co={co}
        onDong={() => setMoId(null)}
        onThayDoi={() => luoiRef.current?.taiLai()}
      />
    </>
  );
}

// ===== Tab Tạo mới (trình soạn tạo định nghĩa mới) =====
function SoanMoiTab() {
  const { co } = useAuth();
  const { message } = App.useApp();
  const [form] = Form.useForm<{ ma: string; ten: string; trinhLaiTu: 'RETURNED_STEP' | 'START' }>();
  const [buoc, setBuoc] = useState<BuocSoan[]>([]);
  const [suaBuoc, setSuaBuoc] = useState<BuocSoan | null>(null);
  const [moBuoc, setMoBuoc] = useState(false);
  const [kichHoatNgay, setKichHoatNgay] = useState(true);
  const [dangLuu, setDangLuu] = useState(false);
  const [tienTrinh, setTienTrinh] = useState<string | null>(null);

  const coTao = co(['PERM.IV.1.CREATE']);
  const coThemBuoc = co(['PERM.IV.2.CREATE']);
  const coKichHoat = co(['PERM.IV.1.TOGGLE_ACTIVE']);

  const buocSapXep = useMemo(() => sapXepBuoc(buoc), [buoc]);
  const kiemLuong = useMemo(() => kiemTraLuong(buocSapXep), [buocSapXep]);

  const themHoacSua = (b: BuocSoan) => {
    setBuoc((ds) => {
      const khac = ds.filter((x) => x.tempId !== b.tempId);
      return [...khac, b];
    });
    setMoBuoc(false);
    setSuaBuoc(null);
  };

  const xoaBuoc = (tempId: string) => setBuoc((ds) => ds.filter((x) => x.tempId !== tempId));

  const luu = async () => {
    const dn = await form.validateFields();
    if (!kiemLuong.hopLe) {
      message.error('Luồng chưa hợp lệ — xem cảnh báo bên dưới.');
      return;
    }
    setDangLuu(true);
    setTienTrinh(null);
    try {
      setTienTrinh('Tạo định nghĩa quy trình…');
      const { id: quyTrinhId } = await taoDinhNghia({
        ma: dn.ma.trim(),
        ten: dn.ten.trim(),
        trinhLaiTu: dn.trinhLaiTu,
      });
      const buocIds: number[] = [];
      for (const b of buocSapXep) {
        setTienTrinh(`Thêm bước: ${b.ten}…`);
        const { id } = await themBuoc(quyTrinhId, dungPayloadBuoc(b));
        buocIds.push(id);
      }
      setTienTrinh('Thêm tuyến chuyển tiếp…');
      for (const ct of dungTuyenTuyenTinh(buocIds)) {
        await themChuyenTiep(quyTrinhId, ct);
      }
      if (kichHoatNgay && coKichHoat) {
        setTienTrinh('Kích hoạt quy trình…');
        await kichHoat(quyTrinhId);
      }
      message.success('Đã lưu định nghĩa quy trình.');
      form.resetFields();
      setBuoc([]);
      setTienTrinh(null);
    } catch (e) {
      message.error(e instanceof ApiError ? e.detail : 'Lưu quy trình thất bại.');
      setTienTrinh((t) => (t ? `Dừng tại: ${t}` : null));
    } finally {
      setDangLuu(false);
    }
  };

  if (!coTao) {
    return <Alert type="warning" showIcon message="Bạn không đủ quyền tạo quy trình." />;
  }

  return (
    <div>
      <Typography.Paragraph type="secondary">
        Quản trị viên tự cấu hình luồng duyệt cho dự án trên giao diện (không cần lập trình lại):
        khai báo các bước, người thực hiện mỗi bước và tuyến chuyển tiếp. Mỗi lần lưu tạo một
        phiên bản định nghĩa mới; thể hiện đã trình giữ nguyên phiên bản đã ghim.
      </Typography.Paragraph>

      <Card title="Thông tin định nghĩa" size="small" style={{ marginBottom: 16 }}>
        <Form form={form} layout="vertical" initialValues={{ trinhLaiTu: 'RETURNED_STEP' }}>
          <Space wrap align="start" size="large">
            <Form.Item
              label="Mã quy trình"
              name="ma"
              rules={[{ required: true, message: 'Nhập mã' }, { max: 50 }]}
            >
              <Input style={{ width: 200 }} aria-label="Mã quy trình" />
            </Form.Item>
            <Form.Item
              label="Tên quy trình"
              name="ten"
              rules={[{ required: true, message: 'Nhập tên' }, { max: 200 }]}
            >
              <Input style={{ width: 320 }} aria-label="Tên quy trình" />
            </Form.Item>
            <Form.Item label="Khi trả lại" name="trinhLaiTu">
              <Select
                style={{ width: 220 }}
                aria-label="Cách trình lại khi trả lại"
                options={[
                  { value: 'RETURNED_STEP', label: 'Trình lại từ bước bị trả' },
                  { value: 'START', label: 'Trình lại từ đầu' },
                ]}
              />
            </Form.Item>
          </Space>
        </Form>
      </Card>

      <Card
        title="Các bước duyệt"
        size="small"
        style={{ marginBottom: 16 }}
        extra={
          coThemBuoc && (
            <Button
              type="primary"
              icon={<PlusOutlined />}
              onClick={() => {
                setSuaBuoc(null);
                setMoBuoc(true);
              }}
            >
              Thêm bước
            </Button>
          )
        }
      >
        <Table<BuocSoan>
          rowKey="tempId"
          dataSource={buocSapXep}
          pagination={false}
          locale={{ emptyText: 'Chưa có bước nào — bấm "Thêm bước".' }}
          columns={[
            { title: 'Thứ tự', dataIndex: 'thuTu', width: 80 },
            { title: 'Tên bước', dataIndex: 'ten' },
            {
              title: 'Loại',
              dataIndex: 'loaiBuoc',
              render: (v: string) => <Tag>{LOAI_BUOC.find((x) => x.value === v)?.label ?? v}</Tag>,
            },
            { title: 'Chế độ', dataIndex: 'cheDo', width: 90 },
            {
              title: 'Người thực hiện',
              dataIndex: 'kieuPhanGiai',
              render: (v: KieuPhanGiai) => KIEU_PHAN_GIAI.find((x) => x.value === v)?.label ?? v,
            },
            { title: 'Hạn (ngày)', dataIndex: 'hanNgay', width: 100 },
            {
              title: 'Thao tác',
              width: 120,
              render: (_: unknown, b: BuocSoan) => (
                <Space>
                  <Button
                    size="small"
                    icon={<EditOutlined />}
                    aria-label="Sửa bước"
                    onClick={() => {
                      setSuaBuoc(b);
                      setMoBuoc(true);
                    }}
                  />
                  <Popconfirm title="Xoá bước này?" onConfirm={() => xoaBuoc(b.tempId)}>
                    <Button size="small" danger icon={<DeleteOutlined />} aria-label="Xoá bước" />
                  </Popconfirm>
                </Space>
              ),
            },
          ]}
        />
        {buocSapXep.length > 0 && (
          <Typography.Paragraph type="secondary" style={{ marginTop: 12 }}>
            Tuyến chuyển tiếp (tuần tự):{' '}
            <Tag>Bắt đầu</Tag>
            {buocSapXep.map((b) => (
              <span key={b.tempId}>
                → <Tag color="blue">{b.ten}</Tag>
              </span>
            ))}
            → <Tag color="green">Chờ phát hành</Tag>
          </Typography.Paragraph>
        )}
      </Card>

      {!kiemLuong.hopLe && buoc.length > 0 && (
        <Alert
          type="warning"
          showIcon
          style={{ marginBottom: 16 }}
          message="Luồng chưa hợp lệ"
          description={
            <ul style={{ margin: 0, paddingLeft: 18 }}>
              {kiemLuong.loi.map((l, i) => (
                <li key={i}>{l}</li>
              ))}
            </ul>
          }
        />
      )}
      {tienTrinh && <Alert type="info" showIcon style={{ marginBottom: 16 }} message={tienTrinh} />}

      <Space>
        {coKichHoat && (
          <Space>
            <Switch checked={kichHoatNgay} onChange={setKichHoatNgay} aria-label="Kích hoạt ngay" />
            <span>Kích hoạt ngay sau khi lưu</span>
          </Space>
        )}
        <Button
          type="primary"
          icon={<SaveOutlined />}
          loading={dangLuu}
          disabled={!kiemLuong.hopLe}
          onClick={() => void luu()}
        >
          Lưu định nghĩa quy trình
        </Button>
      </Space>

      <BuocModal
        mo={moBuoc}
        buoc={suaBuoc}
        soBuoc={buoc.length}
        onHuy={() => {
          setMoBuoc(false);
          setSuaBuoc(null);
        }}
        onLuu={themHoacSua}
      />
    </div>
  );
}

interface BuocFormVal {
  thuTu: number;
  ten: string;
  loaiBuoc: 'CHECK' | 'APPROVE';
  cheDo: 'ANY' | 'ALL';
  hanNgay: number;
  kieuPhanGiai: KieuPhanGiai;
  vaiTroDuAnId?: number;
  nguoiDungId?: number;
  chucDanhId?: number;
  donViId?: number;
  quyenMa?: string;
  nguoiDuPhongId?: number;
}

function BuocModal({
  mo,
  buoc,
  soBuoc,
  onHuy,
  onLuu,
}: {
  mo: boolean;
  buoc: BuocSoan | null;
  soBuoc: number;
  onHuy: () => void;
  onLuu: (b: BuocSoan) => void;
}) {
  const [form] = Form.useForm<BuocFormVal>();
  const kieu = Form.useWatch('kieuPhanGiai', form) as KieuPhanGiai | undefined;

  const luu = async () => {
    const v = await form.validateFields();
    onLuu({
      tempId: buoc?.tempId ?? khoaTempId(),
      thuTu: v.thuTu,
      ten: v.ten,
      loaiBuoc: v.loaiBuoc,
      cheDo: v.cheDo,
      hanNgay: v.hanNgay,
      kieuPhanGiai: v.kieuPhanGiai,
      vaiTroDuAnId: v.vaiTroDuAnId ?? null,
      nguoiDungId: v.nguoiDungId ?? null,
      chucDanhId: v.chucDanhId ?? null,
      donViId: v.donViId ?? null,
      quyenMa: v.quyenMa ?? null,
      nguoiDuPhongId: v.nguoiDuPhongId ?? null,
    });
    form.resetFields();
  };

  const ban = (
    k: KieuPhanGiai[],
    name: keyof BuocFormVal,
    label: string,
    batBuoc = true,
  ) =>
    kieu && k.includes(kieu) ? (
      <Form.Item
        label={label}
        name={name}
        rules={batBuoc ? [{ required: true, message: `Nhập ${label}` }] : undefined}
      >
        <InputNumber style={{ width: '100%' }} min={1} aria-label={label} />
      </Form.Item>
    ) : null;

  return (
    <Modal
      title={buoc ? 'Sửa bước' : 'Thêm bước'}
      open={mo}
      onCancel={onHuy}
      onOk={() => void luu()}
      okText="Lưu bước"
      cancelText="Huỷ"
      destroyOnHidden
      afterOpenChange={(o) => {
        if (o) {
          form.setFieldsValue(
            buoc
              ? { ...buoc, vaiTroDuAnId: buoc.vaiTroDuAnId ?? undefined, nguoiDungId: buoc.nguoiDungId ?? undefined, chucDanhId: buoc.chucDanhId ?? undefined, donViId: buoc.donViId ?? undefined, quyenMa: buoc.quyenMa ?? undefined, nguoiDuPhongId: buoc.nguoiDuPhongId ?? undefined }
              : { thuTu: soBuoc + 1, loaiBuoc: 'CHECK', cheDo: 'ANY', hanNgay: 3, kieuPhanGiai: 'ROLE' },
          );
        }
      }}
    >
      <Form form={form} layout="vertical">
        <Space wrap>
          <Form.Item label="Thứ tự" name="thuTu" rules={[{ required: true, message: 'Nhập thứ tự' }]}>
            <InputNumber min={1} aria-label="Thứ tự bước" />
          </Form.Item>
          <Form.Item label="Hạn (ngày)" name="hanNgay" rules={[{ required: true, message: 'Nhập hạn' }]}>
            <InputNumber min={1} aria-label="Hạn ngày" />
          </Form.Item>
        </Space>
        <Form.Item label="Tên bước" name="ten" rules={[{ required: true, message: 'Nhập tên bước' }, { max: 200 }]}>
          <Input aria-label="Tên bước" />
        </Form.Item>
        <Space wrap>
          <Form.Item label="Loại bước" name="loaiBuoc" rules={[{ required: true }]}>
            <Select style={{ width: 200 }} options={LOAI_BUOC} aria-label="Loại bước" />
          </Form.Item>
          <Form.Item label="Chế độ xử lý" name="cheDo" rules={[{ required: true }]}>
            <Select
              style={{ width: 200 }}
              aria-label="Chế độ xử lý"
              options={[
                { value: 'ANY', label: 'Một người là đủ (ANY)' },
                { value: 'ALL', label: 'Cần tất cả (ALL)' },
              ]}
            />
          </Form.Item>
        </Space>
        <Form.Item
          label="Kiểu phân giải người thực hiện"
          name="kieuPhanGiai"
          rules={[{ required: true }]}
          tooltip="Người thực hiện/kiểm tra/phê duyệt tách bạch với người trình (máy chủ áp)."
        >
          <Select options={KIEU_PHAN_GIAI} aria-label="Kiểu phân giải người thực hiện" />
        </Form.Item>
        {ban(['ROLE'], 'vaiTroDuAnId', 'Vai trò dự án (ID)')}
        {ban(['USER'], 'nguoiDungId', 'Người dùng (ID)')}
        {ban(['ORG_POSITION', 'REL_TO_SUBMITTER', 'PROJECT_ORG'], 'chucDanhId', 'Chức danh (ID)')}
        {ban(['ORG_POSITION'], 'donViId', 'Đơn vị (ID)')}
        <Form.Item label="Người dự phòng (ID, tuỳ chọn)" name="nguoiDuPhongId">
          <InputNumber style={{ width: '100%' }} min={1} aria-label="Người dự phòng" />
        </Form.Item>
      </Form>
    </Modal>
  );
}

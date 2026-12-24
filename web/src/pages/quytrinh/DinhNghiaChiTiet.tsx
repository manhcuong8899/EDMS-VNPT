// Chi tiết + sửa một ĐỊNH NGHĨA QUY TRÌNH (IV.1/IV.2): xem bước + tuyến chuyển tiếp; khi DRAFT
// cho phép thêm/sửa/xoá bước, thêm/xoá tuyến, và kích hoạt; khi ACTIVE cho tạo PHIÊN BẢN MỚI
// (DRAFT) để sửa. Ghi qua api.* (CSRF). Máy chủ chặn sửa khi không phải DRAFT + kiểm quyền THẬT.
import { useCallback, useEffect, useState } from 'react';
import {
  Alert,
  App,
  Button,
  Form,
  Input,
  InputNumber,
  Modal,
  Popconfirm,
  Select,
  Space,
  Spin,
  Table,
  Tag,
  Typography,
} from '../../components/ui';
import { PlusOutlined, EditOutlined, DeleteOutlined } from '@ant-design/icons';
import { ApiError } from '../../api/client';
import {
  chiTietDinhNghia,
  themBuoc,
  suaBuoc,
  xoaBuoc,
  themChuyenTiep,
  xoaChuyenTiep,
  nhanBanDinhNghia,
  kichHoat,
  type ChiTietDinhNghia,
  type BuocChiTiet,
  type ChuyenTiepChiTiet,
  type ThemBuocInput,
  type KieuPhanGiai,
  type KetQuaTuyen,
} from '../../api/quytrinh';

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

const TT_DN: Record<string, { label: string; color: string }> = {
  DRAFT: { label: 'Bản nháp', color: 'default' },
  ACTIVE: { label: 'Đang hiệu lực', color: 'green' },
  RETIRED: { label: 'Ngừng', color: 'red' },
};

export function DinhNghiaChiTietModal({
  id,
  co,
  onDong,
  onThayDoi,
}: {
  id: number | null;
  /** Kiểm quyền để ẩn/hiện nút. */
  co: (q: string[]) => boolean;
  onDong: () => void;
  /** Gọi khi dữ liệu đổi (kích hoạt/tạo phiên bản) để lưới ngoài tải lại. */
  onThayDoi?: () => void;
}) {
  const { message } = App.useApp();
  const [ct, setCt] = useState<ChiTietDinhNghia | null>(null);
  const [dangTai, setDangTai] = useState(false);
  const [loi, setLoi] = useState<string | null>(null);
  const [moBuoc, setMoBuoc] = useState<BuocChiTiet | null | 'moi'>(null);
  const [moTuyen, setMoTuyen] = useState(false);
  const [dangXuLy, setDangXuLy] = useState(false);

  const coSuaBuoc = co(['PERM.IV.2.UPDATE']);
  const coThemBuoc = co(['PERM.IV.2.CREATE']);
  const coXoaBuoc = co(['PERM.IV.2.DELETE']);
  const coKichHoat = co(['PERM.IV.1.TOGGLE_ACTIVE']);
  const coTaoPhienBan = co(['PERM.IV.1.CREATE']);

  const tai = useCallback(async () => {
    if (id == null) return;
    setDangTai(true);
    setLoi(null);
    try {
      setCt(await chiTietDinhNghia(id));
    } catch (e) {
      setLoi(e instanceof ApiError ? e.detail : 'Không tải được định nghĩa.');
    } finally {
      setDangTai(false);
    }
  }, [id]);

  useEffect(() => {
    void tai();
  }, [tai]);

  const laDraft = ct?.dinhNghia.trangThai === 'DRAFT';

  const luuBuoc = async (payload: ThemBuocInput, buocId?: number) => {
    if (id == null) return;
    setDangXuLy(true);
    try {
      if (buocId) await suaBuoc(id, buocId, payload);
      else await themBuoc(id, payload);
      message.success('Đã lưu bước.');
      setMoBuoc(null);
      await tai();
    } catch (e) {
      message.error(e instanceof ApiError ? e.detail : 'Lưu bước thất bại.');
    } finally {
      setDangXuLy(false);
    }
  };

  const xoaMotBuoc = async (buocId: number) => {
    if (id == null) return;
    try {
      await xoaBuoc(id, buocId);
      message.success('Đã xoá bước.');
      await tai();
    } catch (e) {
      message.error(e instanceof ApiError ? e.detail : 'Xoá bước thất bại.');
    }
  };

  const xoaMotTuyen = async (ctId: number) => {
    if (id == null) return;
    try {
      await xoaChuyenTiep(id, ctId);
      message.success('Đã xoá tuyến.');
      await tai();
    } catch (e) {
      message.error(e instanceof ApiError ? e.detail : 'Xoá tuyến thất bại.');
    }
  };

  const kichHoatNgay = async () => {
    if (id == null) return;
    setDangXuLy(true);
    try {
      await kichHoat(id);
      message.success('Đã kích hoạt quy trình.');
      await tai();
      onThayDoi?.();
    } catch (e) {
      message.error(e instanceof ApiError ? e.detail : 'Kích hoạt thất bại.');
    } finally {
      setDangXuLy(false);
    }
  };

  const taoPhienBan = async () => {
    if (id == null) return;
    setDangXuLy(true);
    try {
      const { id: moiId } = await nhanBanDinhNghia(id);
      message.success(`Đã tạo phiên bản mới (DRAFT) #${moiId} để chỉnh sửa.`);
      onThayDoi?.();
      onDong();
    } catch (e) {
      message.error(e instanceof ApiError ? e.detail : 'Tạo phiên bản mới thất bại.');
    } finally {
      setDangXuLy(false);
    }
  };

  const tenBuoc = (buocId: number | null): string => {
    if (buocId == null) return 'Bắt đầu';
    return ct?.buoc.find((b) => b.id === buocId)?.ten ?? `#${buocId}`;
  };

  return (
    <Modal
      title={
        ct
          ? `Quy trình ${ct.dinhNghia.ma} — ${ct.dinhNghia.ten} (v${ct.dinhNghia.phienBan})`
          : 'Định nghĩa quy trình'
      }
      open={id != null}
      onCancel={onDong}
      footer={null}
      width={820}
      destroyOnHidden
    >
      <Spin spinning={dangTai}>
        {loi && <Alert type="error" showIcon message={loi} style={{ marginBottom: 12 }} />}
        {ct && (
          <>
            <Space wrap style={{ marginBottom: 12 }}>
              <Tag color={TT_DN[ct.dinhNghia.trangThai]?.color}>
                {TT_DN[ct.dinhNghia.trangThai]?.label ?? ct.dinhNghia.trangThai}
              </Tag>
              <Typography.Text type="secondary">
                Trình lại:{' '}
                {ct.dinhNghia.trinhLaiTu === 'START' ? 'Từ đầu' : 'Từ bước bị trả'}
              </Typography.Text>
              {laDraft && coKichHoat && (
                <Popconfirm title="Kích hoạt quy trình này?" onConfirm={() => void kichHoatNgay()}>
                  <Button type="primary" size="small" loading={dangXuLy}>
                    Kích hoạt
                  </Button>
                </Popconfirm>
              )}
              {!laDraft && coTaoPhienBan && (
                <Button size="small" loading={dangXuLy} onClick={() => void taoPhienBan()}>
                  Tạo phiên bản mới để sửa
                </Button>
              )}
            </Space>

            {!laDraft && (
              <Alert
                type="info"
                showIcon
                style={{ marginBottom: 12 }}
                message="Định nghĩa đã kích hoạt — chỉ xem. Tạo phiên bản mới để chỉnh sửa."
              />
            )}

            <Typography.Title level={5} style={{ marginBottom: 8 }}>
              Các bước{' '}
              {laDraft && coThemBuoc && (
                <Button
                  size="small"
                  icon={<PlusOutlined />}
                  onClick={() => setMoBuoc('moi')}
                  style={{ marginInlineStart: 8 }}
                >
                  Thêm bước
                </Button>
              )}
            </Typography.Title>
            <Table<BuocChiTiet>
              rowKey="id"
              size="small"
              pagination={false}
              dataSource={[...ct.buoc].sort((a, b) => a.thuTu - b.thuTu)}
              locale={{ emptyText: 'Chưa có bước.' }}
              style={{ marginBottom: 16 }}
              columns={[
                { title: 'Thứ tự', dataIndex: 'thuTu', width: 70 },
                { title: 'Tên bước', dataIndex: 'ten' },
                {
                  title: 'Loại',
                  dataIndex: 'loaiBuoc',
                  render: (v: string) => LOAI_BUOC.find((x) => x.value === v)?.label ?? v,
                },
                { title: 'Chế độ', dataIndex: 'cheDo', width: 80 },
                {
                  title: 'Người thực hiện',
                  dataIndex: 'kieuPhanGiai',
                  render: (v: KieuPhanGiai) => KIEU_PHAN_GIAI.find((x) => x.value === v)?.label ?? v,
                },
                { title: 'Hạn', dataIndex: 'hanNgay', width: 60 },
                ...(laDraft && (coSuaBuoc || coXoaBuoc)
                  ? [
                      {
                        title: 'Thao tác',
                        width: 110,
                        render: (_: unknown, b: BuocChiTiet) => (
                          <Space>
                            {coSuaBuoc && (
                              <Button
                                size="small"
                                icon={<EditOutlined />}
                                aria-label="Sửa bước"
                                onClick={() => setMoBuoc(b)}
                              />
                            )}
                            {coXoaBuoc && (
                              <Popconfirm title="Xoá bước này?" onConfirm={() => void xoaMotBuoc(b.id)}>
                                <Button size="small" danger icon={<DeleteOutlined />} aria-label="Xoá bước" />
                              </Popconfirm>
                            )}
                          </Space>
                        ),
                      },
                    ]
                  : []),
              ]}
            />

            <Typography.Title level={5} style={{ marginBottom: 8 }}>
              Tuyến chuyển tiếp{' '}
              {laDraft && coThemBuoc && (
                <Button
                  size="small"
                  icon={<PlusOutlined />}
                  onClick={() => setMoTuyen(true)}
                  style={{ marginInlineStart: 8 }}
                >
                  Thêm tuyến
                </Button>
              )}
            </Typography.Title>
            <Table<ChuyenTiepChiTiet>
              rowKey="id"
              size="small"
              pagination={false}
              dataSource={ct.chuyenTiep}
              locale={{ emptyText: 'Chưa có tuyến.' }}
              columns={[
                { title: 'Từ', dataIndex: 'tuBuocId', render: (v: number | null) => tenBuoc(v) },
                {
                  title: 'Đến',
                  dataIndex: 'denBuocId',
                  render: (v: number | null) => (v == null ? 'Chờ phát hành' : tenBuoc(v)),
                },
                {
                  title: 'Kết quả',
                  dataIndex: 'ketQua',
                  width: 110,
                  render: (v: string) => (
                    <Tag color={v === 'PASS' ? 'green' : 'orange'}>{v === 'PASS' ? 'Đạt' : 'Trả lại'}</Tag>
                  ),
                },
                ...(laDraft && coXoaBuoc
                  ? [
                      {
                        title: 'Thao tác',
                        width: 90,
                        render: (_: unknown, c: ChuyenTiepChiTiet) => (
                          <Popconfirm title="Xoá tuyến này?" onConfirm={() => void xoaMotTuyen(c.id)}>
                            <Button size="small" danger icon={<DeleteOutlined />} aria-label="Xoá tuyến" />
                          </Popconfirm>
                        ),
                      },
                    ]
                  : []),
              ]}
            />
          </>
        )}
      </Spin>

      {moBuoc !== null && ct && (
        <BuocApiModal
          buoc={moBuoc === 'moi' ? null : moBuoc}
          soBuoc={ct.buoc.length}
          dangLuu={dangXuLy}
          onHuy={() => setMoBuoc(null)}
          onLuu={(payload) => void luuBuoc(payload, moBuoc === 'moi' ? undefined : moBuoc.id)}
        />
      )}

      {moTuyen && ct && (
        <TuyenApiModal
          buoc={ct.buoc}
          dangLuu={dangXuLy}
          onHuy={() => setMoTuyen(false)}
          onLuu={async (tuBuocId, denBuocId, ketQua) => {
            if (id == null) return;
            setDangXuLy(true);
            try {
              await themChuyenTiep(id, { tuBuocId, denBuocId, ketQua });
              message.success('Đã thêm tuyến.');
              setMoTuyen(false);
              await tai();
            } catch (e) {
              message.error(e instanceof ApiError ? e.detail : 'Thêm tuyến thất bại.');
            } finally {
              setDangXuLy(false);
            }
          }}
        />
      )}
    </Modal>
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
  nguoiDuPhongId?: number;
}

function BuocApiModal({
  buoc,
  soBuoc,
  dangLuu,
  onHuy,
  onLuu,
}: {
  buoc: BuocChiTiet | null;
  soBuoc: number;
  dangLuu: boolean;
  onHuy: () => void;
  onLuu: (payload: ThemBuocInput) => void;
}) {
  const [form] = Form.useForm<BuocFormVal>();
  const kieu = Form.useWatch('kieuPhanGiai', form) as KieuPhanGiai | undefined;

  const luu = async () => {
    const v = await form.validateFields();
    onLuu({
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
      nguoiDuPhongId: v.nguoiDuPhongId ?? null,
    });
  };

  const ban = (k: KieuPhanGiai[], name: keyof BuocFormVal, label: string) =>
    kieu && k.includes(kieu) ? (
      <Form.Item label={label} name={name} rules={[{ required: true, message: `Nhập ${label}` }]}>
        <InputNumber style={{ width: '100%' }} min={1} aria-label={label} />
      </Form.Item>
    ) : null;

  return (
    <Modal
      title={buoc ? 'Sửa bước' : 'Thêm bước'}
      open
      onCancel={onHuy}
      onOk={() => void luu()}
      okText="Lưu bước"
      cancelText="Huỷ"
      confirmLoading={dangLuu}
      destroyOnHidden
      afterOpenChange={(o) => {
        if (o) {
          form.setFieldsValue(
            buoc
              ? {
                  thuTu: buoc.thuTu,
                  ten: buoc.ten,
                  loaiBuoc: buoc.loaiBuoc,
                  cheDo: buoc.cheDo,
                  hanNgay: buoc.hanNgay,
                  kieuPhanGiai: buoc.kieuPhanGiai,
                  vaiTroDuAnId: buoc.vaiTroDuAnId ?? undefined,
                  nguoiDungId: buoc.nguoiDungId ?? undefined,
                  chucDanhId: buoc.chucDanhId ?? undefined,
                  donViId: buoc.donViId ?? undefined,
                  nguoiDuPhongId: buoc.nguoiDuPhongId ?? undefined,
                }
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
        <Form.Item label="Kiểu phân giải người thực hiện" name="kieuPhanGiai" rules={[{ required: true }]}>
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

function TuyenApiModal({
  buoc,
  dangLuu,
  onHuy,
  onLuu,
}: {
  buoc: BuocChiTiet[];
  dangLuu: boolean;
  onHuy: () => void;
  onLuu: (tuBuocId: number | null, denBuocId: number | null, ketQua: KetQuaTuyen) => void;
}) {
  const [tuBuocId, setTuBuocId] = useState<number | null>(null);
  const [denBuocId, setDenBuocId] = useState<number | null>(null);
  const [ketQua, setKetQua] = useState<KetQuaTuyen>('PASS');

  const optBuoc = [...buoc]
    .sort((a, b) => a.thuTu - b.thuTu)
    .map((b) => ({ value: b.id, label: `${b.thuTu}. ${b.ten}` }));

  return (
    <Modal
      title="Thêm tuyến chuyển tiếp"
      open
      onCancel={onHuy}
      onOk={() => onLuu(tuBuocId, denBuocId, ketQua)}
      okText="Thêm tuyến"
      cancelText="Huỷ"
      confirmLoading={dangLuu}
      destroyOnHidden
    >
      <Form layout="vertical">
        <Form.Item label="Từ bước">
          <Select
            allowClear
            placeholder="Bắt đầu"
            value={tuBuocId ?? undefined}
            onChange={(v) => setTuBuocId((v as number) ?? null)}
            options={optBuoc}
            aria-label="Từ bước"
          />
        </Form.Item>
        <Form.Item label="Đến bước">
          <Select
            allowClear
            placeholder="Chờ phát hành (kết thúc)"
            value={denBuocId ?? undefined}
            onChange={(v) => setDenBuocId((v as number) ?? null)}
            options={optBuoc}
            aria-label="Đến bước"
          />
        </Form.Item>
        <Form.Item label="Kết quả tuyến">
          <Select
            value={ketQua}
            onChange={(v) => setKetQua(v as KetQuaTuyen)}
            options={[
              { value: 'PASS', label: 'Đạt (đi tiếp)' },
              { value: 'RETURN', label: 'Trả lại' },
            ]}
            aria-label="Kết quả tuyến"
          />
        </Form.Item>
      </Form>
    </Modal>
  );
}

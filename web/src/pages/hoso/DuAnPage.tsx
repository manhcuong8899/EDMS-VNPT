// MH Dự án (I.1): lưới tra cứu (LuoiServer → POST /du-an/tra-cuu) lọc/sắp trên cột + xuất
// Excel; tạo/sửa dự án; chuyển trạng thái; vào 1 dự án → cây thư mục + bộ hồ sơ (trang chi tiết).
import { useRef, useState } from 'react';
import { useNavigate } from 'react-router-dom';
import {
  App,
  Button,
  Form,
  Input,
  Modal,
  Select,
  Space,
  Switch,
  Tag,
  Typography,
} from '../../components/ui';
import { EditOutlined, PlusOutlined, SwapOutlined } from '@ant-design/icons';
import { LuoiServer, type CotLuoi, type LuoiServerRef } from '../../components/grid';
import { EP } from '../../api/endpoints';
import { ApiError } from '../../api/client';
import { capNhatDuAn, doiTrangThaiDuAn, taoDuAn } from '../../api/hoso';
import type { DuAnRow } from '../../api/hosoTypes';
import { useAuth } from '../../auth/AuthContext';

export const TRANG_THAI_DU_AN = [
  { value: 'PREPARING', label: 'Chuẩn bị', color: 'default' },
  { value: 'ACTIVE', label: 'Đang hoạt động', color: 'green' },
  { value: 'PAUSED', label: 'Tạm dừng', color: 'orange' },
  { value: 'CLOSED', label: 'Đã đóng', color: 'red' },
] as const;

function tagTrangThai(tt: string) {
  const m = TRANG_THAI_DU_AN.find((x) => x.value === tt);
  return <Tag color={m?.color}>{m?.label ?? tt}</Tag>;
}

interface GiaTriDuAn {
  ma: string;
  ten: string;
  moTa?: string;
  choBinhLuan: boolean;
  batXacNhan: boolean;
}

export function DuAnPage() {
  const { co } = useAuth();
  const { message } = App.useApp();
  const nav = useNavigate();
  const luoiRef = useRef<LuoiServerRef>(null);
  const [form] = Form.useForm<GiaTriDuAn>();
  const [moForm, setMoForm] = useState(false);
  const [dangSua, setDangSua] = useState<DuAnRow | null>(null);
  const [dangLuu, setDangLuu] = useState(false);
  const [doiTT, setDoiTT] = useState<DuAnRow | null>(null);
  const [ttMoi, setTtMoi] = useState('ACTIVE');

  const coTao = co(['PERM.I.1.CREATE_PROJECT']);
  const coSua = co(['PERM.I.1.UPDATE']);
  const coDoiTT = co(['PERM.I.1.CHANGE_STATE']);
  const coXuat = co(['PERM.I.1.EXPORT_EXCEL']);

  const taiLai = () => luoiRef.current?.taiLai();

  const moTao = () => {
    setDangSua(null);
    form.resetFields();
    setMoForm(true);
  };
  const moSua = (r: DuAnRow) => {
    setDangSua(r);
    form.setFieldsValue({
      ma: r.ma,
      ten: r.ten,
      moTa: r.moTa ?? undefined,
      choBinhLuan: r.choBinhLuan,
      batXacNhan: r.batXacNhan,
    });
    setMoForm(true);
  };

  const luu = async () => {
    const v = await form.validateFields();
    setDangLuu(true);
    try {
      if (dangSua) await capNhatDuAn(dangSua.id, v);
      else await taoDuAn(v);
      message.success('Đã lưu dự án');
      setMoForm(false);
      taiLai();
    } catch (e) {
      if (e instanceof ApiError) {
        const theoTruong = e.loiTheoTruong();
        const items = Object.entries(theoTruong).map(([name, ly]) => ({ name, errors: [ly] }));
        if (items.length) form.setFields(items as never);
        else message.error(e.detail);
      } else message.error('Lưu thất bại');
    } finally {
      setDangLuu(false);
    }
  };

  const luuDoiTT = async () => {
    if (!doiTT) return;
    try {
      await doiTrangThaiDuAn(doiTT.id, ttMoi);
      message.success('Đã chuyển trạng thái');
      setDoiTT(null);
      taiLai();
    } catch (e) {
      message.error(e instanceof ApiError ? e.detail : 'Chuyển trạng thái thất bại');
    }
  };

  const cot: CotLuoi<DuAnRow>[] = [
    { field: 'ma', tieuDe: 'Mã dự án', loaiLoc: 'text', render: (r) => r.ma },
    { field: 'ten', tieuDe: 'Tên dự án', loaiLoc: 'text', render: (r) => r.ten },
    {
      field: 'trangThai',
      tieuDe: 'Trạng thái',
      loaiLoc: 'set',
      tuyChonSet: TRANG_THAI_DU_AN.map((x) => ({ value: x.value, label: x.label })),
      render: (r) => tagTrangThai(r.trangThai),
    },
    {
      field: '__thaoTac',
      tieuDe: 'Thao tác',
      loaiLoc: 'none',
      rong: 160,
      render: (r) => (
        <Space size={4} onClick={(e) => e.stopPropagation()}>
          {coSua && (
            <Button size="small" icon={<EditOutlined />} onClick={() => moSua(r)} aria-label="Sửa dự án" />
          )}
          {coDoiTT && (
            <Button
              size="small"
              icon={<SwapOutlined />}
              onClick={() => {
                setDoiTT(r);
                setTtMoi(r.trangThai);
              }}
              aria-label="Chuyển trạng thái"
            />
          )}
        </Space>
      ),
    },
  ];

  return (
    <div>
      <Typography.Title level={3}>Dự án</Typography.Title>
      <LuoiServer<DuAnRow>
        ref={luoiRef}
        tracuu={EP.daTraCuu}
        cot={cot}
        xuat={EP.daXuat}
        coQuyenXuat={coXuat}
        tenTepXuat="du-an.xlsx"
        getRowId={(r) => String(r.id)}
        onRowClick={(r) => nav(`/ho-so/du-an/${r.id}`)}
        aria-label="Danh sách dự án"
        thaoTac={
          coTao ? (
            <Button type="primary" icon={<PlusOutlined />} onClick={moTao}>
              Thêm dự án
            </Button>
          ) : undefined
        }
      />

      <Modal
        title={dangSua ? 'Sửa dự án' : 'Thêm dự án'}
        open={moForm}
        onCancel={() => setMoForm(false)}
        onOk={() => void luu()}
        confirmLoading={dangLuu}
        okText="Lưu"
        cancelText="Huỷ"
        destroyOnHidden
      >
        <Form
          form={form}
          layout="vertical"
          initialValues={{ choBinhLuan: true, batXacNhan: true }}
        >
          <Form.Item label="Mã dự án" name="ma" rules={[{ required: true, message: 'Nhập mã dự án' }]}>
            <Input disabled={!!dangSua} aria-label="Mã dự án" />
          </Form.Item>
          <Form.Item label="Tên dự án" name="ten" rules={[{ required: true, message: 'Nhập tên dự án' }]}>
            <Input aria-label="Tên dự án" />
          </Form.Item>
          <Form.Item label="Mô tả" name="moTa">
            <Input.TextArea autoSize={{ minRows: 2, maxRows: 4 }} aria-label="Mô tả" />
          </Form.Item>
          <Form.Item label="Cho phép bình luận" name="choBinhLuan" valuePropName="checked">
            <Switch checkedChildren="Bật" unCheckedChildren="Tắt" />
          </Form.Item>
          <Form.Item label="Bắt buộc xác nhận" name="batXacNhan" valuePropName="checked">
            <Switch checkedChildren="Bật" unCheckedChildren="Tắt" />
          </Form.Item>
        </Form>
      </Modal>

      <Modal
        title="Chuyển trạng thái dự án"
        open={!!doiTT}
        onCancel={() => setDoiTT(null)}
        onOk={() => void luuDoiTT()}
        okText="Chuyển"
        cancelText="Huỷ"
        destroyOnHidden
      >
        <Select
          value={ttMoi}
          onChange={setTtMoi}
          style={{ width: '100%' }}
          aria-label="Trạng thái mới"
          options={TRANG_THAI_DU_AN.map((x) => ({ value: x.value, label: x.label }))}
        />
      </Modal>
    </div>
  );
}

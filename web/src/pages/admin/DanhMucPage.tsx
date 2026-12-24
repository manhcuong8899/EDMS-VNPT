// MH Danh mục dùng chung (VI.8): CRUD danh_muc (định dạng tệp, loại cấp tổ chức, chức danh…).
import { useRef, useState } from 'react';
import {
  Button,
  Space,
  Tag,
  Typography,
  Form,
  Input,
  InputNumber,
  Switch,
  Modal,
  Popconfirm,
  App,
} from '../../components/ui';
import { PlusOutlined, EditOutlined, DeleteOutlined } from '@ant-design/icons';
import { LuoiServer, type CotLuoi, type LuoiServerRef } from '../../components/grid';
import { EP } from '../../api/endpoints';
import { ApiError } from '../../api/client';
import { taoDanhMuc, suaDanhMuc, xoaDanhMuc } from '../../api/admin';
import type { DanhMucRow } from '../../api/adminTypes';
import { useAuth } from '../../auth/AuthContext';

interface GiaTriDM {
  loai: string;
  ma: string;
  ten: string;
  thuTu: number;
  active: boolean;
}

export function DanhMucPage() {
  const { co } = useAuth();
  const { message } = App.useApp();
  const luoiRef = useRef<LuoiServerRef>(null);
  const [form] = Form.useForm<GiaTriDM>();
  const [moForm, setMoForm] = useState(false);
  const [dangSua, setDangSua] = useState<DanhMucRow | null>(null);
  const [dangLuu, setDangLuu] = useState(false);

  const coTao = co(['PERM.VI.8.CREATE']);
  const coSua = co(['PERM.VI.8.UPDATE']);
  const coXoa = co(['PERM.VI.8.DELETE']);

  const taiLai = () => luoiRef.current?.taiLai();

  const moTao = () => {
    setDangSua(null);
    form.resetFields();
    setMoForm(true);
  };
  const moSua = (r: DanhMucRow) => {
    setDangSua(r);
    form.setFieldsValue({ loai: r.loai, ma: r.ma, ten: r.ten, thuTu: r.thuTu, active: r.active });
    setMoForm(true);
  };

  const luu = async () => {
    const v = await form.validateFields();
    setDangLuu(true);
    try {
      const payload = { loai: v.loai, ma: v.ma, ten: v.ten, thuTu: v.thuTu ?? 0, active: v.active };
      if (dangSua) await suaDanhMuc(dangSua.id, payload);
      else await taoDanhMuc(payload);
      message.success('Đã lưu danh mục');
      setMoForm(false);
      taiLai();
    } catch (e) {
      message.error(e instanceof ApiError ? e.detail : 'Lưu thất bại');
    } finally {
      setDangLuu(false);
    }
  };

  const xoa = async (r: DanhMucRow) => {
    try {
      await xoaDanhMuc(r.id);
      message.success('Đã xoá danh mục');
      taiLai();
    } catch (e) {
      message.error(e instanceof ApiError ? e.detail : 'Xoá thất bại');
    }
  };

  const cot: CotLuoi<DanhMucRow>[] = [
    { field: 'loai', tieuDe: 'Loại danh mục', loaiLoc: 'set', render: (r) => <Tag>{r.loai}</Tag> },
    { field: 'ma', tieuDe: 'Mã', loaiLoc: 'text', render: (r) => r.ma },
    { field: 'ten', tieuDe: 'Tên', loaiLoc: 'text', render: (r) => r.ten },
    { field: 'thuTu', tieuDe: 'Thứ tự', loaiLoc: 'none', rong: 90, render: (r) => String(r.thuTu) },
    {
      field: 'active',
      tieuDe: 'Trạng thái',
      loaiLoc: 'set',
      tuyChonSet: [
        { value: true, label: 'Hiệu lực' },
        { value: false, label: 'Ngừng' },
      ],
      render: (r) => (r.active ? <Tag color="green">Hiệu lực</Tag> : <Tag>Ngừng</Tag>),
    },
    {
      field: '__thaoTac',
      tieuDe: 'Thao tác',
      loaiLoc: 'none',
      rong: 140,
      render: (r) => (
        <Space size={4} onClick={(e) => e.stopPropagation()}>
          {coSua && (
            <Button size="small" icon={<EditOutlined />} onClick={() => moSua(r)} aria-label="Sửa" />
          )}
          {coXoa && (
            <Popconfirm title="Xoá mục này?" onConfirm={() => void xoa(r)} okText="Xoá" cancelText="Huỷ">
              <Button size="small" danger icon={<DeleteOutlined />} aria-label="Xoá" />
            </Popconfirm>
          )}
        </Space>
      ),
    },
  ];

  return (
    <div>
      <Typography.Title level={3}>Danh mục dùng chung</Typography.Title>
      <LuoiServer<DanhMucRow>
        ref={luoiRef}
        tracuu={EP.danhMucTraCuu}
        cot={cot}
        getRowId={(r) => String(r.id)}
        onRowClick={coSua ? moSua : undefined}
        aria-label="Danh sách danh mục"
        thaoTac={
          coTao ? (
            <Button type="primary" icon={<PlusOutlined />} onClick={moTao}>
              Thêm danh mục
            </Button>
          ) : undefined
        }
      />
      <Modal
        title={dangSua ? 'Sửa danh mục' : 'Thêm danh mục'}
        open={moForm}
        onCancel={() => setMoForm(false)}
        onOk={() => void luu()}
        confirmLoading={dangLuu}
        okText="Lưu"
        cancelText="Huỷ"
        destroyOnHidden
      >
        <Form form={form} layout="vertical" initialValues={{ active: true, thuTu: 0 }}>
          <Form.Item
            label="Loại danh mục"
            name="loai"
            rules={[{ required: true, message: 'Nhập loại danh mục' }]}
            extra="vd: DINH_DANG_TEP, LOAI_CAP_TO_CHUC, CHUC_DANH…"
          >
            <Input disabled={!!dangSua} aria-label="Loại danh mục" />
          </Form.Item>
          <Form.Item label="Mã" name="ma" rules={[{ required: true, message: 'Nhập mã' }]}>
            <Input disabled={!!dangSua} aria-label="Mã" />
          </Form.Item>
          <Form.Item label="Tên" name="ten" rules={[{ required: true, message: 'Nhập tên' }]}>
            <Input aria-label="Tên" />
          </Form.Item>
          <Form.Item label="Thứ tự" name="thuTu">
            <InputNumber style={{ width: '100%' }} min={0} aria-label="Thứ tự" />
          </Form.Item>
          <Form.Item label="Hiệu lực" name="active" valuePropName="checked">
            <Switch checkedChildren="Bật" unCheckedChildren="Tắt" />
          </Form.Item>
        </Form>
      </Modal>
    </div>
  );
}

// MH Nhóm người dùng (VII.2): danh sách + tạo/sửa/xoá/kích hoạt. Lưới dùng chung.
import { useRef, useState } from 'react';
import {
  Button,
  Space,
  Tag,
  Typography,
  Form,
  Input,
  Switch,
  Modal,
  Popconfirm,
  App,
} from '../../components/ui';
import { PlusOutlined, EditOutlined, DeleteOutlined } from '@ant-design/icons';
import { LuoiServer, type CotLuoi, type LuoiServerRef } from '../../components/grid';
import { EP } from '../../api/endpoints';
import { ApiError } from '../../api/client';
import { taoNhom, suaNhom, xoaNhom } from '../../api/admin';
import type { NhomRow } from '../../api/adminTypes';
import { useAuth } from '../../auth/AuthContext';

interface GiaTriNhom {
  ma: string;
  ten: string;
  active: boolean;
}

export function NhomPage() {
  const { co } = useAuth();
  const { message } = App.useApp();
  const luoiRef = useRef<LuoiServerRef>(null);
  const [form] = Form.useForm<GiaTriNhom>();
  const [moForm, setMoForm] = useState(false);
  const [dangSua, setDangSua] = useState<NhomRow | null>(null);
  const [dangLuu, setDangLuu] = useState(false);

  const coTao = co(['PERM.VII.2.CREATE']);
  const coSua = co(['PERM.VII.2.UPDATE']);
  const coXoa = co(['PERM.VII.2.DELETE']);

  const taiLai = () => luoiRef.current?.taiLai();

  const moTao = () => {
    setDangSua(null);
    form.resetFields();
    setMoForm(true);
  };
  const moSua = (r: NhomRow) => {
    setDangSua(r);
    form.setFieldsValue({ ma: r.ma, ten: r.ten, active: r.active });
    setMoForm(true);
  };

  const luu = async () => {
    const v = await form.validateFields();
    setDangLuu(true);
    try {
      if (dangSua) await suaNhom(dangSua.id, v.ma, v.ten, v.active);
      else await taoNhom(v.ma, v.ten, v.active);
      message.success('Đã lưu nhóm');
      setMoForm(false);
      taiLai();
    } catch (e) {
      message.error(e instanceof ApiError ? e.detail : 'Lưu thất bại');
    } finally {
      setDangLuu(false);
    }
  };

  const xoa = async (r: NhomRow) => {
    try {
      await xoaNhom(r.id);
      message.success('Đã xoá nhóm');
      taiLai();
    } catch (e) {
      message.error(e instanceof ApiError ? e.detail : 'Xoá thất bại');
    }
  };

  const cot: CotLuoi<NhomRow>[] = [
    { field: 'ma', tieuDe: 'Mã nhóm', loaiLoc: 'text', render: (r) => r.ma },
    { field: 'ten', tieuDe: 'Tên nhóm', loaiLoc: 'text', render: (r) => r.ten },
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
            <Popconfirm title="Xoá nhóm này?" onConfirm={() => void xoa(r)} okText="Xoá" cancelText="Huỷ">
              <Button size="small" danger icon={<DeleteOutlined />} aria-label="Xoá" />
            </Popconfirm>
          )}
        </Space>
      ),
    },
  ];

  return (
    <div>
      <Typography.Title level={3}>Nhóm người dùng</Typography.Title>
      <LuoiServer<NhomRow>
        ref={luoiRef}
        tracuu={EP.nhomTraCuu}
        cot={cot}
        getRowId={(r) => String(r.id)}
        onRowClick={coSua ? moSua : undefined}
        aria-label="Danh sách nhóm"
        thaoTac={
          coTao ? (
            <Button type="primary" icon={<PlusOutlined />} onClick={moTao}>
              Thêm nhóm
            </Button>
          ) : undefined
        }
      />
      <Modal
        title={dangSua ? 'Sửa nhóm' : 'Thêm nhóm'}
        open={moForm}
        onCancel={() => setMoForm(false)}
        onOk={() => void luu()}
        confirmLoading={dangLuu}
        okText="Lưu"
        cancelText="Huỷ"
        destroyOnHidden
      >
        <Form form={form} layout="vertical" initialValues={{ active: true }}>
          <Form.Item label="Mã nhóm" name="ma" rules={[{ required: true, message: 'Nhập mã nhóm' }]}>
            <Input disabled={!!dangSua} aria-label="Mã nhóm" />
          </Form.Item>
          <Form.Item label="Tên nhóm" name="ten" rules={[{ required: true, message: 'Nhập tên nhóm' }]}>
            <Input aria-label="Tên nhóm" />
          </Form.Item>
          <Form.Item label="Hiệu lực" name="active" valuePropName="checked">
            <Switch checkedChildren="Bật" unCheckedChildren="Tắt" />
          </Form.Item>
        </Form>
      </Modal>
    </div>
  );
}

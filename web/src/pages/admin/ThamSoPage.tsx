// MH Tham số hệ thống (VII.5): danh sách tham_so (lưới dùng chung) + sửa giá trị theo kiểu.
import { useRef, useState } from 'react';
import {
  Button,
  Tag,
  Typography,
  Form,
  Input,
  Switch,
  InputNumber,
  Modal,
  App,
} from '../../components/ui';
import { EditOutlined } from '@ant-design/icons';
import { LuoiServer, type CotLuoi, type LuoiServerRef } from '../../components/grid';
import { EP } from '../../api/endpoints';
import { ApiError } from '../../api/client';
import { capNhatThamSo } from '../../api/admin';
import type { ThamSoRow } from '../../api/adminTypes';
import { useAuth } from '../../auth/AuthContext';

export function ThamSoPage() {
  const { co } = useAuth();
  const { message } = App.useApp();
  const luoiRef = useRef<LuoiServerRef>(null);
  const [form] = Form.useForm<{ giaTri: string }>();
  const [dangSua, setDangSua] = useState<ThamSoRow | null>(null);
  const [dangLuu, setDangLuu] = useState(false);
  const coSua = co(['PERM.VII.5.UPDATE']);

  const moSua = (r: ThamSoRow) => {
    setDangSua(r);
    form.setFieldsValue({ giaTri: r.giaTri });
  };

  const luu = async () => {
    if (!dangSua) return;
    const v = await form.validateFields();
    const giaTri = typeof v.giaTri === 'boolean' ? String(v.giaTri) : String(v.giaTri ?? '');
    setDangLuu(true);
    try {
      await capNhatThamSo(dangSua.khoa, giaTri);
      message.success('Đã cập nhật tham số');
      setDangSua(null);
      luoiRef.current?.taiLai();
    } catch (e) {
      message.error(e instanceof ApiError ? e.detail : 'Cập nhật thất bại');
    } finally {
      setDangLuu(false);
    }
  };

  const kieu = dangSua?.kieu?.toUpperCase();

  const cot: CotLuoi<ThamSoRow>[] = [
    { field: 'khoa', tieuDe: 'Khoá', loaiLoc: 'text', render: (r) => r.khoa },
    { field: 'giaTri', tieuDe: 'Giá trị', loaiLoc: 'none', render: (r) => r.giaTri },
    { field: 'nhom', tieuDe: 'Nhóm', loaiLoc: 'set', render: (r) => r.nhom },
    { field: 'kieu', tieuDe: 'Kiểu', loaiLoc: 'set', render: (r) => <Tag>{r.kieu}</Tag> },
    { field: 'moTa', tieuDe: 'Mô tả', loaiLoc: 'none', render: (r) => r.moTa },
    ...(coSua
      ? [
          {
            field: '__thaoTac',
            tieuDe: 'Thao tác',
            loaiLoc: 'none' as const,
            rong: 110,
            render: (r: ThamSoRow) => (
              <Button
                size="small"
                icon={<EditOutlined />}
                onClick={() => moSua(r)}
                aria-label="Sửa tham số"
              >
                Sửa
              </Button>
            ),
          },
        ]
      : []),
  ];

  return (
    <div>
      <Typography.Title level={3}>Tham số hệ thống</Typography.Title>
      <LuoiServer<ThamSoRow>
        ref={luoiRef}
        tracuu={EP.thamSoTraCuu}
        cot={cot}
        getRowId={(r) => r.khoa}
        onRowClick={coSua ? moSua : undefined}
        aria-label="Danh sách tham số"
      />
      <Modal
        title={`Sửa tham số — ${dangSua?.khoa ?? ''}`}
        open={!!dangSua}
        onCancel={() => setDangSua(null)}
        onOk={() => void luu()}
        confirmLoading={dangLuu}
        okText="Lưu"
        cancelText="Huỷ"
        destroyOnHidden
      >
        <Typography.Paragraph type="secondary">{dangSua?.moTa}</Typography.Paragraph>
        <Form form={form} layout="vertical">
          <Form.Item
            label="Giá trị"
            name="giaTri"
            valuePropName={kieu === 'BOOL' || kieu === 'BOOLEAN' ? 'checked' : 'value'}
            rules={[{ required: kieu !== 'BOOL', message: 'Nhập giá trị' }]}
          >
            {kieu === 'BOOL' || kieu === 'BOOLEAN' ? (
              <Switch checkedChildren="true" unCheckedChildren="false" />
            ) : kieu === 'NUMBER' || kieu === 'INT' ? (
              <InputNumber style={{ width: '100%' }} aria-label="Giá trị" />
            ) : kieu === 'JSON' ? (
              <Input.TextArea rows={4} aria-label="Giá trị" />
            ) : (
              <Input aria-label="Giá trị" />
            )}
          </Form.Item>
        </Form>
      </Modal>
    </div>
  );
}

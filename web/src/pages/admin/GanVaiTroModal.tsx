// Gán vai trò theo PHẠM VI cho người dùng (Lớp 2): chọn vai trò + loại phạm vi
// (SYSTEM/ORG/PROJECT/FOLDER/DOC) + mã phạm vi. Hiển thị quyền hiệu lực hiện có + cho thu hồi.
// Backend chặn leo thang đặc quyền (M-2) — UI chỉ hỗ trợ nhập liệu.
import { useCallback, useEffect, useState } from 'react';
import { Modal, Form, Select, InputNumber, Switch, Space, Tag, Alert, Spin, Typography, App } from '../../components/ui';
import { api, ApiError } from '../../api/client';
import { EP } from '../../api/endpoints';
import { ganVaiTro, quyenHieuLuc } from '../../api/admin';
import type { KetQuaLuoi, QuyenHieuLuc, VaiTroRow } from '../../api/adminTypes';
import type { GanVaiTroGhi } from '../../api/adminTypes';

const LOAI_PHAM_VI = [
  { value: 'SYSTEM', label: 'Toàn hệ thống (SYSTEM)' },
  { value: 'ORG', label: 'Đơn vị tổ chức (ORG)' },
  { value: 'PROJECT', label: 'Dự án (PROJECT)' },
  { value: 'FOLDER', label: 'Thư mục (FOLDER)' },
  { value: 'DOC', label: 'Tài liệu (DOC)' },
];

export function GanVaiTroModal({
  nguoiDungId,
  tenNguoiDung,
  moHienThi,
  onDong,
}: {
  nguoiDungId: number | null;
  tenNguoiDung?: string;
  moHienThi: boolean;
  onDong: () => void;
}) {
  const { message } = App.useApp();
  const [form] = Form.useForm<Omit<GanVaiTroGhi, 'nguoiDungId' | 'loaiChuThe'>>();
  const [vaiTros, setVaiTros] = useState<VaiTroRow[]>([]);
  const [hieuLuc, setHieuLuc] = useState<QuyenHieuLuc | null>(null);
  const [dangTai, setDangTai] = useState(false);
  const [dangGui, setDangGui] = useState(false);
  const scopeType = Form.useWatch('scopeType', form);

  const taiDuLieu = useCallback(async () => {
    if (nguoiDungId == null) return;
    setDangTai(true);
    try {
      const [vt, hl] = await Promise.all([
        api.post<KetQuaLuoi<VaiTroRow>>(EP.vaiTroTraCuu, { kichThuoc: 200 }),
        quyenHieuLuc(nguoiDungId),
      ]);
      setVaiTros((vt?.rows ?? []).filter((v) => v.active));
      setHieuLuc(hl);
    } catch (e) {
      message.error(e instanceof ApiError ? e.detail : 'Không tải được dữ liệu');
    } finally {
      setDangTai(false);
    }
  }, [nguoiDungId, message]);

  useEffect(() => {
    if (moHienThi) void taiDuLieu();
  }, [moHienThi, taiDuLieu]);

  const gui = async () => {
    if (nguoiDungId == null) return;
    const v = await form.validateFields();
    setDangGui(true);
    try {
      await ganVaiTro({
        loaiChuThe: 'USER',
        nguoiDungId,
        vaiTroId: v.vaiTroId,
        scopeType: v.scopeType,
        scopeId: v.scopeType === 'SYSTEM' ? null : v.scopeId ?? null,
        keThua: v.keThua ?? true,
      });
      message.success('Đã gán vai trò');
      form.resetFields();
      await taiDuLieu();
    } catch (e) {
      message.error(e instanceof ApiError ? e.detail : 'Gán vai trò thất bại');
    } finally {
      setDangGui(false);
    }
  };

  return (
    <Modal
      title={`Gán vai trò theo phạm vi${tenNguoiDung ? ` — ${tenNguoiDung}` : ''}`}
      open={moHienThi}
      onCancel={onDong}
      onOk={() => void gui()}
      okText="Gán vai trò"
      cancelText="Đóng"
      confirmLoading={dangGui}
      destroyOnHidden
    >
      <Spin spinning={dangTai}>
        <Alert
          type="info"
          showIcon
          style={{ marginBottom: 12 }}
          message="Phạm vi gán phải nằm trong phạm vi được cấp của bạn. Gán vai trò hệ thống cần quyền phạm vi SYSTEM."
        />
        <Form form={form} layout="vertical" initialValues={{ scopeType: 'ORG', keThua: true }}>
          <Form.Item
            label="Vai trò"
            name="vaiTroId"
            rules={[{ required: true, message: 'Chọn vai trò' }]}
          >
            <Select
              aria-label="Vai trò"
              showSearch
              optionFilterProp="label"
              placeholder="Chọn vai trò"
              options={vaiTros.map((v) => ({
                value: v.id,
                label: `${v.ten} (${v.ma})${v.heThong ? ' — hệ thống' : ''}`,
              }))}
            />
          </Form.Item>
          <Form.Item
            label="Loại phạm vi"
            name="scopeType"
            rules={[{ required: true, message: 'Chọn loại phạm vi' }]}
          >
            <Select aria-label="Loại phạm vi" options={LOAI_PHAM_VI} />
          </Form.Item>
          {scopeType !== 'SYSTEM' && (
            <Form.Item
              label="Mã đối tượng phạm vi"
              name="scopeId"
              rules={[{ required: true, message: 'Nhập mã đối tượng phạm vi' }]}
              extra="ID của đơn vị/dự án/thư mục/tài liệu tương ứng loại phạm vi."
            >
              <InputNumber style={{ width: '100%' }} min={1} aria-label="Mã đối tượng phạm vi" />
            </Form.Item>
          )}
          <Form.Item label="Kế thừa xuống cấp dưới" name="keThua" valuePropName="checked">
            <Switch checkedChildren="Có" unCheckedChildren="Không" />
          </Form.Item>
        </Form>

        <Typography.Title level={5}>Vai trò/phạm vi hiện có</Typography.Title>
        {hieuLuc && hieuLuc.phamVi.length > 0 ? (
          <Space direction="vertical" size={4} style={{ width: '100%' }}>
            {hieuLuc.phamVi.map((p, i) => (
              <Tag key={i} color="blue">
                {p.vaiTro} @ {p.scopeType}
                {p.scopeId != null ? `#${p.scopeId}` : ''}
                {p.keThua ? ' (kế thừa)' : ''}
              </Tag>
            ))}
          </Space>
        ) : (
          <Typography.Text type="secondary">Chưa có gán vai trò theo phạm vi.</Typography.Text>
        )}
      </Spin>
    </Modal>
  );
}

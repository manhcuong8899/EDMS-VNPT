// MH Quản trị tài khoản (VII.1): danh sách (lưới dùng chung) + tạo/sửa/khoá-mở/đặt lại mật
// khẩu + gán vai trò theo phạm vi + xuất Excel. Hiển thị nút theo quyền (ẩn khi thiếu — kiểm
// quyền thật ở máy chủ).
import { useRef, useState } from 'react';
import {
  Button,
  Space,
  Tag,
  Typography,
  Form,
  Modal,
  Popconfirm,
  App,
} from '../../components/ui';
import {
  PlusOutlined,
  LockOutlined,
  UnlockOutlined,
  KeyOutlined,
  EditOutlined,
  SafetyOutlined,
} from '@ant-design/icons';
import { LuoiServer, type CotLuoi, type LuoiServerRef } from '../../components/grid';
import { EP } from '../../api/endpoints';
import { ApiError } from '../../api/client';
import {
  capNhatNguoiDung,
  datLaiMatKhau,
  khoaMoNguoiDung,
  taoNguoiDung,
} from '../../api/admin';
import type { NguoiDungRow } from '../../api/adminTypes';
import { useAuth } from '../../auth/AuthContext';
import { NguoiDungForm, type GiaTriForm } from './NguoiDungForm';
import { GanVaiTroModal } from './GanVaiTroModal';

export function NguoiDungPage() {
  const { co } = useAuth();
  const { message, modal } = App.useApp();
  const luoiRef = useRef<LuoiServerRef>(null);
  const [form] = Form.useForm<GiaTriForm>();
  const [moForm, setMoForm] = useState(false);
  const [dangSua, setDangSua] = useState<NguoiDungRow | null>(null);
  const [dangLuu, setDangLuu] = useState(false);
  const [ganChoId, setGanChoId] = useState<NguoiDungRow | null>(null);

  const coTao = co(['PERM.VII.1.CREATE']);
  const coSua = co(['PERM.VII.1.UPDATE']);
  const coKhoa = co(['PERM.VII.1.TOGGLE_ACCOUNT']);
  const coReset = co(['PERM.VII.1.RESET_PWD']);
  const coGan = co(['PERM.VII.3.ASSIGN_ROLE']);
  const coXuat = co(['PERM.VII.1.EXPORT_EXCEL']);

  const taiLai = () => luoiRef.current?.taiLai();

  const moTao = () => {
    setDangSua(null);
    form.resetFields();
    setMoForm(true);
  };
  const moSua = (r: NguoiDungRow) => {
    setDangSua(r);
    form.resetFields();
    setMoForm(true);
  };

  const luu = async () => {
    const v = await form.validateFields();
    setDangLuu(true);
    try {
      const payload = {
        tenDangNhap: v.tenDangNhap,
        hoTen: v.hoTen,
        email: v.email || null,
        loaiTk: v.loaiTk,
        active: v.active,
        ngonNgu: v.ngonNgu,
      };
      if (dangSua) {
        await capNhatNguoiDung(dangSua.id, payload);
        message.success('Đã cập nhật người dùng');
      } else {
        const kq = await taoNguoiDung(payload);
        if (kq?.matKhauTam_dev) {
          modal.info({
            title: 'Mật khẩu tạm (môi trường thử nghiệm)',
            content: `Mật khẩu tạm: ${kq.matKhauTam_dev}. Phát cho người dùng qua kênh an toàn.`,
          });
        } else {
          message.success('Đã tạo người dùng. Mật khẩu tạm được cấp qua kênh an toàn.');
        }
      }
      setMoForm(false);
      taiLai();
    } catch (e) {
      if (e instanceof ApiError && e.viPham.length) {
        form.setFields(e.viPham.map((p) => ({ name: p.truong as never, errors: [p.ly] })));
      } else {
        message.error(e instanceof ApiError ? e.detail : 'Lưu thất bại');
      }
    } finally {
      setDangLuu(false);
    }
  };

  const doiKhoa = async (r: NguoiDungRow) => {
    try {
      await khoaMoNguoiDung(r.id, !r.active);
      message.success(r.active ? 'Đã vô hiệu hoá tài khoản' : 'Đã kích hoạt tài khoản');
      taiLai();
    } catch (e) {
      message.error(e instanceof ApiError ? e.detail : 'Thao tác thất bại');
    }
  };

  const datLai = async (r: NguoiDungRow) => {
    try {
      const kq = await datLaiMatKhau(r.id);
      if (kq?.matKhauTam_dev) {
        modal.info({
          title: 'Mật khẩu tạm mới (môi trường thử nghiệm)',
          content: `Mật khẩu tạm: ${kq.matKhauTam_dev}`,
        });
      } else {
        message.success('Đã đặt lại mật khẩu. Phát cho người dùng qua kênh an toàn.');
      }
    } catch (e) {
      message.error(e instanceof ApiError ? e.detail : 'Đặt lại mật khẩu thất bại');
    }
  };

  const cot: CotLuoi<NguoiDungRow>[] = [
    { field: 'ten_dang_nhap', tieuDe: 'Tên đăng nhập', loaiLoc: 'text', render: (r) => r.tenDangNhap },
    { field: 'ho_ten', tieuDe: 'Họ tên', loaiLoc: 'text', render: (r) => r.hoTen },
    { field: 'email', tieuDe: 'Email', loaiLoc: 'none', render: (r) => r.email ?? '' },
    {
      field: 'loai_tk',
      tieuDe: 'Loại',
      loaiLoc: 'set',
      tuyChonSet: [
        { value: 'NOI_BO', label: 'Nội bộ' },
        { value: 'DOI_TAC', label: 'Đối tác' },
      ],
      render: (r) => (r.loaiTk === 'NOI_BO' ? 'Nội bộ' : 'Đối tác'),
    },
    {
      field: 'active',
      tieuDe: 'Trạng thái',
      loaiLoc: 'set',
      tuyChonSet: [
        { value: true, label: 'Hiệu lực' },
        { value: false, label: 'Ngừng' },
      ],
      render: (r) =>
        r.biKhoa ? (
          <Tag color="red">Bị khoá</Tag>
        ) : r.active ? (
          <Tag color="green">Hiệu lực</Tag>
        ) : (
          <Tag>Ngừng</Tag>
        ),
    },
    {
      field: '__thaoTac',
      tieuDe: 'Thao tác',
      loaiLoc: 'none',
      rong: 200,
      render: (r) => (
        <Space size={4} onClick={(e) => e.stopPropagation()}>
          {coSua && (
            <Button size="small" icon={<EditOutlined />} onClick={() => moSua(r)} aria-label="Sửa" />
          )}
          {coKhoa && (
            <Button
              size="small"
              icon={r.active ? <LockOutlined /> : <UnlockOutlined />}
              onClick={() => void doiKhoa(r)}
              aria-label={r.active ? 'Vô hiệu hoá' : 'Kích hoạt'}
            />
          )}
          {coReset && (
            <Popconfirm title="Đặt lại mật khẩu người dùng này?" onConfirm={() => void datLai(r)} okText="Đặt lại" cancelText="Huỷ">
              <Button size="small" icon={<KeyOutlined />} aria-label="Đặt lại mật khẩu" />
            </Popconfirm>
          )}
          {coGan && (
            <Button
              size="small"
              icon={<SafetyOutlined />}
              onClick={() => setGanChoId(r)}
              aria-label="Gán vai trò"
            />
          )}
        </Space>
      ),
    },
  ];

  return (
    <div>
      <Typography.Title level={3}>Quản trị tài khoản</Typography.Title>
      <LuoiServer<NguoiDungRow>
        ref={luoiRef}
        tracuu={EP.ndTraCuu}
        xuat={EP.ndXuat}
        coQuyenXuat={coXuat}
        tenTepXuat="tai-khoan.xlsx"
        cot={cot}
        getRowId={(r) => String(r.id)}
        onRowClick={coSua ? moSua : undefined}
        aria-label="Danh sách người dùng"
        thaoTac={
          coTao ? (
            <Button type="primary" icon={<PlusOutlined />} onClick={moTao}>
              Thêm người dùng
            </Button>
          ) : undefined
        }
      />

      <Modal
        title={dangSua ? 'Sửa người dùng' : 'Thêm người dùng'}
        open={moForm}
        onCancel={() => setMoForm(false)}
        onOk={() => void luu()}
        confirmLoading={dangLuu}
        okText="Lưu"
        cancelText="Huỷ"
        destroyOnHidden
      >
        <NguoiDungForm form={form} laSua={!!dangSua} giaTriBanDau={dangSua} />
      </Modal>

      <GanVaiTroModal
        nguoiDungId={ganChoId?.id ?? null}
        tenNguoiDung={ganChoId?.hoTen}
        moHienThi={!!ganChoId}
        onDong={() => setGanChoId(null)}
      />
    </div>
  );
}

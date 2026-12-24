// Form tạo/sửa người dùng (AntD Form validate trước gửi; DTO ghi riêng chống Mass Assignment).
// Quy tắc khớp backend — xem nguoiDungQuyTac.ts (và validate tag của nguoiDungGhiDTO).
import { Form, Input, Select, Switch } from '../../components/ui';
import type { FormInstance } from '../../components/ui';
import type { NguoiDungGhi, NguoiDungRow } from '../../api/adminTypes';

export interface GiaTriForm extends NguoiDungGhi {
  active: boolean;
}

export function NguoiDungForm({
  form,
  laSua,
  giaTriBanDau,
}: {
  form: FormInstance<GiaTriForm>;
  laSua: boolean;
  giaTriBanDau?: NguoiDungRow | null;
}) {
  return (
    <Form<GiaTriForm>
      form={form}
      layout="vertical"
      requiredMark
      initialValues={{
        loaiTk: 'NOI_BO',
        active: true,
        ngonNgu: 'vi',
        ...(giaTriBanDau
          ? {
              tenDangNhap: giaTriBanDau.tenDangNhap,
              hoTen: giaTriBanDau.hoTen,
              email: giaTriBanDau.email ?? undefined,
              loaiTk: giaTriBanDau.loaiTk as 'NOI_BO' | 'DOI_TAC',
              active: giaTriBanDau.active,
              ngonNgu: giaTriBanDau.ngonNgu,
            }
          : {}),
      }}
    >
      <Form.Item
        label="Tên đăng nhập"
        name="tenDangNhap"
        rules={[
          { required: true, message: 'Vui lòng nhập tên đăng nhập' },
          { min: 3, message: 'Tối thiểu 3 ký tự' },
          { max: 64, message: 'Tối đa 64 ký tự' },
        ]}
      >
        <Input
          disabled={laSua}
          autoComplete="username"
          placeholder="vd: nguyenvana"
          aria-label="Tên đăng nhập"
        />
      </Form.Item>

      <Form.Item
        label="Họ tên"
        name="hoTen"
        rules={[
          { required: true, message: 'Vui lòng nhập họ tên' },
          { max: 128, message: 'Tối đa 128 ký tự' },
        ]}
      >
        <Input autoComplete="name" placeholder="Họ và tên đầy đủ" aria-label="Họ tên" />
      </Form.Item>

      <Form.Item
        label="Email"
        name="email"
        rules={[
          { type: 'email', message: 'Email không hợp lệ' },
          { max: 128, message: 'Tối đa 128 ký tự' },
        ]}
      >
        <Input
          type="email"
          inputMode="email"
          autoComplete="email"
          placeholder="name@domain.vn"
          aria-label="Email"
        />
      </Form.Item>

      <Form.Item
        label="Loại tài khoản"
        name="loaiTk"
        rules={[{ required: true, message: 'Vui lòng chọn loại tài khoản' }]}
      >
        <Select
          aria-label="Loại tài khoản"
          options={[
            { value: 'NOI_BO', label: 'Nội bộ' },
            { value: 'DOI_TAC', label: 'Đối tác' },
          ]}
        />
      </Form.Item>

      <Form.Item label="Ngôn ngữ" name="ngonNgu">
        <Select
          aria-label="Ngôn ngữ"
          options={[
            { value: 'vi', label: 'Tiếng Việt' },
            { value: 'en', label: 'English' },
          ]}
        />
      </Form.Item>

      <Form.Item label="Hiệu lực" name="active" valuePropName="checked">
        <Switch checkedChildren="Bật" unCheckedChildren="Tắt" />
      </Form.Item>
    </Form>
  );
}

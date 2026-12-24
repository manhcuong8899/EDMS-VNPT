// MH Vai trò & phân quyền (VII.3/VII.8): danh sách vai trò + TRÌNH SOẠN MA TRẬN QUYỀN
// (vai trò × quyền, nhóm theo phân hệ/chức năng × thao tác lấy từ /api/quyen). Tạo/sửa vai trò,
// gán quyền. Cảnh báo khi sửa vai trò hệ thống. Admin cấu hình trên giao diện — KHÔNG hard-code.
import { useCallback, useEffect, useRef, useState } from 'react';
import {
  Button,
  Space,
  Tag,
  Typography,
  Form,
  Input,
  Switch,
  Modal,
  Checkbox,
  Alert,
  Spin,
  App,
} from '../../components/ui';
import { PlusOutlined, EditOutlined, SafetyCertificateOutlined } from '@ant-design/icons';
import { LuoiServer, type CotLuoi, type LuoiServerRef } from '../../components/grid';
import { EP } from '../../api/endpoints';
import { ApiError } from '../../api/client';
import { danhMucQuyenDay, datQuyenVaiTro, suaVaiTro, taoVaiTro, xemVaiTro } from '../../api/admin';
import type { QuyenRow, VaiTroRow } from '../../api/adminTypes';
import { useAuth } from '../../auth/AuthContext';
import { dungMaTran, datQuyen, datHang, coThayDoi, type MaTran } from './maTranQuyen';

export function VaiTroPage() {
  const { co } = useAuth();
  const { message, modal } = App.useApp();
  const luoiRef = useRef<LuoiServerRef>(null);
  const [form] = Form.useForm<{ ma: string; ten: string; moTa?: string; active: boolean }>();
  const [moForm, setMoForm] = useState(false);
  const [dangSua, setDangSua] = useState<VaiTroRow | null>(null);
  const [dangLuu, setDangLuu] = useState(false);
  const [maTranCho, setMaTranCho] = useState<VaiTroRow | null>(null);

  const coTao = co(['PERM.VII.3.CREATE']);
  const coSua = co(['PERM.VII.3.UPDATE']);
  const coMatran = co(['PERM.VII.3.EDIT_MATRIX']);

  const taiLai = () => luoiRef.current?.taiLai();

  const moTao = () => {
    setDangSua(null);
    form.resetFields();
    setMoForm(true);
  };
  const moSua = (r: VaiTroRow) => {
    setDangSua(r);
    form.setFieldsValue({ ma: r.ma, ten: r.ten, moTa: r.moTa ?? undefined, active: r.active });
    setMoForm(true);
  };

  const luu = async () => {
    const v = await form.validateFields();
    if (dangSua?.heThong) {
      const ok = await new Promise<boolean>((res) =>
        modal.confirm({
          title: 'Sửa vai trò hệ thống',
          content: 'Đây là vai trò hệ thống. Thay đổi có thể ảnh hưởng toàn hệ thống. Tiếp tục?',
          okText: 'Tiếp tục',
          cancelText: 'Huỷ',
          onOk: () => res(true),
          onCancel: () => res(false),
        }),
      );
      if (!ok) return;
    }
    setDangLuu(true);
    try {
      if (dangSua) await suaVaiTro(dangSua.id, { ma: v.ma, ten: v.ten, moTa: v.moTa ?? null, active: v.active });
      else await taoVaiTro({ ma: v.ma, ten: v.ten, moTa: v.moTa ?? null, active: v.active });
      message.success('Đã lưu vai trò');
      setMoForm(false);
      taiLai();
    } catch (e) {
      message.error(e instanceof ApiError ? e.detail : 'Lưu thất bại');
    } finally {
      setDangLuu(false);
    }
  };

  const cot: CotLuoi<VaiTroRow>[] = [
    { field: 'ma', tieuDe: 'Mã vai trò', loaiLoc: 'text', render: (r) => r.ma },
    { field: 'ten', tieuDe: 'Tên vai trò', loaiLoc: 'text', render: (r) => r.ten },
    {
      field: 'he_thong',
      tieuDe: 'Loại',
      loaiLoc: 'set',
      tuyChonSet: [
        { value: true, label: 'Hệ thống' },
        { value: false, label: 'Tự định nghĩa' },
      ],
      render: (r) => (r.heThong ? <Tag color="gold">Hệ thống</Tag> : <Tag>Tự định nghĩa</Tag>),
    },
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
      rong: 200,
      render: (r) => (
        <Space size={4} onClick={(e) => e.stopPropagation()}>
          {coSua && (
            <Button size="small" icon={<EditOutlined />} onClick={() => moSua(r)} aria-label="Sửa">
              Sửa
            </Button>
          )}
          {coMatran && (
            <Button
              size="small"
              icon={<SafetyCertificateOutlined />}
              onClick={() => setMaTranCho(r)}
              aria-label="Ma trận quyền"
            >
              Quyền
            </Button>
          )}
        </Space>
      ),
    },
  ];

  return (
    <div>
      <Typography.Title level={3}>Vai trò & phân quyền</Typography.Title>
      <Typography.Paragraph type="secondary">
        Quản trị viên cấu hình ma trận quyền trên giao diện (không mã hoá cứng). Mỗi vai trò gán tập
        quyền chức năng; phạm vi (Lớp 2) gán ở màn hình tài khoản.
      </Typography.Paragraph>
      <LuoiServer<VaiTroRow>
        ref={luoiRef}
        tracuu={EP.vaiTroTraCuu}
        cot={cot}
        getRowId={(r) => String(r.id)}
        aria-label="Danh sách vai trò"
        thaoTac={
          coTao ? (
            <Button type="primary" icon={<PlusOutlined />} onClick={moTao}>
              Thêm vai trò
            </Button>
          ) : undefined
        }
      />

      <Modal
        title={dangSua ? 'Sửa vai trò' : 'Thêm vai trò'}
        open={moForm}
        onCancel={() => setMoForm(false)}
        onOk={() => void luu()}
        confirmLoading={dangLuu}
        okText="Lưu"
        cancelText="Huỷ"
        destroyOnHidden
      >
        {dangSua?.heThong && (
          <Alert
            type="warning"
            showIcon
            style={{ marginBottom: 12 }}
            message="Vai trò hệ thống — thay đổi có thể ảnh hưởng toàn hệ thống."
          />
        )}
        <Form form={form} layout="vertical" initialValues={{ active: true }}>
          <Form.Item label="Mã vai trò" name="ma" rules={[{ required: true, message: 'Nhập mã vai trò' }]}>
            <Input disabled={!!dangSua} aria-label="Mã vai trò" />
          </Form.Item>
          <Form.Item label="Tên vai trò" name="ten" rules={[{ required: true, message: 'Nhập tên vai trò' }]}>
            <Input aria-label="Tên vai trò" />
          </Form.Item>
          <Form.Item label="Mô tả" name="moTa">
            <Input.TextArea rows={2} aria-label="Mô tả" />
          </Form.Item>
          <Form.Item label="Hiệu lực" name="active" valuePropName="checked">
            <Switch checkedChildren="Bật" unCheckedChildren="Tắt" />
          </Form.Item>
        </Form>
      </Modal>

      {maTranCho && (
        <MaTranQuyenModal
          vaiTro={maTranCho}
          chiDoc={!coMatran}
          onDong={() => setMaTranCho(null)}
        />
      )}
    </div>
  );
}

// ===== Trình soạn ma trận quyền (modal) =====
function MaTranQuyenModal({
  vaiTro,
  chiDoc,
  onDong,
}: {
  vaiTro: VaiTroRow;
  chiDoc: boolean;
  onDong: () => void;
}) {
  const { message } = App.useApp();
  const [maTran, setMaTran] = useState<MaTran | null>(null);
  const [goc, setGoc] = useState<ReadonlySet<string>>(new Set());
  const [chon, setChon] = useState<Set<string>>(new Set());
  const [dangTai, setDangTai] = useState(true);
  const [dangLuu, setDangLuu] = useState(false);

  const tai = useCallback(async () => {
    setDangTai(true);
    try {
      const [ds, ct] = await Promise.all([danhMucQuyenDay(), xemVaiTro(vaiTro.id)]);
      setMaTran(dungMaTran(ds as QuyenRow[]));
      const tap = new Set(ct.quyen ?? []);
      setGoc(tap);
      setChon(new Set(tap));
    } catch (e) {
      message.error(e instanceof ApiError ? e.detail : 'Không tải được ma trận quyền');
    } finally {
      setDangTai(false);
    }
  }, [vaiTro.id, message]);

  useEffect(() => {
    void tai();
  }, [tai]);

  const luu = async () => {
    setDangLuu(true);
    try {
      await datQuyenVaiTro(vaiTro.id, [...chon]);
      message.success('Đã lưu ma trận quyền');
      onDong();
    } catch (e) {
      message.error(e instanceof ApiError ? e.detail : 'Lưu ma trận quyền thất bại');
    } finally {
      setDangLuu(false);
    }
  };

  const thayDoi = coThayDoi(goc, chon);

  return (
    <Modal
      title={`Ma trận quyền — ${vaiTro.ten} (${vaiTro.ma})`}
      open
      width={880}
      onCancel={onDong}
      onOk={() => void luu()}
      okText="Lưu"
      cancelText="Đóng"
      okButtonProps={{ disabled: chiDoc || !thayDoi }}
      confirmLoading={dangLuu}
      destroyOnHidden
    >
      {vaiTro.heThong && (
        <Alert
          type="warning"
          showIcon
          style={{ marginBottom: 12 }}
          message="Vai trò hệ thống — sửa ma trận chỉ dành cho quản trị phạm vi SYSTEM (máy chủ kiểm)."
        />
      )}
      <Spin spinning={dangTai}>
        {maTran && (
          <div style={{ overflowX: 'auto' }}>
            <table
              style={{ borderCollapse: 'collapse', width: '100%', fontSize: 13 }}
              aria-label="Ma trận quyền"
            >
              <thead>
                <tr>
                  <th style={thTD('left', 220)}>Chức năng</th>
                  {maTran.thaoTacs.map((tt) => (
                    <th key={tt} style={thTD('center')}>
                      {NHAN_THAOTAC[tt] ?? tt}
                    </th>
                  ))}
                </tr>
              </thead>
              <tbody>
                {maTran.dong.map((d) => {
                  const dsMa = Object.values(d.theoThaoTac);
                  const tatCa = dsMa.every((m) => chon.has(m));
                  const motPhan = !tatCa && dsMa.some((m) => chon.has(m));
                  return (
                    <tr key={`${d.phanHe}|${d.nhom}`}>
                      <td style={thTD('left', 220)}>
                        <Checkbox
                          checked={tatCa}
                          indeterminate={motPhan}
                          disabled={chiDoc}
                          onChange={(e) => setChon((p) => datHang(p, d, e.target.checked))}
                          aria-label={`Chọn tất cả ${d.nhan}`}
                        >
                          <span>
                            {d.nhan} <Typography.Text type="secondary">({d.nhom})</Typography.Text>
                          </span>
                        </Checkbox>
                      </td>
                      {maTran.thaoTacs.map((tt) => {
                        const ma = d.theoThaoTac[tt];
                        return (
                          <td key={tt} style={thTD('center')}>
                            {ma ? (
                              <Checkbox
                                checked={chon.has(ma)}
                                disabled={chiDoc}
                                onChange={(e) => setChon((p) => datQuyen(p, ma, e.target.checked))}
                                aria-label={ma}
                              />
                            ) : (
                              <span style={{ color: '#ccc' }}>—</span>
                            )}
                          </td>
                        );
                      })}
                    </tr>
                  );
                })}
              </tbody>
            </table>
          </div>
        )}
      </Spin>
    </Modal>
  );
}

const NHAN_THAOTAC: Record<string, string> = {
  VIEW: 'Xem',
  CREATE: 'Tạo',
  UPDATE: 'Sửa',
  DELETE: 'Xoá',
  TOGGLE_ACTIVE: 'Bật/Ngừng',
  TOGGLE_ACCOUNT: 'Khoá/Mở',
  IMPORT_EXCEL: 'Nhập',
  EXPORT_EXCEL: 'Xuất',
  RESET_PWD: 'Đặt MK',
  EDIT_MATRIX: 'Ma trận',
  ASSIGN_ROLE: 'Gán VT',
  REVOKE_ROLE: 'Thu VT',
};

function thTD(align: 'left' | 'center', width?: number): React.CSSProperties {
  return {
    border: '1px solid #eee',
    padding: '6px 8px',
    textAlign: align,
    width,
    whiteSpace: 'nowrap',
  };
}

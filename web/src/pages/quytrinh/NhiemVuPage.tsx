// MH Việc của tôi (II.2/II.3): lưới nhiệm vụ đang chờ (LuoiServer → POST /nhiem-vu/tra-cuu,
// phạm vi cá nhân áp ở máy chủ). Mở nhiệm vụ → thực hiện hành động theo bước (kiểm tra/thẩm
// định/phê duyệt/trả lại) với ô nhập ý kiến. Hành động HIỂN THỊ theo quyền (ẩn khi thiếu) —
// máy chủ VẪN chặn. Uỷ quyền xử lý (II.5). Biến thể di động dùng sẵn trong LuoiServer.
import { useRef, useState } from 'react';
import {
  Button,
  Tag,
  Typography,
  Modal,
  Form,
  Input,
  InputNumber,
  DatePicker,
  Descriptions,
  Space,
  Alert,
  App,
} from '../../components/ui';
import { UserSwitchOutlined } from '@ant-design/icons';
import { LuoiServer, type CotLuoi, type LuoiServerRef } from '../../components/grid';
import { EP } from '../../api/endpoints';
import { ApiError } from '../../api/client';
import {
  moNhiemVu,
  ketLuanNhiemVu,
  taoUyQuyen,
  type NhiemVuRow,
  type NhiemVuChiTiet,
  type LoaiBuoc,
} from '../../api/quytrinh';
import { hanhDongChoPhep } from './hanhDongBuoc';
import { TienTrinhModal } from './TienTrinhHoSo';
import { useAuth } from '../../auth/AuthContext';

const TRANG_THAI_NV: Record<string, { label: string; color: string }> = {
  OPEN: { label: 'Đang xử lý', color: 'blue' },
  DONE: { label: 'Đã xử lý', color: 'green' },
  CANCELLED: { label: 'Đã huỷ', color: 'default' },
};

export function NhiemVuPage() {
  const { co } = useAuth();
  const { message } = App.useApp();
  const luoiRef = useRef<LuoiServerRef>(null);
  const [chiTiet, setChiTiet] = useState<NhiemVuChiTiet | null>(null);
  const [dangMo, setDangMo] = useState(false);
  const [loiMo, setLoiMo] = useState<string | null>(null);
  const [dangGui, setDangGui] = useState(false);
  const [ghiChu, setGhiChu] = useState('');
  const [maKetQua, setMaKetQua] = useState('');
  const [moUyQuyen, setMoUyQuyen] = useState(false);
  const [tienTrinhBo, setTienTrinhBo] = useState<number | null>(null);

  // Nhãn hành động theo LOẠI BƯỚC do máy chủ trả (kiểm tra/thẩm định vs phê duyệt). Mặc định
  // APPROVE khi chưa mở được chi tiết (vd lỗi tải).
  const loaiBuoc: LoaiBuoc = chiTiet?.loaiBuoc ?? 'APPROVE';

  const coMo = co(['PERM.II.3.OPEN_TASK']);
  const coUyQuyen = co(['PERM.II.5.DELEGATE_CREATE']);
  const coTheoDoi = co(['PERM.II.2.TRACK']);

  const moChiTiet = async (r: NhiemVuRow) => {
    if (!coMo) return;
    setDangMo(true);
    setLoiMo(null);
    setChiTiet(null);
    setGhiChu('');
    setMaKetQua('');
    try {
      setChiTiet(await moNhiemVu(r.id));
    } catch (e) {
      setLoiMo(e instanceof ApiError ? e.detail : 'Không mở được nhiệm vụ.');
      setChiTiet({ id: r.id, tenBuoc: r.tenBuoc, trangThai: r.trangThai, boHoSoId: r.boHoSo.id, theHienId: 0 });
    } finally {
      setDangMo(false);
    }
  };

  const hanhDong = chiTiet ? hanhDongChoPhep(loaiBuoc, chiTiet.trangThai, (q) => co([q])) : [];

  const guiKetLuan = async (ketLuan: 'PASS' | 'PASS_NOTE' | 'RETURN', batBuocYKien: boolean) => {
    if (!chiTiet) return;
    if (batBuocYKien && !ghiChu.trim()) {
      message.warning('Vui lòng nhập ý kiến.');
      return;
    }
    setDangGui(true);
    try {
      await ketLuanNhiemVu(chiTiet.id, {
        ketLuan,
        ghiChu: ghiChu.trim() || undefined,
        maKetQua: maKetQua.trim() || undefined,
      });
      message.success('Đã gửi kết luận.');
      setChiTiet(null);
      luoiRef.current?.taiLai();
    } catch (e) {
      message.error(e instanceof ApiError ? e.detail : 'Gửi kết luận thất bại.');
    } finally {
      setDangGui(false);
    }
  };

  const cot: CotLuoi<NhiemVuRow>[] = [
    { field: 'boHoSoMa', tieuDe: 'Mã bộ hồ sơ', loaiLoc: 'text', render: (r) => r.boHoSo.ma },
    { field: 'tenBuoc', tieuDe: 'Bước', loaiLoc: 'text', render: (r) => r.tenBuoc },
    { field: 'hanXuLy', tieuDe: 'Hạn xử lý', loaiLoc: 'date', render: (r) => r.hanXuLy },
    {
      field: 'trangThai',
      tieuDe: 'Trạng thái',
      loaiLoc: 'set',
      tuyChonSet: Object.entries(TRANG_THAI_NV).map(([value, m]) => ({ value, label: m.label })),
      render: (r) => {
        const m = TRANG_THAI_NV[r.trangThai];
        return <Tag color={m?.color}>{m?.label ?? r.trangThai}</Tag>;
      },
    },
  ];

  return (
    <div>
      <Typography.Title level={3}>Việc của tôi</Typography.Title>
      <LuoiServer<NhiemVuRow>
        ref={luoiRef}
        tracuu={EP.qtNhiemVuTraCuu}
        cot={cot}
        getRowId={(r) => String(r.id)}
        onRowClick={coMo ? moChiTiet : undefined}
        thaoTac={
          coUyQuyen ? (
            <Button icon={<UserSwitchOutlined />} onClick={() => setMoUyQuyen(true)}>
              Uỷ quyền xử lý
            </Button>
          ) : undefined
        }
        aria-label="Danh sách nhiệm vụ của tôi"
      />

      <Modal
        title={`Nhiệm vụ — ${chiTiet?.tenBuoc ?? ''}`}
        open={!!chiTiet || dangMo}
        onCancel={() => setChiTiet(null)}
        confirmLoading={dangMo}
        footer={null}
        destroyOnHidden
      >
        {loiMo && <Alert type="error" showIcon message={loiMo} style={{ marginBottom: 12 }} />}
        {chiTiet && (
          <>
            <Descriptions column={1} size="small" bordered style={{ marginBottom: 16 }}>
              <Descriptions.Item label="Bước">{chiTiet.tenBuoc}</Descriptions.Item>
              <Descriptions.Item label="Bộ hồ sơ">#{chiTiet.boHoSoId}</Descriptions.Item>
              <Descriptions.Item label="Trạng thái">
                <Tag color={TRANG_THAI_NV[chiTiet.trangThai]?.color}>
                  {TRANG_THAI_NV[chiTiet.trangThai]?.label ?? chiTiet.trangThai}
                </Tag>
              </Descriptions.Item>
            </Descriptions>

            {coTheoDoi && chiTiet.boHoSoId > 0 && (
              <Button
                size="small"
                style={{ marginBottom: 16 }}
                onClick={() => setTienTrinhBo(chiTiet.boHoSoId)}
              >
                Xem tiến trình hồ sơ
              </Button>
            )}

            {hanhDong.length > 0 ? (
              <Form layout="vertical">
                <Form.Item label="Ý kiến xử lý">
                  <Input.TextArea
                    rows={3}
                    value={ghiChu}
                    onChange={(e) => setGhiChu(e.target.value)}
                    maxLength={2000}
                    aria-label="Ý kiến xử lý"
                    placeholder="Nhập ý kiến (bắt buộc khi trả lại / đạt kèm ý kiến)"
                  />
                </Form.Item>
                <Form.Item label="Mã kết quả (tuỳ chọn)">
                  <Input
                    value={maKetQua}
                    onChange={(e) => setMaKetQua(e.target.value)}
                    maxLength={50}
                    aria-label="Mã kết quả"
                  />
                </Form.Item>
                <Space wrap>
                  {hanhDong.map((h) => (
                    <Button
                      key={h.ketLuan}
                      type={h.loai === 'primary' ? 'primary' : 'default'}
                      danger={h.loai === 'danger'}
                      loading={dangGui}
                      onClick={() => void guiKetLuan(h.ketLuan, h.batBuocYKien)}
                    >
                      {h.nhan}
                    </Button>
                  ))}
                </Space>
              </Form>
            ) : (
              <Typography.Paragraph type="secondary">
                Nhiệm vụ không ở trạng thái xử lý hoặc bạn không có quyền thao tác.
              </Typography.Paragraph>
            )}
          </>
        )}
      </Modal>

      <UyQuyenModal mo={moUyQuyen} dong={() => setMoUyQuyen(false)} />
      <TienTrinhModal boHoSoId={tienTrinhBo} onDong={() => setTienTrinhBo(null)} />
    </div>
  );
}

function UyQuyenModal({ mo, dong }: { mo: boolean; dong: () => void }) {
  const { message } = App.useApp();
  const [form] = Form.useForm<{ denNguoi: number; khoang: unknown; lyDo?: string }>();
  const [dangLuu, setDangLuu] = useState(false);
  const [khoang, setKhoang] = useState<[string, string] | null>(null);

  const luu = async () => {
    const v = await form.validateFields();
    if (!khoang) {
      message.warning('Chọn khoảng thời gian uỷ quyền.');
      return;
    }
    setDangLuu(true);
    try {
      await taoUyQuyen({ denNguoi: v.denNguoi, tuNgay: khoang[0], denNgay: khoang[1], lyDo: v.lyDo });
      message.success('Đã tạo uỷ quyền.');
      form.resetFields();
      setKhoang(null);
      dong();
    } catch (e) {
      message.error(e instanceof ApiError ? e.detail : 'Tạo uỷ quyền thất bại.');
    } finally {
      setDangLuu(false);
    }
  };

  return (
    <Modal
      title="Uỷ quyền xử lý"
      open={mo}
      onCancel={dong}
      onOk={() => void luu()}
      confirmLoading={dangLuu}
      okText="Tạo uỷ quyền"
      cancelText="Huỷ"
      destroyOnHidden
    >
      <Form form={form} layout="vertical">
        <Form.Item
          label="Người được uỷ quyền (ID)"
          name="denNguoi"
          rules={[{ required: true, message: 'Nhập ID người được uỷ quyền' }]}
        >
          <InputNumber style={{ width: '100%' }} min={1} aria-label="ID người được uỷ quyền" />
        </Form.Item>
        <Form.Item label="Thời hạn" required>
          <DatePicker.RangePicker
            style={{ width: '100%' }}
            onChange={(_d, ds) => setKhoang(ds[0] && ds[1] ? [ds[0], ds[1]] : null)}
            aria-label="Khoảng thời gian uỷ quyền"
          />
        </Form.Item>
        <Form.Item label="Lý do" name="lyDo">
          <Input.TextArea rows={2} maxLength={500} aria-label="Lý do uỷ quyền" />
        </Form.Item>
      </Form>
    </Modal>
  );
}

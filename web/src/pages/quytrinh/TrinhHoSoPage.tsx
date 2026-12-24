// MH Trình hồ sơ vào quy trình (II.1): lưới bộ hồ sơ đủ điều kiện trình (DRAFT/RETURNED — lọc
// cố định ở client, máy chủ VẪN kiểm trạng thái + phạm vi). Trình → khởi tạo thể hiện (máy chủ
// GHIM phiên bản quy trình ACTIVE áp cho dự án/bộ). Trình lại cho bộ bị trả về. Hành động hiển
// thị theo quyền (II.1.SUBMIT / II.1.RESUBMIT) — ẩn khi thiếu quyền; máy chủ vẫn chặn.
import { useRef, useState } from 'react';
import {
  Button,
  Tag,
  Typography,
  Modal,
  Form,
  Input,
  Alert,
  App,
} from '../../components/ui';
import { SendOutlined } from '@ant-design/icons';
import { LuoiServer, type CotLuoi, type LuoiServerRef } from '../../components/grid';
import { EP } from '../../api/endpoints';
import { ApiError } from '../../api/client';
import { trinhHoSo, trinhLaiHoSo } from '../../api/quytrinh';
import type { BoHoSoRow } from '../../api/hosoTypes';
import { useAuth } from '../../auth/AuthContext';

const NHAN_TT: Record<string, { label: string; color: string }> = {
  DRAFT: { label: 'Nháp', color: 'default' },
  RETURNED: { label: 'Bị trả lại', color: 'orange' },
  IN_REVIEW: { label: 'Đang kiểm tra', color: 'blue' },
  WAIT_ISSUE: { label: 'Chờ phát hành', color: 'gold' },
  ISSUED: { label: 'Đã phát hành', color: 'green' },
  REVOKED: { label: 'Thu hồi', color: 'red' },
};

export function TrinhHoSoPage() {
  const { co } = useAuth();
  const { message } = App.useApp();
  const luoiRef = useRef<LuoiServerRef>(null);
  const [chon, setChon] = useState<BoHoSoRow | null>(null);
  const [mucDich, setMucDich] = useState('');
  const [dangGui, setDangGui] = useState(false);

  const coTrinh = co(['PERM.II.1.SUBMIT']);
  const coTrinhLai = co(['PERM.II.1.RESUBMIT']);

  const laTrinhLai = chon?.trangThai === 'RETURNED';
  const duocThaoTac = (r: BoHoSoRow) =>
    (r.trangThai === 'DRAFT' && coTrinh) || (r.trangThai === 'RETURNED' && coTrinhLai);

  const gui = async () => {
    if (!chon) return;
    setDangGui(true);
    try {
      const body = { mucDich: mucDich.trim() || undefined };
      if (laTrinhLai) await trinhLaiHoSo(chon.id, body);
      else await trinhHoSo(chon.id, body);
      message.success('Đã trình bộ hồ sơ vào quy trình.');
      setChon(null);
      setMucDich('');
      luoiRef.current?.taiLai();
    } catch (e) {
      message.error(e instanceof ApiError ? e.detail : 'Trình hồ sơ thất bại.');
    } finally {
      setDangGui(false);
    }
  };

  const cot: CotLuoi<BoHoSoRow>[] = [
    { field: 'ma', tieuDe: 'Mã bộ hồ sơ', loaiLoc: 'text', render: (r) => r.ma },
    { field: 'ten', tieuDe: 'Tên bộ hồ sơ', loaiLoc: 'text', render: (r) => r.ten },
    {
      field: 'trangThai',
      tieuDe: 'Trạng thái',
      loaiLoc: 'set',
      tuyChonSet: [
        { value: 'DRAFT', label: 'Nháp' },
        { value: 'RETURNED', label: 'Bị trả lại' },
      ],
      render: (r) => {
        const m = NHAN_TT[r.trangThai];
        return <Tag color={m?.color}>{m?.label ?? r.trangThai}</Tag>;
      },
    },
    {
      field: '__thaoTac',
      tieuDe: 'Thao tác',
      loaiLoc: 'none',
      rong: 150,
      render: (r) =>
        duocThaoTac(r) ? (
          <Button
            size="small"
            type="primary"
            icon={<SendOutlined />}
            onClick={() => {
              setChon(r);
              setMucDich('');
            }}
          >
            {r.trangThai === 'RETURNED' ? 'Trình lại' : 'Trình'}
          </Button>
        ) : null,
    },
  ];

  return (
    <div>
      <Typography.Title level={3}>Trình hồ sơ vào quy trình</Typography.Title>
      <Typography.Paragraph type="secondary">
        Quy trình áp dụng được ghim theo cấu hình của dự án/bộ hồ sơ; khi trình, máy chủ ghim đúng
        phiên bản quy trình đang hiệu lực và sinh nhiệm vụ cho người thực hiện bước đầu.
      </Typography.Paragraph>
      <LuoiServer<BoHoSoRow>
        ref={luoiRef}
        tracuu={EP.bhsTraCuu}
        cot={cot}
        getRowId={(r) => String(r.id)}
        locCoDinh={{ trangThai: { loai: 'set', toanTu: 'in', gia_tri: ['DRAFT', 'RETURNED'] } }}
        aria-label="Danh sách bộ hồ sơ chờ trình"
      />

      <Modal
        title={laTrinhLai ? 'Trình lại bộ hồ sơ' : 'Trình bộ hồ sơ vào quy trình'}
        open={!!chon}
        onCancel={() => setChon(null)}
        onOk={() => void gui()}
        confirmLoading={dangGui}
        okText={laTrinhLai ? 'Trình lại' : 'Trình'}
        cancelText="Huỷ"
        destroyOnHidden
      >
        {chon && (
          <>
            <Alert
              type="info"
              showIcon
              style={{ marginBottom: 12 }}
              message={`Bộ hồ sơ: ${chon.ma} — ${chon.ten}`}
            />
            <Form layout="vertical">
              <Form.Item label="Mục đích trình (tuỳ chọn)">
                <Input
                  value={mucDich}
                  onChange={(e) => setMucDich(e.target.value)}
                  maxLength={50}
                  aria-label="Mục đích trình"
                  placeholder="Vd: Trình phê duyệt thiết kế"
                />
              </Form.Item>
            </Form>
          </>
        )}
      </Modal>
    </div>
  );
}

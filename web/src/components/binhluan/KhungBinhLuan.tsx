// Khung BÌNH LUẬN TRỰC TIẾP trên tài liệu (II.6) — BẮT BUỘC theo yêu cầu người dùng.
// Mỗi bình luận gắn TÀI LIỆU + PHIÊN BẢN + VỊ TRÍ (neo: trang). Thêm/sửa/xoá/đóng-mở.
// CẬP NHẬT TỨC THỜI qua SSE (event binh-luan) — nhận sự kiện → nạp lại danh sách (nội dung
// đầy đủ lấy qua API có PDP; payload SSE chỉ metadata). Nút ẩn theo quyền (máy chủ vẫn chặn).
import { useCallback, useEffect, useRef, useState } from 'react';
import {
  Alert,
  Button,
  Empty,
  Flex,
  Input,
  List,
  Select,
  Space,
  Spin,
  Tag,
  Tooltip,
  Typography,
  App,
} from '../ui';
import {
  CheckOutlined,
  DeleteOutlined,
  EditOutlined,
  SendOutlined,
  WifiOutlined,
} from '@ant-design/icons';
import { useAuth } from '../../auth/AuthContext';
import { ApiError } from '../../api/client';
import {
  danhSachBinhLuan,
  dongMoBinhLuan,
  moLuongBinhLuan,
  suaBinhLuan,
  themBinhLuan,
  xoaBinhLuan,
  type BinhLuanRow,
  type PhamViBinhLuan,
} from '../../api/binhluan';
import { tinhQuyenBinhLuan } from './quyen';

export interface KhungBinhLuanProps {
  taiLieuId: number;
  /** Phiên bản hiện đang xem (bình luận gắn phiên bản này). */
  phienBanId: number | null;
  /** Trang đang xem (từ trình xem) để neo vị trí bình luận mới. */
  trangHienTai?: number;
  /** Id người dùng hiện tại (để bật sửa/xoá bình luận của chính mình). */
  nguoiDungId?: number;
  /** Tài liệu/dự án có bật bình luận không (choBinhLuan). */
  choBinhLuan?: boolean;
}

const MAU_PHAM_VI: Record<PhamViBinhLuan, string> = {
  ALL: 'blue',
  INTERNAL: 'orange',
  GROUP: 'purple',
};
const NHAN_PHAM_VI: Record<PhamViBinhLuan, string> = {
  ALL: 'Mọi người',
  INTERNAL: 'Nội bộ',
  GROUP: 'Nhóm',
};
const NHAN_TRANG_THAI: Record<string, string> = {
  OPEN: 'Mở',
  ANSWERED: 'Đã trả lời',
  CLOSED: 'Đã đóng',
};

export function KhungBinhLuan({
  taiLieuId,
  phienBanId,
  trangHienTai,
  nguoiDungId,
  choBinhLuan = true,
}: KhungBinhLuanProps) {
  const { co } = useAuth();
  const { message } = App.useApp();
  const quyen = tinhQuyenBinhLuan(co);

  const [rows, setRows] = useState<BinhLuanRow[]>([]);
  const [dangTai, setDangTai] = useState(false);
  const [loi, setLoi] = useState<string | null>(null);
  const [truc, setTruc] = useState(false);

  const [noiDung, setNoiDung] = useState('');
  const [phamVi, setPhamVi] = useState<PhamViBinhLuan>('ALL');
  const [dangGui, setDangGui] = useState(false);
  const [suaId, setSuaId] = useState<number | null>(null);
  const [suaNoiDung, setSuaNoiDung] = useState('');

  const tai = useCallback(async () => {
    if (!quyen.xem) return;
    setDangTai(true);
    setLoi(null);
    try {
      const kq = await danhSachBinhLuan(taiLieuId);
      setRows(kq?.rows ?? []);
    } catch (e) {
      setLoi(e instanceof ApiError ? e.detail : 'Không tải được bình luận.');
    } finally {
      setDangTai(false);
    }
  }, [taiLieuId, quyen.xem]);

  useEffect(() => {
    void tai();
  }, [tai]);

  // SSE: nhận bình luận tức thời → nạp lại danh sách (không tải lại trang).
  const taiRef = useRef(tai);
  taiRef.current = tai;
  useEffect(() => {
    if (!quyen.tructiep || !quyen.xem) return;
    const dong = moLuongBinhLuan(taiLieuId, {
      onMo: () => setTruc(true),
      onLoi: () => setTruc(false),
      onBinhLuan: () => {
        void taiRef.current();
      },
    });
    return () => {
      setTruc(false);
      dong();
    };
  }, [taiLieuId, quyen.tructiep, quyen.xem]);

  const gui = async () => {
    if (!phienBanId) {
      message.warning('Chưa có phiên bản để gắn bình luận.');
      return;
    }
    const nd = noiDung.trim();
    if (!nd) return;
    setDangGui(true);
    try {
      await themBinhLuan(taiLieuId, {
        phienBanId,
        noiDung: nd,
        phamVi,
        loai: trangHienTai ? 'PIN' : 'TEXT',
        neo: trangHienTai ? { trang: trangHienTai } : undefined,
      });
      setNoiDung('');
      message.success('Đã gửi bình luận');
      void tai(); // phòng khi không có SSE
    } catch (e) {
      message.error(e instanceof ApiError ? e.detail : 'Gửi bình luận thất bại');
    } finally {
      setDangGui(false);
    }
  };

  const luuSua = async (id: number) => {
    const nd = suaNoiDung.trim();
    if (!nd) return;
    try {
      await suaBinhLuan(id, nd);
      setSuaId(null);
      void tai();
    } catch (e) {
      message.error(e instanceof ApiError ? e.detail : 'Sửa thất bại');
    }
  };

  const xoa = async (id: number) => {
    try {
      await xoaBinhLuan(id);
      void tai();
    } catch (e) {
      message.error(e instanceof ApiError ? e.detail : 'Xoá thất bại');
    }
  };

  const dongMo = async (r: BinhLuanRow) => {
    const tt = r.trangThai === 'CLOSED' ? 'OPEN' : 'CLOSED';
    try {
      await dongMoBinhLuan(r.id, tt);
      void tai();
    } catch (e) {
      message.error(e instanceof ApiError ? e.detail : 'Đổi trạng thái thất bại');
    }
  };

  if (!quyen.xem) {
    return <Alert type="info" showIcon message="Bạn không có quyền xem bình luận tài liệu này." />;
  }

  return (
    <div>
      <Flex align="center" justify="space-between" style={{ marginBottom: 8 }}>
        <Typography.Title level={5} style={{ margin: 0 }}>
          Bình luận
        </Typography.Title>
        {quyen.tructiep && (
          <Tooltip title={truc ? 'Đang nhận bình luận tức thời' : 'Chưa kết nối trực tiếp'}>
            <Tag
              icon={<WifiOutlined />}
              color={truc ? 'green' : 'default'}
              aria-label={truc ? 'Trực tiếp: đang kết nối' : 'Trực tiếp: mất kết nối'}
            >
              {truc ? 'Trực tiếp' : 'Ngoại tuyến'}
            </Tag>
          </Tooltip>
        )}
      </Flex>

      {loi && <Alert type="error" showIcon message={loi} style={{ marginBottom: 8 }} />}

      {quyen.them && choBinhLuan && (
        <Space direction="vertical" size={8} style={{ width: '100%', marginBottom: 12 }}>
          <Input.TextArea
            value={noiDung}
            onChange={(e) => setNoiDung(e.target.value)}
            placeholder="Viết bình luận…"
            autoSize={{ minRows: 2, maxRows: 5 }}
            maxLength={4000}
            aria-label="Nội dung bình luận"
          />
          <Flex gap={8} align="center" wrap>
            <Select<PhamViBinhLuan>
              value={phamVi}
              onChange={setPhamVi}
              style={{ minWidth: 130 }}
              aria-label="Phạm vi nhìn thấy"
              options={[
                { value: 'ALL', label: 'Mọi người' },
                { value: 'INTERNAL', label: 'Nội bộ' },
                { value: 'GROUP', label: 'Nhóm' },
              ]}
            />
            <Typography.Text type="secondary">
              {trangHienTai ? `Gắn trang ${trangHienTai}` : 'Gắn tài liệu'}
              {phienBanId ? ` · phiên bản #${phienBanId}` : ''}
            </Typography.Text>
            <Button
              type="primary"
              icon={<SendOutlined />}
              loading={dangGui}
              onClick={() => void gui()}
              disabled={!noiDung.trim() || !phienBanId}
              style={{ marginInlineStart: 'auto', minHeight: 44 }}
            >
              Gửi
            </Button>
          </Flex>
        </Space>
      )}
      {!choBinhLuan && (
        <Alert type="warning" showIcon message="Bình luận đang tắt cho tài liệu này." style={{ marginBottom: 8 }} />
      )}

      <Spin spinning={dangTai}>
        {rows.length === 0 && !dangTai ? (
          <Empty description="Chưa có bình luận" />
        ) : (
          <List
            dataSource={rows}
            rowKey={(r) => String((r as BinhLuanRow).id)}
            renderItem={(r) => {
              const laCuaToi = nguoiDungId != null && r.nguoiTaoId === nguoiDungId;
              return (
                <List.Item style={{ display: 'block' }}>
                  <Flex gap={8} align="center" wrap style={{ marginBottom: 4 }}>
                    <Tag color={MAU_PHAM_VI[r.phamVi]}>{NHAN_PHAM_VI[r.phamVi]}</Tag>
                    <Tag>{NHAN_TRANG_THAI[r.trangThai] ?? r.trangThai}</Tag>
                    {r.loai === 'PIN' && <Tag color="geekblue">Ghim trang</Tag>}
                    <Typography.Text type="secondary" style={{ fontSize: 12 }}>
                      #{r.id}
                    </Typography.Text>
                  </Flex>
                  {suaId === r.id ? (
                    <Space direction="vertical" style={{ width: '100%' }}>
                      <Input.TextArea
                        value={suaNoiDung}
                        onChange={(e) => setSuaNoiDung(e.target.value)}
                        autoSize={{ minRows: 2, maxRows: 5 }}
                        aria-label="Sửa nội dung bình luận"
                      />
                      <Space>
                        <Button size="small" type="primary" onClick={() => void luuSua(r.id)}>
                          Lưu
                        </Button>
                        <Button size="small" onClick={() => setSuaId(null)}>
                          Huỷ
                        </Button>
                      </Space>
                    </Space>
                  ) : (
                    <Typography.Paragraph style={{ marginBottom: 4, whiteSpace: 'pre-wrap' }}>
                      {r.noiDung}
                    </Typography.Paragraph>
                  )}
                  <Space size={4}>
                    {quyen.sua && laCuaToi && suaId !== r.id && (
                      <Button
                        size="small"
                        icon={<EditOutlined />}
                        onClick={() => {
                          setSuaId(r.id);
                          setSuaNoiDung(r.noiDung);
                        }}
                        aria-label="Sửa bình luận"
                      />
                    )}
                    {quyen.xoa && laCuaToi && (
                      <Button
                        size="small"
                        danger
                        icon={<DeleteOutlined />}
                        onClick={() => void xoa(r.id)}
                        aria-label="Xoá bình luận"
                      />
                    )}
                    {quyen.dongMo && (
                      <Button
                        size="small"
                        icon={<CheckOutlined />}
                        onClick={() => void dongMo(r)}
                        aria-label={r.trangThai === 'CLOSED' ? 'Mở lại bình luận' : 'Đóng bình luận'}
                      >
                        {r.trangThai === 'CLOSED' ? 'Mở lại' : 'Đóng'}
                      </Button>
                    )}
                  </Space>
                </List.Item>
              );
            }}
          />
        )}
      </Spin>
    </div>
  );
}

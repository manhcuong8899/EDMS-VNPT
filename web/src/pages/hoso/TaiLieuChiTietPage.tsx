// MH Chi tiết tài liệu (I.6/I.7 + II.6): Trình xem PDF (pdf.js, qua URL ký tải xuống) +
// danh sách PHIÊN BẢN + tải lên phiên bản mới + KHUNG BÌNH LUẬN TRỰC TIẾP (SSE). Viewer tách
// chunk riêng (React.lazy). Kiểm quyền hiển thị theo quyền (máy chủ vẫn chặn thật).
import { Suspense, lazy, useEffect, useState } from 'react';
import { useNavigate, useParams } from 'react-router-dom';
import {
  Alert,
  App,
  Button,
  Card,
  Col,
  Flex,
  Row,
  Select,
  Space,
  Spin,
  Tag,
  Typography,
} from '../../components/ui';
import {
  ArrowLeftOutlined,
  CloudUploadOutlined,
  DownloadOutlined,
} from '@ant-design/icons';
import { useAuth } from '../../auth/AuthContext';
import { ApiError } from '../../api/client';
import {
  danhSachPhienBan,
  themPhienBan,
  urlTaiXuong,
  urlTuyetDoiTai,
  xemTaiLieu,
} from '../../api/hoso';
import type { KetQuaTaiLen, PhienBanRow, TaiLieuRow } from '../../api/hosoTypes';
import { TaiLenTaiLieu } from '../../components/hoso/TaiLenTaiLieu';
import { KhungBinhLuan } from '../../components/binhluan/KhungBinhLuan';

// Trình xem PDF (pdf.js) tách chunk riêng — KHÔNG vào chunk khởi tạo.
const TrinhXemPDF = lazy(() =>
  import('../../components/viewer/TrinhXemPDF').then((m) => ({ default: m.TrinhXemPDF })),
);

export function TaiLieuChiTietPage() {
  const { id } = useParams();
  const taiLieuId = Number(id);
  const nav = useNavigate();
  const { co, nguoiDung } = useAuth();
  const { message } = App.useApp();

  const [tl, setTl] = useState<TaiLieuRow | null>(null);
  const [phienBans, setPhienBans] = useState<PhienBanRow[]>([]);
  const [phienBanChon, setPhienBanChon] = useState<number | null>(null);
  const [urlXem, setUrlXem] = useState<string | null>(null);
  const [dangTai, setDangTai] = useState(true);
  const [loi, setLoi] = useState<string | null>(null);
  const [trang, setTrang] = useState(1);
  const [moTaiLen, setMoTaiLen] = useState(false);
  const [dangXemDuoc, setDangXemDuoc] = useState(false);

  const coTaiXuong = co(['PERM.I.6.DOWNLOAD']);
  const coXemPhienBan = co(['PERM.I.7.VIEW']);
  const coTaiLen = co(['PERM.I.6.UPLOAD']);

  const tai = async () => {
    setDangTai(true);
    setLoi(null);
    try {
      const doc = await xemTaiLieu(taiLieuId);
      setTl(doc);
      setPhienBanChon(doc.phienBanHienTaiId ?? null);
      if (coXemPhienBan) {
        try {
          const pb = await danhSachPhienBan(taiLieuId);
          setPhienBans(pb ?? []);
        } catch {
          setPhienBans([]);
        }
      }
      // URL ký để xem (trình xem/tải). Chỉ khi có tệp hiện tại + quyền tải.
      if (doc.phienBanHienTaiId && coTaiXuong) {
        try {
          const u = await urlTaiXuong(taiLieuId);
          setUrlXem(urlTuyetDoiTai(u.url));
          setDangXemDuoc(true);
        } catch {
          setDangXemDuoc(false);
        }
      }
    } catch (e) {
      setLoi(e instanceof ApiError ? e.detail : 'Không tải được tài liệu.');
    } finally {
      setDangTai(false);
    }
  };

  useEffect(() => {
    if (!Number.isFinite(taiLieuId) || taiLieuId <= 0) {
      setLoi('Mã tài liệu không hợp lệ.');
      setDangTai(false);
      return;
    }
    void tai();
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [taiLieuId]);

  const taiXuongTrucTiep = async () => {
    try {
      const u = await urlTaiXuong(taiLieuId);
      window.open(urlTuyetDoiTai(u.url), '_blank', 'noopener');
    } catch (e) {
      message.error(e instanceof ApiError ? e.detail : 'Không lấy được liên kết tải.');
    }
  };

  const themBanMoi = async (kq: KetQuaTaiLen) => {
    try {
      await themPhienBan(taiLieuId, kq.tepId);
      message.success('Đã tạo phiên bản mới');
      setMoTaiLen(false);
      void tai();
    } catch (e) {
      message.error(e instanceof ApiError ? e.detail : 'Tạo phiên bản thất bại');
    }
  };

  if (dangTai) {
    return (
      <Flex justify="center" style={{ padding: 48 }}>
        <Spin size="large" aria-label="Đang tải tài liệu" />
      </Flex>
    );
  }
  if (loi) return <Alert type="error" showIcon message={loi} />;
  if (!tl) return <Alert type="warning" showIcon message="Không tìm thấy tài liệu." />;

  const nhanPB = phienBans.find((p) => p.id === phienBanChon);

  return (
    <div>
      <Flex align="center" justify="space-between" wrap gap={8} style={{ marginBottom: 12 }}>
        <Space>
          <Button icon={<ArrowLeftOutlined />} onClick={() => nav('/ho-so/tai-lieu')} aria-label="Quay lại">
            Danh sách
          </Button>
          <Typography.Title level={4} style={{ margin: 0 }}>
            {tl.ma} — {tl.ten}
          </Typography.Title>
          <Tag>{tl.loaiTaiLieu}</Tag>
          {tl.khoaBoi ? <Tag color="orange">Đang khoá</Tag> : null}
        </Space>
        <Space wrap>
          {coXemPhienBan && phienBans.length > 0 && (
            <Select
              value={phienBanChon ?? undefined}
              style={{ minWidth: 160 }}
              aria-label="Chọn phiên bản"
              onChange={setPhienBanChon}
              options={phienBans.map((p) => ({
                value: p.id,
                label: `v${p.soPhienBan}${p.id === tl.phienBanHienTaiId ? ' (hiện tại)' : ''}`,
              }))}
            />
          )}
          {coTaiXuong && (
            <Button icon={<DownloadOutlined />} onClick={() => void taiXuongTrucTiep()}>
              Tải xuống
            </Button>
          )}
          {coTaiLen && (
            <Button type="primary" icon={<CloudUploadOutlined />} onClick={() => setMoTaiLen(true)}>
              Phiên bản mới
            </Button>
          )}
        </Space>
      </Flex>

      <Row gutter={[16, 16]}>
        <Col xs={24} lg={15}>
          <Card size="small" title="Trình xem tài liệu">
            {!tl.phienBanHienTaiId ? (
              <Alert type="info" showIcon message="Tài liệu chưa có tệp. Hãy tải lên phiên bản đầu tiên." />
            ) : !coTaiXuong ? (
              <Alert type="info" showIcon message="Bạn không có quyền tải/xem nội dung tệp." />
            ) : !dangXemDuoc || !urlXem ? (
              <Alert type="warning" showIcon message="Không mở được nội dung tệp." />
            ) : (
              <Suspense
                fallback={
                  <Flex justify="center" style={{ padding: 32 }}>
                    <Spin aria-label="Đang tải trình xem" />
                  </Flex>
                }
              >
                <TrinhXemPDF
                  url={urlXem}
                  nhanPhienBan={nhanPB ? `v${nhanPB.soPhienBan}` : undefined}
                  onTrang={setTrang}
                />
                <Typography.Paragraph type="secondary" style={{ marginTop: 8, marginBottom: 0 }}>
                  Định dạng không phải PDF sẽ không hiển thị — dùng nút “Tải xuống”.
                </Typography.Paragraph>
              </Suspense>
            )}
          </Card>
        </Col>
        <Col xs={24} lg={9}>
          <Card size="small" title="Bình luận trực tiếp">
            <KhungBinhLuan
              taiLieuId={taiLieuId}
              phienBanId={phienBanChon}
              trangHienTai={trang}
              nguoiDungId={nguoiDung?.id}
            />
          </Card>
        </Col>
      </Row>

      <TaiLenTaiLieu
        open={moTaiLen}
        onDong={() => setMoTaiLen(false)}
        onXong={(kq) => void themBanMoi(kq)}
        tieuDe="Tải lên phiên bản mới"
      />
    </div>
  );
}

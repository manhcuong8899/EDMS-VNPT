// MH Tài liệu (I.6): lưới tra cứu (LuoiServer → POST /tai-lieu/tra-cuu) LỌC/SẮP/TRA CỨU ngay
// trên cột; áp data-scope ở máy chủ. Xuất Excel; Nhập Excel metadata (dry-run). Mở tài liệu →
// trang chi tiết (viewer + phiên bản + bình luận).
import { useRef, useState } from 'react';
import { useNavigate } from 'react-router-dom';
import {
  Alert,
  App,
  Button,
  List,
  Modal,
  Space,
  Tag,
  Typography,
  Upload,
} from '../../components/ui';
import { FileExcelOutlined, UploadOutlined } from '@ant-design/icons';
import { LuoiServer, type CotLuoi, type LuoiServerRef } from '../../components/grid';
import { EP } from '../../api/endpoints';
import { nhapTaiLieu } from '../../api/hoso';
import type { KetQuaNhapTaiLieu, TaiLieuRow } from '../../api/hosoTypes';
import { useAuth } from '../../auth/AuthContext';
import { COT_TAI_LIEU } from './cotTaiLieu';

export function TaiLieuPage() {
  const { co } = useAuth();
  const nav = useNavigate();
  const luoiRef = useRef<LuoiServerRef>(null);
  const [moNhap, setMoNhap] = useState(false);

  const coXuat = co(['PERM.I.6.EXPORT_EXCEL']);
  const coNhap = co(['PERM.I.6.IMPORT_EXCEL']);

  const cot: CotLuoi<TaiLieuRow>[] = COT_TAI_LIEU.map((c) => {
    if (c.field === 'phienBanHienTaiId') {
      return {
        ...c,
        render: (r: TaiLieuRow) =>
          r.phienBanHienTaiId ? <Tag color="blue">#{r.phienBanHienTaiId}</Tag> : <Tag>Chưa có tệp</Tag>,
      };
    }
    if (c.field === 'khoaBoi') {
      return {
        ...c,
        render: (r: TaiLieuRow) =>
          r.khoaBoi ? <Tag color="orange">Đang khoá</Tag> : <Tag color="green">Mở</Tag>,
      };
    }
    return c;
  });

  return (
    <div>
      <Typography.Title level={3}>Tài liệu</Typography.Title>
      <LuoiServer<TaiLieuRow>
        ref={luoiRef}
        tracuu={EP.tlTraCuu}
        cot={cot}
        xuat={EP.tlXuat}
        coQuyenXuat={coXuat}
        tenTepXuat="tai-lieu.xlsx"
        getRowId={(r) => String(r.id)}
        onRowClick={(r) => nav(`/ho-so/tai-lieu/${r.id}`)}
        aria-label="Danh sách tài liệu"
        thaoTac={
          coNhap ? (
            <Space>
              <Button
                icon={<FileExcelOutlined />}
                href={(import.meta.env?.VITE_API_BASE_URL ?? '') + EP.tlMau}
                target="_blank"
              >
                Tải mẫu nhập
              </Button>
              <Button icon={<UploadOutlined />} onClick={() => setMoNhap(true)}>
                Nhập Excel
              </Button>
            </Space>
          ) : undefined
        }
      />
      {moNhap && (
        <NhapTaiLieuModal
          onDong={() => setMoNhap(false)}
          onXong={() => {
            setMoNhap(false);
            luoiRef.current?.taiLai();
          }}
        />
      )}
    </div>
  );
}

// Modal nhập Excel metadata tài liệu (dry-run xem trước → nhập thật).
function NhapTaiLieuModal({ onDong, onXong }: { onDong: () => void; onXong: () => void }) {
  const { message } = App.useApp();
  const [file, setFile] = useState<File | null>(null);
  const [ketQua, setKetQua] = useState<KetQuaNhapTaiLieu | null>(null);
  const [dangChay, setDangChay] = useState(false);

  const chay = async (dryRun: boolean) => {
    if (!file) {
      message.warning('Chọn tệp Excel trước');
      return;
    }
    setDangChay(true);
    try {
      const kq = await nhapTaiLieu(file, dryRun);
      setKetQua(kq);
      if (!dryRun) {
        message.success(`Đã nhập ${kq.daGhi} tài liệu`);
        onXong();
      }
    } catch (e) {
      message.error(e instanceof Error ? e.message : 'Nhập Excel thất bại');
    } finally {
      setDangChay(false);
    }
  };

  const coLoi = (ketQua?.loi.length ?? 0) > 0;

  return (
    <Modal
      title="Nhập tài liệu từ Excel"
      open
      onCancel={onDong}
      destroyOnHidden
      footer={[
        <Button key="dong" onClick={onDong}>
          Đóng
        </Button>,
        <Button key="xem" loading={dangChay} disabled={!file} onClick={() => void chay(true)}>
          Xem trước (kiểm tra)
        </Button>,
        <Button
          key="nhap"
          type="primary"
          loading={dangChay}
          disabled={!file || !ketQua || coLoi || ketQua.dryRun === false}
          onClick={() => void chay(false)}
        >
          Nhập thật
        </Button>,
      ]}
    >
      <Space direction="vertical" size={12} style={{ width: '100%' }}>
        <Upload.Dragger
          accept=".xlsx"
          maxCount={1}
          beforeUpload={(f) => {
            setFile(f as File);
            setKetQua(null);
            return false;
          }}
          onRemove={() => {
            setFile(null);
            setKetQua(null);
          }}
        >
          <p className="ant-upload-drag-icon">
            <UploadOutlined />
          </p>
          <p>Kéo thả hoặc chọn tệp .xlsx (theo mẫu).</p>
        </Upload.Dragger>

        {ketQua && (
          <Alert
            type={coLoi ? 'warning' : 'success'}
            showIcon
            message={
              ketQua.dryRun
                ? `Xem trước: ${ketQua.hopLe}/${ketQua.tongDong} dòng hợp lệ${coLoi ? `, ${ketQua.loi.length} lỗi` : ''}.`
                : `Đã nhập ${ketQua.daGhi} tài liệu.`
            }
          />
        )}
        {coLoi && (
          <List
            size="small"
            header={<strong>Lỗi theo dòng</strong>}
            bordered
            dataSource={ketQua!.loi}
            renderItem={(l) => (
              <List.Item>
                <Typography.Text>
                  Dòng {l.dong} — cột <Tag>{l.cot}</Tag> {l.ly}
                </Typography.Text>
              </List.Item>
            )}
          />
        )}
      </Space>
    </Modal>
  );
}

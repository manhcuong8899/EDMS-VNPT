// Tải lên tệp tài liệu theo PHẦN (hỗ trợ tệp lớn) — hiển thị tiến trình, xử lý lỗi 415
// (magic-bytes không hợp lệ) theo thiết kế. Kết quả trả tepId để tạo tài liệu / phiên bản mới.
import { useState } from 'react';
import { Alert, Button, Modal, Space, Typography, Upload } from '../ui';
import { InboxOutlined } from '@ant-design/icons';
import { taiLenTep, type TienTrinhTaiLen } from '../../api/taiLen';
import type { KetQuaTaiLen } from '../../api/hosoTypes';
import { ApiError } from '../../api/client';

export interface TaiLenTaiLieuProps {
  open: boolean;
  onDong: () => void;
  /** Gọi khi tải lên + hoàn tất thành công (đã kiểm magic-bytes + xếp quét). */
  onXong: (kq: KetQuaTaiLen) => void;
  tieuDe?: string;
}

/** Nhãn trạng thái quét mã độc theo mã backend (BoQuet). */
function nhanTrangThaiQuet(tt: string): string {
  switch (tt) {
    case 'CHUA_QUET':
      return 'Chưa quét mã độc';
    case 'DANG_QUET':
      return 'Đang quét mã độc';
    case 'SACH':
      return 'Đã quét — sạch';
    case 'NHIEM':
      return 'Phát hiện mã độc';
    default:
      return tt || 'Không rõ';
  }
}

export function TaiLenTaiLieu({ open, onDong, onXong, tieuDe = 'Tải lên tệp' }: TaiLenTaiLieuProps) {
  const [file, setFile] = useState<File | null>(null);
  const [tienTrinh, setTienTrinh] = useState<TienTrinhTaiLen | null>(null);
  const [dangTai, setDangTai] = useState(false);
  const [loi, setLoi] = useState<string | null>(null);
  const [kqQuet, setKqQuet] = useState<KetQuaTaiLen | null>(null);

  const datLai = () => {
    setFile(null);
    setTienTrinh(null);
    setLoi(null);
    setKqQuet(null);
  };

  const batDau = async () => {
    if (!file) return;
    setDangTai(true);
    setLoi(null);
    setKqQuet(null);
    try {
      const kq = await taiLenTep(file, { onTienTrinh: setTienTrinh });
      setKqQuet(kq);
      onXong(kq);
    } catch (e) {
      if (e instanceof ApiError && e.status === 415) {
        setLoi('Loại tệp không được hỗ trợ (kiểm tra magic-bytes thất bại). Vui lòng chọn tệp hợp lệ.');
      } else if (e instanceof ApiError) {
        setLoi(e.detail);
      } else {
        setLoi('Tải lên thất bại. Vui lòng thử lại.');
      }
    } finally {
      setDangTai(false);
      setTienTrinh(null);
    }
  };

  return (
    <Modal
      title={tieuDe}
      open={open}
      onCancel={() => {
        datLai();
        onDong();
      }}
      destroyOnHidden
      footer={[
        <Button
          key="dong"
          onClick={() => {
            datLai();
            onDong();
          }}
        >
          Đóng
        </Button>,
        <Button
          key="tai"
          type="primary"
          loading={dangTai}
          disabled={!file}
          onClick={() => void batDau()}
        >
          Tải lên
        </Button>,
      ]}
    >
      <Space direction="vertical" size={12} style={{ width: '100%' }}>
        <Upload.Dragger
          maxCount={1}
          multiple={false}
          beforeUpload={(f) => {
            setFile(f as File);
            setKqQuet(null);
            setLoi(null);
            return false; // không tự tải — ta gửi theo phần thủ công
          }}
          onRemove={() => datLai()}
          disabled={dangTai}
        >
          <p className="ant-upload-drag-icon">
            <InboxOutlined />
          </p>
          <p>Kéo thả hoặc bấm chọn tệp để tải lên.</p>
        </Upload.Dragger>

        {tienTrinh && (
          <div aria-live="polite">
            <Typography.Text>
              Đang tải: phần {tienTrinh.daGui}/{tienTrinh.tong} ({tienTrinh.phanTram}%)
            </Typography.Text>
            <progress
              value={tienTrinh.phanTram}
              max={100}
              style={{ width: '100%' }}
              aria-label="Tiến trình tải lên"
            />
          </div>
        )}

        {loi && <Alert type="error" showIcon message={loi} />}

        {kqQuet && (
          <Alert
            type="success"
            showIcon
            message="Tải lên thành công"
            description={
              <span>
                Loại tệp: {kqQuet.loaiTep || 'không rõ'} · Trạng thái:{' '}
                {nhanTrangThaiQuet(kqQuet.trangThaiQuet)}
              </span>
            }
          />
        )}
      </Space>
    </Modal>
  );
}

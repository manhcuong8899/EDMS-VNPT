// Trình xem PDF trong trình duyệt bằng pdf.js (pdfjs-dist 6). Worker cấu hình qua `?url`
// (Vite phát worker thành asset RIÊNG — không gộp vào chunk khởi tạo, không lỗi worker).
// Tệp lấy qua URL ký tải xuống (đã kiểm quyền máy chủ). Điều hướng trang + thu phóng.
import { useEffect, useRef, useState } from 'react';
import * as pdfjsLib from 'pdfjs-dist';
import workerUrl from 'pdfjs-dist/build/pdf.worker.min.mjs?url';
import type { PDFDocumentProxy } from 'pdfjs-dist';
import { Alert, Button, Flex, Space, Spin, Typography } from '../ui';
import {
  LeftOutlined,
  RightOutlined,
  ZoomInOutlined,
  ZoomOutOutlined,
} from '@ant-design/icons';

pdfjsLib.GlobalWorkerOptions.workerSrc = workerUrl;

/** Giải phóng tài nguyên tài liệu (destroy có trong runtime nhưng chưa khai báo ở .d.ts). */
function huyTaiLieu(doc: PDFDocumentProxy | null): void {
  void (doc as (PDFDocumentProxy & { destroy?: () => Promise<void> }) | null)?.destroy?.();
}

export interface TrinhXemPDFProps {
  /** URL tải xuống tuyệt đối (đã ký) của phiên bản hiện tại. */
  url: string;
  /** Nhãn phiên bản để hiển thị (vd "v3"). */
  nhanPhienBan?: string;
  /** Callback khi đổi trang hiện tại (phục vụ neo bình luận theo trang). */
  onTrang?: (trang: number) => void;
}

const MUC_ZOOM = [0.5, 0.75, 1, 1.25, 1.5, 2, 3];

export function TrinhXemPDF({ url, nhanPhienBan, onTrang }: TrinhXemPDFProps) {
  const canvasRef = useRef<HTMLCanvasElement>(null);
  const docRef = useRef<PDFDocumentProxy | null>(null);
  const [soTrang, setSoTrang] = useState(0);
  const [trang, setTrang] = useState(1);
  const [tyLe, setTyLe] = useState(1);
  const [dangTai, setDangTai] = useState(true);
  const [loi, setLoi] = useState<string | null>(null);

  // Nạp tài liệu PDF khi url đổi.
  useEffect(() => {
    let huy = false;
    setDangTai(true);
    setLoi(null);
    const task = pdfjsLib.getDocument({ url });
    task.promise.then(
      (doc) => {
        if (huy) {
          huyTaiLieu(doc);
          return;
        }
        docRef.current = doc;
        setSoTrang(doc.numPages);
        setTrang(1);
        setDangTai(false);
      },
      (e: unknown) => {
        if (huy) return;
        setLoi(e instanceof Error ? e.message : 'Không mở được tệp PDF.');
        setDangTai(false);
      },
    );
    return () => {
      huy = true;
      void task.destroy();
      huyTaiLieu(docRef.current);
      docRef.current = null;
    };
  }, [url]);

  // Vẽ trang hiện tại khi trang/tỷ lệ đổi.
  useEffect(() => {
    const doc = docRef.current;
    const canvas = canvasRef.current;
    if (!doc || !canvas || soTrang === 0) return;
    let huy = false;
    void doc.getPage(trang).then(async (page) => {
      if (huy) return;
      const viewport = page.getViewport({ scale: tyLe });
      const ctx = canvas.getContext('2d');
      if (!ctx) return;
      const dpr = typeof window !== 'undefined' ? window.devicePixelRatio || 1 : 1;
      canvas.width = Math.floor(viewport.width * dpr);
      canvas.height = Math.floor(viewport.height * dpr);
      canvas.style.width = `${Math.floor(viewport.width)}px`;
      canvas.style.height = `${Math.floor(viewport.height)}px`;
      ctx.setTransform(dpr, 0, 0, dpr, 0, 0);
      await page.render({ canvas, canvasContext: ctx, viewport }).promise;
      onTrang?.(trang);
    });
    return () => {
      huy = true;
    };
  }, [trang, tyLe, soTrang, onTrang]);

  const doiZoom = (huong: 1 | -1) => {
    const i = MUC_ZOOM.indexOf(tyLe);
    const ni = Math.min(MUC_ZOOM.length - 1, Math.max(0, (i < 0 ? 2 : i) + huong));
    setTyLe(MUC_ZOOM[ni]);
  };

  if (loi) return <Alert type="error" showIcon message="Lỗi xem tài liệu" description={loi} />;

  return (
    <div>
      <Flex align="center" justify="space-between" wrap gap={8} style={{ marginBottom: 8 }}>
        <Space size={4}>
          <Button
            icon={<LeftOutlined />}
            disabled={trang <= 1}
            onClick={() => setTrang((t) => Math.max(1, t - 1))}
            aria-label="Trang trước"
            style={{ minWidth: 44, minHeight: 44 }}
          />
          <Typography.Text aria-live="polite">
            Trang {trang}/{soTrang || '—'}
          </Typography.Text>
          <Button
            icon={<RightOutlined />}
            disabled={soTrang === 0 || trang >= soTrang}
            onClick={() => setTrang((t) => Math.min(soTrang, t + 1))}
            aria-label="Trang sau"
            style={{ minWidth: 44, minHeight: 44 }}
          />
        </Space>
        <Space size={4} align="center">
          {nhanPhienBan && <Typography.Text type="secondary">Phiên bản {nhanPhienBan}</Typography.Text>}
          <Button
            icon={<ZoomOutOutlined />}
            onClick={() => doiZoom(-1)}
            aria-label="Thu nhỏ"
            style={{ minWidth: 44, minHeight: 44 }}
          />
          <Typography.Text>{Math.round(tyLe * 100)}%</Typography.Text>
          <Button
            icon={<ZoomInOutlined />}
            onClick={() => doiZoom(1)}
            aria-label="Phóng to"
            style={{ minWidth: 44, minHeight: 44 }}
          />
        </Space>
      </Flex>
      <Spin spinning={dangTai}>
        <div
          style={{
            overflow: 'auto',
            maxHeight: '70vh',
            background: '#525659',
            padding: 12,
            textAlign: 'center',
            borderRadius: 6,
          }}
        >
          <canvas ref={canvasRef} role="img" aria-label={`Trang ${trang} của tài liệu`} />
        </div>
      </Spin>
    </div>
  );
}

export default TrinhXemPDF;

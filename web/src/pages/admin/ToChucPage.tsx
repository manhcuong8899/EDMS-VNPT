// MH Cơ cấu tổ chức (VI.14): cây đơn vị (ltree) — xem; NHẬP/XUẤT Excel (mẫu, xuất, nhập có
// xem trước dry-run + báo lỗi theo dòng). Backend chỉ phơi cây + Excel (thêm/sửa/di chuyển/
// ngừng thực hiện qua nhập Excel — xem lệch thiết kế ở báo cáo).
import { useCallback, useEffect, useRef, useState } from 'react';
import {
  Button,
  Space,
  Tag,
  Tree,
  Typography,
  Modal,
  Alert,
  Spin,
  List,
  Upload,
  Empty,
  App,
} from '../../components/ui';
import {
  ReloadOutlined,
  DownloadOutlined,
  UploadOutlined,
  FileExcelOutlined,
  BankOutlined,
} from '@ant-design/icons';
import { EP } from '../../api/endpoints';
import { ApiError } from '../../api/client';
import { cayToChuc, nhapToChuc } from '../../api/admin';
import type { KetQuaNhapToChuc } from '../../api/adminTypes';
import { useAuth } from '../../auth/AuthContext';
import { dungCay, moiKey, type NutCay } from './cayToChuc';

export function ToChucPage() {
  const { co } = useAuth();
  const [cay, setCay] = useState<NutCay[]>([]);
  const [khoaMo, setKhoaMo] = useState<number[]>([]);
  const [dangTai, setDangTai] = useState(false);
  const [loi, setLoi] = useState<string | null>(null);
  const [moNhap, setMoNhap] = useState(false);

  const coNhap = co(['PERM.VI.14.IMPORT_EXCEL']);
  const coXuat = co(['PERM.VI.14.EXPORT_EXCEL']);

  const tai = useCallback(async () => {
    setDangTai(true);
    setLoi(null);
    try {
      const kq = await cayToChuc();
      const c = dungCay(kq?.rows ?? []);
      setCay(c);
      setKhoaMo(moiKey(c));
    } catch (e) {
      setLoi(e instanceof ApiError ? e.detail : 'Không tải được cơ cấu tổ chức');
    } finally {
      setDangTai(false);
    }
  }, []);

  useEffect(() => {
    void tai();
  }, [tai]);

  const treeData = toTreeData(cay);

  return (
    <div>
      <Typography.Title level={3}>Cơ cấu tổ chức</Typography.Title>
      <Space wrap style={{ marginBottom: 12 }}>
        <Button icon={<ReloadOutlined />} onClick={() => void tai()}>
          Tải lại
        </Button>
        {coXuat && (
          <Button
            icon={<DownloadOutlined />}
            href={(import.meta.env?.VITE_API_BASE_URL ?? '') + EP.toChucXuat}
            target="_blank"
          >
            Xuất Excel
          </Button>
        )}
        {coNhap && (
          <>
            <Button
              icon={<FileExcelOutlined />}
              href={(import.meta.env?.VITE_API_BASE_URL ?? '') + EP.toChucMau}
              target="_blank"
            >
              Tải mẫu nhập
            </Button>
            <Button type="primary" icon={<UploadOutlined />} onClick={() => setMoNhap(true)}>
              Nhập Excel
            </Button>
          </>
        )}
      </Space>

      {loi && <Alert type="error" showIcon message={loi} style={{ marginBottom: 12 }} />}

      <Spin spinning={dangTai}>
        {treeData.length === 0 && !dangTai ? (
          <Empty description="Chưa có đơn vị trong phạm vi của bạn" />
        ) : (
          <Tree
            showLine
            showIcon
            treeData={treeData as never}
            expandedKeys={khoaMo}
            onExpand={(k) => setKhoaMo(k as number[])}
            aria-label="Cây cơ cấu tổ chức"
            icon={<BankOutlined />}
          />
        )}
      </Spin>

      {moNhap && (
        <NhapExcelModal
          onDong={() => setMoNhap(false)}
          onXong={() => {
            setMoNhap(false);
            void tai();
          }}
        />
      )}
    </div>
  );
}

interface TreeNode {
  key: number;
  title: React.ReactNode;
  children?: TreeNode[];
}

function toTreeData(cay: NutCay[]): TreeNode[] {
  return cay.map((n) => ({
    key: n.key,
    title: (
      <span>
        {n.title} <Typography.Text type="secondary">({n.ma})</Typography.Text>
        {n.laPhapNhan && (
          <Tag color="blue" style={{ marginInlineStart: 6 }}>
            Pháp nhân
          </Tag>
        )}
        {!n.active && <Tag style={{ marginInlineStart: 6 }}>Ngừng</Tag>}
      </span>
    ),
    children: n.children.length ? toTreeData(n.children) : undefined,
  }));
}

// ===== Modal nhập Excel (dry-run xem trước → nhập thật) =====
function NhapExcelModal({ onDong, onXong }: { onDong: () => void; onXong: () => void }) {
  const { message } = App.useApp();
  const [file, setFile] = useState<File | null>(null);
  const [ketQua, setKetQua] = useState<KetQuaNhapToChuc | null>(null);
  const [dangChay, setDangChay] = useState(false);
  const inputRef = useRef<HTMLInputElement>(null);

  const chay = async (dryRun: boolean) => {
    if (!file) {
      message.warning('Chọn tệp Excel trước');
      return;
    }
    setDangChay(true);
    try {
      const kq = await nhapToChuc(file, dryRun);
      setKetQua(kq);
      if (!dryRun) {
        message.success(`Đã nhập ${kq.daGhi} đơn vị`);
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
      title="Nhập cơ cấu tổ chức từ Excel"
      open
      onCancel={onDong}
      footer={[
        <Button key="huy" onClick={onDong}>
          Đóng
        </Button>,
        <Button key="xem" loading={dangChay} onClick={() => void chay(true)} disabled={!file}>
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
      destroyOnHidden
    >
      <Space direction="vertical" style={{ width: '100%' }} size={12}>
        <Upload.Dragger
          accept=".xlsx"
          maxCount={1}
          beforeUpload={(f) => {
            setFile(f);
            setKetQua(null);
            return false; // không tự tải lên — ta gửi thủ công
          }}
          onRemove={() => {
            setFile(null);
            setKetQua(null);
          }}
        >
          <p className="ant-upload-drag-icon">
            <UploadOutlined />
          </p>
          <p>Kéo thả hoặc bấm chọn tệp .xlsx (theo mẫu).</p>
          <input ref={inputRef} type="file" hidden />
        </Upload.Dragger>

        {ketQua && (
          <Alert
            type={coLoi ? 'warning' : 'success'}
            showIcon
            message={
              ketQua.dryRun
                ? `Xem trước: ${ketQua.hopLe}/${ketQua.tongDong} dòng hợp lệ${coLoi ? `, ${ketQua.loi.length} lỗi` : ''}.`
                : `Đã nhập ${ketQua.daGhi} đơn vị.`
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

// MH Cơ cấu tổ chức (VI.14): cây đơn vị (ltree) — xem + CRUD TRỰC TIẾP trên UI (thêm đơn vị con,
// sửa, di chuyển/đổi cha, ngừng/khôi phục) + NHẬP/XUẤT Excel (mẫu, xuất, nhập có xem trước dry-run).
// Mọi thao tác GHI đi qua api.* (tự gắn CSRF). Máy chủ VẪN kiểm quyền + phạm vi + chống vòng (409).
import { useCallback, useEffect, useMemo, useRef, useState } from 'react';
import {
  Button,
  Space,
  Tag,
  Tree,
  Typography,
  Modal,
  Form,
  Input,
  InputNumber,
  Select,
  Switch,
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
  PlusOutlined,
  EditOutlined,
  SwapOutlined,
  StopOutlined,
  CheckCircleOutlined,
} from '@ant-design/icons';
import { EP } from '../../api/endpoints';
import { ApiError } from '../../api/client';
import {
  cayToChuc,
  nhapToChuc,
  taoDonViToChuc,
  suaDonViToChuc,
  diChuyenDonViToChuc,
  ngungDonViToChuc,
} from '../../api/admin';
import type { KetQuaNhapToChuc } from '../../api/adminTypes';
import { useAuth } from '../../auth/AuthContext';
import { dungCay, moiKey, type NutCay } from './cayToChuc';

/** Làm phẳng cây thành mảng nút (phục vụ Select chọn cha). */
function phang(cay: NutCay[], ra: NutCay[] = []): NutCay[] {
  for (const n of cay) {
    ra.push(n);
    phang(n.children, ra);
  }
  return ra;
}

type ChePhanDo = 'themGoc' | 'themCon' | 'sua';

export function ToChucPage() {
  const { co } = useAuth();
  const { message } = App.useApp();
  const [cay, setCay] = useState<NutCay[]>([]);
  const [khoaMo, setKhoaMo] = useState<number[]>([]);
  const [chonKey, setChonKey] = useState<number | null>(null);
  const [dangTai, setDangTai] = useState(false);
  const [loi, setLoi] = useState<string | null>(null);
  const [moNhap, setMoNhap] = useState(false);
  const [moBienTap, setMoBienTap] = useState<ChePhanDo | null>(null);
  const [moDiChuyen, setMoDiChuyen] = useState(false);

  const coTao = co(['PERM.VI.14.CREATE']);
  const coSua = co(['PERM.VI.14.UPDATE']);
  const coNgung = co(['PERM.VI.14.TOGGLE_ACTIVE']);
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

  const dsPhang = useMemo(() => phang(cay), [cay]);
  const nutChon = useMemo(
    () => dsPhang.find((n) => n.key === chonKey) ?? null,
    [dsPhang, chonKey],
  );

  const treeData = toTreeData(cay);

  const ngung = async (n: NutCay) => {
    try {
      await ngungDonViToChuc(n.key, !n.active);
      message.success(n.active ? 'Đã ngừng hoạt động đơn vị.' : 'Đã khôi phục hoạt động đơn vị.');
      void tai();
    } catch (e) {
      if (e instanceof ApiError && e.status === 409) {
        message.error(e.detail || 'Không thể ngừng: đơn vị còn ràng buộc (đơn vị con/gán).');
      } else {
        message.error(e instanceof ApiError ? e.detail : 'Thao tác thất bại.');
      }
    }
  };

  return (
    <div>
      <Typography.Title level={3}>Cơ cấu tổ chức</Typography.Title>
      <Typography.Paragraph type="secondary">
        Cấu hình tổ chức linh hoạt trực tiếp trên giao diện: thêm đơn vị con, sửa, di chuyển (đổi
        đơn vị cha), ngừng/khôi phục. Có thể nhập/xuất hàng loạt qua Excel.
      </Typography.Paragraph>
      <Space wrap style={{ marginBottom: 12 }}>
        <Button icon={<ReloadOutlined />} onClick={() => void tai()}>
          Tải lại
        </Button>
        {coTao && (
          <Button type="primary" icon={<PlusOutlined />} onClick={() => setMoBienTap('themGoc')}>
            Thêm đơn vị gốc
          </Button>
        )}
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
            <Button icon={<UploadOutlined />} onClick={() => setMoNhap(true)}>
              Nhập Excel
            </Button>
          </>
        )}
      </Space>

      {loi && <Alert type="error" showIcon message={loi} style={{ marginBottom: 12 }} />}

      {nutChon && (coTao || coSua || coNgung) && (
        <Alert
          type="info"
          style={{ marginBottom: 12 }}
          message={
            <Space wrap>
              <span>
                Đơn vị đang chọn: <strong>{nutChon.title}</strong> ({nutChon.ma})
              </span>
              {coTao && (
                <Button size="small" icon={<PlusOutlined />} onClick={() => setMoBienTap('themCon')}>
                  Thêm đơn vị con
                </Button>
              )}
              {coSua && (
                <Button size="small" icon={<EditOutlined />} onClick={() => setMoBienTap('sua')}>
                  Sửa
                </Button>
              )}
              {coSua && (
                <Button size="small" icon={<SwapOutlined />} onClick={() => setMoDiChuyen(true)}>
                  Di chuyển
                </Button>
              )}
              {coNgung &&
                (nutChon.active ? (
                  <Button size="small" danger icon={<StopOutlined />} onClick={() => void ngung(nutChon)}>
                    Ngừng
                  </Button>
                ) : (
                  <Button
                    size="small"
                    icon={<CheckCircleOutlined />}
                    onClick={() => void ngung(nutChon)}
                  >
                    Khôi phục
                  </Button>
                ))}
            </Space>
          }
        />
      )}

      <Spin spinning={dangTai}>
        {treeData.length === 0 && !dangTai ? (
          <Empty description="Chưa có đơn vị trong phạm vi của bạn" />
        ) : (
          <Tree
            showLine
            showIcon
            treeData={treeData as never}
            expandedKeys={khoaMo}
            selectedKeys={chonKey != null ? [chonKey] : []}
            onSelect={(k) => setChonKey(k.length ? (k[0] as number) : null)}
            onExpand={(k) => setKhoaMo(k as number[])}
            aria-label="Cây cơ cấu tổ chức"
            icon={<BankOutlined />}
          />
        )}
      </Spin>

      {moBienTap && (
        <BienTapModal
          che={moBienTap}
          nutChon={moBienTap === 'themCon' ? nutChon : null}
          nutSua={moBienTap === 'sua' ? nutChon : null}
          onDong={() => setMoBienTap(null)}
          onXong={() => {
            setMoBienTap(null);
            void tai();
          }}
        />
      )}

      {moDiChuyen && nutChon && (
        <DiChuyenModal
          nut={nutChon}
          dsPhang={dsPhang}
          onDong={() => setMoDiChuyen(false)}
          onXong={() => {
            setMoDiChuyen(false);
            void tai();
          }}
        />
      )}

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

// ===== Modal thêm/sửa đơn vị =====
interface BienTapVal {
  ma: string;
  ten: string;
  loaiCapId: number;
  laPhapNhan: boolean;
}

function BienTapModal({
  che,
  nutChon,
  nutSua,
  onDong,
  onXong,
}: {
  che: ChePhanDo;
  /** Cha của đơn vị con cần thêm (khi che === 'themCon'). */
  nutChon: NutCay | null;
  /** Đơn vị cần sửa (khi che === 'sua'). */
  nutSua: NutCay | null;
  onDong: () => void;
  onXong: () => void;
}) {
  const { message } = App.useApp();
  const [form] = Form.useForm<BienTapVal>();
  const [dangLuu, setDangLuu] = useState(false);
  const laSua = che === 'sua';

  const tieuDe =
    che === 'sua'
      ? `Sửa đơn vị: ${nutSua?.title ?? ''}`
      : che === 'themCon'
        ? `Thêm đơn vị con của: ${nutChon?.title ?? ''}`
        : 'Thêm đơn vị gốc';

  const luu = async () => {
    const v = await form.validateFields();
    setDangLuu(true);
    try {
      if (laSua && nutSua) {
        await suaDonViToChuc(nutSua.key, { ma: v.ma.trim(), ten: v.ten.trim(), loaiCapId: v.loaiCapId });
        message.success('Đã cập nhật đơn vị.');
      } else {
        await taoDonViToChuc({
          ma: v.ma.trim(),
          ten: v.ten.trim(),
          loaiCapId: v.loaiCapId,
          chaId: che === 'themCon' ? (nutChon?.key ?? null) : null,
          laPhapNhan: v.laPhapNhan,
        });
        message.success('Đã thêm đơn vị.');
      }
      onXong();
    } catch (e) {
      // 409: trùng mã trong phạm vi cha / vi phạm ràng buộc.
      message.error(e instanceof ApiError ? e.detail : 'Lưu đơn vị thất bại.');
    } finally {
      setDangLuu(false);
    }
  };

  return (
    <Modal
      title={tieuDe}
      open
      onCancel={onDong}
      onOk={() => void luu()}
      confirmLoading={dangLuu}
      okText="Lưu"
      cancelText="Huỷ"
      destroyOnHidden
      afterOpenChange={(o) => {
        if (o) {
          form.setFieldsValue(
            laSua && nutSua
              ? { ma: nutSua.ma, ten: nutSua.title, loaiCapId: nutSua.loaiCapId, laPhapNhan: nutSua.laPhapNhan }
              : { laPhapNhan: false },
          );
        }
      }}
    >
      <Form form={form} layout="vertical">
        <Form.Item label="Mã đơn vị" name="ma" rules={[{ required: true, message: 'Nhập mã' }, { max: 50 }]}>
          <Input aria-label="Mã đơn vị" />
        </Form.Item>
        <Form.Item label="Tên đơn vị" name="ten" rules={[{ required: true, message: 'Nhập tên' }, { max: 300 }]}>
          <Input aria-label="Tên đơn vị" />
        </Form.Item>
        <Form.Item
          label="Loại cấp (ID danh mục)"
          name="loaiCapId"
          rules={[{ required: true, message: 'Nhập loại cấp' }]}
          tooltip="Mã danh mục loại cấp tổ chức (vd Tổng công ty/Chi nhánh/Phòng ban)."
        >
          <InputNumber style={{ width: '100%' }} min={1} aria-label="Loại cấp" />
        </Form.Item>
        {!laSua && (
          <Form.Item label="Là pháp nhân" name="laPhapNhan" valuePropName="checked">
            <Switch aria-label="Là pháp nhân" />
          </Form.Item>
        )}
      </Form>
    </Modal>
  );
}

// ===== Modal di chuyển (đổi cha) =====
function DiChuyenModal({
  nut,
  dsPhang,
  onDong,
  onXong,
}: {
  nut: NutCay;
  dsPhang: NutCay[];
  onDong: () => void;
  onXong: () => void;
}) {
  const { message } = App.useApp();
  const [chaMoiId, setChaMoiId] = useState<number | null>(null);
  const [dangLuu, setDangLuu] = useState(false);

  // Loại trừ chính nó (máy chủ vẫn chống vòng với toàn nhánh con — 409).
  const tuyChon = dsPhang
    .filter((n) => n.key !== nut.key)
    .map((n) => ({ value: n.key, label: `${n.title} (${n.ma})` }));

  const luu = async () => {
    if (!chaMoiId) {
      message.warning('Chọn đơn vị cha mới.');
      return;
    }
    setDangLuu(true);
    try {
      await diChuyenDonViToChuc(nut.key, chaMoiId);
      message.success('Đã di chuyển đơn vị.');
      onXong();
    } catch (e) {
      if (e instanceof ApiError && e.status === 409) {
        message.error(e.detail || 'Không thể di chuyển: sẽ tạo vòng trong cây tổ chức.');
      } else {
        message.error(e instanceof ApiError ? e.detail : 'Di chuyển thất bại.');
      }
    } finally {
      setDangLuu(false);
    }
  };

  return (
    <Modal
      title={`Di chuyển: ${nut.title}`}
      open
      onCancel={onDong}
      onOk={() => void luu()}
      confirmLoading={dangLuu}
      okText="Di chuyển"
      cancelText="Huỷ"
      destroyOnHidden
    >
      <Alert
        type="info"
        showIcon
        style={{ marginBottom: 12 }}
        message="Chọn đơn vị cha mới. Máy chủ chặn nếu việc di chuyển tạo vòng trong cây."
      />
      <Select
        showSearch
        style={{ width: '100%' }}
        placeholder="Chọn đơn vị cha mới"
        optionFilterProp="label"
        value={chaMoiId ?? undefined}
        onChange={(v) => setChaMoiId(v as number)}
        options={tuyChon}
        aria-label="Đơn vị cha mới"
      />
    </Modal>
  );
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

// MH Chi tiết dự án (I.1/I.3/I.5): CÂY THƯ MỤC (ltree) điều hướng + tạo/sửa/xoá thư mục;
// danh sách BỘ HỒ SƠ (LuoiServer) lọc theo thư mục đang chọn (locCoDinh = thuMucId/duAnId).
import { useEffect, useRef, useState } from 'react';
import { useNavigate, useParams } from 'react-router-dom';
import {
  Alert,
  App,
  Button,
  Card,
  Col,
  Empty,
  Flex,
  Form,
  Input,
  Modal,
  Popconfirm,
  Row,
  Space,
  Spin,
  Tag,
  Tree,
  Typography,
} from '../../components/ui';
import {
  ArrowLeftOutlined,
  DeleteOutlined,
  FolderAddOutlined,
  PlusOutlined,
} from '@ant-design/icons';
import { LuoiServer, type CotLuoi, type LuoiServerRef } from '../../components/grid';
import type { LocCot } from '../../components/grid';
import { EP } from '../../api/endpoints';
import { ApiError } from '../../api/client';
import {
  cayThuMuc as apiCayThuMuc,
  taoBoHoSo,
  taoThuMuc,
  xemDuAn,
  xoaThuMuc,
} from '../../api/hoso';
import type { BoHoSoRow, DuAnRow } from '../../api/hosoTypes';
import { useAuth } from '../../auth/AuthContext';
import { dungCayThuMuc, moiIdThuMuc, type NutThuMuc } from './cayThuMuc';

const TRANG_THAI_BHS: Record<string, { label: string; color: string }> = {
  DRAFT: { label: 'Nháp', color: 'default' },
  IN_REVIEW: { label: 'Đang kiểm tra', color: 'blue' },
  RETURNED: { label: 'Trả lại', color: 'orange' },
  WAIT_ISSUE: { label: 'Chờ phát hành', color: 'gold' },
  ISSUED: { label: 'Đã phát hành', color: 'green' },
  REVOKED: { label: 'Thu hồi', color: 'red' },
};

interface TreeNode {
  key: number;
  title: React.ReactNode;
  children?: TreeNode[];
}

function toTreeData(cay: NutThuMuc[]): TreeNode[] {
  return cay.map((n) => ({
    key: n.id,
    title: n.ten,
    children: n.con.length ? toTreeData(n.con) : undefined,
  }));
}

export function DuAnChiTietPage() {
  const { id } = useParams();
  const duAnId = Number(id);
  const nav = useNavigate();
  const { co } = useAuth();
  const { message } = App.useApp();
  const luoiRef = useRef<LuoiServerRef>(null);

  const [duAn, setDuAn] = useState<DuAnRow | null>(null);
  const [cay, setCay] = useState<NutThuMuc[]>([]);
  const [moKey, setMoKey] = useState<number[]>([]);
  const [thuMucChon, setThuMucChon] = useState<number | null>(null);
  const [dangTai, setDangTai] = useState(true);
  const [loi, setLoi] = useState<string | null>(null);
  const [moThuMuc, setMoThuMuc] = useState(false);
  const [moBHS, setMoBHS] = useState(false);
  const [formTM] = Form.useForm<{ ten: string }>();
  const [formBHS] = Form.useForm<{ ma: string; ten: string; loaiHoSo: string; giaiDoan: string; boMon: string }>();

  const coTaoTM = co(['PERM.I.3.CREATE']);
  const coXoaTM = co(['PERM.I.3.DELETE']);
  const coTaoBHS = co(['PERM.I.5.CREATE']);
  const coXuatBHS = co(['PERM.I.5.EXPORT_EXCEL']);

  const taiCay = async () => {
    try {
      const rows = await apiCayThuMuc(duAnId);
      const c = dungCayThuMuc(rows ?? []);
      setCay(c);
      setMoKey(moiIdThuMuc(c));
    } catch {
      setCay([]);
    }
  };

  const tai = async () => {
    setDangTai(true);
    setLoi(null);
    try {
      const da = await xemDuAn(duAnId);
      setDuAn(da);
      await taiCay();
    } catch (e) {
      setLoi(e instanceof ApiError ? e.detail : 'Không tải được dự án.');
    } finally {
      setDangTai(false);
    }
  };

  useEffect(() => {
    if (!Number.isFinite(duAnId) || duAnId <= 0) {
      setLoi('Mã dự án không hợp lệ.');
      setDangTai(false);
      return;
    }
    void tai();
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [duAnId]);

  const luuThuMuc = async () => {
    const v = await formTM.validateFields();
    try {
      await taoThuMuc({ duAnId, chaId: thuMucChon ?? undefined, ten: v.ten });
      message.success('Đã tạo thư mục');
      setMoThuMuc(false);
      formTM.resetFields();
      void taiCay();
    } catch (e) {
      message.error(e instanceof ApiError ? e.detail : 'Tạo thư mục thất bại');
    }
  };

  const xoaTM = async (idTM: number) => {
    try {
      await xoaThuMuc(idTM);
      message.success('Đã xoá thư mục');
      if (thuMucChon === idTM) setThuMucChon(null);
      void taiCay();
    } catch (e) {
      message.error(e instanceof ApiError ? e.detail : 'Xoá thư mục thất bại');
    }
  };

  const luuBHS = async () => {
    if (!thuMucChon) {
      message.warning('Chọn thư mục để tạo bộ hồ sơ.');
      return;
    }
    const v = await formBHS.validateFields();
    try {
      await taoBoHoSo({ duAnId, thuMucId: thuMucChon, ...v });
      message.success('Đã tạo bộ hồ sơ');
      setMoBHS(false);
      formBHS.resetFields();
      luoiRef.current?.taiLai();
    } catch (e) {
      message.error(e instanceof ApiError ? e.detail : 'Tạo bộ hồ sơ thất bại');
    }
  };

  const locCoDinh: Record<string, LocCot> = thuMucChon
    ? { thuMucId: { loai: 'number', toanTu: 'eq', gia_tri: thuMucChon } }
    : { duAnId: { loai: 'number', toanTu: 'eq', gia_tri: duAnId } };

  const cotBHS: CotLuoi<BoHoSoRow>[] = [
    { field: 'ma', tieuDe: 'Mã bộ hồ sơ', loaiLoc: 'text', render: (r) => r.ma },
    { field: 'ten', tieuDe: 'Tên bộ hồ sơ', loaiLoc: 'text', render: (r) => r.ten },
    { field: 'loaiHoSo', tieuDe: 'Loại hồ sơ', loaiLoc: 'none' },
    { field: 'giaiDoan', tieuDe: 'Giai đoạn', loaiLoc: 'none' },
    { field: 'boMon', tieuDe: 'Bộ môn', loaiLoc: 'none' },
    {
      field: 'trangThai',
      tieuDe: 'Trạng thái',
      loaiLoc: 'none',
      render: (r) => {
        const m = TRANG_THAI_BHS[r.trangThai];
        return <Tag color={m?.color}>{m?.label ?? r.trangThai}</Tag>;
      },
    },
  ];

  if (dangTai) {
    return (
      <Flex justify="center" style={{ padding: 48 }}>
        <Spin size="large" aria-label="Đang tải dự án" />
      </Flex>
    );
  }
  if (loi) return <Alert type="error" showIcon message={loi} />;

  return (
    <div>
      <Flex align="center" gap={8} wrap style={{ marginBottom: 12 }}>
        <Button icon={<ArrowLeftOutlined />} onClick={() => nav('/ho-so/du-an')} aria-label="Quay lại">
          Danh sách
        </Button>
        <Typography.Title level={4} style={{ margin: 0 }}>
          {duAn?.ma} — {duAn?.ten}
        </Typography.Title>
      </Flex>

      <Row gutter={[16, 16]}>
        <Col xs={24} lg={8}>
          <Card
            size="small"
            title="Cây thư mục"
            extra={
              coTaoTM && (
                <Button
                  size="small"
                  icon={<FolderAddOutlined />}
                  onClick={() => {
                    formTM.resetFields();
                    setMoThuMuc(true);
                  }}
                >
                  Thư mục
                </Button>
              )
            }
          >
            {cay.length === 0 ? (
              <Empty description="Chưa có thư mục" />
            ) : (
              <Tree
                treeData={toTreeData(cay) as never}
                expandedKeys={moKey}
                selectedKeys={thuMucChon ? [thuMucChon] : []}
                onExpand={(k) => setMoKey(k as number[])}
                onSelect={(k) => setThuMucChon((k[0] as number) ?? null)}
                aria-label="Cây thư mục dự án"
              />
            )}
            {thuMucChon && coXoaTM && (
              <Popconfirm
                title="Xoá thư mục đang chọn?"
                onConfirm={() => void xoaTM(thuMucChon)}
                okText="Xoá"
                cancelText="Huỷ"
              >
                <Button danger size="small" icon={<DeleteOutlined />} style={{ marginTop: 8 }}>
                  Xoá thư mục
                </Button>
              </Popconfirm>
            )}
          </Card>
        </Col>
        <Col xs={24} lg={16}>
          <Card
            size="small"
            title={thuMucChon ? 'Bộ hồ sơ trong thư mục' : 'Bộ hồ sơ của dự án'}
          >
            <LuoiServer<BoHoSoRow>
              ref={luoiRef}
              tracuu={EP.bhsTraCuu}
              cot={cotBHS}
              xuat={EP.bhsXuat}
              coQuyenXuat={coXuatBHS}
              tenTepXuat="bo-ho-so.xlsx"
              locCoDinh={locCoDinh}
              lamMoiToken={thuMucChon}
              getRowId={(r) => String(r.id)}
              aria-label="Danh sách bộ hồ sơ"
              thaoTac={
                coTaoBHS ? (
                  <Button
                    type="primary"
                    icon={<PlusOutlined />}
                    disabled={!thuMucChon}
                    onClick={() => {
                      formBHS.resetFields();
                      setMoBHS(true);
                    }}
                  >
                    Thêm bộ hồ sơ
                  </Button>
                ) : undefined
              }
            />
          </Card>
        </Col>
      </Row>

      <Modal
        title="Thêm thư mục"
        open={moThuMuc}
        onCancel={() => setMoThuMuc(false)}
        onOk={() => void luuThuMuc()}
        okText="Lưu"
        cancelText="Huỷ"
        destroyOnHidden
      >
        <Typography.Paragraph type="secondary">
          {thuMucChon ? 'Tạo thư mục con của thư mục đang chọn.' : 'Tạo thư mục gốc của dự án.'}
        </Typography.Paragraph>
        <Form form={formTM} layout="vertical">
          <Form.Item label="Tên thư mục" name="ten" rules={[{ required: true, message: 'Nhập tên thư mục' }]}>
            <Input aria-label="Tên thư mục" />
          </Form.Item>
        </Form>
      </Modal>

      <Modal
        title="Thêm bộ hồ sơ"
        open={moBHS}
        onCancel={() => setMoBHS(false)}
        onOk={() => void luuBHS()}
        okText="Lưu"
        cancelText="Huỷ"
        destroyOnHidden
      >
        <Form form={formBHS} layout="vertical">
          <Form.Item label="Mã bộ hồ sơ" name="ma" rules={[{ required: true, message: 'Nhập mã' }]}>
            <Input aria-label="Mã bộ hồ sơ" />
          </Form.Item>
          <Form.Item label="Tên bộ hồ sơ" name="ten" rules={[{ required: true, message: 'Nhập tên' }]}>
            <Input aria-label="Tên bộ hồ sơ" />
          </Form.Item>
          <Space size={8} style={{ display: 'flex' }} wrap>
            <Form.Item label="Loại hồ sơ" name="loaiHoSo" rules={[{ required: true, message: 'Nhập loại' }]}>
              <Input aria-label="Loại hồ sơ" />
            </Form.Item>
            <Form.Item label="Giai đoạn" name="giaiDoan" rules={[{ required: true, message: 'Nhập giai đoạn' }]}>
              <Input aria-label="Giai đoạn" />
            </Form.Item>
            <Form.Item label="Bộ môn" name="boMon" rules={[{ required: true, message: 'Nhập bộ môn' }]}>
              <Input aria-label="Bộ môn" />
            </Form.Item>
          </Space>
        </Form>
      </Modal>
    </div>
  );
}

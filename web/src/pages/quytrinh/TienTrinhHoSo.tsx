// Thành phần theo dõi tiến trình (II.2): hiển thị các thể hiện (vòng trình) của một bộ hồ sơ —
// bước hiện tại, danh sách nhiệm vụ, ai đang xử lý và trạng thái. Dùng trong Modal ở màn bộ hồ sơ
// và màn nhiệm vụ. Chỉ đọc (GET /bo-ho-so/{id}/the-hien) — quyền + phạm vi kiểm THẬT ở máy chủ.
import { useCallback, useEffect, useState } from 'react';
import {
  Alert,
  Card,
  Empty,
  Modal,
  Space,
  Spin,
  Table,
  Tag,
  Typography,
} from '../../components/ui';
import { ApiError } from '../../api/client';
import { tienTrinhBo, type TheHienRow, type TheHienNhiemVu } from '../../api/quytrinh';

const TT_NV: Record<string, { label: string; color: string }> = {
  OPEN: { label: 'Đang xử lý', color: 'blue' },
  DONE: { label: 'Đã xử lý', color: 'green' },
  CANCELLED: { label: 'Đã huỷ', color: 'default' },
};

const TT_THE_HIEN: Record<string, { label: string; color: string }> = {
  RUNNING: { label: 'Đang chạy', color: 'blue' },
  PASSED: { label: 'Hoàn tất', color: 'green' },
  RETURNED: { label: 'Bị trả lại', color: 'orange' },
  CANCELLED: { label: 'Đã huỷ', color: 'default' },
};

/** Khối tiến trình (dùng nhúng hoặc trong Modal). */
export function TienTrinhHoSo({ boHoSoId }: { boHoSoId: number }) {
  const [rows, setRows] = useState<TheHienRow[]>([]);
  const [dangTai, setDangTai] = useState(false);
  const [loi, setLoi] = useState<string | null>(null);

  const tai = useCallback(async () => {
    setDangTai(true);
    setLoi(null);
    try {
      const kq = await tienTrinhBo(boHoSoId);
      setRows(kq?.rows ?? []);
    } catch (e) {
      setLoi(e instanceof ApiError ? e.detail : 'Không tải được tiến trình.');
    } finally {
      setDangTai(false);
    }
  }, [boHoSoId]);

  useEffect(() => {
    void tai();
  }, [tai]);

  return (
    <Spin spinning={dangTai}>
      {loi && <Alert type="error" showIcon message={loi} style={{ marginBottom: 12 }} />}
      {rows.length === 0 && !dangTai ? (
        <Empty description="Bộ hồ sơ chưa được trình vào quy trình." />
      ) : (
        <Space direction="vertical" size={12} style={{ width: '100%' }}>
          {rows.map((th) => {
            const m = TT_THE_HIEN[th.trangThai];
            return (
              <Card
                key={th.id}
                size="small"
                title={
                  <Space wrap>
                    <span>Vòng {th.vong}</span>
                    <Tag color={m?.color}>{m?.label ?? th.trangThai}</Tag>
                    {th.mucDich && <Typography.Text type="secondary">{th.mucDich}</Typography.Text>}
                  </Space>
                }
              >
                <Table<TheHienNhiemVu>
                  rowKey="id"
                  size="small"
                  pagination={false}
                  dataSource={th.nhiemVu}
                  locale={{ emptyText: 'Chưa sinh nhiệm vụ.' }}
                  columns={[
                    { title: 'Bước', dataIndex: 'buocThuTu', width: 70 },
                    { title: 'Tên bước', dataIndex: 'tenBuoc' },
                    {
                      title: 'Người xử lý',
                      dataIndex: 'nguoiXuLyId',
                      width: 120,
                      render: (v: number) => `#${v}`,
                    },
                    {
                      title: 'Trạng thái',
                      dataIndex: 'trangThai',
                      width: 130,
                      render: (v: string) => {
                        const t = TT_NV[v];
                        return <Tag color={t?.color}>{t?.label ?? v}</Tag>;
                      },
                    },
                    {
                      title: 'Kết luận',
                      dataIndex: 'ketLuan',
                      width: 110,
                      render: (v: string | null) => v ?? '—',
                    },
                  ]}
                />
              </Card>
            );
          })}
        </Space>
      )}
    </Spin>
  );
}

/** Modal bọc TienTrinhHoSo — tiện gọi từ lưới/nút. */
export function TienTrinhModal({
  boHoSoId,
  nhan,
  onDong,
}: {
  boHoSoId: number | null;
  nhan?: string;
  onDong: () => void;
}) {
  return (
    <Modal
      title={`Tiến trình xử lý${nhan ? ` — ${nhan}` : ''}`}
      open={boHoSoId != null}
      onCancel={onDong}
      footer={null}
      width={720}
      destroyOnHidden
    >
      {boHoSoId != null && <TienTrinhHoSo boHoSoId={boHoSoId} />}
    </Modal>
  );
}

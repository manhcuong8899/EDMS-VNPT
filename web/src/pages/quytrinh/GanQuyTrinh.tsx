// Gán quy trình (IV.3): chọn một định nghĩa quy trình ĐANG HIỆU LỰC (ACTIVE) để gán cho dự án
// hoặc bộ hồ sơ. Dùng chung cho màn dự án và bộ hồ sơ. Ghi qua api.* (CSRF) — máy chủ kiểm quyền
// (PERM.IV.3.UPDATE) + phạm vi FOLDER (với bộ hồ sơ) THẬT.
import { useCallback, useEffect, useState } from 'react';
import { Alert, App, Modal, Select, Spin, Typography } from '../../components/ui';
import { ApiError } from '../../api/client';
import {
  traCuuDinhNghia,
  ganQuyTrinhBo,
  ganQuyTrinhDuAn,
  type DinhNghiaRow,
} from '../../api/quytrinh';

export function GanQuyTrinhModal({
  doiTuong,
  id,
  ten,
  onDong,
  onXong,
}: {
  doiTuong: 'bo' | 'duAn';
  id: number | null;
  ten?: string;
  onDong: () => void;
  onXong?: () => void;
}) {
  const { message } = App.useApp();
  const [ds, setDs] = useState<DinhNghiaRow[]>([]);
  const [dangTai, setDangTai] = useState(false);
  const [loi, setLoi] = useState<string | null>(null);
  const [chon, setChon] = useState<number | null>(null);
  const [dangLuu, setDangLuu] = useState(false);

  const tai = useCallback(async () => {
    setDangTai(true);
    setLoi(null);
    try {
      const kq = await traCuuDinhNghia({
        trang: 1,
        kichThuoc: 200,
        locModel: { trangThai: { loai: 'set', toanTu: 'in', gia_tri: ['ACTIVE'] } },
      });
      setDs(kq?.rows ?? []);
    } catch (e) {
      setLoi(e instanceof ApiError ? e.detail : 'Không tải được danh sách quy trình.');
    } finally {
      setDangTai(false);
    }
  }, []);

  useEffect(() => {
    if (id != null) {
      setChon(null);
      void tai();
    }
  }, [id, tai]);

  const luu = async () => {
    if (id == null) return;
    if (!chon) {
      message.warning('Chọn một quy trình đang hiệu lực.');
      return;
    }
    setDangLuu(true);
    try {
      if (doiTuong === 'bo') await ganQuyTrinhBo(id, chon);
      else await ganQuyTrinhDuAn(id, chon);
      message.success('Đã gán quy trình.');
      onXong?.();
      onDong();
    } catch (e) {
      message.error(e instanceof ApiError ? e.detail : 'Gán quy trình thất bại.');
    } finally {
      setDangLuu(false);
    }
  };

  return (
    <Modal
      title={`Gán quy trình${ten ? ` — ${ten}` : ''}`}
      open={id != null}
      onCancel={onDong}
      onOk={() => void luu()}
      confirmLoading={dangLuu}
      okText="Gán quy trình"
      cancelText="Huỷ"
      destroyOnHidden
    >
      <Typography.Paragraph type="secondary">
        {doiTuong === 'bo'
          ? 'Chọn quy trình áp cho bộ hồ sơ này. Khi trình, máy chủ ghim phiên bản đang hiệu lực.'
          : 'Chọn quy trình mặc định cho dự án. Bộ hồ sơ mới trong dự án sẽ kế thừa.'}
      </Typography.Paragraph>
      {loi && <Alert type="error" showIcon message={loi} style={{ marginBottom: 12 }} />}
      <Spin spinning={dangTai}>
        <Select
          showSearch
          style={{ width: '100%' }}
          placeholder="Chọn quy trình (ACTIVE)"
          optionFilterProp="label"
          value={chon ?? undefined}
          onChange={(v) => setChon(v as number)}
          options={ds.map((d) => ({ value: d.id, label: `${d.ma} — ${d.ten} (v${d.phienBan})` }))}
          notFoundContent={dangTai ? 'Đang tải…' : 'Chưa có quy trình đang hiệu lực'}
          aria-label="Chọn quy trình"
        />
      </Spin>
    </Modal>
  );
}

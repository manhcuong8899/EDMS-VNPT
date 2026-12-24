// MH Trung tâm thông báo (X.1.07): danh sách thông báo của người đang đăng nhập + đánh dấu đã
// đọc (từng cái / tất cả) + cập nhật tức thời qua SSE (event `thong-bao`); nếu luồng SSE lỗi thì
// tải lại theo chu kỳ (fallback). Mọi thao tác GHI gắn CSRF. Dữ liệu cá nhân — không cache.
import { useCallback, useEffect, useState } from 'react';
import {
  Button,
  Typography,
  List,
  Tag,
  Space,
  Segmented,
  Empty,
  Spin,
  Badge,
  App,
} from '../../components/ui';
import { CheckOutlined, ReloadOutlined } from '@ant-design/icons';
import { useNavigate } from 'react-router-dom';
import { ApiError } from '../../api/client';
import {
  danhSachThongBao,
  danhDauDoc,
  danhDauDocHet,
  moLuongThongBao,
  type ThongBaoRow,
} from '../../api/thongbao';

const CHU_KY_TAI_LAI = 60_000; // fallback khi SSE không khả dụng

export function ThongBaoPage() {
  const { message } = App.useApp();
  const nav = useNavigate();
  const [loc, setLoc] = useState<'tat-ca' | 'chua-doc'>('tat-ca');
  const [rows, setRows] = useState<ThongBaoRow[]>([]);
  const [dangTai, setDangTai] = useState(false);
  const [dungSSE, setDungSSE] = useState(false);

  const tai = useCallback(async () => {
    setDangTai(true);
    try {
      const kq = await danhSachThongBao(loc === 'chua-doc');
      setRows(kq?.rows ?? []);
    } catch (e) {
      message.error(e instanceof ApiError ? e.detail : 'Không tải được thông báo.');
    } finally {
      setDangTai(false);
    }
  }, [loc, message]);

  useEffect(() => {
    void tai();
  }, [tai]);

  // SSE tức thời; nếu lỗi → bật cờ để dùng tải lại theo chu kỳ.
  useEffect(() => {
    const dong = moLuongThongBao({
      onThongBao: () => void tai(),
      onLoi: () => setDungSSE(true),
    });
    return dong;
  }, [tai]);

  // Fallback: chỉ chạy chu kỳ khi SSE không hoạt động.
  useEffect(() => {
    if (!dungSSE) return;
    const t = setInterval(() => void tai(), CHU_KY_TAI_LAI);
    return () => clearInterval(t);
  }, [dungSSE, tai]);

  const docMot = async (r: ThongBaoRow) => {
    if (!r.daDoc) {
      try {
        await danhDauDoc(r.id);
        setRows((ds) => ds.map((x) => (x.id === r.id ? { ...x, daDoc: true } : x)));
      } catch {
        // bỏ qua lỗi đánh dấu — không chặn điều hướng
      }
    }
    if (r.lienKet) nav(r.lienKet);
  };

  const docHet = async () => {
    try {
      const kq = await danhDauDocHet();
      message.success(`Đã đánh dấu ${kq?.soDaDoc ?? 0} thông báo là đã đọc.`);
      void tai();
    } catch (e) {
      message.error(e instanceof ApiError ? e.detail : 'Thao tác thất bại.');
    }
  };

  const soChuaDoc = rows.filter((r) => !r.daDoc).length;

  return (
    <div>
      <Space align="center" style={{ justifyContent: 'space-between', width: '100%', marginBottom: 12 }}>
        <Typography.Title level={3} style={{ margin: 0 }}>
          Thông báo {soChuaDoc > 0 && <Badge count={soChuaDoc} />}
        </Typography.Title>
        <Space>
          <Button icon={<ReloadOutlined />} onClick={() => void tai()} aria-label="Tải lại">
            Tải lại
          </Button>
          <Button icon={<CheckOutlined />} onClick={() => void docHet()}>
            Đánh dấu tất cả đã đọc
          </Button>
        </Space>
      </Space>

      <Segmented
        value={loc}
        onChange={(v) => setLoc(v as 'tat-ca' | 'chua-doc')}
        options={[
          { value: 'tat-ca', label: 'Tất cả' },
          { value: 'chua-doc', label: 'Chưa đọc' },
        ]}
        style={{ marginBottom: 12 }}
      />

      <Spin spinning={dangTai}>
        {rows.length === 0 && !dangTai ? (
          <Empty description="Không có thông báo" />
        ) : (
          <List<ThongBaoRow>
            dataSource={rows}
            rowKey={(r) => String(r.id)}
            renderItem={(r) => (
              <List.Item
                onClick={() => void docMot(r)}
                style={{ cursor: 'pointer', minHeight: 44, background: r.daDoc ? undefined : '#f0f7ff' }}
                actions={
                  r.daDoc
                    ? [<Tag key="d">Đã đọc</Tag>]
                    : [
                        <Button
                          key="m"
                          type="link"
                          size="small"
                          onClick={(e) => {
                            e.stopPropagation();
                            void docMot(r);
                          }}
                        >
                          Đánh dấu đã đọc
                        </Button>,
                      ]
                }
              >
                <List.Item.Meta
                  title={
                    <Space>
                      {!r.daDoc && <Badge status="processing" />}
                      <Typography.Text strong={!r.daDoc}>{r.tieuDe}</Typography.Text>
                    </Space>
                  }
                  description={r.noiDung ?? undefined}
                />
              </List.Item>
            )}
          />
        )}
      </Spin>
    </div>
  );
}

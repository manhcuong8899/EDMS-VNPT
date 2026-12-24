import { useNavigate } from 'react-router-dom';
import { Result, Button } from '../components/ui';
import { vi } from '../i18n';

export function NotFoundPage() {
  const nav = useNavigate();
  return (
    <Result
      status="404"
      title="404"
      subTitle={vi.khongTimThayTrang}
      extra={
        <Button type="primary" onClick={() => nav('/')}>
          {vi.vePTrangChu}
        </Button>
      }
    />
  );
}

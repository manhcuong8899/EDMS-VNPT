package application

import (
	"bytes"
	"context"
	"io"
	"strings"
	"testing"

	"edms/src/modules/tep/internal/domain"
	"edms/src/platform/danhtinh"
	"edms/src/shared/errs"
)

// --- Fakes trong bộ nhớ ---

type khoGia struct{ data map[string][]byte }

func newKhoGia() *khoGia { return &khoGia{data: map[string][]byte{}} }
func (k *khoGia) Ghi(_ context.Context, key string, r io.Reader) (int64, error) {
	if err := domain.KiemKhoaAnToan(key); err != nil {
		return 0, err
	}
	b, _ := io.ReadAll(r)
	k.data[key] = b
	return int64(len(b)), nil
}
func (k *khoGia) Doc(_ context.Context, key string) (io.ReadCloser, error) {
	return io.NopCloser(bytes.NewReader(k.data[key])), nil
}
func (k *khoGia) Xoa(_ context.Context, key string) error { delete(k.data, key); return nil }

type phanGia struct{ parts map[string][][]byte }

func newPhanGia() *phanGia { return &phanGia{parts: map[string][][]byte{}} }
func (p *phanGia) GhiPhan(_ context.Context, id string, so int, r io.Reader) (int64, error) {
	b, _ := io.ReadAll(r)
	for len(p.parts[id]) <= so {
		p.parts[id] = append(p.parts[id], nil)
	}
	p.parts[id][so] = b
	return int64(len(b)), nil
}
func (p *phanGia) GhepVaDoc(_ context.Context, id string) (io.ReadCloser, error) {
	var buf bytes.Buffer
	for _, b := range p.parts[id] {
		buf.Write(b)
	}
	return io.NopCloser(bytes.NewReader(buf.Bytes())), nil
}
func (p *phanGia) DonPhan(_ context.Context, id string) error { delete(p.parts, id); return nil }

type tepRepoGia struct {
	seq  int64
	data map[int64]domain.Tep
}

func newTepRepoGia() *tepRepoGia { return &tepRepoGia{data: map[int64]domain.Tep{}} }
func (r *tepRepoGia) Luu(_ context.Context, t domain.Tep) (int64, error) {
	r.seq++
	t.ID = r.seq
	r.data[r.seq] = t
	return r.seq, nil
}
func (r *tepRepoGia) Lay(_ context.Context, id int64) (*domain.Tep, error) {
	t, ok := r.data[id]
	if !ok {
		return nil, nil
	}
	return &t, nil
}
func (r *tepRepoGia) CapNhatTrangThaiQuet(_ context.Context, id int64, tt string) error { return nil }

type phienRepoGia struct{ data map[string]*domain.Phien }

func newPhienRepoGia() *phienRepoGia { return &phienRepoGia{data: map[string]*domain.Phien{}} }
func (r *phienRepoGia) MoPhien(_ context.Context, p domain.Phien) error {
	cp := p
	r.data[p.ID] = &cp
	return nil
}
func (r *phienRepoGia) LayPhien(_ context.Context, id string) (*domain.Phien, error) {
	return r.data[id], nil
}
func (r *phienRepoGia) GanTepHoanTat(_ context.Context, id string, tepID int64) error {
	if p := r.data[id]; p != nil {
		p.TepHoanTatID = &tepID
	}
	return nil
}
func (r *phienRepoGia) Xoa(_ context.Context, id string) error { delete(r.data, id); return nil }

type danhMucGia struct{ ds []domain.DinhDang }

func (d danhMucGia) NapWhitelist(_ context.Context) ([]domain.DinhDang, error) { return d.ds, nil }

type thamSoGia struct{ batBuoc bool }

func (t thamSoGia) LayBool(_ context.Context, _ string, _ bool) bool { return t.batBuoc }

func whitelistMau() []domain.DinhDang {
	return []domain.DinhDang{
		{Ma: "PDF", Duoi: []string{"pdf"}, Magic: [][]byte{{0x25, 0x50, 0x44, 0x46}}, Mime: "application/pdf"},
		{Ma: "PNG", Duoi: []string{"png"}, Magic: [][]byte{{0x89, 0x50, 0x4E, 0x47}}, Mime: "image/png"},
	}
}

func gwMau(batBuoc bool) (*Gateway, *khoGia) {
	kho := newKhoGia()
	phan := newPhanGia()
	gw := NewGateway(kho, phan, newTepRepoGia(), newPhienRepoGia(),
		danhMucGia{ds: whitelistMau()}, nil, thamSoGia{batBuoc: batBuoc})
	return gw, kho
}

func ctxU() context.Context {
	return danhtinh.Gan(context.Background(), &danhtinh.DanhTinh{NguoiDungID: 1, TenDangNhap: "u"})
}

func TestGateway_HoanTat_PDF_SinhKhoaKhongTuTenClient(t *testing.T) {
	gw, kho := gwMau(true)
	ctx := ctxU()
	// Tên client độc hại (path traversal) — khoá kho phải KHÔNG chứa thành phần này.
	p, err := gw.BatDauPhien(ctx, "../../etc/passwd.pdf", 100, 1<<20)
	if err != nil {
		t.Fatal(err)
	}
	if err := gw.NhanPhan(ctx, p.ID, 0, strings.NewReader("%PDF-1.7 noi dung")); err != nil {
		t.Fatal(err)
	}
	kq, err := gw.HoanTat(ctx, p.ID, "")
	if err != nil {
		t.Fatalf("hoàn tất PDF phải thành công, nhận %v", err)
	}
	if kq.LoaiTep != "PDF" {
		t.Fatalf("magic bytes phải nhận PDF, nhận %q", kq.LoaiTep)
	}
	// Khoá kho sinh từ uuid phiên, không chứa "passwd"/"..".
	var key string
	for k := range kho.data {
		key = k
	}
	if strings.Contains(key, "passwd") || strings.Contains(key, "..") || strings.HasPrefix(key, "/") {
		t.Fatalf("khoá kho KHÔNG được chứa tên tệp client/traversal: %q", key)
	}
	if !strings.Contains(key, p.ID) {
		t.Fatalf("khoá kho phải chứa uuid phiên máy chủ: %q", key)
	}
}

func TestGateway_HoanTat_TuChoiLoaiNgoaiWhitelist(t *testing.T) {
	gw, _ := gwMau(true)
	ctx := ctxU()
	p, _ := gw.BatDauPhien(ctx, "x.bin", 50, 1<<20)
	gw.NhanPhan(ctx, p.ID, 0, bytes.NewReader([]byte{0x00, 0x01, 0x02, 0x03}))
	_, err := gw.HoanTat(ctx, p.ID, "")
	var lm *errs.LoiMien
	if err == nil || !asLoiMien(err, &lm) || lm.HTTP != 415 {
		t.Fatalf("loại ngoài whitelist phải 415, nhận %v", err)
	}
}

func asLoiMien(err error, target **errs.LoiMien) bool {
	lm, ok := err.(*errs.LoiMien)
	if ok {
		*target = lm
	}
	return ok
}

// Package infrastructure hiện thực các cổng của File Storage Gateway bằng pgx + hệ tệp cục bộ
// (mặc định/test) hoặc SeaweedFS filer (prod). ĐỌC CỘT THEO VỊ TRÍ (ADR-002), tham số hoá.
package infrastructure

import (
	"context"
	"io"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"

	"edms/src/modules/tep/internal/domain"
)

// KhoCucBo là hiện thực KhoDoiTuong + KhoPhan bằng HỆ TỆP CỤC BỘ. Dùng làm mặc định khi chưa
// cấu hình SeaweedFS và cho kiểm thử. Mọi khoá được KIỂM AN TOÀN (chống path traversal) và
// ghép vào gocLuu bằng filepath.Join; từ chối khoá thoát ra ngoài gocLuu.
type KhoCucBo struct {
	gocLuu  string // thư mục gốc lưu đối tượng hoàn tất
	gocPhan string // thư mục gốc lưu phần tạm
}

// NewKhoCucBo tạo kho cục bộ dưới baseDir.
func NewKhoCucBo(baseDir string) (*KhoCucBo, error) {
	goc := filepath.Join(baseDir, "objects")
	phan := filepath.Join(baseDir, "parts")
	for _, d := range []string{goc, phan} {
		if err := os.MkdirAll(d, 0o750); err != nil {
			return nil, err
		}
	}
	return &KhoCucBo{gocLuu: goc, gocPhan: phan}, nil
}

// duongDanAnToan phân giải key dưới root, từ chối thoát ra ngoài (phòng thủ sâu path traversal).
func duongDanAnToan(root, key string) (string, error) {
	if err := domain.KiemKhoaAnToan(key); err != nil {
		return "", err
	}
	full := filepath.Join(root, filepath.FromSlash(key))
	rel, err := filepath.Rel(root, full)
	if err != nil || rel == ".." || strings.HasPrefix(rel, ".."+string(os.PathSeparator)) {
		return "", domain.ErrKhoaTraversal
	}
	return full, nil
}

func (k *KhoCucBo) Ghi(_ context.Context, key string, r io.Reader) (int64, error) {
	full, err := duongDanAnToan(k.gocLuu, key)
	if err != nil {
		return 0, err
	}
	if err := os.MkdirAll(filepath.Dir(full), 0o750); err != nil {
		return 0, err
	}
	f, err := os.OpenFile(full, os.O_CREATE|os.O_TRUNC|os.O_WRONLY, 0o640)
	if err != nil {
		return 0, err
	}
	defer f.Close()
	return io.Copy(f, r)
}

func (k *KhoCucBo) Doc(_ context.Context, key string) (io.ReadCloser, error) {
	full, err := duongDanAnToan(k.gocLuu, key)
	if err != nil {
		return nil, err
	}
	return os.Open(full) //nolint:gosec — full đã qua duongDanAnToan (chống traversal)
}

func (k *KhoCucBo) Xoa(_ context.Context, key string) error {
	full, err := duongDanAnToan(k.gocLuu, key)
	if err != nil {
		return err
	}
	err = os.Remove(full)
	if os.IsNotExist(err) {
		return nil
	}
	return err
}

// --- KhoPhan ---

func (k *KhoCucBo) thuMucPhien(phienID string) (string, error) {
	// phienID là uuid máy chủ; kiểm an toàn như một phân đoạn khoá.
	if err := domain.KiemKhoaAnToan(phienID); err != nil {
		return "", err
	}
	return filepath.Join(k.gocPhan, phienID), nil
}

func (k *KhoCucBo) GhiPhan(_ context.Context, phienID string, so int, r io.Reader) (int64, error) {
	dir, err := k.thuMucPhien(phienID)
	if err != nil {
		return 0, err
	}
	if err := os.MkdirAll(dir, 0o750); err != nil {
		return 0, err
	}
	f, err := os.OpenFile(filepath.Join(dir, partTen(so)), os.O_CREATE|os.O_TRUNC|os.O_WRONLY, 0o640)
	if err != nil {
		return 0, err
	}
	defer f.Close()
	return io.Copy(f, r)
}

func (k *KhoCucBo) GhepVaDoc(_ context.Context, phienID string) (io.ReadCloser, error) {
	dir, err := k.thuMucPhien(phienID)
	if err != nil {
		return nil, err
	}
	ents, err := os.ReadDir(dir)
	if err != nil {
		return nil, err
	}
	sos := make([]int, 0, len(ents))
	for _, e := range ents {
		if e.IsDir() {
			continue
		}
		n, err := strconv.Atoi(strings.TrimPrefix(e.Name(), "part-"))
		if err == nil {
			sos = append(sos, n)
		}
	}
	sort.Ints(sos)
	readers := make([]io.Reader, 0, len(sos))
	files := make([]*os.File, 0, len(sos))
	for _, s := range sos {
		f, err := os.Open(filepath.Join(dir, partTen(s)))
		if err != nil {
			for _, of := range files {
				of.Close()
			}
			return nil, err
		}
		readers = append(readers, f)
		files = append(files, f)
	}
	return &nhieuDoc{r: io.MultiReader(readers...), files: files}, nil
}

func (k *KhoCucBo) DonPhan(_ context.Context, phienID string) error {
	dir, err := k.thuMucPhien(phienID)
	if err != nil {
		return err
	}
	return os.RemoveAll(dir)
}

func partTen(so int) string { return "part-" + strconv.Itoa(so) }

// nhieuDoc đóng gói MultiReader + các tệp phần để Close đóng hết.
type nhieuDoc struct {
	r     io.Reader
	files []*os.File
}

func (m *nhieuDoc) Read(p []byte) (int, error) { return m.r.Read(p) }
func (m *nhieuDoc) Close() error {
	for _, f := range m.files {
		f.Close()
	}
	return nil
}

package application

import (
	"bytes"
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io"
	"time"

	"edms/src/modules/tep/internal/domain"
	"edms/src/platform/danhtinh"
	"edms/src/shared/errs"
)

// Gateway là use case File Storage Gateway.
type Gateway struct {
	kho       KhoDoiTuong
	phan      KhoPhan
	tepRepo   TepRepository
	phienRepo PhienRepository
	danhMuc   DanhMucDinhDang
	quet      BoQuet
	thamSo    ThamSoDoc
	now       func() time.Time
	sinhID    func() string
}

// NewGateway lắp ráp use case (constructor injection).
func NewGateway(kho KhoDoiTuong, phan KhoPhan, tepRepo TepRepository, phienRepo PhienRepository,
	danhMuc DanhMucDinhDang, quet BoQuet, thamSo ThamSoDoc) *Gateway {
	if quet == nil {
		quet = QuetKhongCau{}
	}
	return &Gateway{
		kho: kho, phan: phan, tepRepo: tepRepo, phienRepo: phienRepo,
		danhMuc: danhMuc, quet: quet, thamSo: thamSo,
		now:    time.Now,
		sinhID: sinhUUIDv4,
	}
}

// sinhUUIDv4 sinh một UUID phiên bản 4 từ nguồn ngẫu nhiên mật mã (cho phien_tai_len.id).
func sinhUUIDv4() string {
	var b [16]byte
	_, _ = rand.Read(b[:])
	b[6] = (b[6] & 0x0f) | 0x40
	b[8] = (b[8] & 0x3f) | 0x80
	return fmt.Sprintf("%x-%x-%x-%x-%x", b[0:4], b[4:6], b[6:8], b[8:10], b[10:16])
}

// bytesReader trả io.Reader đọc từ một lát byte (dùng nối lại head đã đọc để nhận magic).
func bytesReader(b []byte) io.Reader { return bytes.NewReader(b) }

// BatDauPhien mở một phiên tải lên theo phần (REQ-21). dungLuong ≤ 2 GB.
func (g *Gateway) BatDauPhien(ctx context.Context, tenTep string, dungLuong int64, kichThuocPhan int) (domain.Phien, error) {
	dt, ok := danhtinh.Tu(ctx)
	if !ok {
		return domain.Phien{}, errs.ChuaXacThuc("Chưa xác thực")
	}
	if dungLuong <= 0 || dungLuong > domain.DungLuongToiDa {
		return domain.Phien{}, errs.DuLieuSai("Dung lượng tệp vượt giới hạn 2 GB hoặc không hợp lệ")
	}
	if kichThuocPhan <= 0 {
		kichThuocPhan = 8 << 20
	}
	p := domain.Phien{
		ID:            g.sinhID(),
		NguoiDungID:   dt.NguoiDungID,
		TenTep:        domain.LamSachTenTep(tenTep),
		DungLuong:     dungLuong,
		KichThuocPhan: kichThuocPhan,
		CreatedAt:     g.now(),
	}
	if err := g.phienRepo.MoPhien(ctx, p); err != nil {
		return domain.Phien{}, err
	}
	return p, nil
}

// NhanPhan nhận một phần của tệp vào kho phần tạm.
func (g *Gateway) NhanPhan(ctx context.Context, phienID string, so int, r io.Reader) error {
	dt, ok := danhtinh.Tu(ctx)
	if !ok {
		return errs.ChuaXacThuc("Chưa xác thực")
	}
	p, err := g.phienRepo.LayPhien(ctx, phienID)
	if err != nil {
		return err
	}
	if p == nil {
		return errs.KhongTimThay("Không tìm thấy phiên tải lên")
	}
	// IDOR: chỉ chủ phiên được gửi phần.
	if p.NguoiDungID != dt.NguoiDungID {
		return errs.PDPDeny("Không phải chủ phiên tải lên")
	}
	if so < 0 {
		return errs.DuLieuSai("Số phần không hợp lệ")
	}
	_, err = g.phan.GhiPhan(ctx, phienID, so, r)
	return err
}

// KetQuaHoanTat là kết quả hoàn tất tải lên.
type KetQuaHoanTat struct {
	TepID         int64
	SHA256        string
	LoaiTep       string
	TrangThaiQuet string
}

// HoanTat hợp nhất các phần, KIỂM LOẠI TỆP BẰNG MAGIC BYTES đối chiếu danh sách trắng
// (KHÔNG tin content_type client — F-S2-06), tính SHA-256, xếp việc quét mã độc, rồi ghi
// kho + siêu dữ liệu. Loại ngoài danh sách trắng → 415 và KHÔNG ghi kho.
func (g *Gateway) HoanTat(ctx context.Context, phienID, contentTypeHint string) (KetQuaHoanTat, error) {
	dt, ok := danhtinh.Tu(ctx)
	if !ok {
		return KetQuaHoanTat{}, errs.ChuaXacThuc("Chưa xác thực")
	}
	p, err := g.phienRepo.LayPhien(ctx, phienID)
	if err != nil {
		return KetQuaHoanTat{}, err
	}
	if p == nil {
		return KetQuaHoanTat{}, errs.KhongTimThay("Không tìm thấy phiên tải lên")
	}
	if p.NguoiDungID != dt.NguoiDungID {
		return KetQuaHoanTat{}, errs.PDPDeny("Không phải chủ phiên tải lên")
	}
	if p.TepHoanTatID != nil {
		return KetQuaHoanTat{}, errs.DuLieuSai("Phiên đã hoàn tất")
	}

	// Đọc luồng hợp nhất MỘT LẦN để vừa lấy magic bytes vừa tính SHA-256 vừa đẩy vào kho —
	// KHÔNG nạp toàn bộ tệp vào RAM.
	rc, err := g.phan.GhepVaDoc(ctx, phienID)
	if err != nil {
		return KetQuaHoanTat{}, err
	}
	defer rc.Close()

	// Đọc đủ byte đầu để nhận magic (512B), sau đó nối lại phần đã đọc với phần còn lại.
	head := make([]byte, 512)
	n, _ := io.ReadFull(rc, head)
	head = head[:n]

	whitelist, err := g.danhMuc.NapWhitelist(ctx)
	if err != nil {
		return KetQuaHoanTat{}, err
	}
	batBuoc := true
	if g.thamSo != nil {
		batBuoc = g.thamSo.LayBool(ctx, "tep.bat_buoc_kiem_dinh_dang", true)
	}
	duoiHint := domain.DuoiTuTen(p.TenTep)
	kq, nhan := domain.NhanDangLoai(head, duoiHint, whitelist)
	if batBuoc && !nhan {
		g.phan.DonPhan(ctx, phienID) //nolint — dọn phần, lỗi dọn không che lỗi chính
		return KetQuaHoanTat{}, errs.Moi("LOAI_TEP_KHONG_HOP_LE", 415,
			"Loại tệp không nằm trong danh sách trắng (kiểm bằng magic bytes)")
	}
	loaiTep := kq.Ma
	contentType := kq.Mime
	if loaiTep == "" {
		// Không bắt buộc kiểm và không nhận dạng được → ghi nhận loại rỗng, giữ hint đã làm sạch.
		contentType = "application/octet-stream"
	}

	// Sinh khoá đối tượng TỪ uuid phiên (máy chủ), KHÔNG từ tên client (chống path traversal).
	duoi := duoiHint
	if duoi == "" {
		duoi = domainDuoiTheoLoai(loaiTep)
	}
	key, err := domain.SinhKhoaDoiTuong(p.ID, duoi, g.now())
	if err != nil {
		return KetQuaHoanTat{}, err
	}

	// Ghi kho: nối head + phần còn lại; tính SHA-256 song song bằng TeeReader.
	hsh := sha256.New()
	full := io.MultiReader(bytesReader(head), rc)
	tee := io.TeeReader(full, hsh)
	soByte, err := g.kho.Ghi(ctx, key, tee)
	if err != nil {
		return KetQuaHoanTat{}, err
	}
	sha := hex.EncodeToString(hsh.Sum(nil))

	// Quét mã độc (ClamAV nếu có; mặc định CHUA_QUET). Nếu phát hiện nhiễm → xoá kho + chặn.
	trangThaiQuet := domain.QuetChua
	if g.quet != nil {
		rc2, err := g.kho.Doc(ctx, key)
		if err == nil {
			tt, qerr := g.quet.Quet(ctx, rc2)
			rc2.Close()
			if qerr == nil {
				trangThaiQuet = tt
			} else {
				trangThaiQuet = domain.QuetLoi
			}
		}
		if trangThaiQuet == domain.QuetNhiem {
			g.kho.Xoa(ctx, key) //nolint
			g.phan.DonPhan(ctx, phienID)
			return KetQuaHoanTat{}, errs.Moi("TEP_NHIEM_MA_DOC", 422, "Tệp bị phát hiện chứa mã độc")
		}
	}

	tep := domain.Tep{
		StorageKey:    key,
		TenTep:        p.TenTep,
		Duoi:          duoi,
		ContentType:   contentType,
		DungLuong:     soByte,
		SHA256:        sha,
		TrangThaiQuet: trangThaiQuet,
		CreatedBy:     dt.NguoiDungID,
	}
	id, err := g.tepRepo.Luu(ctx, tep)
	if err != nil {
		return KetQuaHoanTat{}, err
	}
	if err := g.phienRepo.GanTepHoanTat(ctx, phienID, id); err != nil {
		return KetQuaHoanTat{}, err
	}
	g.phan.DonPhan(ctx, phienID) //nolint — dọn phần tạm sau khi đã ghi kho

	return KetQuaHoanTat{TepID: id, SHA256: sha, LoaiTep: loaiTep, TrangThaiQuet: trangThaiQuet}, nil
}

// LayMeta trả siêu dữ liệu tệp.
func (g *Gateway) LayMeta(ctx context.Context, tepID int64) (*domain.Tep, error) {
	t, err := g.tepRepo.Lay(ctx, tepID)
	if err != nil {
		return nil, err
	}
	if t == nil {
		return nil, errs.KhongTimThay("Không tìm thấy tệp")
	}
	return t, nil
}

// MoLuong mở luồng đọc nội dung tệp theo id (dùng cho tải xuống — stream, không nạp hết RAM).
// KHÔNG kiểm quyền ở đây; caller (module hồ sơ) PHẢI gọi PDP.Authorize theo phạm vi tài liệu TRƯỚC.
func (g *Gateway) MoLuong(ctx context.Context, tepID int64) (*domain.Tep, io.ReadCloser, error) {
	t, err := g.LayMeta(ctx, tepID)
	if err != nil {
		return nil, nil, err
	}
	if err := domain.KiemKhoaAnToan(t.StorageKey); err != nil {
		return nil, nil, err
	}
	rc, err := g.kho.Doc(ctx, t.StorageKey)
	if err != nil {
		return nil, nil, err
	}
	return t, rc, nil
}

// domainDuoiTheoLoai gợi ý đuôi mặc định theo mã định dạng (khi tên client không có đuôi).
func domainDuoiTheoLoai(ma string) string {
	switch ma {
	case "PDF":
		return "pdf"
	case "PNG":
		return "png"
	case "JPG":
		return "jpg"
	case "OOXML":
		return "docx"
	case "ZIP":
		return "zip"
	case "DWG":
		return "dwg"
	case "RVT":
		return "rvt"
	}
	return ""
}

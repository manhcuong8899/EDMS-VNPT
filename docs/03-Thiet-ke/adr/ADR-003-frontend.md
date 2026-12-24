# ADR-003: Lựa chọn Frontend và thư viện UI

- **Thành phần:** Frontend
- **Trạng thái:** Đề xuất – chờ Kiến trúc sư, ATTT phê duyệt
- **Quyết định:** React 19.3 + TypeScript + Vite; Ant Design 6.7; **AG Grid Community 37.0 (MIT) làm DataGrid cho mọi lưới dữ liệu**; pdf.js cho trình xem 2D; thư viện 3D chốt ở đợt 3
- **Thư viện UI:** Ant Design 6 (MIT) là thư viện chính; **AG Grid Community 37.0 (MIT)** cho lưới tra cứu/lọc; Apache ECharts (Apache 2.0) cho biểu đồ; **không dùng thư viện thương mại** (số giấy phép phải mua = 0)
- **Giao diện tham khảo:** khách hàng chỉ định https://khdn-vinaphone.vn làm mẫu phong cách; chi tiết chốt ở S1/S2 khi có ảnh chụp từ khách hàng (xem mục "Phong cách giao diện tham khảo")
- **Ngày / Người quyết định:** Dự thảo 24/12/2026 / chưa có, chờ Ban KHDN chỉ định người ký

## Bối cảnh

HS-01 đã chọn React 18.3 và trình xem bản vẽ, mô hình, bình luận ngay trên trình duyệt. SRS và danh sách màn hình (BA-03) chưa có.
Tiếng Việt và tiếng Anh; dùng trên máy tính và điện thoại; tối thiểu WCAG 2.1 AA.

## Phân tích nhu cầu giao diện

**Ước tính** từ 394 dòng của HS-02, vì SRS chưa có. Đơn vị là dòng chức năng, chưa phải số màn hình; đếm lại sau G1.

| Loại thành phần | Số lượng ước tính | Ví dụ | Yêu cầu đặc thù |
|---|---|---|---|
| Lưới dữ liệu tra cứu, báo cáo | Khoảng 75 dòng (tập con có lưới, trong tổng 76 nhóm HS-02) | I.6.01, II.2.01, III.4.01, VII.4.01 | **DataGrid lọc/tra cứu ngay trên lưới** (yêu cầu mới của khách hàng); lọc, sắp xếp, phân trang ở máy chủ; xuất trên 100.000 dòng chạy nền |
| Nhập, xuất tệp | 35 dòng, đa số là Excel | I.6.08, VI.14.05 | Xử lý ở máy chủ |
| Cây | 3 | I.3.01, VI.10.02, VI.14.01 | Kéo thả, tải dần |
| Ma trận quyền, người phụ trách | 3 | I.4.01, IV.3.02, VII.3.02 | Cố định hàng, cột |
| PivotGrid | 0 | Không có yêu cầu | Không cần thư viện thương mại |
| Dashboard, báo cáo có thể có biểu đồ | 11 | V.2.01, V.3.02, VII.10.03 | Biểu đồ cơ bản |
| Biểu mẫu phức tạp | Khoảng 7 | I.1.03, IV.2.01, VI.10.01, VI.13.02, IX.3.01 | Nhiều bước, xem thử |
| Trình xem và đánh dấu | 4 kiểu xem; 5 nhóm định dạng bình luận | I.7.03, I.7.04, I.8.01, I.8.04, II.6 | Lớp phủ toạ độ, cập nhật trong 5 giây |
| Luồng dùng nhiều trên điện thoại | 5 | Tra cứu, xem, bình luận kèm ảnh, Việc của tôi, xác nhận đã nhận | HS-01 mục 1.4.2 |

Trình xem và bình luận là phần khó nhất, và phải tự xây với mọi phương án (xem F-15 đã sửa ở mục Hệ quả).

**Yêu cầu mới của khách hàng về lưới:** "phần dữ liệu phải dùng DataGrid hỗ trợ tra cứu lọc luôn trong lưới dữ liệu". Vì vậy mỗi tổ hợp phải có một DataGrid mạnh với lọc/tra cứu ngay trên từng cột, đẩy lọc/sắp xếp xuống máy chủ.

## Phương án

### Phương án 1: React 19 + Ant Design 6 + AG Grid Community 37 + ECharts

- Khớp HS-01 và kỹ năng React của Văn phòng điện tử. Có sẵn bảng, cây, biểu mẫu, ngôn ngữ vi-VN.
- **AG Grid Community (MIT)** cho DataGrid: lọc ngay dưới tiêu đề cột (floating filter), Infinite Row Model đẩy lọc/sắp xếp xuống máy chủ, tra cứu bỏ dấu tiếng Việt — **đã kiểm chứng vòng 2** (xem mục DataGrid).
- Gói khá nặng, thiên về máy tính; phải tải theo tuyến và tự làm bố cục điện thoại.

### Phương án 2: Vue 3 + PrimeVue (DataTable) + ECharts

- Là tổ hợp mặc định của đơn vị cho web quản trị; PrimeVue DataTable có lọc cột, bảng có chế độ xếp chồng trên điện thoại.
- Khác HS-01, không dùng lại kinh nghiệm React.

### Phương án 3: Angular + PrimeNG (Table) + ECharts

- Cấu trúc chặt, hợp với nhiều nhóm lớn; PrimeNG Table có lọc cột.
- Chi phí học và chuyển đổi cao nhất so với quy mô này.

## Đánh giá

Thang điểm 1–5, trọng số chuẩn. Điểm là đánh giá của người soạn, chờ người xem xét kiểm tra.

| Tiêu chí (trọng số) | PA1 | PA2 | PA3 | Căn cứ chính |
|---|---|---|---|---|
| 1. Đáp ứng yêu cầu chức năng/NFR (20%) | 5 | 4 | 4 | Cả ba đều có DataGrid lọc cột; PA1 có AG Grid đã kiểm chứng lọc/tra cứu máy chủ + hệ React khớp trình xem, đánh dấu tự xây |
| 2. Hiệu năng & khả năng mở rộng (15%) | 4 | 4 | 4 | Đều tách mã theo tuyến được |
| 3. Bảo mật & tuân thủ (15%) | 4 | 4 | 4 | Đều phải để phân quyền ở máy chủ |
| 4. Giấy phép & pháp lý (10%) | 5 | 5 | 5 | Đều có tổ hợp MIT/Apache |
| 5. Độ trưởng thành & cộng đồng (10%) | 5 | 4 | 4 | Mức phổ biến |
| 6. Năng lực đội ngũ (10%) | 4 | 3 | 2 | React đang dùng ở Văn phòng điện tử; chưa khảo sát đội |
| 7. Chi phí sở hữu (TCO) (10%) | 4 | 4 | 3 | PA1 dùng lại kỹ năng React của Văn phòng điện tử (HS-01 vẫn phải sửa React 18.3 → 19); PA3 chi phí học cao nhất |
| 8. Vận hành on-premise & hỗ trợ (5%) | 4 | 4 | 4 | Đều là tệp tĩnh |
| 9. Tích hợp hệ sinh thái/danh mục chuẩn (5%) | 5 | 5 | 4 | Đều có trong danh mục |
| **Tổng điểm** | **4,45** | **4,05** | **3,80** | Tổng (điểm × trọng số) |

**Kết luận:** chọn PA1.

### Tiêu chí kỹ thuật bắt buộc (khắc phục F-07 doc)

Theo quy tắc 3 của chuẩn, chấm riêng các tiêu chí kỹ thuật bắt buộc cho cả ba tổ hợp:

| Tiêu chí kỹ thuật | PA1 (React 19.3 + AntD 6.7 + AG Grid 37) | PA2 (Vue 3 + PrimeVue) | PA3 (Angular + PrimeNG) | Nguồn |
|---|---|---|---|---|
| WCAG 2.1 AA | AntD công bố hỗ trợ; AG Grid có mẫu ARIA; từng thành phần phải kiểm lại | PrimeVue có hỗ trợ ARIA | PrimeNG có hỗ trợ ARIA | Trang a11y của từng thư viện, kiểm lại ở S2 |
| Tuỳ biến giao diện (theme) | AntD design token (CSS-in-JS/ `cssVar`); AG Grid Theming API | PrimeVue theme (preset/CSS var) | PrimeNG theme | Doc theme từng thư viện |
| TypeScript | Hỗ trợ đầy đủ | Đầy đủ | Đầy đủ (gốc TS) | – |
| Kích thước gói ban đầu | **đo: 507 KB gzip** app đầy đủ (1.6 MB chưa nén) — vượt ngân sách 200 KB JS ban đầu nên **phải tách mã theo tuyến**; trình xem 2D tải riêng | ước tính tương đương | Angular thường lớn hơn | `KQ-thu-nghiem-bo-sung` mục 5 |
| Chu kỳ hỗ trợ | React 19 mới; AntD 6, AG Grid 37 cộng đồng lớn | PrimeVue hoạt động tích cực | Angular LTS rõ ràng | endoflife (kiểm lại) |
| vi-VN | AntD có gói vi_VN; AG Grid cho phép bản dịch tuỳ biến | PrimeVue có vi | PrimeNG có vi | Gói locale từng thư viện |

Phiên bản chốt để truy vết: **React 19.3, Ant Design 6.7, AG Grid Community 37.0, Vite**. Kích thước gói đo được 507 KB gzip; đặt ngân sách tách mã ở DEV-01.

## DataGrid lọc/tra cứu trong lưới — kiểm chứng (yêu cầu mới của khách hàng)

**Chọn AG Grid Community 37.0 (giấy phép MIT, miễn phí).** Đã kiểm chứng vòng 2 (`../thu-nghiem/KQ-thu-nghiem-bo-sung.md` mục 5, ảnh `ma-nguon/poc-luoi/luoi.png`, 0 lỗi/cảnh báo console) với 100.000 hồ sơ:
- **Lọc/tra cứu ngay trên từng cột** (floating filter): văn bản, số, ngày.
- **Lọc chọn nhiều giá trị** tự dựng bằng Ant Design (thay cho Set Filter vốn thuộc bản Enterprise) — **không tốn bản quyền**.
- **Đẩy lọc + sắp xếp xuống máy chủ** (Infinite Row Model, tải khối 100 dòng): `filterModel` + `sortModel` gửi xuống; 100.000 → 20.000 → 5.000 → sắp xếp. API lọc phía máy chủ là **hợp đồng bắt buộc trong SD-04**.
- **Tra cứu bỏ dấu tiếng Việt:** gõ "ban ve ket cau" lọc đúng "Bản vẽ kết cấu" (máy chủ dùng cột sinh `unaccent` + chỉ mục — phối hợp ADR-007).
- **Giấy phép:** mọi tính năng khách hàng yêu cầu nằm trong bản MIT; **không cần mua bản quyền lưới**. Bản Enterprise chỉ cần cho pivot/gộp nhóm/xuất Excel từ lưới — **ngoài phạm vi đợt 1**.

## Phong cách giao diện tham khảo

Khách hàng chỉ định **https://khdn-vinaphone.vn** làm mẫu phong cách giao diện. Tại thời điểm soạn, môi trường **chưa mở được trang** (máy chủ trả 502), nên **không bịa nội dung/bố cục**. Phong cách (màu chủ đạo, kiểu thẻ, bố cục trang) sẽ bám theo trang mẫu này; chi tiết chốt ở **S1/S2 khi có ảnh chụp từ khách hàng**. Việc này ghi cả trong danh sách sửa thuyết minh (TOM-TAT §4).

## Khả năng thích ứng di động

| Tổ hợp | Lưới trên điện thoại | Biểu mẫu | PWA |
|---|---|---|---|
| PA1 | Thay bằng CardList tự viết | Một cột, chia bước | vite-plugin-pwa |
| PA2 | CardList hoặc chế độ xếp chồng | Một cột | vite-plugin-pwa |
| PA3 | CardList | Một cột | @angular/pwa |

Không thêm antd-mobile để tránh hai hệ thống thiết kế. BottomNav, BottomSheet, CardList, ActionBar, Wizard viết trong lớp `ui/`.

## Giấy phép

- React, Ant Design 6, **AG Grid Community 37**, vite-plugin-pwa: MIT. ECharts, pdf.js: Apache 2.0. Được phân phối cho khách hàng nếu giữ thông báo bản quyền.
- Số giấy phép phải mua: **0** (bản MIT của AG Grid đủ cho mọi yêu cầu lọc/tra cứu đợt 1; chỉ bản Enterprise mới có phí, không dùng). Không cần xác nhận Mua sắm; Pháp chế rà danh sách trong SBOM.
- Không dùng thư viện 3D có giấy phép AGPL nếu chưa có ý kiến Pháp chế.

## Hệ quả

- **Mã giao diện luôn tải về trình duyệt nên khách hàng luôn xem được bản rút gọn.** Biện pháp:
  - rút gọn mã, không phát hành source map, bỏ chú thích và `console`;
  - đặt quy tắc nghiệp vụ, tính quyền, điều kiện phê duyệt ở máy chủ; giao diện chỉ hiển thị hành động mà máy chủ trả về;
  - kiểm tra tự động gói phát hành không có tệp `.map`, khoá, địa chỉ nội bộ.
- Bọc Ant Design sau `ui/`. Trang gọi API qua lớp service hoặc hook; dependency-cruiser kiểm tra.
- Bình luận lưu toạ độ theo trang, độc lập mức phóng. Trình xem 2D tải riêng để giữ ngân sách 200 KB JavaScript ban đầu.
- **F-15 đã sửa:** câu "PA1 nhiều thư viện ghép sẵn với trình xem/đánh dấu" là **không chính xác** — trình xem và đánh dấu **phải tự xây với mọi phương án**; điểm tiêu chí 1 của PA1 cao nhờ hệ React khớp HS-01 và DataGrid đã kiểm chứng, không phải nhờ thư viện trình xem có sẵn. Câu "PA1 không phải đổi thuyết minh" cũng sai: HS-01 vẫn phải sửa **React 18.3 → 19**.
- **CSP và an toàn pdf.js (khắc phục F-09 bảo mật):** đặt **CSP không cho script nội tuyến**; **tắt chạy script trong PDF** của đối tác, luôn vá pdf.js; tệp tải lên phục vụ dạng **đính kèm** hoặc từ **tên miền riêng**; bản nháp trên thiết bị **có hạn và xoá khi phiên hết** (phối hợp ADR-013). Chi tiết header CSP để SD-01.
- Uiux-designer chưa tham vấn; cần làm trước khi phê duyệt, kèm ảnh chụp trang mẫu khdn-vinaphone.vn từ khách hàng.

## Nguồn và điểm cần kiểm tra lại

- HS-02 (đếm bằng mẫu từ khoá trên tên chức năng, có thể lệch); HS-01 mục 1.4.2, 1.4.3, 1.4.7.
- `../thu-nghiem/KQ-thu-nghiem-bo-sung.md` mục 5 (AG Grid, kích thước gói).
- Tệp LICENSE trên GitHub của ant-design, **ag-grid-community**, vite-plugin-pwa, pdf.js, echarts, đọc ngày 24/12/2026.
- https://khdn-vinaphone.vn (giao diện tham khảo của khách hàng): ngày 24/12/2026 **chưa mở được** (máy chủ trả 502); chốt chi tiết khi có ảnh chụp.
- Mức đạt WCAG của từng thành phần AntD 6/AG Grid 37: cần kiểm tra lại ở S2.

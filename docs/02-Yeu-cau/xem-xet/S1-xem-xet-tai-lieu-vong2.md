# Báo cáo xem xét S1 – Bộ tài liệu phân tích nghiệp vụ EDMS (đợt 1) – VÒNG 2

- Phạm vi: `docs/02-Yeu-cau/` — BA-01-BRD.md, BA-02-SRS.md, BA-03-User-Flow-Man-hinh.md, BA-04-Ma-tran-phan-quyen.md (+ BA-04-quyen.csv), traceability.md.
- Chuẩn đối chiếu: ISO/IEC/IEEE 29148:2018; Quyết định 671/QĐ-BTTTT; ISO/IEC 25010; ISO 19650. Đối chiếu HS-01/02, PM-01, YC-bo-sung-khach-hang (mục 7), ADR-001/003/004/005/013/014.
- Người xem xét: doc-reviewer · Thời điểm: 2026-12-24
- Phương pháp: đọc toàn văn 5 tài liệu; đối chiếu chéo BA-01↔BA-02↔BA-03↔BA-04↔traceability↔YC↔ADR; kiểm chứng từng phát hiện vòng 1; rà soát riêng phần mô hình tổ chức mới bổ sung. (Công cụ `./sdlc check-doc`/`trace` không chạy được: dự án tại thư mục staging `edms-dot1/` chưa `sdlc init`; dùng rà soát thủ công toàn văn thay thế.)

## Kết quả theo danh mục xem xét
| # | Hạng mục | Kết luận | Ghi chú |
|---|---|---|---|
| 1 | Khép phát hiện vòng 1 (1 Major + các Minor nêu tên) | Đạt | MJ-01 và MN-01/02/03/05 đều đã khép đúng |
| 2 | Nhất quán BA-01↔BA-02↔BA-04↔BA-03↔traceability (mô hình tổ chức) | Đạt | Thực thể, SCOPE.ORG, UC, PERM, màn hình, REQ khớp nhau |
| 3 | VI.14 có UC + PERM + màn hình | Đạt | UC-VI-07 (chi tiết) + `PERM.VI.14.*` (7 mã) + MH-30 |
| 4 | SCOPE.ORG nhất quán (kế thừa nhánh + union) | Đạt | BA-04 §1.3/§1.3.1 ↔ BA-02 SCOPE/UC-ORG-01/REQ-60/61 ↔ BR-17/19 |
| 5 | Kiểm tra quyền ở máy chủ cho dữ liệu theo tổ chức | Đạt | BA-04 §1.4 điểm 3 + UC-ORG-01 luồng chính + UC-SEC-01 |
| 6 | Phủ 50/50 nhóm chức năng đợt 1 | Đạt | BA-04 §6 = 50; BA-02 48 UC phủ 50/50; trace 275 dòng |
| 7 | Số UC/REQ khớp giữa các mục | Đạt | 48 UC (25 L + 23 T), 64 REQ + 15 NFR — khớp tự kiểm |
| 8 | Phân quyền chi tiết tới chức năng và dữ liệu (yêu cầu KH) | Đạt | Hai lớp AND; registry; VI.14 §4.2 nêu rõ Lớp 1 thao tác + Lớp 2 nhánh |
| 9 | Quy trình động trên nền tổ chức (ADR-014 tự xây Go) | Đạt | BR-20/REQ-62/UC-ORG-01 A1–A3; trace IV.3.02, X.1.05 |
| 10 | Truy vết hai chiều REQ↔HS-02 | Đạt một phần | REQ xuyên suốt (10/11/12/27/61) chỉ trace theo ghi chú chung, không theo từng dòng |
| 11 | Câu hỏi mở được ghi nhận | Đạt | CH-S1-03/S2-06/Q-UI-04 đánh dấu đã chốt; CH-S1-07/08/09 mở hợp lý |

## Trạng thái phát hiện VÒNG 1
| Mã V1 | Mức | Nội dung | Kiểm chứng vòng 2 | Trạng thái |
|---|---|---|---|---|
| MJ-01 | Major | Hoán vị nhóm VI.13/VI.16; MH-32 phải là VI.13; VI.16 thiếu màn hình | BA-03 MH-32 = Mẫu dấu phát hành (VI.13); VI.16 nằm trong nhóm của MH-28; VI.x↔MH rà lại đủ (VI.1-9,15,16,17,19→MH-28; VI.10→MH-29; VI.14→MH-30; VI.11-12→MH-31; VI.13→MH-32). Nhất quán với UC-VI-06↔VI.13, UC-VI-09↔VI.16 và trace | Đã khép |
| MN-01 | Minor | Định lượng REQ-36 | REQ-36 nay: "≤5 giây ở tải 100 phiên đồng thời, qua SSE, không tải lại trang"; AC UC-II-06 nêu p95 | Đã khép |
| MN-02 | Minor | Gỡ nhắc VI.18 ở MH-28 | MH-28 bỏ VI.18 khỏi danh sách nhóm; chỉ còn ghi chú "VI.18 thuộc đợt 2, chưa đưa vào MH-28" | Đã khép |
| MN-03 | Minor | Đánh dấu đợt cho dòng AD/3D trong traceability | Đã gắn "· Đợt 2/Đợt 3" cho VIII.1.01, VII.1.04 (đợt 2) và I.7.04, I.8.04-.06, II.4.02, II.6.03, II.6.15 (đợt 3); có khối ghi chú đầu tệp | Đã khép |
| MN-05 | Minor | Bổ sung AC-07/AC-10 | BA-02 §7 (dưới bảng) mô tả rõ quyền của AC-07 (III.3 + VIII) và AC-10 (II.2 + VIEW + VIII) | Đã khép |

> Các Minor vòng 1 còn lại không được nêu tên trong nhiệm vụ không thuộc phạm vi kiểm chứng đợt này; 4 Minor được nêu tên đều đã khép.

## Phát hiện mới (VÒNG 2)
| Mã | Mức | Vị trí | Mô tả | Khuyến nghị | Trạng thái |
|---|---|---|---|---|---|
| F-01 | Minor | BA-02 §3 UC-GRID-01, luồng thay thế A1 (dòng ~282) | Dẫn chiếu sai mã NFR: export > 100.000 dòng chạy nền ghi "(REQ-N09)" nhưng REQ-N09 là TLS/mã hoá; yêu cầu chạy nền đúng là REQ-N06 | Sửa "(REQ-N09)" → "(REQ-N06)" | Mở (chấp nhận để lại) |
| F-02 | Minor | traceability.md (cột SRS) + ghi chú dòng 5 | REQ xuyên suốt máy chủ (REQ-10/11/12/27 và REQ-61 mới của mô hình tổ chức) không truy vết theo từng dòng HS-02; chỉ áp theo ghi chú chung "mọi đường ra dữ liệu áp UC-SEC-01/UC-ORG-01". Cùng cách xử lý đã chấp nhận ở vòng 1 | Cân nhắc gắn REQ-61/REQ-10..12/REQ-27 vào dòng X.1.01 (kiểm soát truy cập) và các dòng DOWNLOAD để truy vết hai chiều rõ hơn ở S2 | Mở (chấp nhận để lại) |
| F-03 | Minor | BA-03 §7 (hàng "Danh mục dùng chung", dòng ~319) | Liệt kê "MH-28…MH-32, MH-30" — MH-30 đã nằm trong dải MH-28…MH-32 (trùng lặp hình thức, không sai nội dung) | Bỏ "MH-30" thừa cho gọn | Mở (chấp nhận để lại) |

## Rà soát mô hình tổ chức (phần mới) — kết luận nhất quán
- Thực thể `OrgUnitType`/`OrgUnit` (materialized path)/`OrgPosition`/`UserOrgMembership`: khai báo nhất quán ở BA-04 §1.6 (mô hình dữ liệu khái niệm) và mô tả nghiệp vụ ở BA-01 §4.5(a–e); từ điển thuật ngữ BA-02 §1.4.
- SCOPE.ORG: BA-04 §1.3 (bảng phạm vi) + §1.3.1 (kế thừa theo đường dẫn tiền tố, union khi ở nhiều nút, cờ `includeDescendants`, không mô hình "deny" đợt 1, kiểm ở máy chủ) ↔ BA-02 REQ-60/61 + UC-ORG-01 ↔ BR-17/19. Đồng nhất.
- VI.14: UC-VI-07 (nâng lên mức chi tiết L, có luồng chính/thay thế/ngoại lệ/Given-When-Then) + 7 mã `PERM.VI.14.*` + MH-30 (cây đa cấp + chức danh + membership, di động chỉ xem) + trace VI.14.01–.05. MH-36 cho gán phạm vi theo nút tổ chức có kế thừa.
- Quy trình động: BR-20 + REQ-62 + UC-ORG-01 (A1 vị trí trong nút, A2 quan hệ với người trình, A3 đơn vị gắn dự án) + ADR-014 (tự xây trên Go, đã chốt 24/12/2026) + trace IV.3.02 & X.1.05 → UC-ORG-01/REQ-62. Nhất quán, có xử lý ngoại lệ không phân giải được người (E1 → người dự phòng/điều phối).
- Kiểm quyền máy chủ cho dữ liệu theo tổ chức: BA-04 §1.4 điểm 3 nêu rõ máy chủ dựng tập nhánh tổ chức hiệu lực (union) rồi áp vào lưới/tìm kiếm/tải tệp; không nhận phạm vi từ client. Khớp UC-SEC-01/UC-ORG-01 và BR-06/07/19.
- Nguồn yêu cầu: YC-bo-sung-khach-hang §7 xác nhận yêu cầu bắt buộc; CH-S1-03/CH-S2-06/Q-UI-04 đánh dấu "đã chốt: bật đợt 1"; các điểm chưa chắc (số cấp tối đa/đa cha, đa pháp nhân, dự án↔nút tổ chức) ghi nhận hợp lệ ở CH-S1-07/08/09, CH-S2-07/08/09 — không tự suy diễn.
- Phủ nhóm chức năng đợt 1 vẫn 50/50 (BA-04 §6: I 9, II 6, III 4, IV 3, VI 18, VII 6, VIII 2, IX 1, X 1); việc bổ sung mô hình tổ chức neo vào nhóm VI.14 sẵn có, không thay đổi tổng số nhóm.
- Số lượng khớp: 48 UC (3 xuyên suốt SEC/GRID/ORG + 45 phân hệ; 25 mức L, 23 mức T), 64 REQ chức năng (REQ-01..64) + 15 NFR (REQ-N01..N15), 273 `PERM.*` + 2 đặc biệt — các con số tự kiểm khớp giữa BA-02, BA-04 và traceability.

## Kết luận
ĐẠT (PASS). Phát hiện Major duy nhất của vòng 1 (MJ-01) đã khép đúng; 4 Minor được nêu tên (MN-01/02/03/05) đã khép. Phần mô hình tổ chức bổ sung nhất quán xuyên suốt 5 tài liệu, đáp ứng yêu cầu YC §7 (cây đa cấp cấu hình được, phân quyền theo nút có kế thừa, quy trình động phân giải theo tổ chức, kiểm ở máy chủ) và các lưu ý của khách hàng (phân quyền tới chi tiết chức năng và dữ liệu; nền tổ chức linh hoạt cho doanh nghiệp lớn; kế thừa cho phân hệ văn bản sau này). Còn 3 Minor mở (F-01 dẫn chiếu REQ-N09→N06; F-02 truy vết hai chiều REQ xuyên suốt; F-03 trùng MH-30 ở BA-03 §7) — đều không ảnh hưởng tính đúng/đủ của yêu cầu, chấp nhận để lại và xử lý khi vào S2.

```sdlc-review
target: S1
result: PASS
critical_open: 0
major_open: 0
minor_open: 3
reviewer: doc-reviewer
```

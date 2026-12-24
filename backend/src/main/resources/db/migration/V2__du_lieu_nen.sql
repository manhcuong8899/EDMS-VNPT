insert into app_role values ('SYS_ADMIN','Quản trị hệ thống'),('BIZ_ADMIN','Quản trị nghiệp vụ'),('LEADER','Lãnh đạo'),('USER','Người dùng');
insert into role_permission values
 ('SYS_ADMIN','USER_MANAGE'),('SYS_ADMIN','SETTING_MANAGE'),('SYS_ADMIN','AUDIT_VIEW'),('SYS_ADMIN','CONVERSION_MANAGE'),
 ('BIZ_ADMIN','CATALOG_MANAGE'),('BIZ_ADMIN','PROCESS_MANAGE'),('BIZ_ADMIN','PROJECT_CREATE'),
 ('LEADER','PROJECT_VIEW_ALL');
insert into setting(key,value,description,group_name,value_type) values
 ('session.idleMinutes','15','Số phút không thao tác thì tự đăng xuất','Đăng nhập','INT'),
 ('login.maxFailures','5','Số lần nhập sai mật khẩu thì khoá tài khoản','Đăng nhập','INT'),
 ('otp.validMinutes','5','Số phút hiệu lực của mã OTP','Đăng nhập','INT'),
 ('upload.maxMegabytes','2048','Dung lượng tối đa của một tệp (MB)','Tệp','INT'),
 ('upload.allowedExt','pdf,doc,docx,xls,xlsx,ppt,pptx,png,jpg,jpeg,tif,tiff,dwg,dxf,dgn,rvt,ifc,nwd,nwc,zip','Các định dạng tệp được nhận','Tệp','TEXT'),
 ('naming.regex','','Biểu thức kiểm tra tên tệp; để trống là không kiểm tra','Tệp','TEXT'),
 ('naming.example','','Ví dụ tên tệp đúng, hiển thị khi tên tệp sai','Tệp','TEXT'),
 ('naming.mode','WARN','Xử lý khi tên tệp sai: BLOCK là chặn, WARN là cảnh báo','Tệp','TEXT'),
 ('code.dossier','{DU_AN}-{GIAI_DOAN}-{BO_MON}-{LOAI}-{SO:4}','Quy tắc mã bộ hồ sơ','Mã hồ sơ','TEXT'),
 ('code.document','{HO_SO}-{LOAI_TL}-{SO:3}','Quy tắc mã tài liệu','Mã hồ sơ','TEXT'),
 ('code.issue','PH-{DU_AN}-{NAM}-{SO:4}','Quy tắc số phiếu phát hành','Mã hồ sơ','TEXT'),
 ('conversion.maxAttempts','3','Số lần chuyển đổi tối đa trước khi báo lỗi','Chuyển đổi','INT'),
 ('conversion.timeoutMinutes','30','Thời gian chờ chuyển đổi tối đa một tệp (phút)','Chuyển đổi','INT'),
 ('trash.days','30','Số ngày giữ mục trong thùng rác','Tệp','INT'),
 ('stamp.text','ĐÃ PHÁT HÀNH','Dòng đầu của dấu phát hành','Phát hành','TEXT');
insert into catalog_item(type,code,name,sort_no) values
 ('STAGE','TKCS','Thiết kế cơ sở',1),('STAGE','TKKT','Thiết kế kỹ thuật',2),('STAGE','BVTC','Thiết kế bản vẽ thi công',3),('STAGE','HC','Hoàn công',4),
 ('DISCIPLINE','KT','Kiến trúc',1),('DISCIPLINE','KC','Kết cấu',2),('DISCIPLINE','DI','Điện',3),('DISCIPLINE','NU','Cấp thoát nước',4),('DISCIPLINE','HV','Điều hoà, thông gió',5),('DISCIPLINE','PC','Phòng cháy chữa cháy',6),
 ('DOSSIER_TYPE','BV','Hồ sơ bản vẽ',1),('DOSSIER_TYPE','TM','Hồ sơ thuyết minh, tính toán',2),('DOSSIER_TYPE','MH','Hồ sơ mô hình',3),
 ('DOC_TYPE','BV','Bản vẽ',1),('DOC_TYPE','TM','Thuyết minh',2),('DOC_TYPE','TT','Bảng tính',3),('DOC_TYPE','MH','Mô hình',4),('DOC_TYPE','AN','Ảnh, bản quét',5),
 ('PURPOSE','S1','Dùng để phối hợp',1),('PURPOSE','S2','Dùng để tham khảo',2),('PURPOSE','S3','Dùng để xem xét, góp ý',3),('PURPOSE','S4','Dùng để phê duyệt',4),('PURPOSE','A1','Đã duyệt, dùng để thi công',5),
 ('RETURN_REASON','THIEU','Thiếu thành phần hồ sơ',1),('RETURN_REASON','SAI','Nội dung cần chỉnh sửa',2);
insert into process(code,name,status) values ('QT-CHUAN','Kiểm tra và phê duyệt hai bước','ACTIVE');
insert into process_step(process_id,seq,name,assignee_role,mode,due_days) select id,1,'Kiểm tra','REVIEWER','ALL',3 from process where code='QT-CHUAN';
insert into process_step(process_id,seq,name,assignee_role,mode,due_days) select id,2,'Phê duyệt','APPROVER','ANY',2 from process where code='QT-CHUAN';
insert into structure_template(code,name,tree) values ('MAU-CHUAN','Mẫu cấu trúc theo giai đoạn thiết kế','[
 {"name":"01. Thiết kế cơ sở","children":[{"name":"Kiến trúc"},{"name":"Kết cấu"},{"name":"Cơ điện"}]},
 {"name":"02. Thiết kế kỹ thuật","children":[{"name":"Kiến trúc"},{"name":"Kết cấu"},{"name":"Cơ điện"}]},
 {"name":"03. Bản vẽ thi công","children":[{"name":"Kiến trúc"},{"name":"Kết cấu"},{"name":"Cơ điện"}]},
 {"name":"04. Hoàn công"}]');

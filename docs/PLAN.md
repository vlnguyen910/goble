# Goble – Kế hoạch các phase

MVP 1.0 dự kiến hoàn thành trong khoảng 3 đến 5 tháng, qua 7 phase (Phase 0 đến 6). Sau 1.0 là Phase 7 để mở rộng. Dự án do 1 dev và 1 AI agent thực hiện, với mục đích chính là học tập, nên thời lượng chỉ để tham khảo, không phải deadline.

## Nguyên tắc

- Làm phần rủi ro kỹ thuật trước: kiểm chứng Wails v3, keychain và build đa nền tảng ngay ở Phase 0.
- Đi theo hành trình người dùng: kết nối, xem dữ liệu, điều hướng FK, sửa dữ liệu, rồi viết SQL.
- Làm sớm các tính năng khác biệt: dán connection string ở Phase 1, điều hướng FK hai chiều ở Phase 3.
- Dùng `Driver` interface chung ngay từ đầu để sau này thêm DB mới mà không phải viết lại core.

## Tổng quan

| Phase | Tên | Kết quả bàn giao | Trạng thái |
| --- | --- | --- | --- |
| 0 | Nền tảng | Khung Wails + Svelte build được trên 3 OS, CI chạy | Gần xong, còn thiếu CI |
| 1 | Quản lý kết nối | Dán URL hoặc điền form, keychain | Xong |
| 2 | Schema và data grid | Sidebar schema, grid phân trang, lọc, sắp xếp | Xong phần chính |
| 3 | Điều hướng FK | Panel có breadcrumb, đi nhiều cấp | Xong phần chính |
| 4 | Chỉnh sửa dữ liệu | Sửa ô trực tiếp, lưu trong transaction hoặc hủy | Xong |
| 5 | SQL editor và xuất dữ liệu | Autocomplete, query đã lưu, xuất CSV/JSON | Xong |
| 6 | Ổn định và phát hành | Bản 1.0 đã ký số cho 3 OS | Chưa |
| 7 | Mở rộng | SSH tunnel, SQL Server, MongoDB, Redis, ERD, schema diff | Sau 1.0 |

## Ước lượng thời gian

AI agent viết phần lớn code. Dev review, chạy thử và học từ code đó, nên cần thêm thời gian dự phòng.

| Phase | AI agent làm phần lớn | Có dự phòng cho việc học |
| --- | --- | --- |
| 0. Nền tảng | 2–3 ngày | 1–2 tuần |
| 1. Kết nối | 3–5 ngày | 2–3 tuần |
| 2. Schema, grid | khoảng 1 tuần | 2–3 tuần |
| 3. FK hai chiều | khoảng 1 tuần | 2–4 tuần |
| 4. Sửa dữ liệu | 3–5 ngày | 2–3 tuần |
| 5. SQL editor | khoảng 1 tuần | 2–3 tuần |
| 6. Phát hành | khoảng 1 tuần | 2–4 tuần |
| **Tổng MVP** | **khoảng 6 tuần** | **3–5 tháng** |

- Một phase xong khi đạt tiêu chí hoàn thành, không phải khi hết thời gian.
- Trễ so với ước lượng là bình thường. Chỉ cần xem lại khi một phase kéo dài gấp đôi mức đã tính dự phòng.
- Nên đọc hiểu code AI viết trước khi chuyển sang phase sau, vì phần sau xây dựng trên phần trước.

## Cột mốc

1. **Demo kết nối** (sau Phase 1): dán URL là kết nối được tới PostgreSQL, MySQL, SQLite.
2. **Alpha nội bộ** (sau Phase 3): đã có điều hướng FK, có thể kiểm chứng điểm khác biệt với người dùng thật.
3. **Đủ tính năng** (sau Phase 5): hoàn thành toàn bộ phạm vi MVP.
4. **Phát hành 1.0** (sau Phase 6).

## Các phase

### Phase 0: Nền tảng
Mục tiêu: chứng minh stack chạy ổn trên 3 OS và dựng sẵn kiến trúc 3 tầng.
- Khởi tạo repo, cấu trúc Go (core, adapters, storage) và frontend Svelte + TS
- Spike Wails v3 (bindings, events), spike keychain, kiểm tra SQLite không cần CGO
- Định nghĩa `Driver` interface
- Dựng CI GitHub Actions build 3 OS; dựng môi trường test với testcontainers-go
- Layout chính: sidebar, vùng nội dung, panel phải

Xong khi: app rỗng mở được trên 3 OS từ artifact CI.

### Phase 1: Quản lý kết nối
Mục tiêu: kết nối được trong vài giây bằng cách dán URL.
- Parser cho `postgres://`, `mysql://`, `sqlite:///`
- Form có thể chỉnh sửa, tự điền từ URL đã parse
- Adapter cho pgx, go-sql-driver/mysql, modernc sqlite
- Nút test kết nối, SSL/TLS
- Config không chứa mật khẩu; mật khẩu lưu trong OS keychain
- Máy không có keychain: mật khẩu lưu trong file mã hoá AES-256-GCM, khoá tạo từ `machine-id` của máy
- Tuỳ chọn không lưu mật khẩu; bấm vào kết nối trong danh sách là kết nối ngay
- Danh sách kết nối, có màu và nhãn môi trường

Xong khi: không có mật khẩu nào nằm trên đĩa ở dạng rõ.

### Phase 2: Schema và data grid
Mục tiêu: duyệt dữ liệu nhanh, kể cả bảng hàng triệu dòng.
- Metadata: schema, bảng, cột, kiểu, PK, index, FK (cache theo kết nối)
- Cây sidebar có ô tìm kiếm; grid dùng `<table>` tự viết, phân trang phía server (lọc, sắp xếp và phân trang đều chạy ở server nên chưa cần TanStack Table; thêm TanStack Virtual khi một trang quá dài)
- Lọc theo tham số, sắp xếp nhiều cột, hiển thị đúng các kiểu đặc biệt (JSON, NULL, binary…)
- Mở nhiều tab, xem cấu trúc bảng, hủy query đang chạy

Xong khi: bảng 1 triệu dòng mở trang đầu trong dưới 1 giây. Đã đo: khoảng 17ms trên PostgreSQL và MySQL.

Còn lại: xem cấu trúc bảng, sắp xếp nhiều cột.

### Phase 3: Điều hướng FK
Mục tiêu: đây là tính năng khác biệt chính so với TablePlus.
- Ô FK hiển thị dạng link; bấm để mở dòng được tham chiếu ở panel bên phải
- Lookup theo lô `WHERE id IN (…)` cho mỗi trang (tránh N+1)
- Panel bên phải có breadcrumb, đi được nhiều cấp
- Tạm hoãn: danh sách các bảng tham chiếu tới dòng hiện tại kèm số lượng (đã làm ở commit `07e2e16`, gỡ ở `406e0de`), và xem trước khi hover
- Hỗ trợ FK nhiều cột và FK tự tham chiếu

Xong khi: đi được từ đơn hàng tới khách hàng, rồi tiếp tới các bản ghi mà khách hàng đó tham chiếu, chỉ bằng click.

### Phase 4: Chỉnh sửa dữ liệu
Mục tiêu: sửa dữ liệu nhanh nhưng an toàn.
- Sửa ô trực tiếp theo kiểu dữ liệu; thêm, xóa, nhân bản dòng
- Đánh dấu các thay đổi đang chờ; sinh SQL theo PK cho từng dialect
- Lưu trong transaction, rollback, hủy tất cả; báo số thay đổi đã lưu
- Chặn sửa bảng không có PK; chế độ chỉ đọc cho production

Chia làm hai phần:
- 4a: sửa ô, xoá dòng (xong)
- 4b: thêm dòng, nhân bản dòng (xong)

Quyết định:
- Câu `UPDATE`/`DELETE` lọc theo PK và kiểm tra mỗi câu ảnh hưởng đúng 1 dòng; nếu không thì rollback cả transaction
- Không có bước xem trước SQL. Nút "Xem SQL" mở SQL của các thay đổi đang chờ trong màn Query, với giá trị đã điền sẵn cho dễ đọc
- Kết nối gắn tag `production` mặc định chỉ đọc, có nút cho phép sửa theo từng phiên. Go core chặn ghi, không chỉ UI: `ApplyChanges` từ chối, `RunQuery` chạy ở session read-only của DB
- Nhân bản dòng dùng `INSERT … SELECT` để DB tự copy (giữ đúng binary, array, timestamp). PK một cột để DB tự sinh, PK nhiều cột được điền sẵn để sửa; bỏ qua generated column
- Đóng tab hoặc đổi kết nối khi còn thay đổi chưa lưu thì hỏi trước

Xong khi: lưu thay đổi chạy trong một transaction và báo đúng số thay đổi đã lưu; lưu lỗi không để lại dữ liệu nửa vời.

### Phase 5: SQL editor và xuất dữ liệu
Mục tiêu: làm được việc hằng ngày mà không cần mở tool khác.
- CodeMirror 6, autocomplete theo schema (bảng, cột, alias)
- Chạy câu đang chọn hoặc toàn bộ, mỗi câu có kết quả riêng; dừng được query đang chạy
- Query đã lưu theo từng kết nối (`queries.json`), phím tắt
- Auto commit hoặc thủ công (Commit/Rollback)
- Xuất CSV/JSON dạng stream

Quyết định:
- Bỏ tính năng lịch sử query
- Mỗi tab query giữ một connection riêng (`db.Session`), nên transaction, `SET` và temp table còn hiệu lực giữa các lần chạy. Đóng tab là rollback và đóng connection
- Mỗi câu chỉ hiện tối đa 500 dòng đầu; cần đủ thì xuất file
- Xuất file chạy lại câu lệnh trên một session read-only riêng, nên không ghi được dữ liệu và không thấy thay đổi chưa commit

Xong khi: xuất 1 triệu dòng mà app không bị treo.

### Phase 6: Ổn định và phát hành
Mục tiêu: bản 1.0 đủ tin cậy để dùng hằng ngày.
- Test tích hợp cho 3 DB, kiểm tra hiệu năng, rà soát bảo mật
- Ký số và notarize cho macOS, ký số cho Windows, đóng gói AppImage/deb cho Linux
- Cơ chế tự cập nhật, chạy beta, viết tài liệu, phát hành trên GitHub Releases

Xong khi: không còn lỗi nghiêm trọng nào; cài đặt xong là chạy, không cần cài thêm runtime.

### Phase 7: Mở rộng
- SQL Server, MongoDB, Redis (cần mở rộng `Driver` interface cho dữ liệu không quan hệ)
- ERD tạo từ schema, schema diff
- SSH tunnel (đã có bản cài đặt trong `git stash`)
- Ưu tiên backlog theo phản hồi beta

## Rủi ro chính

| Rủi ro | Cách giảm thiểu |
| --- | --- |
| Wails v3 có thể chưa ổn định | Kiểm tra ở Phase 0, ghim phiên bản, tách binding thành một lớp mỏng |
| Keychain trên Linux cần Secret Service | Spike ở Phase 0, có phương án dự phòng |
| Khác biệt giữa các dialect DB | Dùng `Driver` interface, test tích hợp cho từng DB |
| Hiệu năng với bảng lớn | Phân trang phía server, virtual scroll, lookup theo lô, đếm lazy |
| Chi phí và thời gian ký số | Đăng ký chứng chỉ từ Phase 4 |
| Phình phạm vi | Khóa phạm vi MVP, việc mới đưa vào Phase 7 |



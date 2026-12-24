# Mã nguồn mở về quản lý dự án đã tham khảo

Xem ngày 24/12/2026. Chương trình này **chỉ học cách làm, không chép mã** của các dự án dưới đây (nhiều dự án dùng giấy phép GPL, AGPL).

| Dự án | Bản đã xem | Giấy phép | Điều học được |
|---|---|---|---|
| [OpenProject](https://github.com/opf/openproject) | 18.2.0 | GPLv3 | Ngân sách gắn với dự án; nhật ký ghi giá trị cũ và mới; `lock_version` để không ghi đè nhau |
| [Vikunja](https://github.com/go-vikunja/vikunja) | 2.9.1 | AGPLv3 | Máy chủ Go một tệp chạy; đẩy thay đổi tới các máy đang mở |
| [Kanboard](https://github.com/kanboard/kanboard) | 1.2.60 | MIT | Dữ liệu SQLite một tệp, dễ sao lưu; dòng hoạt động |
| [Frappe Gantt](https://github.com/frappe/gantt) | 12/2026 | MIT | Cách vẽ Gantt bằng SVG |
| [Plane](https://github.com/makeplane/plane) | – | AGPLv3 | So sánh tính năng |
| [Redmine](https://github.com/redmine/redmine) | – | GPLv2 | So sánh tính năng |

## Vì sao không cài thẳng một phần mềm có sẵn

- Các phần mềm trên quản lý *công việc*. Chúng không có sẵn đợt giao vốn, phân bổ theo nguồn vốn, điều chỉnh âm, giá trị hoàn thành theo tháng, hạn PAC, hồ sơ giao kế toán.
- Phần lớn bắt buộc tài khoản, còn yêu cầu ở đây là ai trong LAN cũng dùng được.
- OpenProject, Plane cần Docker và nhiều dịch vụ kèm theo. Chương trình này chỉ là một tệp `.exe`.

## Thư viện có trong chương trình

| Thư viện | Giấy phép | Dùng để |
|---|---|---|
| [modernc.org/sqlite](https://gitlab.com/cznic/sqlite) | BSD-3-Clause | Cơ sở dữ liệu |
| [excelize](https://github.com/qax-os/excelize) | BSD-3-Clause | Đọc, ghi Excel |

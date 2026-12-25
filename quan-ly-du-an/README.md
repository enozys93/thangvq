# Quản lý dự án đầu tư trong mạng LAN

Chương trình theo dõi **tiến độ** và **nguồn vốn** của các dự án đầu tư. Một máy chạy `qlda.exe`, các máy khác trong mạng nội bộ mở bằng trình duyệt. Không đăng nhập, ai trong mạng cũng xem và sửa được. Không cần Internet, không cần cài thêm phần mềm.

## Chạy trên Windows

1. Chọn một máy bật thường xuyên. Chép cả thư mục vào ổ đĩa của máy đó, ví dụ `D:\QLDA`. Không để trong thư mục mạng, OneDrive hay Google Drive, vì tệp dữ liệu có thể hỏng khi bị đồng bộ.
2. Bấm đúp `qlda.exe`. Nếu Windows báo "Windows protected your PC", bấm **More info → Run anyway** (tệp chưa có chữ ký số).
3. Bấm đúp `mo-tuong-lua.bat` một lần để các máy khác vào được. Cần quyền quản trị. Nếu Windows tự hỏi về tường lửa khi chạy lần đầu thì chọn **Allow**.
4. Cửa sổ chương trình in ra địa chỉ dạng `http://192.168.1.20:8080`. Gửi địa chỉ này cho các máy khác.
5. Muốn chương trình tự chạy khi đăng nhập Windows, bấm đúp `tu-chay-cung-windows.bat`.

Đóng cửa sổ màu đen là dừng chương trình. Nên xin bộ phận mạng đặt địa chỉ IP cố định cho máy này, nếu không địa chỉ có thể đổi sau khi khởi động lại.

## Các màn hình

| Màn hình | Dùng để |
|---|---|
| Tổng quan | Số dự án, tiến độ bình quân, vốn giao → phân bổ → hợp đồng → hoàn thành → thanh toán, việc cần lãnh đạo chỉ đạo |
| Dự án | Cây chương trình → dự án → giai đoạn → hạng mục, gói thầu; bấm vào ô để sửa; nạp và xuất Excel |
| Gantt | Lịch từng dự án, hạn nghiệm thu PAC, số ngày quá hạn |
| Nguồn vốn | Vốn được giao theo đợt và nguồn, phân bổ cho dự án (kể cả điều chỉnh âm), hợp đồng, thanh toán, kế hoạch từng tháng |
| Đôn đốc | Quá hạn, sắp đến hạn, vướng mắc, việc lãnh đạo giao, hợp đồng quá hạn, hồ sơ chưa giao kế toán; chép danh sách để gửi Zalo |
| Nhật ký | Ai sửa ô nào, giá trị cũ và mới, hoàn tác từng lần sửa |
| Cài đặt | Tên đơn vị, chương trình, nguồn vốn, mẫu hạng mục theo loại dự án, số ngày cảnh báo |

Khi sửa ô: **Enter** lưu, **Tab** lưu và sang ô kế, **Esc** bỏ. Tiền gõ được `2 tỷ`, `850 tr` hoặc số theo đơn vị đang chọn.

## Nhiều người cùng sửa

- Người này lưu thì màn hình của người khác tự cập nhật.
- Hai người sửa cùng một ô: người lưu sau thấy cả hai giá trị và chọn giữ giá trị nào.
- Lần sửa đầu tiên, chương trình hỏi tên để ghi vào nhật ký. Tên do người dùng tự gõ, **không phải là xác thực**.
- Mọi thay đổi và xoá đều hoàn tác được ở màn hình Nhật ký.

## Excel

**Xuất Excel** tạo tệp có đủ các trang. Sửa trong Excel rồi **Nạp Excel** vào lại: chương trình liệt kê từng thay đổi để xem trước, bấm ghi mới lưu. Ô để trống nghĩa là giữ nguyên. Số liệu người khác đã sửa sau khi xuất tệp thì không bị ghi đè. Trang "Cây dự án" xuất từ bảng *Quản lý tiến độ dự án* cũng nạp thẳng được.

## Cách tính

- Tiến độ dự án = (số hạng mục Xong + tổng % của hạng mục Đang làm) ÷ (số hạng mục − Không áp dụng), tính đến nghiệm thu PAC. Quyết toán (giai đoạn 3) có cột riêng, không tính vào %.
- **Đánh giá tiến độ** mặc định là *Tự động*; bấm vào ô Đánh giá để chọn tay (ví dụ Tạm dừng) hoặc chọn lại *Tự động*. Quy tắc, xét từ trên xuống:

| Mức | Khi nào |
|---|---|
| Hoàn thành | Mọi hạng mục đến nghiệm thu PAC đều Xong (chưa kể quyết toán); kèm nghiệm thu PAC sớm hay muộn bao nhiêu ngày |
| Chậm tiến độ | Quá hạn PAC mà chưa nghiệm thu, hoặc nghiệm thu muộn, hoặc thấp hơn kế hoạch từ 20% |
| Có nguy cơ chậm | Có hạng mục quá hạn hay vướng mắc, hạn hạng mục muộn hơn hạn PAC, thấp hơn kế hoạch từ 10%, hoặc sát hạn PAC mà còn từ 2 hạng mục chưa xong |
| Nhanh hơn tiến độ | Cao hơn kế hoạch từ 10%, hoặc đã nghiệm thu PAC sớm |
| Đúng tiến độ | Các trường hợp còn lại |
| Chưa rõ | Chưa nhập hạn PAC và hạn hạng mục |

  Kế hoạch đến hôm nay tính từ hạn của từng hạng mục; nếu ít hạng mục có hạn thì tính từ ngày bắt đầu đến hạn PAC. Ngưỡng 10% và số ngày "sát hạn" sửa ở Cài đặt.
- Dự án năm trước chưa hoàn thành thì vẫn hiện ở năm đang xem.
- Vốn tính theo năm của đợt giao vốn. Hợp đồng và thanh toán tính theo ngày ký, ngày thanh toán.
- Đợt giao vốn chưa nhập số được giao thì chương trình nhắc nhập, không báo phân bổ vượt.

Công thức nằm ở `tinh.go` và `danhgia.go`.

## Sao lưu, khôi phục

Dữ liệu là một tệp `du-lieu\qlda.db`. Mỗi ngày chương trình tạo một bản trong `du-lieu\sao-luu`, giữ 30 bản gần nhất. Các bản này nằm cùng ổ đĩa, nên mỗi tuần hãy vào **Cài đặt → Tải bản sao dữ liệu** và cất ở máy khác.

Đừng chép `qlda.db` khi chương trình đang chạy: số liệu mới nhất có thể còn nằm ở tệp `qlda.db-wal`. Hãy dùng nút tải bản sao, hoặc dừng chương trình rồi mới chép.

Khôi phục: dừng chương trình, xoá `qlda.db-wal` và `qlda.db-shm` nếu có, chép bản sao đè lên `qlda.db`, chạy lại.

## An toàn

Chương trình chỉ nhận kết nối từ địa chỉ nội bộ (10.x, 172.16–31.x, 192.168.x và địa chỉ cục bộ của máy). **Không mở cổng này ra Internet** (NAT, port forwarding, tunnel), vì không có đăng nhập. Muốn giới hạn hẹp hơn thì dùng `-mang`.

## Nạp số liệu IMS

Nút **Nạp Excel** nhận cả tệp số liệu đọc từ IMS, có các trang `1_DuAn`, `2_VonBoTri_T…` và nếu có `3_VonXacNhan`, `4b_…`, `GhepMa`. Khoá nối là mã dự án. Chương trình cho xem trước, ghi, và hoàn tác được cả lần nạp.

- Lấy tổng mức đầu tư (gồm VAT), ngày bắt đầu, ngày quyết định đầu tư, hạn PAC, vốn phân bổ, vốn được giao và giá trị hoàn thành.
- Tiền được đưa về đúng tổng của IMS bằng phần chênh lệch, ghi vào đợt điều chỉnh chưa có số văn bản. Đợt đã có số văn bản không bị sửa. Nạp lại cùng tệp không đổi gì.
- Giá trị hoàn thành trên IMS là số luỹ kế, nên phần tăng thêm ghi vào tháng của tệp.
- Trạng thái từng hạng mục lấy ở trang `7b_HangMuc` (mỗi hạng mục một dòng: Mã hạng mục, Hạng mục, Trạng thái, Ngày hoàn thành) hoặc `7_TienDo_HangMuc` (mỗi dự án một dòng). Mục đang Xong không bị hạ xuống. Không có ngày thì để trống. Chỉ dự án chưa có hạng mục nào mới được thêm hạng mục.
- Mã chưa có thì bỏ qua và báo. Trang `GhepMa` dùng để đổi mã tạm sang mã IMS và thêm dự án mới.

## Lên bản mới

Từ bản 1.2: trên máy đang chạy chương trình, mở `http://localhost:8080`, vào **Cài đặt → Cập nhật chương trình** và chọn tệp zip cập nhật. Chương trình kiểm chữ ký, chạy thử, sao lưu số liệu, thay `qlda.exe`, mở lại; các máy khác tự tải lại trang. Bản mới không chạy được thì tự khôi phục bản cũ cùng số liệu. Bản ngay trước được giữ ở `qlda-cu.exe`.

Máy khác trong mạng không cập nhật được, và tệp không có chữ ký đúng bị từ chối: chương trình không có đăng nhập nên đây là chỗ chặn phần mềm lạ.

Từ bản cũ hơn, hoặc khi nút không dùng được: dừng chương trình, chép `qlda.exe` mới đè lên tệp cũ, chạy lại. **Không chép đè thư mục `du-lieu`.** Bản số liệu trước khi nâng cấp nằm trong `du-lieu\sao-luu`.

### Phát hành bản mới

Tăng `phienBan` trong `main.go`, dựng `qlda.exe` rồi ký:

```
go run ./dong-goi -khoa khoa-ky.txt -exe qlda.exe -phien-ban 1.3 -noi-dung "Có gì mới" -ra QLDA-cap-nhat-1.3.zip
```

Khoá ký không nằm trong kho mã này. Mất khoá thì tạo khoá mới bằng `-tao-khoa`, thay `khoaCongKhai` trong `capnhat.go` và chép tay một lần.

## Tham số

```
qlda.exe -cong 8090                    đổi cổng (nhớ sửa cổng trong mo-tuong-lua.bat)
qlda.exe -du-lieu D:\QLDA\2026.db      dùng tệp dữ liệu khác
qlda.exe -mang 192.168.1.0/24          chỉ cho một dải mạng vào
qlda.exe -host qlda.noibo              cho phép mở bằng tên miền nội bộ
qlda.exe -khong-mo                     không tự mở trình duyệt
qlda.exe -minh-hoa -du-lieu thu.db     chạy thử với 10 dự án hư cấu
```

## Dựng từ mã nguồn

Cần Go 1.27 trở lên.

```
go test ./...
go build -o qlda .
GOOS=windows GOARCH=amd64 CGO_ENABLED=0 go build -trimpath -ldflags "-s -w" -o qlda.exe .
```

Mã nguồn mở đã tham khảo: [docs/THAM_KHAO_MA_NGUON_MO.md](docs/THAM_KHAO_MA_NGUON_MO.md).

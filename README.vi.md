# KSplit — Trình cắt & ghép tệp nhị phân

*[English](README.md) | __Tiếng Việt__*

KSplit là ứng dụng desktop đa nền tảng (Windows, Linux) viết bằng Go + [Fyne](https://fyne.io), dùng để **cắt** một tệp lớn thành nhiều phần nhỏ và **ghép** lại thành tệp gốc. Toàn bộ thao tác thực hiện thuần trên luồng byte nhị phân (không nén), kèm xác thực SHA-256 cho từng phần để đảm bảo dữ liệu không bị hỏng.

## Tính năng

- **Cắt tệp:** chia tệp nguồn thành các phần tuần tự `<tên_tệp>.ksplit_001`, `.ksplit_002`, ... theo dung lượng do người dùng chọn (MB/GB).
- **Băm SHA-256 ngay trong lượt ghi đĩa:** mỗi phần được băm trong khi đang ghi, nên tệp không phải đọc lại lần nữa chỉ để tính checksum. Mỗi phần có tệp checksum đi kèm `<phần>.ksplit_NNN_sha`.
- **Ghép tệp:** chọn tệp `.ksplit_001`, ứng dụng tự động dò tìm các phần tiếp theo theo thứ tự, xác thực toàn bộ checksum trước, chỉ ghép khi mọi thứ khớp 100%; nếu một phần bị hỏng, quá trình dừng ngay và báo rõ phần bị lỗi.
- **Kiểm tra trước khi chạy (preflight):** kiểm tra đường dẫn hợp lệ, tên tệp hợp lệ trên cả Windows/Linux, thư mục đích có quyền ghi, đủ dung lượng trống (kèm phần dự phòng), tránh ghi đè hoặc xung đột với bộ tệp cắt cũ.
- **Giao diện không đơ:** toàn bộ xử lý I/O và băm chạy ở nền, giao diện không bao giờ bị đơ khi xử lý tệp lớn.
- **Kéo-thả tệp:** kéo tệp bất kỳ vào cửa sổ để tự động điền vào tab Cắt hoặc Ghép (tự nhận diện tệp `.ksplit_001`).
- **Đa ngôn ngữ:** hỗ trợ Tiếng Việt và English, chuyển đổi ngay trong ứng dụng bằng nút ở góc trên bên phải.

## Tải & chạy

Bin đã build sẵn nằm trong thư mục [`bin/`](bin/):

- Linux (binary thường): `bin/ksplit-v1.0.1-linux-amd64`
- Linux (AppImage): `bin/ksplit-v1.0.1-x86_64.AppImage`
- Windows: `bin/ksplit-v1.0.1-windows-amd64.exe`

**Linux**

Cần cấp quyền execute cho file trước khi chạy:

```bash
chmod +x ksplit-v1.0.1-linux-amd64
./ksplit-v1.0.1-linux-amd64
```

Chạy trực tiếp như trên vẫn hoạt động bình thường, nhưng hầu hết dock/taskbar (ví dụ dash của GNOME Shell) chỉ hiển thị đúng icon ứng dụng cho cửa sổ khớp với một file `.desktop` đã cài đặt — nếu không sẽ hiện icon mặc định chung chung. Có 2 cách khắc phục:

- **AppImage** (không cần cài đặt gì): file `.AppImage` tự mang theo `.desktop` và icon riêng, nên trên máy đã có công cụ tích hợp AppImage (ví dụ [AppImageLauncher](https://github.com/TheAssassin/AppImageLauncher)) icon sẽ tự đăng ký ngay lần chạy đầu. Nếu máy chưa có công cụ đó thì nó chạy y như binary thường.
  ```bash
  chmod +x ksplit-v1.0.1-x86_64.AppImage
  ./ksplit-v1.0.1-x86_64.AppImage
  ```
- **Script cài đặt** (dùng được trên mọi máy, không cần công cụ tích hợp): đăng ký binary thường cho user hiện tại (cài vào `~/.local/bin`, `~/.local/share/applications` và icon theme, không cần quyền root):
  ```bash
  ./packaging/linux/install.sh
  ```

**Windows**

Double-click vào `ksplit-v1.0.1-windows-amd64.exe` — không cần cài đặt hay phụ thuộc gì thêm.

Vì file chưa được ký số (code-signed), Windows SmartScreen sẽ hiện cảnh báo **"Windows protected your PC"** ở lần chạy đầu tiên. Đây là điều bình thường với file thực thi chưa ký số, không phải dấu hiệu file bị lỗi hay nhiễm mã độc. Để tiếp tục, bấm **More info**, sau đó bấm **Run anyway**.

## Định dạng tệp

- Các phần: `<tên_tệp_gốc>.ksplit_001`, `.ksplit_002`, ... (chỉ số 3 chữ số).
- Checksum đi kèm: `<phần>.ksplit_NNN_sha` — chứa chuỗi SHA-256 dạng hex thuần.
- Ghép luôn bắt đầu từ tệp `.ksplit_001` và dò các phần kế tiếp theo thứ tự, dừng khi thiếu phần hoặc gặp phần cuối.

## Sử dụng

1. Mở ứng dụng, vào tab **Cắt tệp**: chọn tệp nguồn, nhập dung lượng mỗi phần (MB/GB), rồi bấm **Bắt đầu cắt**.
2. Chuyển sang tab **Ghép tệp**: chọn tệp `.ksplit_001` (hoặc kéo-thả), bấm **Bắt đầu ghép** — các phần và checksum tiếp theo sẽ được tự động tìm và xác thực trước khi ghép.
3. Đổi ngôn ngữ giao diện (VI/EN) bằng nút ở góc trên bên phải cửa sổ.

## Phát triển

Hướng dẫn build từ source, môi trường dev bằng Docker, và chạy test được trình bày trong [DEVELOPMENT.md](DEVELOPMENT.md).

## Giấy phép

Phát hành theo giấy phép [MIT](LICENSE).

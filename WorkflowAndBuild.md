---
Description: This document describes the workflow and build process for the Go Cross-Platform Binary File Splitter & Joiner project.
---

# Quy trình cắt & tính Checksum chuẩn Binary

- **Khi Split**: Cắt file theo số byte ấn định -> Đồng thời vừa ghi byte vừa stream qua hàm băm SHA-256 -> Tạo part `.ksplit_NNN` và checksum `.ksplit_NNN_sha` tương ứng.
- **Khi Merge**: Chọn file `.ksplit_001` -> Đọc tuần tự các part -> Kiểm tra Checksum SHA-256 từng phần, nếu khớp 100% mới tiến hành ghép lại thành file gốc.

# Lệnh Biên Dịch (Build) Thành File Portable Độc Lập

Bạn chỉ cần cài Go trên máy, mở Terminal/CMD tại thư mục code và thực hiện lệnh sau để đóng gói thành 1 file chạy duy nhất:

1. Biên dịch ra file .exe cho Windows:

```Bash
# Trên Windows:
go build -ldflags="-H windowsgui -s -w" -o FileSplitter.exe main.go

# Hoặc Biên dịch chéo (Cross-compile) từ Linux sang Windows:
GOOS=windows GOARCH=amd64 go build -ldflags="-H windowsgui -s -w" -o FileSplitter.exe main.go
```

Cờ `-ldflags="-H windowsgui -s -w"` giúp ẩn cửa sổ màu đen CMD, giảm dung lượng file xuống mức nhỏ nhất và biến nó thành app GUI hoàn chỉnh.

2. Biên dịch ra file chạy cho Linux (Ubuntu, Mint, Debian):

```Bash
# Trên Linux:
go build -ldflags="-s -w" -o FileSplitter main.go
chmod +x FileSplitter
```

## Kết quả thu được:

- `FileSplitter.exe`: Chỉ cần đúp chuột trên bất kỳ máy Windows nào là mở GUI lên dùng ngay.

- `FileSplitter`: Chỉ cần đúp chuột trên Ubuntu/Mint/Debian là ứng dụng nhảy ra.

=> Cả 2 đều không cần cài đặt, không phụ thuộc thư viện rác, vừa cắt/nối binary max tốc độ vừa có sẵn xác thực SHA-256 an toàn tuyệt đối!

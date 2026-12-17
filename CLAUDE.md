# Nail Data Studio

Tool xem / sửa / gộp file `Nail_Data.db` (SQLite của phần mềm POS tiệm nail). Khi xuất, tool tạo 1 file mới đã sửa và 1 file backup nguyên vẹn.

## Quy tắc
- Khi có yêu cầu thay đổi: **sửa trực tiếp code hiện có**, không viết lại hay tạo tool mới.
- Toàn bộ UI + logic nằm trong `web/template.html`. Bản Windows (`winapp/`) chỉ thêm lớp Go bọc ngoài (server 127.0.0.1 có token, hộp thoại Windows). Mọi thay đổi giao diện chỉ sửa ở `template.html`.
- Không commit file `.db` (chứa dữ liệu khách hàng thật) và không commit file build.

## Build & test
- `./build.sh` → `Nail_Data_Studio.html` + `NailDataStudio.exe` (cross-compile từ Linux, cần Go + Node + Python3).
- Test trên Linux không cần hộp thoại: `cd winapp && go build -o nds_linux . && NDS_STUB_DIR=/out NDS_STUB_OPEN=/path/Nail_Data.db NDS_STUB_OPEN2=/path/src.db ./nds_linux`, rồi dùng Playwright mở URL được in ra.

## Cấu trúc DB (đã kiểm chứng)
- File không khai báo khóa ngoại; bảng quan hệ `RELS` và mô tả cột `DESC` nằm trong `template.html`.
- `Bill.Id` là số ticket trong ngày; một ticket được xác định bằng `Bill.Id + Day` (`table_id` mới là khóa chính).
- Card_Receipt, Refund_Receipt, Batch lưu tiền bằng cent.
- Trigger xóa dây chuyền: Employee_Total → Turn, Promotion_Redeem → Feedback.
- Customer nối với các bảng khác qua `phone`.

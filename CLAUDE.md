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

## Gộp 2 file (tab "Gộp dữ liệu", hàm `renderMergePlan` / `runMerge` / `showMergeDetail`)
- Thiết kế cho trường hợp **cùng 1 máy, 2 thời điểm** (user chọn ngày 2026-12-20).
- Mỗi dòng nguồn được xếp loại: giống hệt / mới (Id > max Id đích) / thiếu giữa chừng (Id ≤ max Id nhưng không có ở đích, coi là đã bị xóa, mặc định bỏ qua) / cùng Id khác nội dung / trùng khóa tự nhiên (`NK_DEFAULT`) giống hoặc khác nội dung.
- Bản nào mới hơn được xác định bằng ngày Bill lớn nhất; mặc định giữ bản mới hơn khi nội dung khác nhau.
- Bill trùng (Id + Day) mà khác nội dung → thêm dòng và đánh lại số ticket; các bảng con nối theo (bill_id, ngày) được dịch qua `bmap`. Khóa chính được dịch qua `remap["Bảng.cột"]`.
- Lựa chọn riêng cho từng dòng nằm trong `MS.ovr[bảng][pk]`.
- Bảng không có khóa chính vẫn được so theo khóa tự nhiên (tránh sinh dòng trùng).
- `TRANSIENT_TABLES` (Account_Temp: hàng chờ thợ trong ngày) mặc định không gộp. `GAP_ADD_TABLES` (Customer): dòng "thiếu giữa chừng" mặc định thêm lại, vì đó thường là khách bị mất chứ không phải bị xóa có chủ ý.
- **Khôi phục cấu trúc bảng** (`schemaDiffCard` / `fixSchema`): khi cấu trúc bảng ở file đang mở yếu hơn file nguồn (mất PK / NOT NULL / UNIQUE, đổi kiểu cột), bảng được tạo lại theo câu lệnh CREATE của file nguồn rồi chép dữ liệu sang, chuẩn hóa theo định dạng học từ file nguồn (`learnFormats` / `normDate`): cấp id mới cho id NULL hoặc trùng, số→text, ngày kiểu Excel `22-Aug` / `Feb-29` → `MM/DD`, NULL→'' nếu file nguồn dùng rỗng. Có dùng `PRAGMA legacy_alter_table=ON` khi DROP + RENAME; trigger và index được tạo lại.
- Ca thật (2026-12-20): ở file mới của user, bảng Customer từng bị nhập lại từ Excel/CSV (mất PK, phone thành INTEGER, sinh nhật dạng `22-Aug`, mất 823 khách so với backup). Quy trình đúng: khôi phục cấu trúc → Phân tích → Gộp.

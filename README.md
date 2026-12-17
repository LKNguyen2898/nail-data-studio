# Nail Data Studio – mã nguồn

- `web/template.html`: toàn bộ giao diện và logic (JS thuần, dùng sql.js). Hai chỗ `/*__SQLJS__*/` và `/*__WASM__*/` được chèn khi build.
- `winapp/`: bản Windows bằng Go (go-webview2 + zenity). Có server nội bộ 127.0.0.1 với token; API `/api/open|read|stat|write|saveas|pickdir|reveal`.
- `build.sh`: build ra `Nail_Data_Studio.html` và `NailDataStudio.exe`.
- Test trên Linux: `cd winapp && go build -o nds_linux . && NDS_STUB_DIR=/out NDS_STUB_OPEN=/path/Nail_Data.db ./nds_linux` (chạy không cần hộp thoại).

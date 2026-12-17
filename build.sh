#!/usr/bin/env bash
# Build Nail Data Studio: HTML 1 file + Windows exe
set -euo pipefail
cd "$(dirname "$0")"
(cd web && npm install --no-audit --no-fund >/dev/null)   # sql.js 1.12.0
python3 - <<'PY'
import base64
t=open('web/template.html').read()
js=open('web/node_modules/sql.js/dist/sql-wasm.js').read()
w=base64.b64encode(open('web/node_modules/sql.js/dist/sql-wasm.wasm','rb').read()).decode()
out=t.replace('/*__SQLJS__*/',js).replace('/*__WASM__*/',w)
open('Nail_Data_Studio.html','w').write(out)
open('winapp/index.html','w').write(out)
PY
cd winapp
go run github.com/akavel/rsrc@v0.10.2 -manifest app.manifest -ico app.ico -arch amd64 -o rsrc_windows_amd64.syso
GOOS=windows GOARCH=amd64 CGO_ENABLED=0 go build -trimpath -ldflags "-H windowsgui -s -w" -o ../NailDataStudio.exe .
echo "OK: Nail_Data_Studio.html, NailDataStudio.exe"

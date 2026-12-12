#!/bin/bash
# 构建「Zalo一键汉化」GUI 单文件安装器
# 用法：bash build.sh
# 产物：Zalo一键汉化.exe
# 可用环境变量覆盖工具路径：GO_EXE / PY_EXE / RSRC_EXE / OUTPUT
set -e
cd "$(dirname "$0")"

# 优先 PATH，其次常见安装位置；不再写死作者机器路径
find_tool() {
  local p
  p="$(command -v "$1" 2>/dev/null || true)"
  if [ -n "$p" ]; then echo "$p"; return; fi
  for c in "${@:2}"; do
    if [ -x "$c" ]; then echo "$c"; return; fi
  done
  echo ""
}

GO="${GO_EXE:-$(find_tool go \
  "$HOME/go/bin/go.exe" \
  "/c/Program Files/Go/bin/go.exe" \
  "/d/ruanjian/kaifaHuanJing/go/bin/go.exe")}"
if [ -z "$GO" ] || [ ! -x "$GO" ]; then
  echo "未找到 Go，请安装 Go 1.24+ 或设置 GO_EXE"; exit 1
fi
echo "Go: $GO"

# 从 pc/work 同步最新汉化工程进 payload（构建时以 work 为准）
SRC="../work"
DST="payload"
mkdir -p "$DST/translate" "$DST/seed" "$DST/bing"
cp "$SRC"/auto_patch.py "$SRC"/01_parse.py "$SRC"/02_translate.py "$SRC"/03_apply.py \
   "$SRC"/04_pack.py "$SRC"/05_force_promo_zh.py "$SRC"/corpus.json "$SRC"/inline.json \
   "$SRC"/lang_en.json "$SRC"/lang_vi.json "$SRC"/overrides.json "$SRC"/trans_cache.json \
   "$SRC"/zh_dict.json "$SRC"/zh_text.json "$DST/" 2>/dev/null || true
cp "$SRC"/translate/* "$DST/translate/" 2>/dev/null || true
cp "$SRC"/seed/* "$DST/seed/" 2>/dev/null || true
cp "$SRC"/bing/* "$DST/bing/" 2>/dev/null || true
cp "../watch_zh.vbs" "$DST/" 2>/dev/null || true

# 图标资源：rsrc.syso 已随仓库提供，只有图标更新时才需要 Python + rsrc
PY="${PY_EXE:-$(find_tool python python3 \
  "$LOCALAPPDATA/Programs/Python/Python313/python.exe" \
  "$LOCALAPPDATA/Programs/Python/Python312/python.exe" \
  "$HOME/.workbuddy/binaries/python/versions/3.13.12/python.exe")}"
RSRC="${RSRC_EXE:-$(find_tool rsrc "$HOME/go/bin/rsrc.exe" "$HOME/gopath/bin/rsrc.exe")}"
if [ ! -f rsrc.syso ] || [ zalo-hanhua.ico -nt rsrc.syso ]; then
  if [ -n "$PY" ] && [ -x "$PY" ] && [ -n "$RSRC" ] && [ -x "$RSRC" ]; then
    echo "图标有更新，重新生成资源…"
    "$PY" make_icon.py
    "$RSRC" -ico zalo-hanhua.ico -manifest app.manifest -o rsrc.syso
  else
    echo "警告：rsrc.syso 需要更新但本地无生成工具，exe 可能沿用旧图标"
  fi
fi

echo "编译中…"
"$GO" mod tidy
OUT="${OUTPUT:-Zalo一键汉化.exe}"
GOOS=windows GOARCH=amd64 CGO_ENABLED=0 "$GO" build -trimpath \
  -ldflags="-s -w -H windowsgui" \
  -o "$OUT" .
ls -la "$OUT"
echo "构建完成：pc/gui-installer/$OUT"

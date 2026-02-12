#!/bin/bash
# 发型会员管理系统 - 一键编译脚本
# 生成 Windows exe 和 macOS 可执行文件

PROJECT_DIR="$(cd "$(dirname "$0")" && pwd)"
OUTPUT_DIR="$PROJECT_DIR/release"

echo "==============================="
echo "  发型会员管理系统 - 编译脚本"
echo "==============================="

# 1. 安装前端依赖
echo ""
echo "[1/4] 检查前端依赖..."
if [ ! -d "$PROJECT_DIR/frontend/node_modules" ]; then
  echo "  安装前端依赖..."
  cd "$PROJECT_DIR/frontend" && npm install
else
  echo "  前端依赖已存在，跳过"
fi

# 2. 构建前端
echo ""
echo "[2/4] 构建前端..."
cd "$PROJECT_DIR/frontend" && npm run build
if [ $? -ne 0 ]; then
  echo "  前端构建失败！"
  exit 1
fi
echo "  前端构建完成"

# 3. 整理 Go 依赖
echo ""
echo "[3/4] 整理 Go 依赖..."
cd "$PROJECT_DIR" && go mod tidy
if [ $? -ne 0 ]; then
  echo "  Go 依赖整理失败！"
  exit 1
fi

# 创建 macOS .app 包的函数
create_mac_app() {
  local BINARY_NAME="$1"
  local APP_NAME="$2"
  local APP_DIR="$OUTPUT_DIR/$APP_NAME"

  rm -rf "$APP_DIR"
  mkdir -p "$APP_DIR/Contents/MacOS"
  mkdir -p "$APP_DIR/Contents/Resources"

  # 复制二进制到 .app 中
  cp "$OUTPUT_DIR/$BINARY_NAME" "$APP_DIR/Contents/MacOS/hair"

  # 创建启动脚本（后台运行二进制，终端窗口自动关闭）
  cat > "$APP_DIR/Contents/MacOS/launcher" << 'LAUNCHER'
#!/bin/bash
DIR="$(cd "$(dirname "$0")" && pwd)"
nohup "$DIR/hair" > /dev/null 2>&1 &
LAUNCHER
  chmod +x "$APP_DIR/Contents/MacOS/launcher"

  # 创建 Info.plist
  cat > "$APP_DIR/Contents/Info.plist" << 'PLIST'
<?xml version="1.0" encoding="UTF-8"?>
<!DOCTYPE plist PUBLIC "-//Apple//DTD PLIST 1.0//EN" "http://www.apple.com/DTDs/PropertyList-1.0.dtd">
<plist version="1.0">
<dict>
  <key>CFBundleName</key>
  <string>发型会员管理系统</string>
  <key>CFBundleDisplayName</key>
  <string>发型会员管理系统</string>
  <key>CFBundleIdentifier</key>
  <string>com.hair.management</string>
  <key>CFBundleVersion</key>
  <string>1.0.0</string>
  <key>CFBundleExecutable</key>
  <string>launcher</string>
  <key>CFBundlePackageType</key>
  <string>APPL</string>
  <key>LSMinimumSystemVersion</key>
  <string>10.13</string>
</dict>
</plist>
PLIST

  echo "  ✓ macOS App: $APP_DIR"
}

# 4. 编译可执行文件
echo ""
echo "[4/4] 编译可执行文件..."
mkdir -p "$OUTPUT_DIR"

# Windows 64位
echo "  编译 Windows (amd64)..."
CGO_ENABLED=0 GOOS=windows GOARCH=amd64 go build -ldflags="-s -w -H windowsgui" -o "$OUTPUT_DIR/hair.exe" .
if [ $? -eq 0 ]; then
  echo "  ✓ Windows: $OUTPUT_DIR/hair.exe"
else
  echo "  ✗ Windows 编译失败"
fi

# macOS ARM (Apple Silicon)
echo "  编译 macOS (Apple Silicon)..."
CGO_ENABLED=0 GOOS=darwin GOARCH=arm64 go build -ldflags="-s -w" -o "$OUTPUT_DIR/hair_mac_arm64" .
if [ $? -eq 0 ]; then
  echo "  ✓ macOS ARM 二进制: $OUTPUT_DIR/hair_mac_arm64"
  # 打包为 .app
  create_mac_app "hair_mac_arm64" "hair_arm64.app"
else
  echo "  ✗ macOS ARM 编译失败"
fi

# macOS Intel
echo "  编译 macOS (Intel)..."
CGO_ENABLED=0 GOOS=darwin GOARCH=amd64 go build -ldflags="-s -w" -o "$OUTPUT_DIR/hair_mac_amd64" .
if [ $? -eq 0 ]; then
  echo "  ✓ macOS Intel 二进制: $OUTPUT_DIR/hair_mac_amd64"
  # 打包为 .app
  create_mac_app "hair_mac_amd64" "hair_amd64.app"
else
  echo "  ✗ macOS Intel 编译失败"
fi

echo ""
echo "==============================="
echo "  编译完成！文件位于: $OUTPUT_DIR/"
echo ""
ls -lhR "$OUTPUT_DIR/" | head -20
echo ""
echo "  使用说明："
echo "  Windows: 双击 hair.exe 运行"
echo "  macOS:   双击 hair_arm64.app（Apple Silicon）或 hair_amd64.app（Intel）"
echo "  程序启动后会自动打开浏览器"
echo "==============================="

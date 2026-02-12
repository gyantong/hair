#!/bin/bash
# 发型会员管理系统 - 一键启动/停止脚本
# 用法:
#   ./start.sh          启动服务
#   ./start.sh stop     停止服务
#   ./start.sh restart  重启服务
#   ./start.sh status   查看状态

PORT=8601
PROJECT_DIR="$(cd "$(dirname "$0")" && pwd)"
PID_FILE="$PROJECT_DIR/.server.pid"
LOG_FILE="$PROJECT_DIR/server.log"

# 停止服务
stop_server() {
  # 通过 PID 文件停止
  if [ -f "$PID_FILE" ]; then
    PID=$(cat "$PID_FILE")
    if kill -0 "$PID" 2>/dev/null; then
      kill "$PID" 2>/dev/null
      echo "已停止服务 (PID: $PID)"
    fi
    rm -f "$PID_FILE"
  fi
  # 兜底：杀掉占用端口的进程
  OLD_PID=$(lsof -ti:$PORT 2>/dev/null)
  if [ -n "$OLD_PID" ]; then
    kill -9 $OLD_PID 2>/dev/null
    echo "已清理端口 $PORT 上的进程 (PID: $OLD_PID)"
  fi
}

# 查看状态
check_status() {
  if [ -f "$PID_FILE" ]; then
    PID=$(cat "$PID_FILE")
    if kill -0 "$PID" 2>/dev/null; then
      echo "服务运行中 (PID: $PID)"
      echo "访问地址: http://localhost:$PORT"
      echo "日志文件: $LOG_FILE"
      return 0
    fi
  fi
  echo "服务未运行"
  return 1
}

# 启动服务
start_server() {
  echo "==============================="
  echo "  发型会员管理系统 - 启动脚本"
  echo "==============================="

  # 1. 杀掉旧进程
  echo ""
  echo "[1/4] 清理旧进程..."
  stop_server

  # 2. 检查前端依赖
  echo ""
  echo "[2/4] 检查前端依赖..."
  if [ ! -d "$PROJECT_DIR/frontend/node_modules" ]; then
    echo "  安装前端依赖..."
    cd "$PROJECT_DIR/frontend" && npm install
  else
    echo "  前端依赖已存在，跳过"
  fi

  # 3. 构建前端
  echo ""
  echo "[3/4] 构建前端..."
  cd "$PROJECT_DIR/frontend" && npm run build
  if [ $? -ne 0 ]; then
    echo "  前端构建失败！"
    exit 1
  fi
  echo "  前端构建完成"

  # 4. 后台启动后端
  echo ""
  echo "[4/4] 后台启动服务..."
  cd "$PROJECT_DIR"
  nohup go run main.go >> "$LOG_FILE" 2>&1 &
  SERVER_PID=$!
  echo $SERVER_PID > "$PID_FILE"

  sleep 2

  if kill -0 $SERVER_PID 2>/dev/null; then
    echo ""
    echo "==============================="
    echo "  启动成功！（后台运行）"
    echo "  访问地址: http://localhost:$PORT"
    echo "  进程 PID: $SERVER_PID"
    echo "  日志文件: $LOG_FILE"
    echo ""
    echo "  停止服务: ./start.sh stop"
    echo "  重启服务: ./start.sh restart"
    echo "  查看状态: ./start.sh status"
    echo "  查看日志: tail -f $LOG_FILE"
    echo "==============================="
  else
    echo "  启动失败，请查看日志: $LOG_FILE"
    rm -f "$PID_FILE"
    exit 1
  fi
}

# 主入口
case "${1}" in
  stop)
    stop_server
    ;;
  restart)
    start_server
    ;;
  status)
    check_status
    ;;
  *)
    start_server
    ;;
esac

@echo off
chcp 65001 >nul

echo 🚀 启动 gRPC 双向通信服务器...
echo 🌐 服务器地址: localhost:50051
echo 📊 功能: 支持多客户端连接和双向命令执行
echo.

echo ✅ 检查依赖...
where go >nul 2>&1
if errorlevel 1 (
    echo ❌ Go 环境未找到，请先安装 Go
    pause
    exit /b 1
)

echo ✅ 编译并启动服务器...
go run server/main.go

if errorlevel 1 (
    echo ❌ 服务器启动失败，请检查错误信息
    pause
    exit /b 1
)
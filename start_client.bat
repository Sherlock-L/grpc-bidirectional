@echo off
chcp 65001 >nul

if "%1"=="" (
    echo ❌ 用法: %0 客户端名称 [服务器地址]
    echo 📍 示例: %0 my-client localhost:50051
    pause
    exit /b 1
)

set SERVER_ADDR=localhost:50051
if not "%2"=="" set SERVER_ADDR=%2

echo 🚀 启动客户端: %1
echo 🌐 服务器: %SERVER_ADDR%
echo.

go run client/main.go %1 %SERVER_ADDR%

pause
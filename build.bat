@echo off
chcp 65001 >nul

echo 🔨 构建 gRPC 双向通信项目...

echo ✅ 检查依赖...
where go >nul 2>&1
if errorlevel 1 (
    echo ❌ Go 环境未找到，请先安装 Go
    pause
    exit /b 1
)

echo 📦 下载依赖...
go mod tidy

if errorlevel 1 (
    echo ❌ 依赖下载失败
    pause
    exit /b 1
)

echo 🔧 生成 protobuf 代码...
call scripts\generate.bat

if errorlevel 1 (
    echo ❌ protobuf 代码生成失败
    pause
    exit /b 1
)

echo 🏗️ 编译项目...

echo 📄 编译服务器...
go build -o bin\server.exe server/main.go

if errorlevel 1 (
    echo ❌ 服务器编译失败
    pause
    exit /b 1
)

echo 📄 编译客户端...
go build -o bin\client.exe client/main.go

if errorlevel 1 (
    echo ❌ 客户端编译失败
    pause
    exit /b 1
)

echo ✅ 项目构建完成!
echo 📁 可执行文件位置: bin\
dir bin\

echo.
echo 🚀 使用说明:
echo   📁 bin\server.exe - 启动服务器 (端口 50051)
echo   📁 bin\client.exe 客户端名 - 启动客户端
echo   📋 start_server.bat - 直接启动服务器
echo   📋 start_client.bat 客户端名 - 直接启动客户端

pause
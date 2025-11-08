@echo off
chcp 65001 >nul
echo 🔧 生成 Go 代码从 protobuf...

echo ✅ 检查依赖...
where go >nul 2>&1
if errorlevel 1 (
    echo ❌ Go 环境未找到，请先安装 Go
    pause
    exit /b 1
)

:: 设置 GOPATH
set GOPATH=%USERPROFILE%\go
set PATH=%GOPATH%\bin;%PATH%

:: 检查 protoc 工具
echo 📦 检查 protoc 工具...
where protoc >nul 2>&1
if errorlevel 1 (
    echo ⚠️  protoc 未找到，请确保已安装 protoc
    echo 📖 安装参考: https://grpc.io/docs/protoc-installation/
    echo 🔗 或从 GitHub 下载: https://github.com/protocolbuffers/protobuf/releases
    pause
    exit /b 1
)

:: 安装必要的工具
echo 📦 安装 protoc 插件...
go install google.golang.org/protobuf/cmd/protoc-gen-go@latest
go install google.golang.org/grpc/cmd/protoc-gen-go-grpc@latest

:: 清理旧的生成文件
echo 🧹 清理旧文件...
if exist "bidirectional" rmdir /s /q bidirectional >nul 2>&1
if exist "proto\bidirectional" rmdir /s /q proto\bidirectional >nul 2>&1

:: 生成代码
echo 🔨 生成代码...
protoc ^
    --go_out=. ^
    --go-grpc_out=. ^
    --proto_path=proto ^
    proto/bidirectional.proto

if errorlevel 1 (
    echo ❌ 代码生成失败!
    echo 📖 请检查 protoc 是否安装正确
    pause
    exit /b 1
)

:: 移动生成的文件到正确位置
if exist "bidirectional" (
    if not exist "proto\bidirectional" mkdir proto\bidirectional
    move bidirectional\*.pb.go proto\bidirectional\ >nul 2>&1
    rmdir bidirectional >nul 2>&1
    echo ✅ protobuf 文件已生成到: proto\bidirectional
) else (
    echo ❌ 未找到生成的代码文件
    pause
    exit /b 1
)

echo ✅ 代码生成完成!
dir proto\bidirectional

echo.
echo 📋 项目结构:
echo   📁 proto/bidirectional/
echo     📄 bidirectional.pb.go      - Protobuf 消息定义
echo     📄 bidirectional_grpc.pb.go - gRPC 服务定义
echo.
echo 🚀 下一步:
echo   1. 运行 start_server.bat 启动服务器
echo   2. 运行 start_client.bat 客户端名 启动客户端
echo.

pause
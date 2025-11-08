# gRPC 双向通信项目

一个基于 gRPC 的双向通信系统，支持服务器与多个客户端之间的实时通信和命令执行。

## 🚀 项目特性

- **双向通信**: 服务器和客户端可以互相发送消息
- **多客户端支持**: 支持多个客户端同时连接
- **远程命令执行**: 服务器可以向客户端发送系统命令
- **心跳机制**: 自动检测客户端连接状态
- **Windows 支持**: 针对 Windows 系统优化

## 📁 项目结构

```
grpc-bidirectional/
├── proto/                    # Protobuf 定义
│   ├── bidirectional.proto   # 协议定义
│   └── bidirectional/        # 生成的代码
├── server/                   # 服务器代码
│   └── main.go
├── client/                   # 客户端代码
│   └── main.go
├── scripts/                  # 构建脚本
│   └── generate.bat
├── bin/                     # 编译输出
├── start_server.bat         # 服务器启动脚本
├── start_client.bat         # 客户端启动脚本
├── build.bat                # 项目构建脚本
└── go.mod                   # Go 模块定义
```

## 🛠️ 快速开始

### 1. 环境要求

- Go 1.16+
- protoc 编译器

### 2. 安装依赖

```bash
# 安装 protoc
# 从 https://github.com/protocolbuffers/protobuf/releases 下载 protoc
# 或使用包管理器安装

# 安装 Go 插件
go install google.golang.org/protobuf/cmd/protoc-gen-go@latest
go install google.golang.org/grpc/cmd/protoc-gen-go-grpc@latest
```

### 3. 构建项目

运行一键构建脚本：

```bash
build.bat
```

### 4. 启动服务

**启动服务器：**
```bash
start_server.bat
# 或直接运行
bin\server.exe
```

**启动客户端：**
```bash
start_client.bat my-client
# 或直接运行
bin\client.exe my-client
```

## 📋 使用说明

### 服务器功能

1. **查看已连接客户端** - 显示所有连接的客户端信息
2. **广播消息** - 向所有客户端发送消息
3. **发送命令** - 向特定客户端发送系统命令
4. **状态监控** - 实时显示连接状态

### 支持的命令

- `dir` - 查看目录
- `ipconfig` - 网络配置
- `tasklist` - 进程列表
- `whoami` - 当前用户
- `systeminfo` - 系统信息
- 其他 Windows 命令

## 🔧 开发说明

### 生成 Protobuf 代码

```bash
scripts\generate.bat
```

### 项目配置

- **服务器端口**: 50051
- **心跳间隔**: 30秒
- **连接超时**: 自动处理

## 🐛 故障排除

### 常见问题

1. **protoc 未找到**
   - 下载 protoc 并添加到 PATH
   - 或指定 protoc 路径

2. **端口被占用**
   - 检查 50051 端口是否被占用
   - 修改服务器端口

3. **依赖下载失败**
   - 设置 GOPROXY: `go env -w GOPROXY=https://goproxy.cn,direct`

## 📄 协议说明

项目使用双向流式 gRPC 协议：

- `ClientMessage`: 客户端到服务器的消息
- `ServerMessage`: 服务器到客户端的消息

支持的消息类型：
- 注册请求
- 命令请求/响应
- 心跳消息
- 文本消息

## 🤝 贡献

欢迎提交 Issue 和 Pull Request！
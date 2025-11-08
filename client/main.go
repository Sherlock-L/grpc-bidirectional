package main

import (
	"bufio"
	"context"
	"fmt"
	"log"
	"net"
	"os"
	"os/exec"
	"runtime"
	"strings"
	"time"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
	"grpc-bidirectional/proto/bidirectional"
)

type client struct {
	clientID   string
	clientName string
	conn       *grpc.ClientConn
	service    bidirectional.BidirectionalServiceClient
	stream     bidirectional.BidirectionalService_CommunicateClient
}

func getLocalIP() (string, error) {
	// 获取本机IP地址
	conn, err := net.Dial("udp", "8.8.8.8:80")
	if err != nil {
		return "", err
	}
	defer conn.Close()

	localAddr := conn.LocalAddr().(*net.UDPAddr)
	return localAddr.IP.String(), nil
}

func newClient(serverAddr, clientName string) (*client, error) {
	conn, err := grpc.Dial(serverAddr, grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		return nil, err
	}

	service := bidirectional.NewBidirectionalServiceClient(conn)
	stream, err := service.Communicate(context.Background())
	if err != nil {
		conn.Close()
		return nil, err
	}

	clientID := fmt.Sprintf("%s-%d", clientName, time.Now().UnixNano())

	// 获取本地IP
	clientIP, err := getLocalIP()
	if err != nil {
		clientIP = "unknown"
		log.Printf("⚠️ 无法获取本地IP: %v", err)
	}

	c := &client{
		clientID:   clientID,
		clientName: clientName,
		conn:       conn,
		service:    service,
		stream:     stream,
	}

	// 发送注册消息
	registerMsg := &bidirectional.ClientMessage{
		ClientId: clientID,
		Content: &bidirectional.ClientMessage_Register{
			Register: &bidirectional.RegisterRequest{
				ClientName:   clientName,
				ClientIp:     clientIP, // 上报客户端IP
				Capabilities: getSystemCapabilities(),
			},
		},
	}

	if err := stream.Send(registerMsg); err != nil {
		conn.Close()
		return nil, err
	}

	log.Printf("✅ 客户端注册成功:")
	log.Printf("   📛 名称: %s", clientName)
	log.Printf("   🌐 IP: %s", clientIP)
	log.Printf("   🆔 ID: %s", clientID)
	log.Printf("   🎯 服务器: %s", serverAddr)

	return c, nil
}

func getSystemCapabilities() []string {
	capabilities := []string{"file_operations", "system_info"}
	if runtime.GOOS == "windows" {
		capabilities = append(capabilities, "windows_commands")
	} else {
		capabilities = append(capabilities, "unix_commands")
	}
	return capabilities
}

func (c *client) start() error {
	defer c.conn.Close()

	// 启动心跳
	go c.sendHeartbeats()
	
	// 启动用户输入处理
	go c.handleUserInput()

	log.Printf("📡 开始监听服务器消息...")

	// 处理服务器消息
	for {
		msg, err := c.stream.Recv()
		if err != nil {
			log.Printf("❌ 接收消息错误: %v", err)
			// 不再直接退出，而是尝试重新连接或继续运行
			log.Printf("⚠️ 连接异常，但客户端将继续运行")
			
			// 等待一段时间后继续尝试
			time.Sleep(5 * time.Second)
			continue
		}

		switch content := msg.Content.(type) {
		case *bidirectional.ServerMessage_Message:
			fmt.Printf("\n📨 服务器消息: %s\n", content.Message)

		case *bidirectional.ServerMessage_Command:
			fmt.Printf("\n🎯 收到命令请求: %s\n", content.Command.CommandId)
			go c.handleCommand(content.Command)

		default:
			fmt.Printf("\n❓ 收到未知消息类型\n")
		}
	}
}

// 处理用户输入
func (c *client) handleUserInput() {
	scanner := bufio.NewScanner(os.Stdin)
	
	for {
		fmt.Print("💬 输入消息给服务器 (输入 'quit' 退出): ")
		if !scanner.Scan() {
			break
		}
		
		input := strings.TrimSpace(scanner.Text())
		
		if input == "" {
			continue
		}
		
		if strings.ToLower(input) == "quit" {
			fmt.Println("👋 退出客户端")
			os.Exit(0)
		}
		
		// 发送消息到服务器
		msg := &bidirectional.ClientMessage{
			Content: &bidirectional.ClientMessage_Message{
				Message: input,
			},
		}
		
		if err := c.stream.Send(msg); err != nil {
			fmt.Printf("❌ 发送消息失败: %v\n", err)
		} else {
			fmt.Printf("✅ 消息已发送到服务器: %s\n", input)
		}
	}
}

func (c *client) handleCommand(cmd *bidirectional.CommandRequest) {
	fmt.Printf("💻 执行命令: %s\n", cmd.Command)

	// 防止异常崩溃
	defer func() {
		if r := recover(); r != nil {
			fmt.Printf("⚠️ 命令执行出现异常，但客户端继续运行: %v\n", r)
			// 发送错误响应
			response := &bidirectional.ClientMessage{
				Content: &bidirectional.ClientMessage_Response{
					Response: &bidirectional.CommandResponse{
						CommandId: cmd.CommandId,
						Success:   false,
						Output:    "",
						Error:     fmt.Sprintf("命令执行异常: %v", r),
					},
				},
			}
			if err := c.stream.Send(response); err != nil {
				fmt.Printf("❌ 发送异常响应失败: %v\n", err)
			}
		}
	}()

	var output string
	var err error

	// Windows 命令处理
	if runtime.GOOS == "windows" {
		switch strings.ToLower(cmd.Command) {
		case "dir":
			output, err = executeCommand("cmd", "/c", "dir")
		case "ipconfig":
			output, err = executeCommand("cmd", "/c", "ipconfig")
		case "netstat":
			output, err = executeCommand("cmd", "/c", "netstat -an")
		case "tasklist":
			output, err = executeCommand("cmd", "/c", "tasklist")
		case "whoami":
			output, err = executeCommand("cmd", "/c", "whoami")
		case "systeminfo":
			output, err = executeCommand("cmd", "/c", "systeminfo")
		case "echo", "ping", "net", "type":
			// 直接执行这些命令
			output, err = executeCommand("cmd", "/c", cmd.Command)
		default:
			// 尝试直接执行命令
			if strings.Contains(cmd.Command, " ") {
				parts := strings.Split(cmd.Command, " ")
				output, err = executeCommand(parts[0], parts[1:]...)
			} else {
				output, err = executeCommand(cmd.Command)
			}
		}
	} else {
		// Linux/Mac 命令处理
		switch cmd.Command {
		case "ls":
			output, err = executeCommand("ls", "-l")
		case "pwd":
			output, err = executeCommand("pwd")
		case "date":
			output, err = executeCommand("date")
		case "whoami":
			output, err = executeCommand("whoami")
		case "uname":
			output, err = executeCommand("uname", "-a")
		case "ps":
			output, err = executeCommand("ps", "aux")
		default:
			// 尝试直接执行命令
			output, err = executeCommand("sh", "-c", cmd.Command)
		}
	}

	response := &bidirectional.ClientMessage{
		Content: &bidirectional.ClientMessage_Response{
			Response: &bidirectional.CommandResponse{
				CommandId: cmd.CommandId,
				Success:   err == nil,
				Output:    output,
				Error:     "",
			},
		},
	}

	if err != nil {
		response.GetResponse().Error = err.Error()
		fmt.Printf("❌ 命令执行失败: %v\n", err)
	} else {
		fmt.Printf("✅ 命令执行成功，输出长度: %d 字符\n", len(output))
		if len(output) > 500 {
			fmt.Printf("📋 输出 (前500字符):\n%s...\n", output[:500])
		} else if len(output) > 0 {
			fmt.Printf("📋 输出:\n%s\n", output)
		} else {
			fmt.Printf("📋 命令执行完成，无输出\n")
		}
	}

	if err := c.stream.Send(response); err != nil {
		fmt.Printf("❌ 发送响应失败: %v\n", err)
	}
}

func executeCommand(name string, arg ...string) (string, error) {
	cmd := exec.Command(name, arg...)
	
	// 设置UTF-8编码环境（Windows下需要）
	if runtime.GOOS == "windows" {
		cmd.Env = append(os.Environ(), "PYTHONIOENCODING=utf-8")
	}
	
	output, err := cmd.CombinedOutput()
	
	// 简化UTF-8处理：直接使用Go的字符串转换，但添加清理
	outputStr := string(output)
	
	// 如果字符串包含非UTF-8字符，进行清理
	cleanedStr := cleanUTF8(outputStr)
	
	return cleanedStr, err
}

// 清理字符串中的非UTF-8字符
func cleanUTF8(s string) string {
	// 将字符串转换为rune切片，再转回字符串
	// 这样可以自动过滤掉无效的UTF-8序列
	runes := []rune(s)
	
	// 检查是否有无效字符（通常是UTF-8替换字符）
	for i, r := range runes {
		if r == '\ufffd' { // Unicode替换字符
			// 用空格替换无效字符
			runes[i] = ' '
		}
	}
	
	return string(runes)
}

func (c *client) sendHeartbeats() {
	ticker := time.NewTicker(30 * time.Second)
	defer ticker.Stop()

	for {
		select {
		case <-ticker.C:
			heartbeat := &bidirectional.ClientMessage{
				Content: &bidirectional.ClientMessage_Heartbeat{
					Heartbeat: &bidirectional.Heartbeat{
						Timestamp: time.Now().Unix(),
					},
				},
			}

			if err := c.stream.Send(heartbeat); err != nil {
				log.Printf("❌ 发送心跳失败: %v", err)
				return
			}
			log.Printf("💓 心跳已发送")
		}
	}
}

func main() {
	if len(os.Args) < 2 {
		fmt.Println("用法: client <客户端名称> [服务器地址]")
		fmt.Println("示例: client my-client localhost:50051")
		os.Exit(1)
	}

	clientName := os.Args[1]
	serverAddr := "localhost:50051"
	if len(os.Args) > 2 {
		serverAddr = os.Args[2]
	}

	fmt.Printf("🚀 启动客户端: %s, 连接服务器: %s\n", clientName, serverAddr)

	client, err := newClient(serverAddr, clientName)
	if err != nil {
		log.Fatalf("❌ 创建客户端失败: %v", err)
	}

	if err := client.start(); err != nil {
		log.Fatalf("❌ 客户端运行失败: %v", err)
	}
}

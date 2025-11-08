package main

import (
	"bufio"
	"fmt"
	"log"
	"net"
	"os"
	"strings"
	"sync"
	"time"

	"grpc-bidirectional/proto/bidirectional"
	"google.golang.org/grpc"
	"google.golang.org/grpc/peer"
)

type server struct {
	bidirectional.UnimplementedBidirectionalServiceServer
	clients    sync.Map // map[string]*clientConnection
	mu         sync.RWMutex
}

type clientConnection struct {
	stream bidirectional.BidirectionalService_CommunicateServer
	id     string
	name   string
	ip     string
}

func (s *server) Communicate(stream bidirectional.BidirectionalService_CommunicateServer) error {
	// 获取客户端连接信息
	peerInfo, ok := peer.FromContext(stream.Context())
	var clientIP string
	if ok {
		clientIP = peerInfo.Addr.String()
	} else {
		clientIP = "unknown"
	}

	// 等待客户端注册
	firstMsg, err := stream.Recv()
	if err != nil {
		return err
	}

	// 验证第一条消息必须是注册消息
	register := firstMsg.GetRegister()
	if register == nil {
		return fmt.Errorf("first message must be registration")
	}

	clientID := fmt.Sprintf("client-%d", time.Now().UnixNano())
	conn := &clientConnection{
		stream: stream,
		id:     clientID,
		name:   register.ClientName,
		ip:     register.ClientIp, // 使用客户端上报的IP
	}

	// 注册客户端
	s.clients.Store(clientID, conn)

	// 打印详细的注册信息
	log.Printf("🚀 客户端注册成功:")
	log.Printf("   📛 名称: %s", register.ClientName)
	log.Printf("   🌐 IP地址: %s (连接IP: %s)", register.ClientIp, clientIP)
	log.Printf("   🆔 客户端ID: %s", clientID)
	log.Printf("   💪 能力: %v", register.Capabilities)
	log.Printf("   📊 当前连接数: %d", s.getClientCount())

	// 清理函数
	defer func() {
		s.clients.Delete(clientID)
		log.Printf("❌ 客户端断开: %s (%s) - IP: %s", conn.name, clientID, conn.ip)
		log.Printf("📊 剩余连接数: %d", s.getClientCount())
	}()

	// 发送欢迎消息
	welcomeMsg := &bidirectional.ServerMessage{
		Content: &bidirectional.ServerMessage_Message{
			Message: fmt.Sprintf("欢迎 %s! 你已成功连接到服务器", register.ClientName),
		},
	}
	if err := stream.Send(welcomeMsg); err != nil {
		return err
	}

	// 处理客户端消息
	for {
		msg, err := stream.Recv()
		if err != nil {
			log.Printf("📡 客户端 %s 连接断开: %v", conn.name, err)
			return err
		}

		// 添加异常处理，防止服务端崩溃
		func() {
			defer func() {
				if r := recover(); r != nil {
					log.Printf("⚠️ 处理客户端消息时出现异常，但服务端继续运行: %v", r)
				}
			}()

			switch content := msg.Content.(type) {
			case *bidirectional.ClientMessage_Response:
				// 处理命令响应
				s.handleCommandResponse(content.Response, conn)
			case *bidirectional.ClientMessage_Heartbeat:
				// 处理心跳
				log.Printf("💓 收到来自 %s (%s) 的心跳", conn.name, conn.ip)
			case *bidirectional.ClientMessage_Message:
				// 处理客户端消息
				log.Printf("💬 收到来自 %s (%s) 的消息: %s", conn.name, conn.ip, content.Message)
				
				// 可以在这里添加消息处理逻辑，比如广播给其他客户端
				fmt.Printf("📨 客户端消息: %s\n", content.Message)
			default:
				log.Printf("❓ 收到未知消息类型从 %s", conn.name)
			}
		}()
	}
}

func (s *server) getClientCount() int {
	count := 0
	s.clients.Range(func(key, value interface{}) bool {
		count++
		return true
	})
	return count
}

func (s *server) handleCommandResponse(response *bidirectional.CommandResponse, conn *clientConnection) {
	log.Printf("📨 收到命令响应从客户端 %s (IP: %s):", conn.name, conn.ip)
	log.Printf("   🆔 命令ID: %s", response.CommandId)
	if response.Success {
		log.Printf("   ✅ 执行成功")
		log.Printf("   📋 输出:\n%s", response.Output)
	} else {
		log.Printf("   ❌ 执行失败: %s", response.Error)
	}
}

// 向所有客户端广播消息
func (s *server) BroadcastMessage(message string) int {
	broadcastMsg := &bidirectional.ServerMessage{
		Content: &bidirectional.ServerMessage_Message{
			Message: message,
		},
	}

	count := 0
	s.clients.Range(func(key, value interface{}) bool {
		conn := value.(*clientConnection)
		if err := conn.stream.Send(broadcastMsg); err != nil {
			log.Printf("❌ 广播消息失败到 %s: %v", conn.name, err)
		} else {
			count++
		}
		return true
	})
	return count
}

// 向特定客户端发送命令
func (s *server) SendCommandToClient(clientID, command string) error {
	connInterface, ok := s.clients.Load(clientID)
	if !ok {
		return fmt.Errorf("客户端未找到: %s", clientID)
	}

	conn := connInterface.(*clientConnection)
	commandID := fmt.Sprintf("cmd-%d", time.Now().UnixNano())

	cmdMsg := &bidirectional.ServerMessage{
		Content: &bidirectional.ServerMessage_Command{
			Command: &bidirectional.CommandRequest{
				CommandId: commandID,
				Command:   command,
				Parameters: map[string]string{
					"timestamp": time.Now().Format(time.RFC3339),
				},
			},
		},
	}

	if err := conn.stream.Send(cmdMsg); err != nil {
		return err
	}

	log.Printf("📤 已发送命令到 %s (IP: %s): %s", conn.name, conn.ip, command)
	return nil
}

// 获取已连接的客户端列表
func (s *server) GetConnectedClients() []map[string]string {
	var clients []map[string]string
	s.clients.Range(func(key, value interface{}) bool {
		conn := value.(*clientConnection)
		clientInfo := map[string]string{
			"id":   conn.id,
			"name": conn.name,
			"ip":   conn.ip,
		}
		clients = append(clients, clientInfo)
		return true
	})
	return clients
}

func main() {
	lis, err := net.Listen("tcp", ":50051")
	if err != nil {
		log.Fatalf("❌ 监听失败: %v", err)
	}

	s := grpc.NewServer()
	bidirectionalServer := &server{}
	bidirectional.RegisterBidirectionalServiceServer(s, bidirectionalServer)

	log.Printf("🚀 gRPC 服务器启动在 :50051")
	log.Printf("📊 等待客户端连接...")

	// 启动一个goroutine来处理服务器端的主动操作
	go startServerCLI(bidirectionalServer)

	if err := s.Serve(lis); err != nil {
		log.Fatalf("❌ 服务启动失败: %v", err)
	}
}

// 简单的CLI让服务端可以主动操作
func startServerCLI(server *server) {
	time.Sleep(2 * time.Second) // 等待服务器启动

	scanner := bufio.NewScanner(os.Stdin)

	for {
		fmt.Println("\n" + strings.Repeat("=", 50))
		fmt.Println("🎮 服务器控制台")
		fmt.Println(strings.Repeat("=", 50))
		fmt.Println("1. 查看已连接客户端")
		fmt.Println("2. 广播消息")
		fmt.Println("3. 向客户端发送命令")
		fmt.Println("4. 刷新状态")
		fmt.Println("5. 退出")
		fmt.Print("请选择操作: ")

		scanner.Scan()
		choice := strings.TrimSpace(scanner.Text())

		switch choice {
		case "1":
			clients := server.GetConnectedClients()
			fmt.Printf("\n📊 已连接客户端 (%d 个):\n", len(clients))
			for i, client := range clients {
				fmt.Printf("%d. 📛 %s\n", i+1, client["name"])
				fmt.Printf("   🌐 IP: %s\n", client["ip"])
				fmt.Printf("   🆔 ID: %s\n", client["id"])
				fmt.Println()
			}

		case "2":
			fmt.Print("💬 输入要广播的消息: ")
			scanner.Scan()
			message := strings.TrimSpace(scanner.Text())
			if message == "" {
				fmt.Println("❌ 消息不能为空")
				break
			}
			count := server.BroadcastMessage(message)
			fmt.Printf("✅ 消息已广播到 %d 个客户端\n", count)

		case "3":
			clients := server.GetConnectedClients()
			if len(clients) == 0 {
				fmt.Println("❌ 没有已连接的客户端")
				break
			}

			fmt.Println("👥 选择客户端:")
			for i, client := range clients {
				fmt.Printf("%d. %s (IP: %s)\n", i+1, client["name"], client["ip"])
			}

			fmt.Print("请输入客户端编号: ")
			scanner.Scan()
			var clientChoice int
			fmt.Sscan(scanner.Text(), &clientChoice)

			if clientChoice < 1 || clientChoice > len(clients) {
				fmt.Println("❌ 无效选择")
				break
			}

			clientID := clients[clientChoice-1]["id"]
			clientName := clients[clientChoice-1]["name"]

			fmt.Print("💻 输入要执行的命令 (如 'dir', 'ipconfig', 'echo Hello'): ")
			scanner.Scan()
			command := strings.TrimSpace(scanner.Text())
			if command == "" {
				fmt.Println("❌ 命令不能为空")
				break
			}

			if err := server.SendCommandToClient(clientID, command); err != nil {
				fmt.Printf("❌ 发送命令失败: %v\n", err)
			} else {
				fmt.Printf("✅ 命令已发送到客户端: %s\n", clientName)
			}

		case "4":
			clients := server.GetConnectedClients()
			fmt.Printf("📊 当前状态: %d 个客户端连接\n", len(clients))

		case "5":
			fmt.Println("👋 退出服务器控制台")
			return

		default:
			fmt.Println("❌ 无效选择")
		}
	}
}
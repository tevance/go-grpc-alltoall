package main

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"net"
	"os"
	"sync"
	"time"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"

	roundpb "go-grpc-alltoall/go-grpc-alltoall/proto"
)

type Config struct {
	Nodes    []NodeConfig `json:"nodes"`
	MainNode string       `json:"main_node"`
}

type NodeConfig struct {
	ID   string `json:"id"`
	IP   string `json:"ip"`
	Port string `json:"port"`
}

type server struct {
	roundpb.UnimplementedRoundServiceServer
}

var (
	isMainNode   bool
	totalNodes   int
	doneCount    int
	mu           sync.Mutex
	roundStart   time.Time
	config       Config
	id           string
	mainNodeAddr string
)

func (s *server) SendMessage(ctx context.Context, msg *roundpb.RoundMessage) (*roundpb.Ack, error) {
	log.Printf("[%s] Received message from %s: %s", id, msg.From, msg.Content)
	return &roundpb.Ack{Ok: true}, nil
}

func (s *server) NotifyDone(ctx context.Context, msg *roundpb.DoneMessage) (*roundpb.Ack, error) {
	mu.Lock()
	defer mu.Unlock()

	doneCount++
	log.Printf("[main] Received DONE from %s (%d/%d)", msg.From, doneCount, totalNodes-1)

	if doneCount == totalNodes-1 {
		duration := time.Since(roundStart)
		log.Printf("[main] All nodes done. Total round duration: %.2f ms", float64(duration.Milliseconds()))
	}

	return &roundpb.Ack{Ok: true}, nil
}

func loadConfig(path string) Config {
	file, err := os.ReadFile(path)
	if err != nil {
		log.Fatalf("Failed to read config: %v", err)
	}

	var cfg Config
	if err := json.Unmarshal(file, &cfg); err != nil {
		log.Fatalf("Failed to parse config: %v", err)
	}
	return cfg
}

func startServer(listenAddr string, wg *sync.WaitGroup) {
	defer wg.Done()

	lis, err := net.Listen("tcp", listenAddr)
	if err != nil {
		log.Fatalf("[%s] Failed to listen on %s: %v", id, listenAddr, err)
	}
	s := grpc.NewServer()
	roundpb.RegisterRoundServiceServer(s, &server{})

	log.Printf("[%s] Server listening on %s", id, listenAddr)
	if err := s.Serve(lis); err != nil {
		log.Fatalf("[%s] Server failed: %v", id, err)
	}
}

func sendMessages() {
	if isMainNode {
		roundStart = time.Now()
		log.Printf("[main] Round started...")
	}

	for _, peer := range config.Nodes {
		if peer.ID == id {
			continue
		}

		target := fmt.Sprintf("%s:%s", peer.IP, peer.Port)
		conn, err := grpc.Dial(target, grpc.WithTransportCredentials(insecure.NewCredentials()))
		if err != nil {
			log.Printf("[%s] Failed to connect to %s: %v", id, target, err)
			continue
		}
		client := roundpb.NewRoundServiceClient(conn)

		msg := fmt.Sprintf("Hello %s from %s", peer.ID, id)
		sendStart := time.Now()
		_, err = client.SendMessage(context.Background(), &roundpb.RoundMessage{
			From:    id,
			Content: msg,
		})
		sendDuration := time.Since(sendStart)
		conn.Close()

		if err != nil {
			log.Printf("[%s] Send to %s failed: %v", id, peer.ID, err)
		} else {
			log.Printf("[%s] Sent to %s: %s (%.2f ms)", id, peer.ID, msg, float64(sendDuration.Microseconds())/1000)
		}
		time.Sleep(300 * time.Millisecond)
	}

	if !isMainNode {
		conn, err := grpc.Dial(mainNodeAddr, grpc.WithTransportCredentials(insecure.NewCredentials()))
		if err != nil {
			log.Printf("[%s] Could not connect to main node: %v", id, err)
			return
		}
		defer conn.Close()

		client := roundpb.NewRoundServiceClient(conn)
		_, err = client.NotifyDone(context.Background(), &roundpb.DoneMessage{From: id})
		if err != nil {
			log.Printf("[%s] Failed to notify main node: %v", id, err)
		} else {
			log.Printf("[%s] Reported DONE to main node", id)
		}
	}
}

func main() {
	if len(os.Args) < 2 {
		log.Fatalf("Usage: ./node <node_id>")
	}
	id = os.Args[1]

	config = loadConfig("config.json")
	totalNodes = len(config.Nodes)
	mainNodeAddr = config.MainNode

	for _, n := range config.Nodes {
		if n.ID == id && fmt.Sprintf("%s:%s", n.IP, n.Port) == config.MainNode {
			isMainNode = true
		}
	}

	var wg sync.WaitGroup
	wg.Add(1)
	listenAddr := ""
	for _, n := range config.Nodes {
		if n.ID == id {
			listenAddr = fmt.Sprintf("%s:%s", n.IP, n.Port)
			break
		}
	}
	go startServer(listenAddr, &wg)

	// Give servers time to start
	time.Sleep(2 * time.Second)
	sendMessages()

	wg.Wait()
}

package main

import (
	"context"
	"encoding/json"
	"fmt"
	"io/ioutil"
	"log"
	"net"
	"os"
	"sync"
	"time"

	roundpb "go-grpc-alltoall/go-grpc-alltoall/proto"

	"google.golang.org/grpc"
)

type Node struct {
	ID   string `json:"id"`
	IP   string `json:"ip"`
	Port string `json:"port"`
}

type Config struct {
	Nodes []Node `json:"nodes"`
}

type server struct {
	roundpb.UnimplementedRoundServiceServer
	id string
}

func (s *server) SendMessage(ctx context.Context, msg *roundpb.RoundMessage) (*roundpb.Ack, error) {
	log.Printf("[%s] Received message from %s: %s", s.id, msg.From, msg.Content)
	return &roundpb.Ack{Ok: true}, nil
}

func startServer(id, addr string, wg *sync.WaitGroup) {
	defer wg.Done()
	lis, err := net.Listen("tcp", addr)
	if err != nil {
		log.Fatalf("[%s] failed to listen: %v", id, err)
	}

	grpcServer := grpc.NewServer()
	roundpb.RegisterRoundServiceServer(grpcServer, &server{id: id})
	log.Printf("[%s] Server listening at %s", id, addr)
	grpcServer.Serve(lis)
}

func sendMessages(id string, peers []Node) {
	for _, peer := range peers {
		addr := fmt.Sprintf("%s:%s", peer.IP, peer.Port)
		conn, err := grpc.Dial(addr, grpc.WithInsecure())
		if err != nil {
			log.Printf("[%s] Could not connect to %s: %v", id, peer.ID, err)
			continue
		}
		client := roundpb.NewRoundServiceClient(conn)

		for i := 1; i <= 2; i++ {
			msg := fmt.Sprintf("Hello %s from %s [msg %d]", peer.ID, id, i)
			_, err := client.SendMessage(context.Background(), &roundpb.RoundMessage{
				From:    id,
				Content: msg,
			})
			if err != nil {
				log.Printf("[%s] Send to %s failed: %v", id, peer.ID, err)
			} else {
				log.Printf("[%s] Sent to %s: %s", id, peer.ID, msg)
			}
			time.Sleep(300 * time.Millisecond)
		}

		conn.Close()
	}
}

func main() {
	if len(os.Args) < 2 {
		log.Fatalf("Usage: go run node/main.go <node_id>")
	}
	nodeID := os.Args[1]

	cfgBytes, err := ioutil.ReadFile("config.json")
	if err != nil {
		log.Fatalf("Failed to read config.json: %v", err)
	}

	var cfg Config
	if err := json.Unmarshal(cfgBytes, &cfg); err != nil {
		log.Fatalf("Failed to parse config: %v", err)
	}

	var myNode Node
	var peers []Node
	for _, n := range cfg.Nodes {
		if n.ID == nodeID {
			myNode = n
		} else {
			peers = append(peers, n)
		}
	}

	if myNode.ID == "" {
		log.Fatalf("Node %s not found in config", nodeID)
	}

	var wg sync.WaitGroup
	wg.Add(1)
	go startServer(myNode.ID, myNode.IP+":"+myNode.Port, &wg)

	// Give time for all nodes to start
	time.Sleep(3 * time.Second)

	// Every node sends messages to all others
	sendMessages(myNode.ID, peers)

	wg.Wait()
}

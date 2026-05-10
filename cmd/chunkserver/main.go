package main

import (
	"fmt"
	"gfs/common"
	"log"
	"net"
	"net/rpc"
	"os"
	"time"
)

const (
	ChunkSize         = 64 * 1024 * 1024 // 64MB
	StorageDir        = "./chunk_storage"
	HeartbeatInterval = 3 * time.Second
)

type ChunkServer struct {
	Address    string // 自己的地址，比如 "localhost:8001"
	MasterAddr string // Master 的地址
}

func (cs *ChunkServer) initStorage() {
	err := os.MkdirAll(StorageDir, 0755)
	if err != nil {
		log.Fatal(err)
	}
}
func (cs *ChunkServer) StartRPCServer() {
	listener, err := net.Listen("tcp", cs.Address)
	if err != nil {
		log.Fatal(err)
	}
	log.Printf("ChunkServer listening on %s\n", cs.Address)
	go rpc.Accept(listener)
}
func (cs *ChunkServer) Register() error {
	client, err := rpc.Dial("tcp", cs.MasterAddr)
	if err != nil {
		log.Print("cannot connect to master")
		return fmt.Errorf("cannot connect to master %v", err)
	}
	defer client.Close()
	args := &common.RegisterArgs{
		Address: cs.Address,
	}
	reply := &common.RegisterReply{}
	err = client.Call("Master.Register", args, reply)
	if err != nil {
		return fmt.Errorf("register failed: %v", err)
	}
	log.Println("Registered with Master successfully")
	return nil
}
func (cs *ChunkServer) SendHeartBeat() {
	for {
		time.Sleep(HeartbeatInterval)
		client, err := rpc.Dial("tcp", cs.MasterAddr)
		if err != nil {
			log.Printf("Heartbeat: cannot connect to master: %v", err)
			continue
		}
		args := &common.HeartbeatArgs{Address: cs.Address}
		reply := &common.HeartbeatReply{}
		err = client.Call("Master.HeartBeat", args, reply)
		client.Close()
		if err != nil {
			log.Printf("Heartbeat failed: %v", err)
		}
	}
}
func main() {
	if len(os.Args) < 3 {
		log.Fatal("Usage: chunkserver <address> <master_address>")
	}
	cs := &ChunkServer{
		Address:    os.Args[1],
		MasterAddr: os.Args[2],
	}
	cs.initStorage()
	cs.StartRPCServer()
	err := cs.Register()
	if err != nil {
		log.Fatal(err)
	}

	go cs.SendHeartBeat()
	select {}
}

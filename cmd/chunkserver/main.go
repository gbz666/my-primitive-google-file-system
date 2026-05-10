package main

import (
	"fmt"
	"gfs/common"
	"log"
	"net"
	"net/rpc"
	"os"
	"strings"
	"time"
)

type ChunkServer struct {
	Address    string // 自己的地址，比如 "localhost:8001"
	MasterAddr string // Master 的地址
}

var folder_name string

const (
	ChunkSize         = 64 * 1024 * 1024 // 64MB
	StorageDir        = "./chunk_storage"
	HeartbeatInterval = 3 * time.Second
)

func (cs *ChunkServer) initStorage() {
	folder_name = strings.ReplaceAll(cs.Address, ":", "_")
	folder_name = StorageDir + "/" + folder_name
	err := os.MkdirAll(folder_name, 0755)
	if err != nil {
		log.Fatal(err)
	}
}
func (cs *ChunkServer) StartRPCServer() {
	rpc.Register(cs)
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

func (cs *ChunkServer) WriteChunk(args *common.WriteChunkArgs, reply *common.WriteChunkReply) error {
	//感觉似乎不用标注文件名，可以理解为chunkhandle就是唯一标识符了
	chunkPath := fmt.Sprintf("%s/%d", folder_name, args.Handle)
	err := os.WriteFile(chunkPath, args.Data, 0644)
	if err != nil {
		log.Printf("[WriteChunk] handle=%d failed: %v", args.Handle, err)
		reply.OK = false
		return err
	}
	log.Printf("[WriteChunk] handle=%d size=%d bytes", args.Handle, len(args.Data))
	for _, addr := range args.Locations {
		if addr == cs.Address {
			continue // 跳过自己，已经存过了
		}

		// 通过 RPC 连到副本 chunkserver
		client, err := rpc.Dial("tcp", addr)
		if err != nil {
			log.Printf("[WriteChunk] cannot reach replica %s: %v", addr, err)
			reply.OK = false
			return err
		}

		// 转发同样的数据，但 Locations 置空
		// 这样副本收到后只存盘，不会再往下转发，避免死循环
		forwardArgs := &common.WriteChunkArgs{
			Handle:    args.Handle,
			Data:      args.Data,
			Locations: nil, // 关键：置空，副本不再转发
		}
		forwardReply := &common.WriteChunkReply{}
		err = client.Call("ChunkServer.WriteChunk", forwardArgs, forwardReply)
		client.Close()

		if err != nil || !forwardReply.OK {
			log.Printf("[WriteChunk] replica %s write failed", addr)
			reply.OK = false
			return fmt.Errorf("replica %s failed", addr)
		}
		log.Printf("[WriteChunk] forwarded to replica %s OK", addr)
	}
	reply.OK = true
	return nil
}
func (cs *ChunkServer) ReadChunk(args *common.ReadChunkArgs, reply *common.ReadChunkReply) error {
	//感觉似乎不用标注文件名，可以理解为chunkhandle就是唯一标识符了
	chunkPath := fmt.Sprintf("%s/%d", folder_name, args.Handle)
	data, err := os.ReadFile(chunkPath)
	if err != nil {
		log.Printf("[ReadChunk] handle=%d failed: %v", args.Handle, err)
		reply.OK = false
		return err
	}
	log.Printf("[ReadChunk] handle=%d size=%d bytes", args.Handle, len(data))
	reply.OK = true
	reply.Data = data
	return nil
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

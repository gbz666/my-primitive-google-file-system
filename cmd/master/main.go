package main

import (
	"gfs/common"
	"log"
	"net"
	"net/rpc"
	"time"
)

// Master 嵌入 common.MasterData，这样就能给它定义方法
type Master struct {
	common.MasterData
}

func (m *Master) Register(args *common.RegisterArgs, reply *common.RegisterReply) error {
	m.Mu.Lock()
	defer m.Mu.Unlock()

	server := &common.ServerStatus{
		Address:       args.Address,
		LastHeartbeat: time.Now().Unix(),
		IsDead:        false,
	}
	m.ChunkServers[args.Address] = server
	reply.OK = true
	return nil
}
func (m *Master) CreateFile(args *common.CreateArgs, reply *common.CreateReply) error {
	m.Mu.Lock()
	defer m.Mu.Unlock()

	log.Printf("[CreateFile] filename=%s\n", args.Filename)
	m.FileToChunks[args.Filename] = []common.ChunkHandle{}
	log.Printf("[CreateFile] current files: %v\n", m.FileToChunks)

	reply.OK = true
	return nil
}
func (m *Master) HeartBeat(args *common.HeartbeatArgs, reply *common.HeartbeatReply) error {
	m.Mu.Lock()
	defer m.Mu.Unlock()
	if server, ok := m.ChunkServers[args.Address]; ok {
		server.LastHeartbeat = time.Now().Unix()
		server.IsDead = false
		reply.OK = true
	} else {
		reply.OK = false
	}
	return nil
}
func (m *Master) GetLocation(args *common.GetLocArgs, reply *common.GetLocReply) error {
	m.Mu.Lock()
	defer m.Mu.Unlock()

	log.Printf("[GetLocation] filename=%s\n", args.Filename)
	ChunkIDs := m.FileToChunks[args.Filename]
	log.Printf("[GetLocation] chunkIDs=%v\n", ChunkIDs)

	reply.ChunkIDs = ChunkIDs
	reply.Locations = make(map[common.ChunkHandle][]string)
	for _, handle := range ChunkIDs {
		reply.Locations[handle] = m.Chunks[handle].LocationIDs
		log.Printf("[GetLocation] chunk %d locations=%v\n", handle, m.Chunks[handle].LocationIDs)
	}
	return nil
}
func main() {
	master := &Master{
		MasterData: common.MasterData{
			FileToChunks: make(map[string][]common.ChunkHandle),
			Chunks:       make(map[common.ChunkHandle]*common.ChunkInfo),
			ChunkServers: make(map[string]*common.ServerStatus),
		},
	}

	rpc.Register(master)
	listener, err := net.Listen("tcp", ":9000")
	if err != nil {
		log.Fatal(err)
	}
	log.Println("Master listening on :9000")
	rpc.Accept(listener)
}

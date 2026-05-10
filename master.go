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

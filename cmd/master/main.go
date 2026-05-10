package main

import (
	"fmt"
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
func (m *Master) AllocateChunk(args *common.AllocateChunkArgs, reply *common.AllocateChunkReply) error {
	m.Mu.Lock()
	defer m.Mu.Unlock()
	if _, ok := m.FileToChunks[args.Filename]; !ok {
		return fmt.Errorf("file %s does not exist", args.Filename)
	}
	var maxHandle common.ChunkHandle = 0
	for h := range m.Chunks {
		if h > maxHandle {
			maxHandle = h
		}
	}
	newHandle := maxHandle + 1
	var aliveServers []string
	var cnt = 0
	for addr, status := range m.ChunkServers {
		if !status.IsDead && cnt < 3 {
			cnt += 1
			aliveServers = append(aliveServers, addr)
		} else if cnt >= 3 {
			break
		}

	}

	primary := aliveServers[0]
	m.Chunks[newHandle] = &common.ChunkInfo{
		Handle:      newHandle,
		Version:     1,
		LocationIDs: aliveServers,
		PrimaryID:   primary,
	}
	m.FileToChunks[args.Filename] = append(m.FileToChunks[args.Filename], newHandle)

	log.Printf("[AllocateChunk] file=%s handle=%d replicas=%v primary=%s",
		args.Filename, newHandle, aliveServers, primary)

	// 返回给 client
	reply.Handle = newHandle
	reply.Primary = primary
	reply.Locations = aliveServers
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

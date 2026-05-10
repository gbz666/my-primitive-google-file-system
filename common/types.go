package common

import "sync"

// ChunkHandle 是给每个数据块分配的唯一 ID
type ChunkHandle int64

// MasterData 存储 Master 的全局状态
type MasterData struct {
	FileToChunks map[string][]ChunkHandle
	Chunks       map[ChunkHandle]*ChunkInfo
	ChunkServers map[string]*ServerStatus
	Mu           sync.RWMutex
}

// ChunkInfo 描述一个数据块的具体情况
type ChunkInfo struct {
	Handle      ChunkHandle
	Version     int
	LocationIDs []string
	PrimaryID   string
}

// ServerStatus 描述一个 ChunkServer 的状态
type ServerStatus struct {
	Address       string
	LastHeartbeat int64
	IsDead        bool
}

// ---- RPC 参数和返回值 ----

type RegisterArgs struct {
	Address string
}

type RegisterReply struct {
	OK bool
}

type GetLocArgs struct {
	Filename string
}

type GetLocReply struct {
	ChunkIDs  []ChunkHandle
	Locations map[ChunkHandle][]string
}

type CreateArgs struct {
	Filename string
}

type CreateReply struct {
	OK bool
}

type DeleteArgs struct {
	Filename string
}

type DeleteReply struct {
	OK bool
}

type GetPrimaryArgs struct {
	ChunkID ChunkHandle
}

type GetPrimaryReply struct {
	PrimaryAddr string
	AllAddrs    []string
}

type HeartbeatArgs struct {
	Address string
}

type HeartbeatReply struct {
	OK bool
}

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

// AllocateChunkArgs client 向 master 请求为文件分配一个新 chunk
type AllocateChunkArgs struct {
	Filename string
}

// AllocateChunkReply master 返回 chunk handle 和副本位置
type AllocateChunkReply struct {
	Handle    ChunkHandle
	Primary   string   // primary chunkserver 地址
	Locations []string // 所有副本的地址（包含 primary）
}

// WriteChunkArgs client 向 chunkserver 写入一个 chunk 的数据
type WriteChunkArgs struct {
	Handle    ChunkHandle
	Data      []byte
	Locations []string
}

// WriteChunkReply chunkserver 确认写入结果
type WriteChunkReply struct {
	OK bool
}

// ReadChunkArgs client 向 chunkserver 读取一个 chunk 的数据
type ReadChunkArgs struct {
	Handle ChunkHandle
}

// ReadChunkReply chunkserver 返回 chunk 数据
type ReadChunkReply struct {
	Data []byte
	OK   bool
}

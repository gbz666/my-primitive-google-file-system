package common

import (
	"bufio"
	"fmt"
	"net"
	"net/rpc"
	"os"
	"strings"
	"sync"
)

// ChunkHandle 是给每个数据块分配的唯一 ID（通常是 64 位整数）
type ChunkHandle int64

// ChunkInfo 描述一个数据块的具体情况
type ChunkInfo struct {
	handle      ChunkHandle
	version     int      // 块版本号，用于识别过期的副本
	locationIDs []string // 存储该副本的 ChunkServer 地址列表
	primaryID   string   // 谁是这个块的“主副本”（Primary），负责处理写入
}

// ServerStatus 描述一个 DataNode 的状态
type ServerStatus struct {
	address       string
	lastHeartbeat int64 // 上次收到心跳的时间，太久没收到就认为它挂了
	isDead        bool
}

// ---- RPC 参数和返回值 ----

// Master.Register 的参数
type RegisterArgs struct {
	Address string // chunkserver 的地址
}

// Master.Register 的返回值
type RegisterReply struct {
	OK bool
}

// Master.GetLocations（读操作第一步）
type GetLocArgs struct {
	Filename string
}

type GetLocReply struct {
	ChunkIDs  []ChunkHandle
	Locations map[ChunkHandle][]string // 每个 chunk 存在哪些 server
}

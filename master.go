package main

import (
	"/common"
	"bufio"
	"fmt"
	"net"
	"net/rpc"
	"os"
	"strings"
	"sync"
)

// MasterData 存储 Master 的全局状态
type MasterData struct {
	// 1. 文件名 -> 块 ID 列表 (一个大文件会被切成很多块)
	// Key: 文件路径 "/home/user/data.txt"
	// Value: [ChunkID_1, ChunkID_2, ...]
	fileToChunks map[string][]ChunkHandle

	// 2. 块 ID -> 具体的 Chunk 信息
	// Key: ChunkID
	chunks map[ChunkHandle]*ChunkInfo

	// 3. 活跃的 ChunkServer 列表
	// Key: Server 地址 (比如 "192.168.1.10:5001")
	// Value: 该 Server 的状态信息
	chunkServers map[string]*ServerStatus

	// 互斥锁：因为会有很多 Client 同时请求 Master，
	mu sync.RWMutex
}

func (m *MasterData) Register(serverAddr string) error {
	return nil
}

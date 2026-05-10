# GFS - 简化版 Google File System 实现

基于 [The Google File System](https://pdos.csail.mit.edu/6.824/papers/gfs.pdf) 论文，使用 Go 语言实现的简化版分布式文件系统。参考 MIT 6.824 分布式系统课程。

## 架构

```
Client ──▶ Master (metadata, port 9000)
  │
  └──▶ ChunkServer(s) (data storage, chain replication)
```

- **Master**：管理文件 metadata、chunk 分配、ChunkServer 状态
- **ChunkServer**：存储 chunk 数据，支持链式复制（Chain Replication）
- **Client**：交互式 CLI，支持 create/write/read/location 操作

## 快速开始

```bash
# 终端 1：启动 Master
go run cmd/master/main.go

# 终端 2：启动 ChunkServer（可启动多个实现副本）
go run cmd/chunkserver/main.go localhost:8001 localhost:9000

# 终端 3（可选）：启动第二个 ChunkServer
go run cmd/chunkserver/main.go localhost:8002 localhost:9000

# 终端 4：启动 Client
go run cmd/client/main.go localhost:9000
```

Client 交互命令：

```
> create myfile
> write myfile hello world
> read myfile
> location myfile
> quit
```

## 项目结构

```
├── common/types.go              # 公共数据结构和 RPC 定义
├── cmd/
│   ├── master/main.go           # Master 节点
│   ├── chunkserver/main.go      # ChunkServer 节点
│   └── client/main.go           # 交互式客户端
├── assets/                      # 运行截图
└── chunk_storage/               # 运行时 chunk 数据（自动生成）
```

## 已实现功能

- 三进程架构（Master + ChunkServer + Client）
- Chunk 分配与副本管理（最多 3 副本）
- **链式复制（Chain Replication）**：Primary 写本地后转发给 Secondary，通过 `Locations: nil` 终止转发链
- ChunkServer 注册与心跳机制
- 文件创建、Chunk 读写、位置查询
- 持久化 chunk 存储（本地磁盘）
- 交互式 CLI 客户端

## 未实现功能

本项目是 GFS 论文的简易实现，以下论文特性均未实现：

- 租约（Lease）机制 — 直接硬选 Primary
- 版本号管理 — Version 字段存在但未使用
- 死服务器检测 — Master 不会主动标记 ChunkServer 下线
- 大文件自动分片 — 单次写入只能写一个 chunk
- Master 持久化 — 重启后 metadata 全部丢失
- Checksum 数据校验
- Snapshot（快照）、Record Append（原子追加）
- 垃圾回收、文件删除、读取负载均衡、Shadow Master

## 截图

| 组件 | 基础版（单机） | 副本版（链式复制） |
|------|---------------|-------------------|
| Master | ![master_base](assets/master_base.png) | ![master_replica](assets/master_replica.png) |
| ChunkServer | ![primary_base](assets/primary_base.png) | ![chunkserver1](assets/chunkserver1_replica.png) |
| Client | ![client_base](assets/client_base.png) | ![client_replica](assets/client_replica.png) |

## 参考

- [The Google File System (2003)](https://pdos.csail.mit.edu/6.824/papers/gfs.pdf)
- [MIT 6.824 Distributed Systems](https://pdos.csail.mit.edu/6.824/)

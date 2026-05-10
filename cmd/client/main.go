package main

import (
	"bufio"
	"fmt"
	"gfs/common"
	"log"
	"net/rpc"
	"os"
	"strings"
)

func CreateFile(masterAddr string, filename string) error {
	client, err := rpc.Dial("tcp", masterAddr)
	if err != nil {
		return fmt.Errorf("cannot connect to master: %v", err)
	}
	defer client.Close()

	args := &common.CreateArgs{Filename: filename}
	reply := &common.CreateReply{}
	err = client.Call("Master.CreateFile", args, reply)
	if err != nil {
		return fmt.Errorf("CreateFile failed: %v", err)
	}
	log.Printf("CreateFile %s successfully\n", filename)
	return nil
}

func GetLocation(masterAddr string, filename string) error {
	client, err := rpc.Dial("tcp", masterAddr)
	if err != nil {
		return fmt.Errorf("cannot connect to master: %v", err)
	}
	defer client.Close()

	args := &common.GetLocArgs{Filename: filename}
	reply := &common.GetLocReply{}
	err = client.Call("Master.GetLocation", args, reply)
	if err != nil {
		return fmt.Errorf("GetLocation failed: %v", err)
	}

	fmt.Printf("File: %s\n", filename)
	for _, handle := range reply.ChunkIDs {
		fmt.Printf("  Chunk %d -> %v\n", handle, reply.Locations[handle])
	}
	return nil
}

func usage() {
	fmt.Println("Commands:")
	fmt.Println("  create <filename>               - create a file")
	fmt.Println("  write <filename> <text>          - write data to file")
	fmt.Println("  read <filename>                  - read data from file")
	fmt.Println("  location <filename>              - get chunk locations")
	fmt.Println("  quit                             - exit")
}

// WriteFile 写入流程：先问 master 分配 chunk，再把数据发给 chunkserver
func WriteFile(masterAddr string, filename string, data []byte) error {
	// ---- 第一步：问 master 要一个 chunk ----
	client, err := rpc.Dial("tcp", masterAddr)
	if err != nil {
		return fmt.Errorf("cannot connect to master: %v", err)
	}
	allocArgs := &common.AllocateChunkArgs{Filename: filename}
	allocReply := &common.AllocateChunkReply{}
	err = client.Call("Master.AllocateChunk", allocArgs, allocReply)
	client.Close()
	if err != nil {
		return fmt.Errorf("AllocateChunk failed: %v", err)
	}

	log.Printf("Got chunk handle=%d primary=%s replicas=%v",
		allocReply.Handle, allocReply.Primary, allocReply.Locations)

	// ---- 第二步：把数据发给 primary chunkserver ----
	csClient, err := rpc.Dial("tcp", allocReply.Primary)
	if err != nil {
		return fmt.Errorf("cannot connect to chunkserver %s: %v", allocReply.Primary, err)
	}
	defer csClient.Close()

	writeArgs := &common.WriteChunkArgs{
		Handle:    allocReply.Handle,
		Data:      data,
		Locations: allocReply.Locations,
	}
	writeReply := &common.WriteChunkReply{}
	err = csClient.Call("ChunkServer.WriteChunk", writeArgs, writeReply)
	if err != nil {
		return fmt.Errorf("WriteChunk failed: %v", err)
	}

	fmt.Printf("Written %d bytes to %s (chunk %d)\n", len(data), filename, allocReply.Handle)
	return nil
}

// ReadFile 读取流程：先问 master chunk 在哪，再去 chunkserver 读数据
func ReadFile(masterAddr string, filename string) error {
	// ---- 第一步：问 master chunk 位置 ----
	client, err := rpc.Dial("tcp", masterAddr)
	if err != nil {
		return fmt.Errorf("cannot connect to master: %v", err)
	}
	locArgs := &common.GetLocArgs{Filename: filename}
	locReply := &common.GetLocReply{}
	err = client.Call("Master.GetLocation", locArgs, locReply)
	client.Close()
	if err != nil {
		return fmt.Errorf("GetLocation failed: %v", err)
	}

	if len(locReply.ChunkIDs) == 0 {
		return fmt.Errorf("file %s has no data", filename)
	}

	// ---- 第二步：逐个 chunk 从 chunkserver 读数据 ----
	var allData []byte
	for _, handle := range locReply.ChunkIDs {
		locations := locReply.Locations[handle]
		if len(locations) == 0 {
			return fmt.Errorf("chunk %d has no location", handle)
		}
		// 从第一个副本读就行
		target := locations[0]

		csClient, err := rpc.Dial("tcp", target)
		if err != nil {
			return fmt.Errorf("cannot connect to chunkserver %s: %v", target, err)
		}
		readArgs := &common.ReadChunkArgs{Handle: handle}
		readReply := &common.ReadChunkReply{}
		err = csClient.Call("ChunkServer.ReadChunk", readArgs, readReply)
		csClient.Close()
		if err != nil {
			return fmt.Errorf("ReadChunk %d failed: %v", handle, err)
		}

		allData = append(allData, readReply.Data...)
	}

	fmt.Printf("Read %d bytes from %s:\n%s\n", len(allData), filename, string(allData))
	return nil
}
func main() {
	if len(os.Args) < 2 {
		fmt.Println("Usage: client <master_addr>")
		os.Exit(1)
	}
	masterAddr := os.Args[1]
	scanner := bufio.NewScanner(os.Stdin)

	fmt.Printf("Connected to master %s\n", masterAddr)
	usage()

	for {
		fmt.Print("> ")
		if !scanner.Scan() {
			break
		}
		input := strings.Fields(scanner.Text())
		if len(input) == 0 {
			continue
		}

		command := input[0]
		switch command {
		case "create":
			if len(input) < 2 {
				fmt.Println("Usage: create <filename>")
				continue
			}
			err := CreateFile(masterAddr, input[1])
			if err != nil {
				fmt.Printf("Error: %v\n", err)
			}
		case "location":
			if len(input) < 2 {
				fmt.Println("Usage: location <filename>")
				continue
			}
			err := GetLocation(masterAddr, input[1])
			if err != nil {
				fmt.Printf("Error: %v\n", err)
			}
		case "quit":
			fmt.Println("Bye")
			return
		case "write":
			if len(input) < 3 {
				fmt.Println("Usage: write <filename> <text>")
				continue
			}
			text := strings.Join(input[2:], " ")
			err := WriteFile(masterAddr, input[1], []byte(text))
			if err != nil {
				fmt.Printf("Error: %v\n", err)
			}
		case "read":
			if len(input) < 2 {
				fmt.Println("Usage: read <filename>")
				continue
			}
			err := ReadFile(masterAddr, input[1])
			if err != nil {
				fmt.Printf("Error: %v\n", err)
			}
		default:
			fmt.Printf("Unknown command: %s\n", command)
			usage()
		}
	}
}

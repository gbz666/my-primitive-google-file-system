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
	fmt.Println("  create <filename>       - create a file")
	fmt.Println("  location <filename>     - get chunk locations")
	fmt.Println("  quit                    - exit")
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
		default:
			fmt.Printf("Unknown command: %s\n", command)
			usage()
		}
	}
}

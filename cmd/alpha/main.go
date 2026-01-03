package main

import (
	"fmt"
	"log"
	"net"
	"vortex/pkg/p2p"
)

func main() {
	fmt.Println("⚡ VORTEX [Node-Alpha] - Seeding Mode")

	listener, err := net.Listen("tcp", ":6881")
	if err != nil {
		log.Fatal(err)
	}
	defer listener.Close()

	for {
		conn, err := listener.Accept()
		if err != nil {
			continue
		}
		go handleConnection(conn)
	}
}

func handleConnection(conn net.Conn) {
	defer conn.Close()
	fmt.Printf("[+] Connection from %s\n", conn.RemoteAddr())

	// 1. Wait for Handshake from Leecher
	handshake, err := p2p.Unmarshal(conn)
	if err != nil {
		fmt.Printf("[-] Invalid Handshake: %v\n", err)
		return
	}
	fmt.Printf("[*] Handshake received. InfoHash: %x\n", handshake.InfoHash)

	// 2. Respond with our Handshake
	ourID := [20]byte{1, 2, 3, 4, 5} // Mock Peer ID
	response := p2p.NewHandshake(handshake.InfoHash, ourID)
	conn.Write(response.Serialize())

	// 3. Simple Piece Simulation
	fmt.Println("[>] Peer authenticated. Streaming piece-data...")
	conn.Write([]byte("DATA_STREAM_PIECE_001_ENCRYPTED_VORTEX"))
}

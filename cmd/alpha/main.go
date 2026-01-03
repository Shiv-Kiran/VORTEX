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

	// 3. Read the data from Omega
	buf := make([]byte, 32<<20) // 32MB
	n, err := conn.Read(buf)
	if err != nil {
		fmt.Printf("[-] Error reading data: %v\n", err)
		return
	}
	data := buf[:n]
	fmt.Printf("[>] Received data: %s\n", string(data))

	// 4. Echo the data back
	conn.Write(data)
	fmt.Println("[√] Data echoed back.")
}

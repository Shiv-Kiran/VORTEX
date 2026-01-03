package main

import (
	"fmt"
	"log"
	"net"
	"vortex/pkg/p2p"
)

func main() {
	fmt.Println("📡 VORTEX [Node-Omega] - Leeching Mode")

	// Mock InfoHash (In real use, this comes from a .torrent file)
	infoHash := [20]byte{0xDE, 0xAD, 0xBE, 0xEF}
	peerID := [20]byte{9, 8, 7, 6, 5}

	// 1. Connect to Alpha
	conn, err := net.Dial("tcp", "localhost:6881")
	if err != nil {
		log.Fatal(err)
	}
	defer conn.Close()

	// 2. Send Handshake
	h := p2p.NewHandshake(infoHash, peerID)
	conn.Write(h.Serialize())

	// 3. Read Response Handshake
	res, err := p2p.Unmarshal(conn)
	if err != nil {
		log.Fatal("Failed to verify peer:", err)
	}
	fmt.Printf("[+] Handshake verified with Peer: %x\n", res.PeerID)

	// 4. Send the data
	data := "Hello from Omega" // In web app, this will be user input
	conn.Write([]byte(data))
	fmt.Printf("[>] Sent data: %s\n", data)

	// 5. Read the echoed data
	buf := make([]byte, 32<<20) // 32MB
	n, _ := conn.Read(buf)
	echoed := buf[:n]
	fmt.Printf("[√] Echoed data: %s\n", string(echoed))
}

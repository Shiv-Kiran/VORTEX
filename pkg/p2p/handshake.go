package p2p

import (
	"fmt"
	"io"
)

// Handshake represents a BitTorrent protocol handshake (68 bytes)
type Handshake struct {
	Pstr     string   // Protocol identifier (BitTorrent protocol)
	InfoHash [20]byte // SHA-1 hash of the torrent info
	PeerID   [20]byte // Unique ID for our client
}

// New creates a standard BitTorrent handshake
func NewHandshake(infoHash, peerID [20]byte) *Handshake {
	return &Handshake{
		Pstr:     "BitTorrent protocol",
		InfoHash: infoHash,
		PeerID:   peerID,
	}
}

// Serialize converts the struct into a byte slice for the wire
func (h *Handshake) Serialize() []byte {
	buf := make([]byte, 68)
	buf[0] = byte(len(h.Pstr)) // pstrlen
	curr := 1
	curr += copy(buf[curr:], h.Pstr)
	curr += copy(buf[curr:], make([]byte, 8)) // 8 reserved bytes (0)
	curr += copy(buf[curr:], h.InfoHash[:])
	curr += copy(buf[curr:], h.PeerID[:])
	return buf
}

// Unmarshal parses a 68-byte buffer into a Handshake struct
func Unmarshal(r io.Reader) (*Handshake, error) {
	buf := make([]byte, 68)
	_, err := io.ReadFull(r, buf)
	if err != nil {
		return nil, err
	}

	pstrlen := int(buf[0])
	if pstrlen != 19 {
		return nil, fmt.Errorf("invalid protocol length: %d", pstrlen)
	}

	var infoHash, peerID [20]byte
	copy(infoHash[:], buf[28:48])
	copy(peerID[:], buf[48:68])

	return &Handshake{
		Pstr:     string(buf[1:20]),
		InfoHash: infoHash,
		PeerID:   peerID,
	}, nil
}

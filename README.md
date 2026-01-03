# VORTEX | Decentralized Data Engine

> "Information wants to be free, but it needs a high-speed vehicle."

VORTEX is a high-performance, Go-based BitTorrent implementation built from the ground up. It moves beyond simple file sharing, aiming for ML-prioritized swarms and live P2P data streaming.

## Project Status

### Phase: GHOST-LINK (Completed)
- **BitTorrent Handshake Simulation**: Implements the 68-byte handshake protocol with pstrlen, protocol string, reserved bytes, InfoHash, and PeerID.
- **P2P Data Exchange**: Alpha (seeder) and Omega (leecher) nodes exchange custom data after handshake.
- **Web UI**: Interactive web interface for sending text or files, with visual simulation logs and PNG image display.
- **Versatile Data Handling**: Supports text input and file uploads (up to 32MB), with automatic PNG detection and rendering.

## Prerequisites

- Go 1.21 or later
- A web browser for the UI

## Installation

1. Clone or navigate to the project directory.
2. Initialize the module (if not already done):
   ```
   go mod init vortex
   ```
3. Build the components:
   ```
   go build ./...
   ```

## Usage

### Console Simulation

1. **Start the Seeder (Alpha)**:
   ```
   go run cmd/alpha/main.go
   ```
   Alpha listens on port 6881 for connections.

2. **Run the Leecher (Omega)**:
   ```
   go run cmd/omega/main.go
   ```


### Web UI Simulation

1. **Start Alpha** (as above).

2. **Start the Web UI**:
   ```
   go run cmd/web/main.go
   ```
   The UI serves on `http://localhost:8080`.

---

Built with ❤️
package main

import (
	"encoding/base64"
	"fmt"
	"html/template"
	"log"
	"net"
	"net/http"
	"vortex/pkg/p2p"
)

func main() {
	fmt.Println("🌐 VORTEX [Web UI] - Simulation Interface")
	fmt.Println("🌐 Go To - http://localhost:8080")

	http.HandleFunc("/", indexHandler)
	http.HandleFunc("/send", sendHandler)

	log.Fatal(http.ListenAndServe(":8080", nil))
}

func isPNG(data []byte) bool {
	return len(data) >= 8 && data[0] == 0x89 && data[1] == 0x50 && data[2] == 0x4E && data[3] == 0x47 && data[4] == 0x0D && data[5] == 0x0A && data[6] == 0x1A && data[7] == 0x0A
}

func dataToHTML(data []byte, label string) string {
	if isPNG(data) {
		b64 := base64.StdEncoding.EncodeToString(data)
		return fmt.Sprintf("<h3>%s (PNG Image):</h3><img src='data:image/png;base64,%s' style='max-width:300px;' />", label, b64)
	}
	return fmt.Sprintf("<h3>%s (Text):</h3><pre>%s</pre>", label, template.HTMLEscapeString(string(data)))
}

func performOmegaBytes(data []byte) (string, []byte, []byte) {
	// Mock InfoHash (In real use, this comes from a .torrent file)
	infoHash := [20]byte{0xDE, 0xAD, 0xBE, 0xEF}
	peerID := [20]byte{9, 8, 7, 6, 5}

	// 1. Connect to Alpha
	conn, err := net.Dial("tcp", "localhost:6881")
	if err != nil {
		return fmt.Sprintf("Failed to connect to Alpha: %v", err), nil, nil
	}
	defer conn.Close()

	// 2. Send Handshake
	h := p2p.NewHandshake(infoHash, peerID)
	_, err = conn.Write(h.Serialize())
	if err != nil {
		return fmt.Sprintf("Failed to send handshake: %v", err), nil, nil
	}

	// 3. Read Response Handshake
	res, err := p2p.Unmarshal(conn)
	if err != nil {
		return fmt.Sprintf("Failed to verify peer: %v", err), nil, nil
	}

	log := fmt.Sprintf("📡 VORTEX [Node-Omega] - Leeching Mode\n[+] Handshake verified with Peer: %x\n", res.PeerID)

	// 4. Send the data
	_, err = conn.Write(data)
	if err != nil {
		return log + fmt.Sprintf("Failed to send data: %v", err), data, nil
	}
	log += "[>] Data sent via BitTorrent handshake protocol\n"

	// 5. Read the echoed data
	buf := make([]byte, 32<<20) // 32MB
	n, err := conn.Read(buf)
	if err != nil {
		return log + fmt.Sprintf("Failed to read echoed data: %v", err), data, nil
	}
	echoed := buf[:n]
	log += "[√] Data received via BitTorrent protocol\n"

	return log, data, echoed
}

func indexHandler(w http.ResponseWriter, r *http.Request) {
	html := `
<!DOCTYPE html>
<html>
<head>
    <title>VORTEX GHOST-LINK Simulation</title>
    <style>
        body { font-family: Arial, sans-serif; margin: 40px; }
        form { margin-bottom: 20px; }
        input[type="text"] { width: 300px; padding: 8px; }
        button { padding: 8px 16px; background: #007bff; color: white; border: none; cursor: pointer; }
        .result { margin-top: 20px; padding: 10px; background: #f0f0f0; }
        .data-section { margin: 10px 0; }
    </style>
</head>
<body>
    <h1>⚡ VORTEX GHOST-LINK P2P Simulation</h1>
    <p>Enter text or upload a file to send to Alpha (make sure Alpha is running on :6881):</p>
    <form action="/send" method="post" enctype="multipart/form-data">
        <input type="text" name="data" placeholder="Enter your message">
        <input type="file" name="file">
        <button type="submit">Send Data</button>
    </form>
    <div class="result">
        <h2>BitTorrent Protocol Simulation Log:</h2>
        <pre>{{.}}</pre>
        <div class="data-section">
            <!-- Data sections will be added here -->
        </div>
    </div>
</body>
</html>
`
	tmpl, _ := template.New("index").Parse(html)
	tmpl.Execute(w, "")
}

func sendHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != "POST" {
		http.Redirect(w, r, "/", http.StatusSeeOther)
		return
	}

	err := r.ParseMultipartForm(32 << 20) // 32MB max
	if err != nil {
		http.Error(w, "Failed to parse form", http.StatusBadRequest)
		return
	}

	data := r.FormValue("data")

	var payload []byte
	if data != "" {
		payload = []byte(data)
	} else {
		file, _, err := r.FormFile("file")
		if err != nil {
			http.Error(w, "No data or file provided", http.StatusBadRequest)
			return
		}
		defer file.Close()
		payload = make([]byte, 32<<20) // 32MB
		n, err := file.Read(payload)
		if err != nil && err.Error() != "EOF" {
			http.Error(w, "Failed to read file", http.StatusInternalServerError)
			return
		}
		payload = payload[:n]
	}

	// Perform Omega simulation
	log, sent, received := performOmegaBytes(payload)

	html := `
<!DOCTYPE html>
<html>
<head>
    <title>VORTEX GHOST-LINK Simulation</title>
    <style>
        body { font-family: Arial, sans-serif; margin: 40px; }
        form { margin-bottom: 20px; }
        input[type="text"] { width: 300px; padding: 8px; }
        button { padding: 8px 16px; background: #007bff; color: white; border: none; cursor: pointer; }
        .result { margin-top: 20px; padding: 10px; background: #f0f0f0; }
        .data-section { margin: 10px 0; }
    </style>
</head>
<body>
    <h1>⚡ VORTEX GHOST-LINK P2P Simulation</h1>
    <p>Enter text or upload a file to send to Alpha (make sure Alpha is running on :6881):</p>
    <form action="/send" method="post" enctype="multipart/form-data">
        <input type="text" name="data" placeholder="Enter your message">
        <input type="file" name="file">
        <button type="submit">Send Data</button>
    </form>
    <div class="result">
        <h2>BitTorrent Protocol Simulation Log:</h2>
        <pre>` + template.HTMLEscapeString(log) + `</pre>
        <div class="data-section">
            ` + dataToHTML(sent, "Data Sent") + `
        </div>
        <div class="data-section">
            ` + dataToHTML(received, "Data Received") + `
        </div>
    </div>
</body>
</html>
`
	w.Header().Set("Content-Type", "text/html")
	fmt.Fprint(w, html)
}

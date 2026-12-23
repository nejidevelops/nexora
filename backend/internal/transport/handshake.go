package transport

import (
	"crypto/sha1"
	"encoding/base64"
	"errors"
	"fmt"
	"net"
	"net/http"
	"strings"
)

const websocketGUID = "258EAFA5-E914-47DA-95CA-C5AB0DC85B11"

func upgrade(w http.ResponseWriter, r *http.Request) (net.Conn, error) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return nil, errors.New("Invalid HTTP method")
	}

	if !headerContains(r.Header, "Upgrade", "websocket") {
		http.Error(w, "Invalid Upgrade header", http.StatusBadRequest)
		return nil, errors.New("Missing websocket upgrade header")
	}

	if !headerContains(r.Header, "Connection", "upgrade") {
		http.Error(w, "Invalid Connection header", http.StatusBadRequest)
		return nil, errors.New("Missing connection upgrade token")
	}

	if r.Header.Get("Sec-WebSocket-Version") != "13" {
		w.Header().Set("Sec-WebSocket-Version", "13")
		http.Error(w, "Unsupported WebSocket version", http.StatusBadRequest)
		return nil, errors.New("Unsupported WebSocket version")
	}

	key := r.Header.Get("Sec-WebSocket-Key")

	decodedKey, err := base64.StdEncoding.DecodeString(key)

	if err != nil || len(decodedKey) != 16 {
		http.Error(w, "Invalid Websocket key", http.StatusBadRequest)
		return nil, errors.New("Invalid websocket key")
	}

	hijacker, ok := w.(http.Hijacker)
	if !ok {
		http.Error(w, "Websocket upgrade unsupported", http.StatusInternalServerError)
		return nil, errors.New("HTTP server does not support hijacking")
	}

	hash := sha1.Sum([]byte(key + websocketGUID))
	accept := base64.StdEncoding.EncodeToString(hash[:])

	conn, rw, err := hijacker.Hijack()
	if err != nil {
		return nil, fmt.Errorf("Hijack connection: %w", err)
	}

	response := fmt.Sprintf(
		"HTTP/1.1 101 Switching Protocols\r\n"+
			"Upgrade: websocket\r\n"+
			"Connection: Upgrade\r\n"+
			"Sec-Websocket-Accept: %s\r\n"+
			"\r\n",
		accept,
	)

	if _, err := rw.WriteString(response); err != nil {
		conn.Close()
		return nil, fmt.Errorf("Write handshake response: %w", err)
	}

	if err := rw.Flush(); err != nil {
		conn.Close()
		return nil, fmt.Errorf("Flush handshake response: %w", err)
	}

	return conn, nil
}

func headerContains(h http.Header, name, expected string) bool {
	for _, value := range h.Values(name) {
		for _, token := range strings.Split(value, ",") {
			if strings.EqualFold(strings.TrimSpace(token), expected) {
				return true
			}
		}
	}

	return false
}

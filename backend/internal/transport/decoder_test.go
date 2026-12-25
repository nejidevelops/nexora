package transport

import (
	"bytes"
	"encoding/binary"
	"net"
)

func makeClientFrame(opcode Opcode, payload []byte) []byte {
	mask := [4]byte{0x12, 0x34, 0x56, 0x78}

	var buffer bytes.Buffer

	buffer.WriteByte(0x80 | byte(opcode))

	length := len(payload)

	switch {
	case length <= 125:
		buffer.WriteByte(0x80 | byte(length))

	case length <= 65536:
		buffer.WriteByte(0x80 | 126)
		var extended [8]byte
		binary.BigEndian.PutUint64(extended[:], uint64(length))
		buffer.Write(extended[:])

	default:
		buffer.WriteByte(0x80 | 127)

		var extended [8]byte
		binary.BigEndian.PutUint64(extended[:], uint64(length))
		buffer.Write(extended[:])
	}

	buffer.Write(mask[:])

	masked := make([]byte, len(payload))

	for i := range payload {
		masked[i] = payload[i] ^ mask[i%4]
	}

	buffer.Write(masked)

	return buffer.Bytes()
}

func decodeWithPipe(raw []byte) (*Frame, error) {
	server, client := net.Pipe()

	writeErr := make(chan error, 1)

	go func() {
		defer client.Close()
		writeErr <- writeAll(client, raw)
	}()

	frame, err := DecodeFrame(server)

	server.Close()

	<-writeErr

	return frame, err
}

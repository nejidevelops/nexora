package transport

import (
	"encoding/binary"
	"errors"
	"io"
)

const maxFrameSize = 10 * 1024 * 1024 // 10 MB

var ErrInvalidFrame = errors.New("Invalid WebSocket frame")

func DecodeFrame(reader io.Reader) (*Frame, error) {
	var header [2]byte

	if _, err := io.ReadFull(reader, header[:]); err != nil {
		return nil, err
	}

	fin := header[0]&0x80 != 0
	rsv := header[0] & 0x70
	opcode := Opcode(header[0] & 0x0F)

	masked := header[1]&0x80 != 0
	payloadLength := uint64(header[1] & 0x7F)

	if rsv != 0 {
		return nil, ErrInvalidFrame
	}

	if !validOpcode(opcode) {
		return nil, ErrInvalidFrame
	}

	// Decode extended payload length
	switch payloadLength {
	case 126:
		var extended [2]byte

		if _, err := io.ReadFull(reader, extended[:]); err != nil {
			return nil, err
		}

		payloadLength = uint64(binary.BigEndian.Uint16(extended[:]))

	case 127:
		var extended [8]byte

		if _, err := io.ReadFull(reader, extended[:]); err != nil {
			return nil, err
		}

		payloadLength = binary.BigEndian.Uint64(extended[:])

		if payloadLength&(uint64(1)<<63) != 0 {
			return nil, ErrInvalidFrame
		}
	}

	if payloadLength > maxFrameSize {
		return nil, ErrInvalidFrame
	}

	// Client to server frames must be masked.
	if !masked {
		return nil, ErrInvalidFrame
	}

	// Control frames must not exceed 125 bytes or be fragmented
	if isControlFrame(opcode) {
		if !fin || payloadLength > 125 {
			return nil, ErrInvalidFrame
		}
	}

	// Read masking key.
	var maskingKey [4]byte

	if _, err := io.ReadFull(reader, maskingKey[:]); err != nil {
		return nil, err
	}

	// Read payload
	payload := make([]byte, int(payloadLength))

	if _, err := io.ReadFull(reader, payload); err != nil {
		return nil, err
	}

	// Unmask payload
	for i := range payload {
		payload[i] ^= maskingKey[i%4]
	}

	return &Frame{
		FIN:     fin,
		Opcode:  opcode,
		Masked:  masked,
		Payload: payload,
	}, nil
}

func validOpcode(opcode Opcode) bool {
	switch opcode {
	case Continuation, TextFrame, BinaryFrame,
		CloseFrame, PingFrame, PongFrame:
		return true
	default:
		return false
	}
}

func isControlFrame(opcode Opcode) bool {
	return opcode >= CloseFrame
}

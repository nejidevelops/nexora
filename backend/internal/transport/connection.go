package transport

import (
	"fmt"
	"io"
	"net"
)

func HandleConnection(conn net.Conn) error {
	defer conn.Close()

	for {
		frame, err := DecodeFrame(conn)

		if err != nil {
			if err == io.EOF {
				return nil
			}

			return fmt.Errorf("Decode frame: %w", err)
		}

		switch frame.Opcode {
		case TextFrame:
			fmt.Printf("Received: %s\n", string(frame.Payload))

			response := &Frame{
				FIN:     true,
				Opcode:  TextFrame,
				Payload: []byte("Message received by Nexora"),
			}

			if err := EncodeFrame(conn, response); err != nil {
				return err
			}

		case PingFrame:
			pong := &Frame{
				FIN:     true,
				Opcode:  PongFrame,
				Payload: frame.Payload,
			}

			if err := EncodeFrame(conn, pong); err != nil {
				return err
			}

		case CloseFrame:
			_ = EncodeFrame(conn, &Frame{
				FIN:     true,
				Opcode:  CloseFrame,
				Payload: frame.Payload,
			})

			return nil

		case PongFrame:
			fmt.Println("Pong received")
		}
	}
}

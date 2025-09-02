//go:build windows
// +build windows

package main

import (
	"context"
	"encoding/binary"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"os"
	"syscall"
	"time"

	"github.com/Microsoft/go-winio"
)

func startServer(ctx context.Context, pipeName string) (err error) {
	var listener net.Listener

	cfg := &winio.PipeConfig{
		SecurityDescriptor: "D:P(A;;GA;;;SY)(A;;GA;;;BA)(A;;GA;;;BU)",
		InputBufferSize:    4096,
		OutputBufferSize:   4096,
	}

	pipePath := fmt.Sprintf(`\\.\pipe\%s`, pipeName)

	listener, err = winio.ListenPipe(pipePath, cfg)
	if err != nil {
		if errors.Is(err, syscall.ERROR_ACCESS_DENIED) {
			err = fmt.Errorf("failed to listen on pipe %s: access denied, please make sure no other process is using the same named pipe and you have permission to access it: %w", pipePath, err)
		}
		return
	}
	defer listener.Close()

	modelChan := make(chan *Model, 20)

	go func() {
		for {
			select {
			case <-ctx.Done():
				listener.Close()
				return
			case model := <-modelChan:
				if model.Action != "write" {
					fmt.Printf(model.Message)
				} else if model.Action == "exit" {
					listener.Close()
				} else if model.Action == "read" {
					fmt.Println("the reader should now receive read command")
				} else {
					fmt.Println("unknown action:", model.Action)
				}
			}
		}
	}()

	for {
		var conn net.Conn
		conn, err = listener.Accept()
		if err != nil {
			return
		} else {
			go func(conn net.Conn) {
				for {
					conn.SetReadDeadline(time.Now().Add(500 * time.Millisecond))
					var length uint32
					err = binary.Read(conn, binary.BigEndian, &length)
					if err != nil {
						if !os.IsTimeout(err) {
							if err == io.EOF {
								err = nil
								continue
							}
							return
						}
						return
					}

					if length > 0 {
						data := make([]byte, length)
						for {
							conn.SetReadDeadline(time.Now().Add(500 * time.Millisecond))
							var n int
							n, err = io.ReadFull(conn, data)
							if err != nil {
								if !os.IsTimeout(err) {
									if err == io.EOF {
										err = nil
										continue
									}
									return
								}
								return
							}
							if n != int(length) {
								err = fmt.Errorf("short read from pipe: got %d, want %d", n, length)
								return
							}

							break
						}

						var model Model
						err = json.Unmarshal(data, &model)
						if err != nil {
							return
						}

						modelChan <- &model
					}
				}
			}(conn)
		}
	}
}

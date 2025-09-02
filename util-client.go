//go:build windows
// +build windows

package main

import (
	"context"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"net"
	"os"
	"time"

	"github.com/Microsoft/go-winio"
)

var (
	errServerIPCPipeNotFound = fmt.Errorf("IPC pipe not found, the service maybe not running now")
)

func setDataToServer(ctx context.Context, pipeName string, model *Model) (err error) {
	ipcDialCtx, ipcDialCtxCancelFunc := context.WithTimeout(ctx, 5*time.Second)
	defer func() {
		select {
		case <-ipcDialCtx.Done():
		default:
			if ipcDialCtxCancelFunc != nil {
				ipcDialCtxCancelFunc()
			}
		}
	}()

	var conn net.Conn
	conn, err = winio.DialPipeContext(ipcDialCtx, pipeName)
	if err != nil {
		if os.IsNotExist(err) {
			err = errServerIPCPipeNotFound
		}
		return err
	}

	data, err := json.Marshal(model)
	if err != nil {
		return err
	}

	dataWithLength := make([]byte, 4+len(data))
	binary.BigEndian.PutUint32(dataWithLength[:4], uint32(len(data)))
	copy(dataWithLength[4:], data)

	var writeLen int
	writeLen, err = conn.Write(dataWithLength)
	if err != nil {
		return
	}

	if writeLen != len(dataWithLength) {
		return fmt.Errorf("short write: wrote %d bytes, expected %d bytes", writeLen, len(dataWithLength))
	}

	return
}

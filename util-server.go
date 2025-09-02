package main

import (
	"errors"
	"fmt"
	"net"
	"syscall"

	"github.com/Microsoft/go-winio"
)

func startServer() (err error) {
	var listener net.Listener

	cfg := &winio.PipeConfig{
		// (A;;GA;;;SY)：允许 SYSTEM（服务常用运行账户）
		// (A;;GA;;;BA)：允许管理员组（Built-in Administrators）
		// (A;;GA;;;BU)：允许本机所有普通用户（Built-in Users）
		SecurityDescriptor: "D:P(A;;GA;;;SY)(A;;GA;;;BA)(A;;GA;;;BU)",
		InputBufferSize:    4096,
		OutputBufferSize:   4096,
	}

	listener, err = winio.ListenPipe(pipeName, cfg)
	if err != nil {
		if errors.Is(err, syscall.ERROR_ACCESS_DENIED) {
			err = fmt.Errorf("failed to listen on pipe %s: access denied, please make sure no other process is using the same named pipe and you have permission to access it: %w", pipeName, err)
		}
		return
	}

	return
}

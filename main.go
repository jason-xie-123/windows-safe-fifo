//go:build windows
// +build windows

package main

import (
	"fmt"
	"os"
	packageVersion "windows-safe-fifo/version"

	"github.com/urfave/cli/v2"
)

func main() {
	app := &cli.App{
		Name:    "windows-safe-fifo",
		Usage:   "CLI tool to echo windows safe fifo scripts",
		Version: packageVersion.Version,
		Flags: []cli.Flag{
			&cli.StringFlag{
				Name:  "action",
				Usage: "support action: read / write / exit",
			},
			&cli.StringFlag{
				Name:  "message",
				Usage: "the write message",
			},
		},
		Action: func(c *cli.Context) error {
			action := c.String("action")
			if len(action) == 0 {
				return fmt.Errorf("invalid value for --action: %s. Valid options are 'read', 'write', 'exit'", action)
			}

			if action == "read" {
			} else if action == "write" {
			} else if action == "exit" {
			} else {
				return fmt.Errorf("invalid value for --action: %s. Valid options are 'read', 'write', 'exit'", action)
			}

			return nil
		},
	}

	err := app.Run(os.Args)
	if err != nil {
		fmt.Println(err)
		os.Exit(1)
	}
}

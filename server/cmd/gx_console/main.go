// Command gx_console starts and stops gx_login and gx_world
// from a plain terminal prompt: "start" and "stop".
package main

import (
	"bufio"
	"fmt"
	"github.com/Spelunkern/Shaiya-GX/server/internal/admin"
	"os"
	"strings"

	"github.com/Spelunkern/Shaiya-GX/server/internal/control"
)

func status() {
	state := func(name string) string {
		if control.Running(name) {
			return "ON"
		}
		return "OFF"
	}
	fmt.Printf("login: %s | world: %s\n", state("gx_login"), state("gx_world"))
}

func main() {
	if len(os.Args) > 1 {
		if err := admin.Run(os.Args[1:]); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		return
	}
	fmt.Println("GX Server Console")
	status()
	fmt.Println(`Commands: "start" | "stop"`)
	input := bufio.NewScanner(os.Stdin)
	for {
		fmt.Print("> ")
		if !input.Scan() {
			return
		}
		switch strings.ToLower(strings.TrimSpace(input.Text())) {
		case "start":
			if err := control.StartAll(); err != nil {
				fmt.Printf("error -- %v\n", err)
			} else {
				fmt.Println("server started")
			}
			status()
		case "stop":
			control.StopAll()
			fmt.Println("server stopped")
			status()
		case "":
		default:
			fmt.Println(`unknown command. Use "start" or "stop".`)
		}
	}
}

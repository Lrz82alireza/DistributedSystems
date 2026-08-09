package main

import (
	"fmt"
	"os"
)

func main() {
	if len(os.Args) < 2 {
		fmt.Println(
			"usage: go run ./replica configs/A1.json",
		)
		return
	}

	cfg, err := LoadConfig(os.Args[1])
	if err != nil {
		fmt.Println("error loading config:", err)
		return
	}

	replica := NewReplica(cfg)
	err = replica.Start()

	if err != nil {
		fmt.Println("server stopped:", err)
	}
}

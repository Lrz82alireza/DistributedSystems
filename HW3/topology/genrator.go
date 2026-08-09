package main

import (
	"encoding/json"
	"fmt"
	"log"
	"os"
	"strconv"
	"strings"
)

type Config struct {
	ID          string   `json:"id"`
	Port        int      `json:"port"`
	Peers       []string `json:"peers"`
	Consistency string   `json:"consistency"`
	QuorumSize  int      `json:"quorumSize"`
	DelayMS     int      `json:"delayMS"`
}

var replicaNames = []string{
	"A1",
	"A2",
	"A3",
	"A4",
	"A5",
	"A6",
	"A7",
	"A8",
	"A9",
	"AA",
	"AB",
	"AC",
	"AD",
}

var adjMatrix = [][]int{
	//    1, 2, 3, 4, 5, 6, 7, 8, 9, A, B, C, D
	[]int{0, 1, 0, 0, 0, 1, 0, 0, 0, 1, 0, 0, 0}, // 1
	[]int{1, 0, 1, 0, 0, 0, 0, 0, 0, 0, 0, 0, 1}, // 2
	[]int{0, 1, 0, 1, 0, 0, 0, 0, 0, 0, 0, 0, 0}, // 3
	[]int{0, 0, 1, 0, 1, 0, 0, 0, 0, 0, 0, 0, 0}, // 4
	[]int{0, 0, 0, 1, 0, 1, 0, 0, 0, 0, 0, 0, 0}, // 5
	[]int{1, 0, 0, 0, 1, 0, 1, 0, 0, 0, 0, 0, 0}, // 6
	[]int{0, 0, 0, 0, 0, 1, 0, 1, 0, 0, 0, 0, 0}, // 7
	[]int{0, 0, 0, 0, 0, 0, 1, 0, 1, 0, 0, 0, 0}, // 8
	[]int{0, 0, 0, 0, 0, 0, 0, 1, 0, 1, 0, 0, 0}, // 9
	[]int{1, 0, 0, 0, 0, 0, 0, 0, 1, 0, 1, 0, 0}, // A
	[]int{0, 0, 0, 0, 0, 0, 0, 0, 0, 1, 0, 1, 0}, // B
	[]int{0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 1, 0, 1}, // C
	[]int{0, 1, 0, 0, 0, 0, 0, 0, 0, 0, 0, 1, 0}, // D
}

func main() {
	if len(os.Args) < 2 {
		fmt.Println("Usage: go run ./topology <consistency(eventual|strong)> (Optional)<quorumSize> (Optional)<Delay>")
		return
	}
	if strings.ToLower(os.Args[1]) != "strong" && strings.ToLower(os.Args[1]) != "eventual" {
		fmt.Println("Unknown Consistency Option!")
		return
	}
	quorumSize := len(adjMatrix)
	var err error

	if len(os.Args) >= 3 {
		quorumSize, err = strconv.Atoi(os.Args[2])
		if err != nil {
			fmt.Println("Invalid Quorum Size!")
			return
		}
	}

	delayMS := 10

	if len(os.Args) >= 4 {
		delayMS, err = strconv.Atoi(os.Args[3])
		if err != nil {
			fmt.Println("Invalid Delay Value! Going with default 10ms")
			delayMS = 10
		}
	}

	err = os.MkdirAll("configs", 0755)
	if err != nil {
		log.Fatal(err)
	}

	for i, adj := range adjMatrix {
		replicaId := replicaNames[i]
		port := 9000 + i + 1
		peers := make([]string, 0, 3)
		for j, peer := range adj {
			if peer == 1 {
				peers = append(peers, fmt.Sprintf("localhost:%d", 9000+j+1))
			}
		}
		cfg := Config{
			ID:          replicaId,
			Port:        port,
			Peers:       peers,
			Consistency: strings.ToLower(os.Args[1]),
			QuorumSize:  quorumSize,
			DelayMS:     delayMS,
		}
		f, err := os.Create("configs/" + replicaId + ".json")
		if err != nil {
			log.Fatal(err)
		}
		encoder := json.NewEncoder(f)
		encoder.SetIndent("", "  ")
		err = encoder.Encode(cfg)
		f.Close()
	}
}

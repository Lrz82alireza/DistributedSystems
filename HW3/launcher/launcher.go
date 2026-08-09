package main

import (
	"bufio"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"os/exec"
	"strings"
	"sync"
	"time"
)

var replicas = []string{
	"A1", "A2", "A3", "A4", "A5", "A6", "A7", "A8", "A9", "AA", "AB", "AC", "AD",
}

type Config struct {
	ID          string   `json:"id"`
	Port        int      `json:"port"`
	Peers       []string `json:"peers"`
	Consistency string   `json:"consistency"`
	QuorumSize  int      `json:"quorumSize"`
	DelayMS     int      `json:"delayMS"`
}

type Process struct {
	cmd  *exec.Cmd
	port int
	id   string
}

var processes = map[string]*Process{}
var mu sync.Mutex

func main() {
	scanner := bufio.NewScanner(os.Stdin)

	fmt.Print("commands: run <id>, kill <id>, dump, exit\n > ")

	for scanner.Scan() {
		line := scanner.Text()
		parts := strings.Split(line, " ")

		switch parts[0] {

		case "run":
			if strings.ToLower(parts[1]) == "all" {
				for _, id := range replicas {
					startReplica(id)
				}
			} else {
				startReplica(parts[1])
			}
		case "kill":
			if strings.ToLower(parts[1]) == "all" {
				for _, id := range replicas {
					killReplica(id)
				}
			} else {
				killReplica(parts[1])
			}

		case "dump":
			dumpAll()

		case "exit":
			dumpAll()
			os.Exit(0)
		}
		fmt.Print(" > ")
	}
}

func startReplica(id string) {
	cfg := fmt.Sprintf("configs/%s.json", id)

	cmd := exec.Command("go", "run", "./replica", cfg)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr

	err := cmd.Start()
	if err != nil {
		fmt.Println("failed:", err)
		return
	}

	port := extractPort(cfg)

	mu.Lock()
	processes[id] = &Process{cmd: cmd, port: port, id: id}
	mu.Unlock()

	fmt.Println("started", id)
}

func killReplica(id string) {
	mu.Lock()
	p, ok := processes[id]
	if !ok {
		mu.Unlock()
		fmt.Println("not running")
		return
	}
	mu.Unlock()

	if p.port > 0 {
		http.Get(fmt.Sprintf("http://localhost:%d/shutdown", p.port))
		time.Sleep(500 * time.Millisecond) // Give it time to shutdown
	}

	if p.cmd.Process != nil && p.cmd.ProcessState == nil {
		p.cmd.Process.Kill()
		p.cmd.Wait()
	}

	mu.Lock()
	delete(processes, id)
	mu.Unlock()

	fmt.Println("killed", id)
}

func dumpAll() {
	os.MkdirAll("configs/data", 0755)

	mu.Lock()
	ids := make([]string, 0, len(processes))
	for id := range processes {
		ids = append(ids, id)
	}
	mu.Unlock()

	for _, id := range ids {
		mu.Lock()
		p, ok := processes[id]
		mu.Unlock()
		if !ok {
			continue
		}

		resp, err := http.Get(fmt.Sprintf("http://localhost:%d/dump", p.port))
		if err != nil {
			fmt.Println("dump failed:", id)
			continue
		}

		var data map[string]any
		json.NewDecoder(resp.Body).Decode(&data)
		resp.Body.Close()

		file, _ := os.Create(fmt.Sprintf("configs/data/%s.json", id))
		json.NewEncoder(file).Encode(data)
		file.Close()
	}

	// Kill all processes and release ports
	mu.Lock()
	for id := range processes {
		mu.Unlock()
		killReplica(id)
		mu.Lock()
	}
	mu.Unlock()
}

func extractPort(configPath string) int {
	file, err := os.Open(configPath)
	if err != nil {
		fmt.Println("error opening config:", err)
		return 0
	}
	defer file.Close()

	var cfg Config
	err = json.NewDecoder(file).Decode(&cfg)
	if err != nil {
		fmt.Println("error decoding config:", err)
		return 0
	}

	return cfg.Port
}

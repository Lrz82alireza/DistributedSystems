package main

import (
	"bufio"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"
)

var replicaMap = map[string]int{
	"A1": 9001, "A2": 9002, "A3": 9003, "A4": 9004, "A5": 9005, "A6": 9006, "A7": 9007, "A8": 9008, "A9": 9009,
	"AA": 9010, "AB": 9011, "AC": 9012, "AD": 9013,
}

type Value struct {
	Key            string         `json:"key"`
	Value          string         `json:"value"`
	Version        int            `json:"version"`
	UpdatedBy      string         `json:"updatedBy"`
	OriginTS       int64          `json:"originTS"`
	LocalTimestamp int64          `json:"localTimestamp"`
	VectorClock    map[string]int `json:"vectorClock"`
}

func main() {
	replica := flag.String("replica", "A1", "replica to connect to (e.g., A1, A2, AA, etc.)")
	flag.Parse()

	port, ok := replicaMap[strings.ToUpper(*replica)]
	if !ok {
		fmt.Println("invalid replica name. valid names:", validReplicas())
		os.Exit(1)
	}

	baseURL := fmt.Sprintf("http://localhost:%d", port)
	currentReplica := *replica

	fmt.Printf("Connected to replica %s at %s\n", currentReplica, baseURL)
	fmt.Println("Commands: get <key>, put <key> <value>, connect <replica>, exit")
	fmt.Print("> ")

	scanner := bufio.NewScanner(os.Stdin)
	for scanner.Scan() {
		line := scanner.Text()
		parts := strings.Fields(line)

		if len(parts) == 0 {
			fmt.Print("> ")
			continue
		}

		switch parts[0] {
		case "get":
			if len(parts) < 2 {
				fmt.Println("usage: get <key>")
			} else {
				get(baseURL, parts[1])
			}

		case "put":
			if len(parts) < 3 {
				fmt.Println("usage: put <key> <value>")
			} else {
				put(baseURL, parts[1], strings.Join(parts[2:], " "))
			}

		case "connect":
			if len(parts) < 2 {
				fmt.Println("usage: connect <replica>")
			} else {
				newReplica := strings.ToUpper(parts[1])
				newPort, ok := replicaMap[newReplica]
				if !ok {
					fmt.Println("invalid replica name. valid names:", validReplicas())
				} else {
					baseURL = fmt.Sprintf("http://localhost:%d", newPort)
					currentReplica = newReplica
					fmt.Printf("Connected to replica %s\n", currentReplica)
				}
			}

		case "exit":
			os.Exit(0)

		default:
			fmt.Println("unknown command:", parts[0])
		}

		fmt.Print("> ")
	}
}

func validReplicas() string {
	replicas := make([]string, 0, len(replicaMap))
	for r := range replicaMap {
		replicas = append(replicas, r)
	}
	return strings.Join(replicas, ", ")
}

func get(baseURL, key string) {
	resp, err := http.Get(fmt.Sprintf("%s/kv/%s", baseURL, key))
	if err != nil {
		fmt.Println("error:", err)
		return
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		fmt.Println("error reading response:", err)
		return
	}

	if resp.StatusCode == http.StatusNotFound {
		fmt.Println("key not found")
		return
	}

	if resp.StatusCode != http.StatusOK {
		fmt.Printf("error: status %d\n", resp.StatusCode)
		return
	}

	var value Value
	err = json.Unmarshal(body, &value)
	if err != nil {
		fmt.Println("error parsing response:", err)
		return
	}

	fmt.Printf("key: %s\n", value.Key)
	fmt.Printf("value: %s\n", value.Value)
	fmt.Printf("version: %d\n", value.Version)
	fmt.Printf("updatedBy: %s\n", value.UpdatedBy)
	fmt.Printf("originTS: %d\n", value.OriginTS)
	fmt.Printf("vectorClock: %v\n", value.VectorClock)
}

func put(baseURL, key, value string) {
	payload := map[string]string{
		"key":   key,
		"value": value,
	}

	jsonData, err := json.Marshal(payload)
	if err != nil {
		fmt.Println("error:", err)
		return
	}

	req, err := http.NewRequest("PUT", fmt.Sprintf("%s/kv", baseURL), strings.NewReader(string(jsonData)))
	if err != nil {
		fmt.Println("error:", err)
		return
	}
	req.Header.Set("Content-Type", "application/json")

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		fmt.Println("error:", err)
		return
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		fmt.Println("error reading response:", err)
		return
	}

	if resp.StatusCode == http.StatusInternalServerError {
		fmt.Println("quorum not reached - write failed")
		return
	}

	if resp.StatusCode != http.StatusOK {
		fmt.Printf("error: status %d\n", resp.StatusCode)
		return
	}

	var result Value
	err = json.Unmarshal(body, &result)
	if err != nil {
		fmt.Println("error parsing response:", err)
		return
	}

	fmt.Printf("written: %s = %s (version %d)\n", result.Key, result.Value, result.Version)
}

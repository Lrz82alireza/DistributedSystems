package main

import (
	"bufio"
	"encoding/json"
	"fmt"
	"log"
	"os"
	"strings"
)

type Interface struct {
	requestPipePath  string
	responsePipePath string
	reqWriter        *bufio.Writer
	respReader       *bufio.Reader
	reqFile          *os.File
	respFile         *os.File
}

func NewInterface(requestPath string, responsePath string) *Interface {
	return &Interface{
		requestPipePath:  requestPath,
		responsePipePath: responsePath,
	}
}

func (i *Interface) openPipes() error {
	reqFile, err := os.OpenFile(i.requestPipePath, os.O_WRONLY, os.ModeNamedPipe)
	if err != nil {
		return fmt.Errorf("cannot open request pipe (is worker running?): %v", err)
	}

	i.reqFile = reqFile
	i.reqWriter = bufio.NewWriter(reqFile)

	respFile, err := os.OpenFile(i.responsePipePath, os.O_RDONLY, os.ModeNamedPipe)
	if err != nil {
		i.reqFile.Close()
		return fmt.Errorf("cannot open response pipe (is worker running?): %v", err)
	}

	i.respFile = respFile
	i.respReader = bufio.NewReader(respFile)

	return nil
}

func (i *Interface) closePipes() {
	if i.reqFile != nil {
		err := i.reqFile.Close()
		if err != nil {
			fmt.Println("cannot close request pipe (is worker running?)", err)
		}
	}
	if i.respFile != nil {
		err := i.respFile.Close()
		if err != nil {
			fmt.Println("cannot close response pipe (is worker running?)", err)
		}

	}
}

func (i *Interface) sendRequest(requestLine string) (status string, result float64, errMsg string, err error) {
	if _, err := i.reqWriter.WriteString(requestLine + "\n"); err != nil {
		return "", 0, "", fmt.Errorf("failed to write request: %v", err)
	}
	if err := i.reqWriter.Flush(); err != nil {
		return "", 0, "", fmt.Errorf("failed to flush request: %v", err)
	}

	responseLine, err := i.respReader.ReadString('\n')
	if err != nil {
		return "", 0, "", fmt.Errorf("failed to read response: %v", err)
	}
	responseLine = strings.TrimSpace(responseLine)

	var resp struct {
		Status string  `json:"status"`
		Result float64 `json:"result,omitempty"`
		Error  string  `json:"error,omitempty"`
	}
	if err := json.Unmarshal([]byte(responseLine), &resp); err != nil {
		return "", 0, "", fmt.Errorf("invalid JSON response: %v", err)
	}

	return resp.Status, resp.Result, resp.Error, nil
}

func (i *Interface) Run() error {
	if err := i.openPipes(); err != nil {
		return err
	}
	defer i.closePipes()

	log.Println("Interface started. Enter commands like 'ADD 5 7' or 'exit' to quit.")

	reader := bufio.NewReader(os.Stdin)
	for {
		fmt.Print("> ")
		input, err := reader.ReadString('\n')
		if err != nil {
			log.Printf("Error reading input: %v", err)
			continue
		}
		input = strings.TrimSpace(input)
		if input == "" {
			continue
		}
		if input == "exit" {
			log.Println("Exiting interface...")
			break
		}

		status, result, errMsg, err := i.sendRequest(input)
		if err != nil {
			log.Printf("Request failed: %v", err)
			fmt.Println("Error:", err)
			continue
		}

		if status == "OK" {
			fmt.Printf("%s %v\n", status, result)
		} else {
			fmt.Printf("%s %s\n", status, errMsg)
		}
	}
	return nil
}

func main() {
	client := NewInterface("/tmp/calc_req_pipe", "/tmp/calc_resp_pipe")
	if err := client.Run(); err != nil {
		log.Fatalf("Interface error: %v", err)
	}
}

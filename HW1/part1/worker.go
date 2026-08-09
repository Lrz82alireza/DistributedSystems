// worker.go
package main

import (
	"bufio"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"os"
	"os/signal"
	"strconv"
	"strings"
	"syscall"
)

type Worker struct {
	requestPipePath  string
	responsePipePath string
}

func NewWorker(requestPath string, responsePath string) *Worker {
	return &Worker{
		requestPipePath:  requestPath,
		responsePipePath: responsePath,
	}
}

func (w *Worker) createPipe(pipePath string) error {
	if _, err := os.Stat(pipePath); os.IsNotExist(err) {
		if err := syscall.Mkfifo(pipePath, 0666); err != nil {
			return fmt.Errorf("failed to create pipe %s: %v", pipePath, err)
		}
		log.Printf("Pipe created: %s", pipePath)
	} else if err != nil {
		return fmt.Errorf("failed to stat pipe %s: %v", pipePath, err)
	} else {
		log.Printf("Pipe already exists: %s", pipePath)
	}
	return nil
}

func (w *Worker) removePipe(pipePath string) error {
	if err := os.Remove(pipePath); err != nil && !os.IsNotExist(err) {
		return fmt.Errorf("failed to remove pipe %s: %v", pipePath, err)
	}
	return nil
}

func (w *Worker) add(a float64, b float64) (float64, error) {
	return a + b, nil
}

func (w *Worker) sub(a float64, b float64) (float64, error) {
	return a - b, nil
}

func (w *Worker) mul(a float64, b float64) (float64, error) {
	return a * b, nil
}

func (w *Worker) max(a float64, b float64) (m float64, e error) {
	if a < b {
		return b, nil
	} else {
		return a, nil
	}
}

func (w *Worker) min(a float64, b float64) (float64, error) {
	if a < b {
		return a, nil
	} else {
		return b, nil
	}
}

func (w *Worker) div(a float64, b float64) (float64, error) {
	if b == 0 {
		return 0, fmt.Errorf("division by zero")
	}
	return a / b, nil
}

func (w *Worker) parseAndCompute(requestLine string) (float64, error) {
	parts := strings.Fields(requestLine)
	if len(parts) != 3 {
		return 0, fmt.Errorf("invalid number of arguments: expected 3, got %d", len(parts))
	}

	op := strings.ToUpper(parts[0])
	aStr, bStr := parts[1], parts[2]

	a, err := strconv.ParseFloat(aStr, 64)
	if err != nil {
		return 0, fmt.Errorf("invalid first operand: %v", err)
	}
	b, err := strconv.ParseFloat(bStr, 64)
	if err != nil {
		return 0, fmt.Errorf("invalid second operand: %v", err)
	}

	switch op {
	case "ADD":
		return w.add(a, b)
	case "SUB":
		return w.sub(a, b)
	case "MUL":
		return w.mul(a, b)
	case "DIV":
		return w.div(a, b)
	case "MIN":
		return w.min(a, b)
	case "MAX":
		return w.max(a, b)
	default:
		return 0, fmt.Errorf("unknown operation: %s", op)
	}
}

func (w *Worker) handleRequest(reqReader *bufio.Reader, respWriter *bufio.Writer) error {
	line, err := reqReader.ReadString('\n')
	if err != nil {
		if err == io.EOF {
			return fmt.Errorf("request pipe closed by writer")
		}
		return fmt.Errorf("failed to read request: %v", err)
	}
	line = strings.TrimSpace(line)
	if line == "" {
		return nil
	}
	log.Printf("Received request: %s", line)

	result, computeErr := w.parseAndCompute(line)

	type Response struct {
		Status string  `json:"status"`
		Result float64 `json:"result,omitempty"`
		Error  string  `json:"error,omitempty"`
	}

	var resp Response
	if computeErr != nil {
		resp = Response{
			Status: "ERR",
			Error:  computeErr.Error(),
		}
	} else {
		resp = Response{
			Status: "OK",
			Result: result,
		}
	}

	jsonData, err := json.Marshal(resp)
	if err != nil {
		return fmt.Errorf("failed to marshal JSON: %v", err)
	}

	if _, err := respWriter.WriteString(string(jsonData) + "\n"); err != nil {
		return fmt.Errorf("failed to write response: %v", err)
	}
	if err := respWriter.Flush(); err != nil {
		return fmt.Errorf("failed to flush response: %v", err)
	}
	log.Printf("Sent response: %s", jsonData)
	return nil
}

func (w *Worker) Run() error {
	if err := w.createPipe(w.requestPipePath); err != nil {
		return err
	}
	if err := w.createPipe(w.responsePipePath); err != nil {
		return err
	}

	reqFile, err := os.OpenFile(w.requestPipePath, os.O_RDONLY, os.ModeNamedPipe)
	if err != nil {
		return fmt.Errorf("failed to open request pipe for reading: %v", err)
	}
	defer reqFile.Close()

	respFile, err := os.OpenFile(w.responsePipePath, os.O_WRONLY, os.ModeNamedPipe)
	if err != nil {
		return fmt.Errorf("failed to open response pipe for writing: %v", err)
	}
	defer respFile.Close()

	reqReader := bufio.NewReader(reqFile)
	respWriter := bufio.NewWriter(respFile)

	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, os.Interrupt, syscall.SIGTERM)
	done := make(chan struct{})

	go func() {
		<-sigChan
		log.Println("Shutdown signal received, cleaning up...")
		reqFile.Close()
		respFile.Close()
		close(done)
	}()

	log.Println("Worker is running and waiting for requests...")
	for {
		select {
		case <-done:
			log.Println("Exiting worker loop")
			w.removePipe(w.requestPipePath)
			w.removePipe(w.responsePipePath)
			return nil
		default:
		}

		if err := w.handleRequest(reqReader, respWriter); err != nil {
			log.Printf("Error in handleRequest: %v", err)
			if strings.Contains(err.Error(), "closed") || strings.Contains(err.Error(), "EOF") ||
				strings.Contains(err.Error(), "request pipe closed") {
				log.Println("Pipe appears to be closed, shutting down worker.")
				break
			}
			break
		}
	}

	w.removePipe(w.requestPipePath)
	w.removePipe(w.responsePipePath)
	return nil
}

func main() {
	worker := NewWorker("/tmp/calc_req_pipe", "/tmp/calc_resp_pipe")
	if err := worker.Run(); err != nil {
		log.Fatalf("Worker failed: %v", err)
	}
	log.Println("Worker terminated successfully")
}

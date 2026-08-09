// part2/main.go
package main

import (
	"encoding/csv"
	"encoding/json"
	"fmt"
	"log"
	"math"
	"os"
	"path/filepath"
	"runtime"
	"sync"
	"sync/atomic"
	"time"
)

type Result struct {
	GOMAXPROCS   int
	Goroutines   int
	Workload     string
	TotalTimeMs  float64
	Throughput   float64
	AvgLatencyMs float64
	MaxLatencyMs float64
	MinLatencyMs float64
	StdDevMs     float64
	BlockCount   uint64
}

func computeCPUIntensive(iterations int) {
	sum := 0.0
	for i := 0; i < iterations; i++ {
		sum += math.Sqrt(float64(i))
	}
	_ = sum
}

func runCPUBound(goroutines int, workPerGoroutine int) (latencies []time.Duration, totalTime time.Duration, err error) {
	var wg sync.WaitGroup
	start := time.Now()
	latencyChan := make(chan time.Duration, goroutines)

	for i := 0; i < goroutines; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			goroStart := time.Now()
			computeCPUIntensive(workPerGoroutine)
			latencyChan <- time.Since(goroStart)
		}()
	}
	wg.Wait()
	close(latencyChan)
	totalTime = time.Since(start)

	for lat := range latencyChan {
		latencies = append(latencies, lat)
	}
	return latencies, totalTime, nil
}

func runMixed(goroutines int, workPerGoroutine int, contentionIterations int) (latencies []time.Duration, totalTime time.Duration, blockCount uint64, err error) {
	sem := make(chan struct{}, 1)
	sem <- struct{}{}
	var wg sync.WaitGroup
	start := time.Now()
	latencyChan := make(chan time.Duration, goroutines)
	var blockCnt uint64

	for i := 0; i < goroutines; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			goroStart := time.Now()
			computeCPUIntensive(workPerGoroutine / 10)
			for j := 0; j < contentionIterations; j++ {
				select {
				case <-sem:
					computeCPUIntensive(workPerGoroutine / 100)
					sem <- struct{}{}
				default:
					atomic.AddUint64(&blockCnt, 1)
					runtime.Gosched()
				}
			}
			latencyChan <- time.Since(goroStart)
		}()
	}
	wg.Wait()
	close(latencyChan)
	totalTime = time.Since(start)

	for lat := range latencyChan {
		latencies = append(latencies, lat)
	}
	return latencies, totalTime, blockCnt, nil
}

func computeStats(durations []time.Duration) (minMs, maxMs, avgMs, stddevMs float64) {
	if len(durations) == 0 {
		return 0, 0, 0, 0
	}
	ms := make([]float64, len(durations))
	sum := 0.0
	for i, d := range durations {
		ms[i] = float64(d.Microseconds()) / 1000.0
		sum += ms[i]
	}
	avg := sum / float64(len(ms))
	min := ms[0]
	max := ms[0]
	for _, v := range ms {
		if v < min {
			min = v
		}
		if v > max {
			max = v
		}
	}
	var sqDiff float64
	for _, v := range ms {
		diff := v - avg
		sqDiff += diff * diff
	}
	stddev := math.Sqrt(sqDiff / float64(len(ms)))
	return min, max, avg, stddev
}

func runBenchmark(goroutines int, gomaxprocs int, workload string) (Result, error) {
	runtime.GOMAXPROCS(gomaxprocs)

	cpuWorkIter := 50_000_000
	mixContentionIter := 5000
	mixCPUWork := 5_000_000

	var latencies []time.Duration
	var totalTime time.Duration
	var blockCount uint64
	var err error

	switch workload {
	case "cpu":
		latencies, totalTime, err = runCPUBound(goroutines, cpuWorkIter)
		if err != nil {
			return Result{}, err
		}
		blockCount = 0
	case "mixed":
		latencies, totalTime, blockCount, err = runMixed(goroutines, mixCPUWork, mixContentionIter)
		if err != nil {
			return Result{}, err
		}
	default:
		return Result{}, fmt.Errorf("unknown workload: %s", workload)
	}

	minMs, maxMs, avgMs, stddevMs := computeStats(latencies)
	throughput := float64(goroutines) / totalTime.Seconds()

	return Result{
		GOMAXPROCS:   gomaxprocs,
		Goroutines:   goroutines,
		Workload:     workload,
		TotalTimeMs:  float64(totalTime.Microseconds()) / 1000.0,
		Throughput:   throughput,
		AvgLatencyMs: avgMs,
		MaxLatencyMs: maxMs,
		MinLatencyMs: minMs,
		StdDevMs:     stddevMs,
		BlockCount:   blockCount,
	}, nil
}

func saveResults(results []Result, dir string) error {
	if err := os.MkdirAll(dir, 0755); err != nil {
		return fmt.Errorf("failed to create results dir: %v", err)
	}

	csvPath := filepath.Join(dir, "benchmark_results.csv")
	csvFile, err := os.Create(csvPath)
	if err != nil {
		return err
	}
	defer csvFile.Close()
	writer := csv.NewWriter(csvFile)
	defer writer.Flush()
	writer.Write([]string{"GOMAXPROCS", "Goroutines", "Workload", "TotalTimeMs", "Throughput", "AvgLatencyMs", "MaxLatencyMs", "MinLatencyMs", "StdDevMs", "BlockCount"})
	for _, r := range results {
		writer.Write([]string{
			fmt.Sprint(r.GOMAXPROCS),
			fmt.Sprint(r.Goroutines),
			r.Workload,
			fmt.Sprintf("%.2f", r.TotalTimeMs),
			fmt.Sprintf("%.2f", r.Throughput),
			fmt.Sprintf("%.2f", r.AvgLatencyMs),
			fmt.Sprintf("%.2f", r.MaxLatencyMs),
			fmt.Sprintf("%.2f", r.MinLatencyMs),
			fmt.Sprintf("%.2f", r.StdDevMs),
			fmt.Sprint(r.BlockCount),
		})
	}
	log.Printf("CSV saved to %s", csvPath)

	jsonPath := filepath.Join(dir, "benchmark_results.json")
	jsonData, err := json.MarshalIndent(results, "", "  ")
	if err != nil {
		return err
	}
	if err := os.WriteFile(jsonPath, jsonData, 0644); err != nil {
		return err
	}
	log.Printf("JSON saved to %s", jsonPath)

	return nil
}

func main() {
	goroutineCounts := []int{1, 2, 4, 8, 16, 32, 64}
	gomaxprocsValues := []int{1, 2, runtime.NumCPU()}
	workloads := []string{"cpu", "mixed"}

	var allResults []Result

	for _, gomax := range gomaxprocsValues {
		for _, wl := range workloads {
			for _, n := range goroutineCounts {
				log.Printf("Running: GOMAXPROCS=%d, workload=%s, goroutines=%d", gomax, wl, n)
				res, err := runBenchmark(n, gomax, wl)
				if err != nil {
					log.Printf("Error: %v", err)
					continue
				}
				allResults = append(allResults, res)
			}
		}
	}

	if err := saveResults(allResults, "results"); err != nil {
		log.Fatalf("Failed to save results: %v", err)
	}

	fmt.Println("Benchmark complete. Results saved in ./results/")
}

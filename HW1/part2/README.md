# Part 2 — Concurrency, Scheduling, and Context

This directory contains the benchmark program used to analyze the effects of goroutines, Go scheduler behavior, and context switching under different workloads.

The program runs multiple experiments with different numbers of goroutines and different GOMAXPROCS values, collects performance metrics, and generates result files and an HTML report.

## How to run the benchmark

open a terminal inside this directory and run: 
```bash
go run main.go
```

The program will execute all benchmark configurations and store the results in the results directory.
These files would be generated:
```
benchmark_results.csv
benchmark_results.json
```

Surely, generating these raw files isn't enough, so there is another file in the same directoy named `html_report.go` that can be used to create a more visual and user-friendly output.

## How to generate an HTML report?

simple, just run 
```bash
go run html_report.go
```

It'll generate a new file named `report.html` which contains a more user-friendly output view. Open it in your favorite browser

## Benchmark parameters

The program automatically runs experiments using different values for: 

### number of go routines `goroutineCount`
```
1
2
4
8
16
32
64
```

### Maximum number of processors `GOMAXPROCS`

```
1
2
runtime.NumCPU()
```

## Workload Types

### CPU Bound
Each goroutine performs a purely computational task without shared resources.

This workload mainly stresses the CPU and Go scheduler.

### Mixed Workload

Each goroutine performs computation but also competes for a shared resource, introducing contention and blocking.

This workload simulates real-world scenarios where multiple tasks access shared resources.

## Collected Metrics

Collected metrics
For each experiment configuration the following metrics are recorded:

- Total execution time
- Throughput
- Average latency
- Maximum latency
- Minimum latency
- Latency standard deviation
- Number of goroutines
- GOMAXPROCS value
- Block count (for mixed workload)

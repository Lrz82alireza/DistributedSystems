# Part 1: Inter-Process Communication using Named Pipes

This directory contains two independent Go programs:  
- `worker.go` – the computation server.  
- `interface.go` – the interactive client.

## How to run the Worker

Open a terminal and execute:

```bash
go run worker.go
```

The worker will create two named pipes (/tmp/calc_req_pipe and /tmp/calc_resp_pipe) and wait for incoming requests.

## How to run the Interface

Once the worker is running, open another terminal and execute:

```bash
go run interface.go
```

## Correct execution order

1. First start the worker.
2. Then start the interface.

## Sample input and output

```bash
> ADD 5 7
OK 12
> SUB 10 3
OK 7
> MUL 4 6
OK 24
> DIV 8 2
OK 4
> DIV 5 0
ERR division by zero
> ADD 5
ERR invalid number of arguments: expected 3, got 2
> ADD HH 7
ERR invalid first operand: strconv.ParseFloat: parsing "HH": invalid syntax
> JAM 1 2
ERR unknown operation: JAM
> exit
2026/05/13 21:00:38 Exiting interface.
```

## Message exchange protocol

### Pipes
- Request pipe: ```/tmp/calc_req_pipe``` (used by interface to send requests)
- Response pipe: ```/tmp/calc_resp_pipe``` (used by worker to send responses)

### Request format

A single line of text:

```bash 
OP A B 
```

where OP is one of ADD, SUB, MUL, DIV, and A, B are numbers (integer or floating point).

Example: ```ADD 5 7```

### Rsponse format

A JSON string terminated by a newline ```(\n)```.

#### Success response:

```bash
{"status":"ok","result":12}
```

#### Error response:

```bash
{"status":"error","error":"division by zero"}
```
## Notes

- Named pipes are created in ```/tmp``` and are visible with ```ls -l /tmp/calc_*``` while the worker is running.
- The worker is responsible for creating and deleting the pipes. The interface only opens them. 
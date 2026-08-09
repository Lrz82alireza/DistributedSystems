# HW2: Distributed System (RPC & VMs)

This repository contains a simple distributed system implemented in Go, spanning across 3 Virtual Machines using RPC for communication. The setup and deployment are fully automated using a shell script and Multipass.

## Directory Structure
- `auth-vm/`: Handles user authentication via RPC (VM2).
- `file-vm/`: Serves files securely via RPC (VM3).
- `web-vm/`: Serves the user interface and acts as a client to VM2 and VM3 (VM1).
- `manage.sh`: Automation script for setting up VMs, building binaries, deploying, and running the services.

## Prerequisites
- Go 1.18 or higher installed on the host machine.
- `multipass` installed for lightweight VM management.
- `gnome-terminal` (default on Ubuntu) for viewing real-time logs.

## Quick Start Guide

You can manage the entire lifecycle of this project using the `manage.sh` script. First, make it executable:
chmod +x manage.sh

### 1. Setup Virtual Machines
Run the setup command to create three VMs (vm1, vm2, vm3):
./manage.sh setup
*Important:* After running this, note the IP addresses of `vm2` and `vm3` and update the `authAddress` and `fileAddress` variables in `web-vm/main.go` (Mode 2).

### 2. Build Binaries
Compile the Go code into standalone Linux binaries:
./manage.sh build

### 3. Deploy
Transfer the compiled binaries and necessary assets (HTML templates, files, JSON data) to the VMs:
./manage.sh deploy

### 4. Run Services
Start the RPC and Web servers. This will open new terminal tabs to display real-time logs:
./manage.sh start
*Once running, open your browser and navigate to the IP address of VM1 on port 8080 (e.g., `http://<VM1_IP>:8080`).*

### 5. Stop or Shutdown
- To gracefully stop the Go services: `./manage.sh stop`
- To completely power off the VMs and free up RAM: `./manage.sh shutdown`
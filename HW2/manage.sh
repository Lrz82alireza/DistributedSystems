#!/bin/bash

# Configuration
VM1="vm1"
VM2="vm2"
VM3="vm3"

setup() {
    echo "Checking and setting up Virtual Machines..."
    for vm in $VM1 $VM2 $VM3; do
        if multipass info $vm > /dev/null 2>&1; then
            echo "[INFO] $vm already exists. Skipping creation."
        else
            echo "[ACTION] Creating $vm (512MB RAM)..."
            multipass launch --name $vm --memory 512M
        fi
    done
    echo "------------------------------------------------"
    echo "Setup Complete! Here are your VM IP Addresses:"
    multipass list
    echo "------------------------------------------------"
    echo "IMPORTANT: Copy the IPs of $VM2 and $VM3 and update 'web-vm/main.go' before building!"
}

build() {
    echo "Building Go binaries for Linux (amd64)..."
    
    echo "[BUILD] Compiling Auth Server..."
    cd auth-vm && env GOOS=linux GOARCH=amd64 go build -o auth-server main.go && cd ..
    
    echo "[BUILD] Compiling File Server..."
    cd file-vm && env GOOS=linux GOARCH=amd64 go build -o file-server main.go && cd ..
    
    echo "[BUILD] Compiling Web Server..."
    cd web-vm && env GOOS=linux GOARCH=amd64 go build -o web-server main.go && cd ..
    
    echo "All binaries built successfully."
}

deploy() {
    echo "Deploying files to Virtual Machines..."

    echo "[DEPLOY] Transferring to $VM2 (Auth)..."
    multipass transfer auth-vm/auth-server $VM2:
    multipass transfer auth-vm/users.json $VM2:

    echo "[DEPLOY] Transferring to $VM3 (File)..."
    multipass transfer file-vm/file-server $VM3:
    multipass exec $VM3 -- rm -rf files  
    multipass transfer -r file-vm/files $VM3:

    echo "[DEPLOY] Transferring to $VM1 (Web)..."
    multipass transfer web-vm/web-server $VM1:
    multipass exec $VM1 -- rm -rf templates 
    multipass transfer -r web-vm/templates $VM1:

    echo "Deployment complete."
}

start() {
    echo "Starting services in new terminal tabs..."
    
    gnome-terminal --tab --title="VM2 - Auth Server" -- bash -c "echo 'Starting Auth Server on VM2...'; multipass exec $VM2 -- ./auth-server; exec bash"
    sleep 1

    gnome-terminal --tab --title="VM3 - File Server" -- bash -c "echo 'Starting File Server on VM3...'; multipass exec $VM3 -- ./file-server; exec bash"
    sleep 1

    gnome-terminal --tab --title="VM1 - Web Server" -- bash -c "echo 'Starting Web Server on VM1...'; multipass exec $VM1 -- ./web-server; exec bash"
    
    echo "Services are running! Check the new tabs in your terminal."
}
stop() {
    echo "Stopping all services..."
    multipass exec $VM2 -- pkill -f auth-server || echo "$VM2 already stopped."
    multipass exec $VM3 -- pkill -f file-server || echo "$VM3 already stopped."
    multipass exec $VM1 -- pkill -f web-server || echo "$VM1 already stopped."
    echo "All services stopped."
}

shutdown() {
    echo "Shutting down Virtual Machines to free up RAM..."
    multipass stop $VM1 $VM2 $VM3
    echo "All VMs are powered off."
}

case "$1" in
    setup) setup ;;
    build) build ;;
    deploy) deploy ;;
    start) start ;;
    stop) stop ;;
    shutdown) shutdown ;;
    *) 
        echo "Usage: ./manage.sh {setup|build|deploy|start|stop|shutdown}"
        echo "  setup    : Creates VMs if they don't exist and shows their IPs."
        echo "  build    : Compiles the Go code into Linux binaries."
        echo "  deploy   : Transfers binaries and folders to the VMs."
        echo "  start    : Runs the services in new terminal tabs."
        echo "  stop     : Kills the running Go services."
        echo "  shutdown : Powers off the VMs completely."
        ;;
esac
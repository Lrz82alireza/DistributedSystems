package main

import (
	"log"
	"net"
	"net/rpc"
	"os"
	"path/filepath"
)

// --- CONFIGURATION ---

// Mode 1: Localhost Environment (Active)
// var listenAddress string = ":9003"

// Mode 2: Virtual Machine Environment (Commented)
var listenAddress string = "0.0.0.0:9003"

// --- END CONFIGURATION ---

type EmptyRequest struct{}

type FileMetadata struct {
	Name      string
	Extension string
}

type MetadataResponse struct {
	Files   []FileMetadata
	Success bool
	Message string
}

type FileRequest struct {
	FileName string
}

type FileResponse struct {
	Content []byte
	Success bool
	Message string
}

type FileService struct{}

func getLocalIP() string {
	var addrs []net.Addr
	var err error
	addrs, err = net.InterfaceAddrs()
	if err != nil {
		return "127.0.0.1"
	}
	var addr net.Addr
	for _, addr = range addrs {
		var ipNet *net.IPNet
		var isIpNet bool
		ipNet, isIpNet = addr.(*net.IPNet)
		if isIpNet && !ipNet.IP.IsLoopback() {
			if ipNet.IP.To4() != nil {
				return ipNet.IP.String()
			}
		}
	}
	return "127.0.0.1"
}

func (f *FileService) GetMetadata(req *EmptyRequest, res *MetadataResponse) error {
	log.Println("[RPC CALL] GetMetadata invoked.")

	var dirPath string = "files"
	var entries []os.DirEntry
	var err error

	entries, err = os.ReadDir(dirPath)
	if err != nil {
		log.Println("[ERROR] Could not read files directory.")
		res.Success = false
		res.Message = "Cannot read files directory."
		return nil
	}

	var fileList []FileMetadata = make([]FileMetadata, 0)
	var entry os.DirEntry
	for _, entry = range entries {
		if !entry.IsDir() {
			var name string = entry.Name()
			var ext string = filepath.Ext(name)
			var meta FileMetadata = FileMetadata{
				Name:      name,
				Extension: ext,
			}
			fileList = append(fileList, meta)
		}
	}

	log.Printf("[SUCCESS] Returned metadata for %d files.", len(fileList))
	res.Files = fileList
	res.Success = true
	res.Message = "Metadata retrieved."
	return nil
}

func (f *FileService) GetFile(req *FileRequest, res *FileResponse) error {
	log.Printf("[RPC CALL] GetFile invoked for: %s", req.FileName)

	var filePath string = filepath.Join("files", req.FileName)
	var data []byte
	var err error

	data, err = os.ReadFile(filePath)
	if err != nil {
		log.Printf("[ERROR] File '%s' not found or cannot be read.", req.FileName)
		res.Success = false
		res.Message = "File not found or cannot be read."
		res.Content = nil
		return nil
	}

	log.Printf("[SUCCESS] File '%s' served successfully.", req.FileName)
	res.Success = true
	res.Message = "File retrieved successfully."
	res.Content = data
	return nil
}

func main() {
	var err error
	var fileService *FileService = &FileService{}

	err = rpc.Register(fileService)
	if err != nil {
		log.Fatal("Error registering File service: ", err)
	}

	var listener net.Listener
	listener, err = net.Listen("tcp", listenAddress)
	if err != nil {
		log.Fatal("Listener error: ", err)
	}

	var systemIP string = getLocalIP()
	log.Printf("File Service (VM3) starting. System IP: %s, Listening on: %s", systemIP, listenAddress)

	rpc.Accept(listener)
}

package main

import (
	"html/template"
	"log"
	"net"
	"net/http"
	"net/rpc"
	"path/filepath"
	"strings"
)

// --- CONFIGURATION ---

// Mode 1: Localhost Environment (Active)
// var authAddress string = "localhost:9002"
// var fileAddress string = "localhost:9003"
// var webListenAddress string = ":8080"

// Mode 2: Virtual Machine Environment (Commented)
var authAddress string = "10.100.152.79:9002"
var fileAddress string = "10.100.152.116:9003"
var webListenAddress string = "0.0.0.0:8080"

// --- END CONFIGURATION ---

type FileMetadata struct {
	Name      string
	Extension string
}

type PageData struct {
	Error        string
	FileSuccess  bool
	FileMessage  string
	MetadataList []FileMetadata
}

type LoginRequest struct {
	Username string
	Password string
}

type LoginResponse struct {
	Success bool
	Message string
}

type EmptyRequest struct{}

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

func loginHandler(w http.ResponseWriter, r *http.Request) {
	var err error
	var tmpl *template.Template
	var data PageData = PageData{}

	tmpl, err = template.ParseFiles("templates/login.html")
	if err != nil {
		http.Error(w, "Template error", http.StatusInternalServerError)
		return
	}

	if r.Method == "GET" {
		log.Println("[HTTP GET] /login requested.")
		tmpl.Execute(w, data)
		return
	}

	if r.Method == "POST" {
		var username string = r.FormValue("username")
		var password string = r.FormValue("password")

		log.Printf("[HTTP POST] Login attempt for user: %s. Connecting to VM2 at %s...", username, authAddress)

		var client *rpc.Client
		client, err = rpc.Dial("tcp", authAddress)
		if err != nil {
			log.Println("[ERROR] VM2 Connection failed: ", err)
			data.Error = "Could not connect to Auth Service (VM2)"
			tmpl.Execute(w, data)
			return
		}
		defer client.Close()

		var req LoginRequest = LoginRequest{Username: username, Password: password}
		var res LoginResponse = LoginResponse{}

		err = client.Call("AuthService.Login", &req, &res)
		if err != nil {
			log.Println("[ERROR] VM2 RPC Call failed: ", err)
			data.Error = "RPC Call failed"
			tmpl.Execute(w, data)
			return
		}

		if res.Success {
			log.Println("[SUCCESS] Authentication passed. Fetching metadata from VM3...")
			fetchMetadataAndRenderHome(w)
		} else {
			log.Println("[FAILED] Authentication failed.")
			data.Error = res.Message
			tmpl.Execute(w, data)
		}
	}
}

func fetchMetadataAndRenderHome(w http.ResponseWriter) {
	var err error
	var tmpl *template.Template
	var data PageData = PageData{}

	tmpl, err = template.ParseFiles("templates/home.html")
	if err != nil {
		http.Error(w, "Template error", http.StatusInternalServerError)
		return
	}

	log.Printf("[RPC CALL] Requesting file metadata from VM3 at %s...", fileAddress)
	var client *rpc.Client
	client, err = rpc.Dial("tcp", fileAddress)
	if err != nil {
		log.Println("[ERROR] VM3 Connection failed: ", err)
		data.FileSuccess = false
		data.FileMessage = "Could not connect to File Service (VM3)"
		tmpl.Execute(w, data)
		return
	}
	defer client.Close()

	var req EmptyRequest = EmptyRequest{}
	var res MetadataResponse = MetadataResponse{}

	err = client.Call("FileService.GetMetadata", &req, &res)
	if err != nil {
		log.Println("[ERROR] VM3 RPC Call failed: ", err)
		data.FileSuccess = false
		data.FileMessage = "RPC Call to File Service failed"
		tmpl.Execute(w, data)
		return
	}

	data.FileSuccess = res.Success
	data.FileMessage = res.Message
	data.MetadataList = res.Files

	log.Println("[SUCCESS] Home page rendered with metadata.")
	tmpl.Execute(w, data)
}

func viewHandler(w http.ResponseWriter, r *http.Request) {
	var fileName string = r.URL.Query().Get("file")
	if fileName == "" {
		http.Error(w, "File name is required", http.StatusBadRequest)
		return
	}

	log.Printf("[HTTP GET] /view requested for file: %s. Connecting to VM3 at %s...", fileName, fileAddress)

	var err error
	var client *rpc.Client
	client, err = rpc.Dial("tcp", fileAddress)
	if err != nil {
		log.Println("[ERROR] VM3 Connection failed: ", err)
		http.Error(w, "Could not connect to File Service (VM3)", http.StatusInternalServerError)
		return
	}
	defer client.Close()

	var req FileRequest = FileRequest{FileName: fileName}
	var res FileResponse = FileResponse{}

	log.Printf("[RPC CALL] Requesting content for file '%s' from VM3...", fileName)
	err = client.Call("FileService.GetFile", &req, &res)
	if err != nil || !res.Success {
		log.Println("[ERROR] VM3 File retrieval failed.")
		http.Error(w, "Failed to retrieve file from VM3", http.StatusNotFound)
		return
	}

	var ext string = strings.ToLower(filepath.Ext(fileName))
	var contentType string = "text/plain"

	switch ext {
	case ".png":
		contentType = "image/png"
	case ".jpg", ".jpeg":
		contentType = "image/jpeg"
	case ".gif":
		contentType = "image/gif"
	}

	w.Header().Set("Content-Type", contentType)

	var writtenBytes int
	writtenBytes, err = w.Write(res.Content)
	if err != nil {
		log.Println("[ERROR] Failed to write response: ", err)
	} else {
		log.Printf("[SUCCESS] Delivered %d bytes to client for file '%s'.", writtenBytes, fileName)
	}
}

func main() {
	http.HandleFunc("/", loginHandler)
	http.HandleFunc("/login", loginHandler)
	http.HandleFunc("/view", viewHandler)

	var systemIP string = getLocalIP()
	log.Printf("Web Server (VM1) starting. System IP: %s, Listening on: %s", systemIP, webListenAddress)

	var err error = http.ListenAndServe(webListenAddress, nil)
	if err != nil {
		log.Fatal("Server error: ", err)
	}
}

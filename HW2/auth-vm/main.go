package main

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"log"
	"net"
	"net/rpc"
	"os"
)

// --- CONFIGURATION ---

// Mode 1: Localhost Environment (Active)
// var listenAddress string = ":9002"

// Mode 2: Virtual Machine Environment (Commented)
var listenAddress string = "0.0.0.0:9002"

// --- END CONFIGURATION ---

type LoginRequest struct {
	Username string
	Password string
}

type LoginResponse struct {
	Success bool
	Message string
}

type UserData struct {
	Username string `json:"username"`
	Password string `json:"password"`
}

type AuthService struct {
	Users map[string]string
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

func (s *AuthService) Login(req *LoginRequest, res *LoginResponse) error {
	var username string = req.Username
	var password string = req.Password

	log.Printf("[RPC CALL] Login invoked for user: %s", username)

	var storedHash string
	var exists bool
	storedHash, exists = s.Users[username]

	if !exists {
		log.Printf("[FAILED] User '%s' not found.", username)
		res.Success = false
		res.Message = "User not found."
		return nil
	}

	var hasher = sha256.New()
	hasher.Write([]byte(password))
	var hashedPassword string = hex.EncodeToString(hasher.Sum(nil))

	if storedHash == hashedPassword {
		log.Printf("[SUCCESS] User '%s' logged in.", username)
		res.Success = true
		res.Message = "Login successful."
	} else {
		log.Printf("[FAILED] Invalid credentials for user '%s'.", username)
		res.Success = false
		res.Message = "Invalid credentials."
	}

	return nil
}

func main() {
	var err error
	var fileData []byte
	fileData, err = os.ReadFile("users.json")
	if err != nil {
		log.Fatal("Error reading users.json: ", err)
	}

	var usersList []UserData
	err = json.Unmarshal(fileData, &usersList)
	if err != nil {
		log.Fatal("Error parsing users JSON: ", err)
	}

	var usersMap map[string]string = make(map[string]string)
	var u UserData
	for _, u = range usersList {
		usersMap[u.Username] = u.Password
	}

	var authService *AuthService = &AuthService{Users: usersMap}
	err = rpc.Register(authService)
	if err != nil {
		log.Fatal("Error registering Auth service: ", err)
	}

	var listener net.Listener
	listener, err = net.Listen("tcp", listenAddress)
	if err != nil {
		log.Fatal("Listener error: ", err)
	}

	var systemIP string = getLocalIP()
	log.Printf("Auth Service (VM2) starting. System IP: %s, Listening on: %s", systemIP, listenAddress)

	rpc.Accept(listener)
}

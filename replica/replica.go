package main

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
	"sync"
	"time"
)

var EVENTUAL = "eventual"
var STRONG = "strong"

type Replica struct {
	Config *Config
	Store  *Store
	server *http.Server
}

func NewReplica(cfg *Config) *Replica {
	return &Replica{
		Config: cfg,
		Store:  NewStore(),
	}
}

func (r *Replica) Start() error {

	file, err := os.Create("logs/" + r.Config.ID + ".log")
	if err != nil {
		panic(err)
	}

	log.SetOutput(file)
	log.SetFlags(log.LstdFlags | log.Lmicroseconds)

	mux := http.NewServeMux()
	mux.HandleFunc("/kv", r.HandlePut)
	mux.HandleFunc("/kv/", r.HandleGet)
	mux.HandleFunc("/replicate", r.HandleReplicate)
	mux.HandleFunc("/dump", r.HandleDump)
	mux.HandleFunc("/shutdown", r.HandleShutdown)
	mux.HandleFunc("/rollback/", r.handleRollback)

	addr := fmt.Sprintf(":%d", r.Config.Port)

	fmt.Printf(
		"Replica %s listening on %s\n",
		r.Config.ID,
		addr,
	)
	r.server = &http.Server{
		Addr:    addr,
		Handler: mux,
	}
	return r.server.ListenAndServe()
}

func (r *Replica) HandlePut(w http.ResponseWriter, req *http.Request) {
	start := time.Now()
	if req.Method != http.MethodPut {
		http.Error(w, "Only PUT allowed", http.StatusMethodNotAllowed)
		return
	}

	var body struct {
		Key   string `json:"key"`
		Value string `json:"value"`
	}

	err := json.NewDecoder(req.Body).Decode(&body)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	result := r.Store.Put(body.Key, body.Value, r.Config.ID)
	log.Printf(r.Config.ID+": PUT started for key %s\n", body.Key)
	currentQuorum := 1
	if r.Config.Consistency == EVENTUAL {

		go r.replicateToPeers(result)

		w.Header().Set("Content-Type", "application/json")

		json.NewEncoder(w).Encode(result)
		log.Printf(r.Config.ID+": PUT latency for key %s (SUCCEED): %d µs\n", body.Key, time.Since(start).Microseconds())

	} else {
		currentQuorum += r.replicateStrong(result)

		log.Printf("%s: currentQuorum=%d", r.Config.ID, currentQuorum)

		if currentQuorum >= r.Config.QuorumSize {
			w.Header().Set("Content-Type", "application/json")
			json.NewEncoder(w).Encode(result)
			log.Printf(r.Config.ID+": PUT latency for key %s (SUCCEED): %d µs\n", body.Key, time.Since(start).Microseconds())

		} else {
			r.Store.Rollback(result.Key)
			old, _ := r.Store.Get(result.Key)
			log.Printf("%#v", old)

			r.replicateRollback(old)
			http.Error(w, "Failed to Achieve Quorum", http.StatusInternalServerError)
			log.Printf(r.Config.ID+": PUT latency for key %s (FAILED): %d µs\n", body.Key, time.Since(start).Microseconds())

		}
	}
}

func (r *Replica) HandleGet(w http.ResponseWriter, req *http.Request) {
	start := time.Now()
	key := req.URL.Path[len("/kv/"):]

	val, ok := r.Store.Get(key)

	if !ok {
		http.Error(w, "Key not found", http.StatusNotFound)
		return
	}

	w.Header().Set("Content-Type", "application/json")

	json.NewEncoder(w).Encode(val)
	log.Printf(r.Config.ID+": GET latency for key %s: %d µs\n", key, time.Since(start).Microseconds())
}

func (r *Replica) HandleReplicate(w http.ResponseWriter, req *http.Request) {
	start := time.Now()
	if req.Method != http.MethodPost {
		http.Error(w, "Only POST allowed", http.StatusMethodNotAllowed)
		return
	}

	var v Value
	err := json.NewDecoder(req.Body).Decode(&v)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	applied := r.Store.ApplyReplication(v)
	log.Printf(r.Config.ID+": REPLICATE done for key %s\n", v.Key)

	rep_success := 0
	if applied {
		if r.Config.Consistency == STRONG {
			rep_success = r.replicateStrong(v)
		} else {
			r.replicateToPeers(v)
		}
		w.WriteHeader(http.StatusOK)
		rep_success++
	} else {
		w.WriteHeader(http.StatusNotModified)
	}
	json.NewEncoder(w).Encode(struct {
		NumOfSuccess int
		Status       int
	}{
		NumOfSuccess: rep_success,
		Status:       http.StatusOK,
	})
	log.Printf(r.Config.ID+": REPLICATE latency for key %s: %d µs\n", v.Key, time.Since(start).Microseconds())
}

func (r *Replica) handleRollback(w http.ResponseWriter, req *http.Request) {
	start := time.Now()
	if req.Method != http.MethodPost {
		http.Error(w, "Only POST allowed", http.StatusMethodNotAllowed)
		return
	}
	key := req.URL.Path[len("/rollback/"):]

	var v Value
	err := json.NewDecoder(req.Body).Decode(&v)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	val, _ := r.Store.Get(key)
	if val.equals(v) {
		w.WriteHeader(http.StatusNotModified)
	} else {
		r.Store.Rollback(val.Key)
		r.replicateRollback(v)
		w.WriteHeader(http.StatusOK)
	}
	log.Printf(r.Config.ID+": ROLLBACK latency for key %s: %d µs\n", v.Key, time.Since(start).Microseconds())

}

func (r *Replica) HandleDump(w http.ResponseWriter, req *http.Request) {
	if req.Method != http.MethodGet {
		http.Error(w, "Only GET allowed", http.StatusMethodNotAllowed)
		return
	}

	r.Store.mu.RLock()
	defer r.Store.mu.RUnlock()

	json.NewEncoder(w).Encode(r.Store.data)
}

func (r *Replica) replicateToPeers(v Value) {
	for _, peer := range r.Config.Peers {
		go func(p string) {
			r.simulateDelay()
			jsonData, _ := json.Marshal(v)
			http.Post("http://"+p+"/replicate", "application/json", bytes.NewBuffer(jsonData))
		}(peer)
	}
}

func (r *Replica) replicateStrong(v Value) int {

	client := &http.Client{
		Timeout: 5000 * time.Millisecond,
	}

	jsonData, _ := json.Marshal(v)
	success := 0
	var success_mu sync.Mutex
	var wg sync.WaitGroup
	wg.Add(len(r.Config.Peers))
	for _, peer := range r.Config.Peers {
		go func(p string) {
			r.simulateDelay()
			resp, err := client.Post("http://"+p+"/replicate", "application/json", bytes.NewBuffer(jsonData))
			if err != nil {
				log.Println(err)
				wg.Done()
				return
			}
			defer resp.Body.Close()
			result := struct {
				NumOfSuccess int
				Status       int
			}{}
			json.NewDecoder(resp.Body).Decode(&result)
			success_mu.Lock()
			success += result.NumOfSuccess
			log.Printf("%s: Replicate Strong success=%d", r.Config.ID, success)

			success_mu.Unlock()
			wg.Done()
		}(peer)
	}
	wg.Wait()
	return success
}

func (r *Replica) replicateRollback(v Value) {
	for _, peer := range r.Config.Peers {
		go func(p string) {
			r.simulateDelay()
			jsonData, _ := json.Marshal(v)
			http.Post("http://"+p+"/rollback/"+v.Key, "application/json", bytes.NewBuffer(jsonData))
		}(peer)
	}
}

func (r *Replica) simulateDelay() {
	time.Sleep(time.Duration(r.Config.DelayMS) * time.Millisecond)
}

func (r *Replica) HandleShutdown(w http.ResponseWriter, req *http.Request) {
	w.WriteHeader(http.StatusOK)
	w.Write([]byte("shutting down"))

	go func() {
		time.Sleep(100 * time.Millisecond)
		if r.server != nil {
			r.server.Shutdown(context.Background())
		}
	}()
}

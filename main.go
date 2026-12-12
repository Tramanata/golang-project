package main

import (
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"time"
)

func (p *NodePool) healthHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	p.mu.RLock()
	defer p.mu.RUnlock()
	err := json.NewEncoder(w).Encode(p.nodes)
	if err != nil {
		log.Println(err)
	}
}

func (p *NodePool) rpcHandler(w http.ResponseWriter, r *http.Request) {
	nodePointer, err := p.NextHealthyNode()
	if err != nil {
		w.WriteHeader(http.StatusServiceUnavailable)
		return
	}
	upstreamNode := nodePointer.URL

	//Sending request to upstream node
	upstreamReq, err := http.NewRequestWithContext(r.Context(), http.MethodPost, upstreamNode, r.Body)
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		return
	}
	upstreamReq.Header.Set("Content-Type", "application/json")

	upstreamResponse, err := p.client.Do(upstreamReq)
	if err != nil {
		w.WriteHeader(http.StatusBadGateway)
		return
	}
	defer upstreamResponse.Body.Close()

	//sending response to caller
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(upstreamResponse.StatusCode)

	_, err = io.Copy(w, upstreamResponse.Body)
	if err != nil {
		log.Println(err)
	}
}

func main() {
	mux := http.NewServeMux() //Create own isolated router
	pool := NewNodePool([]string{"https://mainnet.base.org", "https://base-rpc.publicnode.com", "https://1rpc.io/base"}, 10*time.Second)

	go pool.StartHealthCheck(10 * time.Second)
	mux.HandleFunc("GET /health", pool.healthHandler)
	mux.HandleFunc("POST /rpc", pool.rpcHandler)

	fmt.Println("Server starting on port 8080...")
	log.Fatal(http.ListenAndServe(":8080", mux))
}

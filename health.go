package main

import (
	"encoding/json"
	"net/http"
	"strconv"
	"strings"
	"time"
)

type rpcResponse struct {
	Result string `json:"result"`
}

const eth_blockNumber = `{"jsonrpc":"2.0","method":"eth_blockNumber","params":[],"id":1}`
const maxLag = 5

func (p *NodePool) checkNode(node *Node) {
	start := time.Now()
	req, err := http.NewRequest(http.MethodPost, node.URL, strings.NewReader(eth_blockNumber))
	if err != nil {
		return
	}
	req.Header.Set("Content-Type", "application/json")

	resp, err := p.client.Do(req)
	if err != nil {
		p.mu.Lock()
		node.Healthy = false
		p.mu.Unlock()
		return
	}
	defer resp.Body.Close()

	//decoding
	var rpcResp rpcResponse                           //create var off struct
	err = json.NewDecoder(resp.Body).Decode(&rpcResp) //Decode json for go format
	if err != nil {
		p.mu.Lock()
		node.Healthy = false
		p.mu.Unlock()
		return
	}
	trimmedResp := strings.TrimPrefix(rpcResp.Result, "0x")    //rpcResp.Result = result, and remove 0x
	blockNumber, err := strconv.ParseUint(trimmedResp, 16, 64) //Get block number
	if err != nil {
		p.mu.Lock()
		node.Healthy = false
		p.mu.Unlock()
		return
	}

	//Change node values
	p.mu.Lock()
	node.Healthy = true
	node.BlockNumber = blockNumber
	node.Latency = time.Since(start)
	p.mu.Unlock()
}

func (p *NodePool) CheckLaggingNodes() {
	p.mu.Lock()
	defer p.mu.Unlock()
	var maxBlockNumber uint64
	for index := range p.nodes {
		if p.nodes[index].Healthy == false {
			continue
		}
		if p.nodes[index].BlockNumber > maxBlockNumber {
			maxBlockNumber = p.nodes[index].BlockNumber
		}
	}

	for index := range p.nodes {
		if p.nodes[index].Healthy == false {
			continue
		}
		diff := maxBlockNumber - p.nodes[index].BlockNumber
		if diff > maxLag {
			p.nodes[index].Healthy = false
			continue
		}
	}
}

func (p *NodePool) StartHealthCheck(interval time.Duration) {
	for index := range p.nodes {
		p.checkNode(p.nodes[index])
	}
	p.CheckLaggingNodes()

	ticker := time.NewTicker(interval)
	defer ticker.Stop()
	for range ticker.C {
		for index := range p.nodes {
			p.checkNode(p.nodes[index])
		}
		p.CheckLaggingNodes()
	}
}

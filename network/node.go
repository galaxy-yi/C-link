package network

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"strconv"
	"sync"

	"c-link/blockchain"
	"c-link/wallet"

	"github.com/gorilla/mux"
	"github.com/gorilla/websocket"
)

// Node 网络节点
type Node struct {
	Blockchain *blockchain.Blockchain
	Peers      map[string]*Peer
	Port       string
	mutex      sync.RWMutex
	upgrader   websocket.Upgrader
}

// Peer 对等节点
type Peer struct {
	ID   string
	Addr string
	Conn *websocket.Conn
}

// Message 网络消息
type Message struct {
	Type string      `json:"type"`
	Data interface{} `json:"data"`
}

// NewNode 创建新节点
func NewNode(bc *blockchain.Blockchain, port string) *Node {
	return &Node{
		Blockchain: bc,
		Peers:      make(map[string]*Peer),
		Port:       port,
		upgrader: websocket.Upgrader{
			CheckOrigin: func(r *http.Request) bool {
				return true // 允许所有来源
			},
		},
	}
}

// Start 启动节点
func (n *Node) Start() {
	r := mux.NewRouter()

	// API 路由
	r.HandleFunc("/api/blockchain", n.getBlockchain).Methods("GET")
	r.HandleFunc("/api/blocks", n.getBlocks).Methods("GET")
	r.HandleFunc("/api/block/{index}", n.getBlock).Methods("GET")
	r.HandleFunc("/api/balance/{address}", n.getBalance).Methods("GET")
	r.HandleFunc("/api/transaction", n.createTransaction).Methods("POST")
	r.HandleFunc("/api/validate", n.validateBlock).Methods("POST")
	r.HandleFunc("/api/validator/add", n.addValidator).Methods("POST")
	r.HandleFunc("/api/validator/remove", n.removeValidator).Methods("POST")
	r.HandleFunc("/api/validators", n.getValidators).Methods("GET")
	r.HandleFunc("/api/wallet/new", n.createWallet).Methods("POST")
	r.HandleFunc("/api/peers", n.getPeers).Methods("GET")
	r.HandleFunc("/api/peers", n.addPeer).Methods("POST")

	// WebSocket 路由
	r.HandleFunc("/ws", n.handleWebSocket)

	// 静态文件服务
	r.PathPrefix("/").Handler(http.FileServer(http.Dir("./static/")))

	fmt.Printf("Node starting on port %s\n", n.Port)
	log.Fatal(http.ListenAndServe(n.Port, r))
}

// getBlockchain 获取区块链信息
func (n *Node) getBlockchain(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"length": len(n.Blockchain.Blocks),
		"valid":  n.Blockchain.IsChainValid(),
		"latest_block": n.Blockchain.GetLatestBlock(),
	})
}

// getBlocks 获取所有区块
func (n *Node) getBlocks(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(n.Blockchain.Blocks)
}

// getBlock 获取指定区块
func (n *Node) getBlock(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	index, err := strconv.Atoi(vars["index"])
	if err != nil {
		http.Error(w, "Invalid block index", http.StatusBadRequest)
		return
	}

	block := n.Blockchain.GetBlockByIndex(index)
	if block == nil {
		http.Error(w, "Block not found", http.StatusNotFound)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(block)
}

// getBalance 获取地址余额
func (n *Node) getBalance(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	address := vars["address"]

	balance := n.Blockchain.GetBalance(address)
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]float64{"balance": balance})
}

// createTransaction 创建交易
func (n *Node) createTransaction(w http.ResponseWriter, r *http.Request) {
	var req struct {
		From   string  `json:"from"`
		To     string  `json:"to"`
		Amount float64 `json:"amount"`
		Fee    float64 `json:"fee"`
		Data   string  `json:"data"`
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	err := n.Blockchain.CreateTransaction(req.From, req.To, req.Amount, req.Fee, req.Data)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{"status": "Transaction created successfully"})

	// 广播交易到其他节点
	n.broadcastMessage(Message{
		Type: "new_transaction",
		Data: req,
	})
}

// validateBlock 验证区块 (PoS)
func (n *Node) validateBlock(w http.ResponseWriter, r *http.Request) {
	var req struct {
		ValidatorAddress string `json:"validator_address"`
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	// 如果没有指定验证者，自动选择一个
	validatorAddress := req.ValidatorAddress
	if validatorAddress == "" {
		validatorAddress = n.Blockchain.SelectValidator()
	}

	block := n.Blockchain.ValidatePendingTransactions(validatorAddress)
	if block == nil {
		http.Error(w, "Invalid validator or no pending transactions", http.StatusBadRequest)
		return
	}

	err := n.Blockchain.AddBlock(block)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"status": "Block validated successfully",
		"block":  block,
	})

	// 广播新区块到其他节点
	n.broadcastMessage(Message{
		Type: "new_block",
		Data: block,
	})
}

// addValidator 添加验证者
func (n *Node) addValidator(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Address string  `json:"address"`
		Stake   float64 `json:"stake"`
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	err := n.Blockchain.AddValidator(req.Address, req.Stake)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{"status": "Validator added successfully"})
}

// removeValidator 移除验证者
func (n *Node) removeValidator(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Address string `json:"address"`
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	err := n.Blockchain.RemoveValidator(req.Address)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{"status": "Validator removed successfully"})
}

// getValidators 获取验证者列表
func (n *Node) getValidators(w http.ResponseWriter, r *http.Request) {
	validators := n.Blockchain.GetValidators()
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(validators)
}

// createWallet 创建新钱包
func (n *Node) createWallet(w http.ResponseWriter, r *http.Request) {
	wallet := wallet.NewWallet()
	walletInfo := wallet.GetWalletInfo(true) // 包含私钥

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(walletInfo)
}

// getPeers 获取对等节点列表
func (n *Node) getPeers(w http.ResponseWriter, r *http.Request) {
	n.mutex.RLock()
	defer n.mutex.RUnlock()

	peers := make([]string, 0, len(n.Peers))
	for addr := range n.Peers {
		peers = append(peers, addr)
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string][]string{"peers": peers})
}

// addPeer 添加对等节点
func (n *Node) addPeer(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Address string `json:"address"`
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	// TODO: 实现连接到对等节点的逻辑
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{"status": "Peer added successfully"})
}

// handleWebSocket 处理WebSocket连接
func (n *Node) handleWebSocket(w http.ResponseWriter, r *http.Request) {
	conn, err := n.upgrader.Upgrade(w, r, nil)
	if err != nil {
		log.Printf("WebSocket upgrade error: %v", err)
		return
	}
	defer conn.Close()

	// 处理WebSocket消息
	for {
		var msg Message
		err := conn.ReadJSON(&msg)
		if err != nil {
			log.Printf("WebSocket read error: %v", err)
			break
		}

		n.handleMessage(msg, conn)
	}
}

// handleMessage 处理收到的消息
func (n *Node) handleMessage(msg Message, conn *websocket.Conn) {
	switch msg.Type {
	case "get_blockchain":
		response := Message{
			Type: "blockchain",
			Data: n.Blockchain,
		}
		conn.WriteJSON(response)
	case "new_block":
		// 处理新区块
		log.Println("Received new block from peer")
	case "new_transaction":
		// 处理新交易
		log.Println("Received new transaction from peer")
	}
}

// broadcastMessage 广播消息到所有对等节点
func (n *Node) broadcastMessage(msg Message) {
	n.mutex.RLock()
	defer n.mutex.RUnlock()

	for _, peer := range n.Peers {
		if peer.Conn != nil {
			peer.Conn.WriteJSON(msg)
		}
	}
}
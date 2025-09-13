package blockchain

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"strconv"
	"time"
)

// Block 区块结构 (PoS)
type Block struct {
	Index        int           `json:"index"`
	Timestamp    int64         `json:"timestamp"`
	Transactions []Transaction `json:"transactions"`
	PrevHash     string        `json:"prev_hash"`
	Hash         string        `json:"hash"`
	Validator    string        `json:"validator"`     // 验证者地址
	Signature    string        `json:"signature"`     // 验证者签名
}

// Transaction 交易结构
type Transaction struct {
	ID       string  `json:"id"`
	From     string  `json:"from"`
	To       string  `json:"to"`
	Amount   float64 `json:"amount"`
	Fee      float64 `json:"fee"`
	Data     string  `json:"data"`
	Signature string `json:"signature"`
}

// NewBlock 创建新区块 (PoS)
func NewBlock(index int, transactions []Transaction, prevHash string, validator string) *Block {
	block := &Block{
		Index:        index,
		Timestamp:    time.Now().Unix(),
		Transactions: transactions,
		PrevHash:     prevHash,
		Validator:    validator,
		Signature:    "", // 稍后由验证者签名
	}
	block.Hash = block.CalculateHash()
	return block
}

// CalculateHash 计算区块哈希 (PoS)
func (b *Block) CalculateHash() string {
	transactionsJSON, _ := json.Marshal(b.Transactions)
	record := strconv.Itoa(b.Index) + strconv.FormatInt(b.Timestamp, 10) + string(transactionsJSON) + b.PrevHash + b.Validator
	h := sha256.New()
	h.Write([]byte(record))
	hashed := h.Sum(nil)
	return hex.EncodeToString(hashed)
}

// SignBlock 验证者签名区块 (PoS)
func (b *Block) SignBlock(signature string) {
	b.Signature = signature
	fmt.Printf("Block %d signed by validator %s\n", b.Index, b.Validator)
}

// IsValid 验证区块
func (b *Block) IsValid(prevBlock *Block) bool {
	if prevBlock != nil && b.PrevHash != prevBlock.Hash {
		return false
	}
	return b.Hash == b.CalculateHash()
}

// CreateGenesisBlock 创建创世区块 (PoS)
func CreateGenesisBlock() *Block {
	genesisTransactions := []Transaction{
		{
			ID:     "genesis",
			From:   "system",
			To:     "genesis",
			Amount: 1000000,
			Fee:    0,
			Data:   "Genesis Block - C-Link PoS Blockchain",
		},
	}
	
	genesisBlock := NewBlock(0, genesisTransactions, "0", "genesis_validator")
	genesisBlock.SignBlock("genesis_signature")
	return genesisBlock
}
package blockchain

import (
	"encoding/json"
	"errors"
	"fmt"
	"sync"
	"time"
)

// Validator 验证者结构
type Validator struct {
	Address string  `json:"address"`
	Stake   float64 `json:"stake"`
	Active  bool    `json:"active"`
}

// Blockchain 区块链结构 (PoS)
type Blockchain struct {
	Blocks              []*Block                `json:"blocks"`
	PendingTransactions []Transaction           `json:"pending_transactions"`
	ValidationReward    float64                 `json:"validation_reward"`
	Balances            map[string]float64      `json:"balances"`
	Validators          map[string]*Validator   `json:"validators"`
	MinStake            float64                 `json:"min_stake"`
	mutex               sync.RWMutex
}

// NewBlockchain 创建新的区块链 (PoS)
func NewBlockchain() *Blockchain {
	return &Blockchain{
		Blocks:              []*Block{},
		PendingTransactions: []Transaction{},
		ValidationReward:    50.0,
		Balances:            make(map[string]float64),
		Validators:          make(map[string]*Validator),
		MinStake:            1000.0,
	}
}

// AddBlock 添加区块到链中
func (bc *Blockchain) AddBlock(block *Block) error {
	bc.mutex.Lock()
	defer bc.mutex.Unlock()

	if len(bc.Blocks) > 0 {
		lastBlock := bc.Blocks[len(bc.Blocks)-1]
		if !block.IsValid(lastBlock) {
			return errors.New("invalid block")
		}
	}

	bc.Blocks = append(bc.Blocks, block)
	bc.updateBalances(block)
	return nil
}

// CreateTransaction 创建交易
func (bc *Blockchain) CreateTransaction(from, to string, amount, fee float64, data string) error {
	bc.mutex.Lock()
	defer bc.mutex.Unlock()

	// 检查余额
	if bc.GetBalance(from) < amount+fee {
		return errors.New("insufficient balance")
	}

	transaction := Transaction{
		ID:     generateTransactionID(),
		From:   from,
		To:     to,
		Amount: amount,
		Fee:    fee,
		Data:   data,
	}

	bc.PendingTransactions = append(bc.PendingTransactions, transaction)
	return nil
}

// AddValidator 添加验证者
func (bc *Blockchain) AddValidator(address string, stake float64) error {
	bc.mutex.Lock()
	defer bc.mutex.Unlock()

	if stake < bc.MinStake {
		return fmt.Errorf("stake amount %.2f is below minimum required %.2f", stake, bc.MinStake)
	}

	if bc.GetBalance(address) < stake {
		return errors.New("insufficient balance for staking")
	}

	// 扣除质押金额
	bc.Balances[address] -= stake

	validator := &Validator{
		Address: address,
		Stake:   stake,
		Active:  true,
	}

	bc.Validators[address] = validator
	return nil
}

// SelectValidator 选择验证者 (简单的权重随机选择)
func (bc *Blockchain) SelectValidator() string {
	bc.mutex.RLock()
	defer bc.mutex.RUnlock()

	if len(bc.Validators) == 0 {
		return "genesis_validator" // 如果没有验证者，返回创世验证者
	}

	// 计算总质押量
	totalStake := 0.0
	activeValidators := make([]*Validator, 0)
	for _, validator := range bc.Validators {
		if validator.Active {
			totalStake += validator.Stake
			activeValidators = append(activeValidators, validator)
		}
	}

	if len(activeValidators) == 0 {
		return "genesis_validator"
	}

	// 简单选择第一个活跃验证者 (实际应该基于权重随机选择)
	return activeValidators[0].Address
}

// ValidatePendingTransactions 验证待处理的交易 (PoS)
func (bc *Blockchain) ValidatePendingTransactions(validatorAddress string) *Block {
	bc.mutex.Lock()
	defer bc.mutex.Unlock()

	// 检查是否为有效验证者
	validator, exists := bc.Validators[validatorAddress]
	if !exists || !validator.Active {
		return nil
	}

	// 添加验证奖励交易
	rewardTransaction := Transaction{
		ID:     generateTransactionID(),
		From:   "system",
		To:     validatorAddress,
		Amount: bc.ValidationReward,
		Fee:    0,
		Data:   "Validation Reward",
	}

	transactions := append(bc.PendingTransactions, rewardTransaction)

	// 创建新区块
	var prevHash string
	index := len(bc.Blocks)
	if index > 0 {
		prevHash = bc.Blocks[index-1].Hash
	} else {
		prevHash = "0"
	}

	block := NewBlock(index, transactions, prevHash, validatorAddress)
	block.SignBlock("validator_signature_" + validatorAddress) // 简化的签名

	// 清空待处理交易
	bc.PendingTransactions = []Transaction{}

	return block
}

// GetBalance 获取地址余额
func (bc *Blockchain) GetBalance(address string) float64 {
	bc.mutex.RLock()
	defer bc.mutex.RUnlock()

	balance, exists := bc.Balances[address]
	if !exists {
		return 0.0
	}
	return balance
}

// updateBalances 更新余额
func (bc *Blockchain) updateBalances(block *Block) {
	for _, tx := range block.Transactions {
		if tx.From != "system" {
			bc.Balances[tx.From] -= (tx.Amount + tx.Fee)
		}
		bc.Balances[tx.To] += tx.Amount
	}
}

// IsChainValid 验证区块链
func (bc *Blockchain) IsChainValid() bool {
	bc.mutex.RLock()
	defer bc.mutex.RUnlock()

	for i := 1; i < len(bc.Blocks); i++ {
		currentBlock := bc.Blocks[i]
		prevBlock := bc.Blocks[i-1]

		if !currentBlock.IsValid(prevBlock) {
			return false
		}
	}
	return true
}

// GetLatestBlock 获取最新区块
func (bc *Blockchain) GetLatestBlock() *Block {
	bc.mutex.RLock()
	defer bc.mutex.RUnlock()

	if len(bc.Blocks) == 0 {
		return nil
	}
	return bc.Blocks[len(bc.Blocks)-1]
}

// GetBlockByIndex 根据索引获取区块
func (bc *Blockchain) GetBlockByIndex(index int) *Block {
	bc.mutex.RLock()
	defer bc.mutex.RUnlock()

	if index < 0 || index >= len(bc.Blocks) {
		return nil
	}
	return bc.Blocks[index]
}

// ToJSON 转换为JSON
func (bc *Blockchain) ToJSON() ([]byte, error) {
	bc.mutex.RLock()
	defer bc.mutex.RUnlock()
	return json.MarshalIndent(bc, "", "  ")
}

// GetValidators 获取所有验证者
func (bc *Blockchain) GetValidators() map[string]*Validator {
	bc.mutex.RLock()
	defer bc.mutex.RUnlock()
	return bc.Validators
}

// GetValidator 获取指定验证者
func (bc *Blockchain) GetValidator(address string) *Validator {
	bc.mutex.RLock()
	defer bc.mutex.RUnlock()
	return bc.Validators[address]
}

// RemoveValidator 移除验证者
func (bc *Blockchain) RemoveValidator(address string) error {
	bc.mutex.Lock()
	defer bc.mutex.Unlock()

	validator, exists := bc.Validators[address]
	if !exists {
		return errors.New("validator not found")
	}

	// 返还质押金额
	bc.Balances[address] += validator.Stake
	delete(bc.Validators, address)
	return nil
}

// generateTransactionID 生成交易ID
func generateTransactionID() string {
	return fmt.Sprintf("tx_%d", time.Now().UnixNano())
}
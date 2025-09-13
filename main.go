package main

import (
	"fmt"
	"os"
	"os/signal"
	"syscall"

	"c-link/blockchain"
	"c-link/network"
	"c-link/wallet"
)

func main() {
	fmt.Println("Starting C-Link Blockchain...")

	// 初始化区块链
	bc := blockchain.NewBlockchain()

	// 创建创世区块
	genesisBlock := blockchain.CreateGenesisBlock()
	bc.AddBlock(genesisBlock)

	// 初始化钱包
	w := wallet.NewWallet()
	address := w.GetAddress()
	fmt.Printf("Wallet Address: %s\n", address)

	// 启动网络节点
	node := network.NewNode(bc, ":8080")
	go node.Start()

	fmt.Println("C-Link Blockchain is running on port 8080")
	fmt.Println("Press Ctrl+C to stop")

	// 等待中断信号
	c := make(chan os.Signal, 1)
	signal.Notify(c, os.Interrupt, syscall.SIGTERM)
	<-c

	fmt.Println("\nShutting down C-Link Blockchain...")
}
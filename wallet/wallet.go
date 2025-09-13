package wallet

import (
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"math/big"
)

// Wallet 钱包结构
type Wallet struct {
	PrivateKey *ecdsa.PrivateKey
	PublicKey  []byte
	Address    string
}

// NewWallet 创建新钱包
func NewWallet() *Wallet {
	privateKey, publicKey := generateKeyPair()
	address := generateAddress(publicKey)

	return &Wallet{
		PrivateKey: privateKey,
		PublicKey:  publicKey,
		Address:    address,
	}
}

// generateKeyPair 生成密钥对
func generateKeyPair() (*ecdsa.PrivateKey, []byte) {
	curve := elliptic.P256()
	privateKey, err := ecdsa.GenerateKey(curve, rand.Reader)
	if err != nil {
		panic(err)
	}

	publicKey := append(privateKey.PublicKey.X.Bytes(), privateKey.PublicKey.Y.Bytes()...)
	return privateKey, publicKey
}

// generateAddress 生成地址
func generateAddress(publicKey []byte) string {
	hash := sha256.Sum256(publicKey)
	return hex.EncodeToString(hash[:])[:40] // 取前20字节
}

// GetAddress 获取钱包地址
func (w *Wallet) GetAddress() string {
	return w.Address
}

// GetPrivateKeyHex 获取私钥的十六进制表示
func (w *Wallet) GetPrivateKeyHex() string {
	return hex.EncodeToString(w.PrivateKey.D.Bytes())
}

// GetPublicKeyHex 获取公钥的十六进制表示
func (w *Wallet) GetPublicKeyHex() string {
	return hex.EncodeToString(w.PublicKey)
}

// SignTransaction 签名交易
func (w *Wallet) SignTransaction(transactionData string) (string, error) {
	hash := sha256.Sum256([]byte(transactionData))
	r, s, err := ecdsa.Sign(rand.Reader, w.PrivateKey, hash[:])
	if err != nil {
		return "", err
	}

	signature := append(r.Bytes(), s.Bytes()...)
	return hex.EncodeToString(signature), nil
}

// VerifySignature 验证签名
func VerifySignature(publicKeyHex, transactionData, signatureHex string) bool {
	publicKeyBytes, err := hex.DecodeString(publicKeyHex)
	if err != nil {
		return false
	}

	signatureBytes, err := hex.DecodeString(signatureHex)
	if err != nil {
		return false
	}

	// 重构公钥
	curve := elliptic.P256()
	keyLen := len(publicKeyBytes) / 2
	x := big.Int{}
	y := big.Int{}
	x.SetBytes(publicKeyBytes[:keyLen])
	y.SetBytes(publicKeyBytes[keyLen:])

	publicKey := ecdsa.PublicKey{
		Curve: curve,
		X:     &x,
		Y:     &y,
	}

	// 重构签名
	sigLen := len(signatureBytes) / 2
	r := big.Int{}
	s := big.Int{}
	r.SetBytes(signatureBytes[:sigLen])
	s.SetBytes(signatureBytes[sigLen:])

	// 验证签名
	hash := sha256.Sum256([]byte(transactionData))
	return ecdsa.Verify(&publicKey, hash[:], &r, &s)
}

// WalletInfo 钱包信息
type WalletInfo struct {
	Address    string `json:"address"`
	PublicKey  string `json:"public_key"`
	PrivateKey string `json:"private_key,omitempty"` // 通常不应该暴露私钥
}

// GetWalletInfo 获取钱包信息
func (w *Wallet) GetWalletInfo(includePrivateKey bool) WalletInfo {
	info := WalletInfo{
		Address:   w.Address,
		PublicKey: w.GetPublicKeyHex(),
	}

	if includePrivateKey {
		info.PrivateKey = w.GetPrivateKeyHex()
	}

	return info
}

// String 字符串表示
func (w *Wallet) String() string {
	return fmt.Sprintf("Wallet{Address: %s}", w.Address)
}
# C-Link Blockchain

一个用Go语言实现的类似以太坊的区块链项目，具有完整的区块链功能包括挖矿、交易、钱包管理和P2P网络。

## 功能特性

- ✅ **区块链核心功能**
  - 区块创建和验证
  - 工作量证明(PoW)挖矿
  - 交易处理和验证
  - 区块链完整性验证

- ✅ **钱包系统**
  - ECDSA密钥对生成
  - 数字签名和验证
  - 地址生成
  - 余额查询

- ✅ **网络功能**
  - HTTP REST API
  - WebSocket实时通信
  - P2P节点通信(基础框架)
  - 区块和交易广播

- ✅ **Web界面**
  - 区块链浏览器
  - 交易创建界面
  - 挖矿控制面板
  - 钱包管理

## 项目结构

```
C-link/
├── main.go                 # 主程序入口
├── go.mod                  # Go模块依赖
├── blockchain/             # 区块链核心模块
│   ├── block.go           # 区块结构和功能
│   └── blockchain.go      # 区块链管理
├── wallet/                # 钱包模块
│   └── wallet.go          # 钱包功能实现
├── network/               # 网络模块
│   └── node.go            # 网络节点和API
└── static/                # Web界面
    └── index.html         # 区块链浏览器界面
```

## 快速开始

### 1. 安装依赖

```bash
go mod tidy
```

### 2. 运行区块链节点

```bash
go run main.go
```

### 3. 访问Web界面

打开浏览器访问: http://localhost:8080

## API接口

### 区块链信息
- `GET /api/blockchain` - 获取区块链基本信息
- `GET /api/blocks` - 获取所有区块
- `GET /api/block/{index}` - 获取指定索引的区块

### 交易相关
- `POST /api/transaction` - 创建新交易
- `GET /api/balance/{address}` - 查询地址余额

### 挖矿
- `POST /api/mine` - 挖掘新区块

### 钱包
- `POST /api/wallet/new` - 创建新钱包

### 网络
- `GET /api/peers` - 获取对等节点列表
- `POST /api/peers` - 添加对等节点
- `GET /ws` - WebSocket连接

## 使用示例

### 创建钱包

```bash
curl -X POST http://localhost:8080/api/wallet/new
```

### 创建交易

```bash
curl -X POST http://localhost:8080/api/transaction \
  -H "Content-Type: application/json" \
  -d '{
    "from": "sender_address",
    "to": "recipient_address",
    "amount": 100,
    "fee": 1,
    "data": "Test transaction"
  }'
```

### 挖矿

```bash
curl -X POST http://localhost:8080/api/mine \
  -H "Content-Type: application/json" \
  -d '{
    "miner_address": "your_wallet_address"
  }'
```

### 查询余额

```bash
curl http://localhost:8080/api/balance/your_wallet_address
```

## 核心概念

### 区块结构
每个区块包含:
- 索引(Index)
- 时间戳(Timestamp)
- 交易列表(Transactions)
- 前一个区块哈希(PrevHash)
- 当前区块哈希(Hash)
- 随机数(Nonce)
- 挖矿难度(Difficulty)

### 交易结构
每个交易包含:
- 交易ID(ID)
- 发送方地址(From)
- 接收方地址(To)
- 转账金额(Amount)
- 交易费用(Fee)
- 附加数据(Data)
- 数字签名(Signature)

### 工作量证明
使用SHA-256哈希算法实现工作量证明机制，矿工需要找到满足难度要求的随机数。

## 技术栈

- **Go 1.21+** - 主要编程语言
- **Gorilla Mux** - HTTP路由
- **Gorilla WebSocket** - WebSocket通信
- **crypto/ecdsa** - 椭圆曲线数字签名
- **crypto/sha256** - 哈希算法

## 开发计划

- [ ] 完善P2P网络通信
- [ ] 实现智能合约功能
- [ ] 添加更多共识算法
- [ ] 优化挖矿算法
- [ ] 添加交易池管理
- [ ] 实现区块链分叉处理
- [ ] 添加更多安全特性

## 注意事项

⚠️ **这是一个教育和演示项目，不建议在生产环境中使用。**

- 私钥管理需要更安全的实现
- 网络通信需要加密
- 需要添加更多的安全验证
- 性能优化有待改进

## 许可证

MIT License

## 贡献

欢迎提交Issue和Pull Request来改进这个项目！
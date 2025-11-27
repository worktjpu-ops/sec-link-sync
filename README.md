# YL System - TCP通信系统

一个基于TCP的客户端-服务器通信系统，包含身份认证、消息签名、心跳机制等功能。

## 功能特性

- **身份认证**: 基于AK/SK的身份验证机制
- **消息签名**: 使用HMAC-SHA256算法对消息进行签名和验证
- **心跳机制**: 自动心跳检测和重连机制
- **消息类型**: 支持认证、心跳、业务三种消息类型
- **连接管理**: 服务器端连接池管理
- **定时任务**: 服务器可定时向客户端发送业务消息

## 项目结构

```
defu.com/tunnel/
├── cmd/
│   ├── client/          # 客户端启动程序
│   └── server/          # 服务器启动程序
├── config/              # 配置文件
├── internal/
│   ├── client/          # 客户端核心逻辑
│   └── server/          # 服务器核心逻辑
├── pkg/
│   ├── config/          # 配置管理
│   ├── connection/      # 连接管理
│   ├── crypto/          # 加密和签名
│   ├── message/         # 消息类型定义
│   └── protocol/        # 协议处理
├── go.mod
└── README.md
```

## 快速开始

### 1. 安装依赖

```bash
go mod tidy
```

### 2. 配置数据库

创建PostgreSQL数据库：

```sql
-- 服务器数据库
CREATE DATABASE yl_server;

-- 客户端数据库
CREATE DATABASE yl_client;
```

### 3. 配置服务器

编辑 `config/server.yaml`:

```yaml
server:
  server:
    host: "0.0.0.0"
    port: 8080
  database:
    host: "127.0.0.1"
    port: 5432
    user: "postgres"
    password: "your_password"
    database: "yl_server"
  heartbeat:
    interval: 10
    timeout: 30
```

### 4. 配置客户端

编辑 `config/client.yaml`:

```yaml
client:
  server:
    host: "127.0.0.1"
    port: 8080
  auth:
    ak: "your-ak"
    sk: "your-sk"
  database:
    host: "127.0.0.1"
    port: 5432
    user: "postgres"
    password: "your_password"
    database: "yl_client"
  heartbeat:
    interval: 10
    timeout: 30
```

### 5. 启动服务器

```bash
cd cmd/server
go run main.go
```

### 6. 启动客户端

```bash
cd cmd/client
go run main.go
```

## 消息格式

所有消息使用JSON格式，结构如下：

```json
{
  "ak": "access-key",
  "timestamp": 1234567890,
  "nonce": "random-uuid",
  "signature": "hmac-signature",
  "type": "auth|heartbeat|business",
  "body": {}
}
```

## 签名算法

使用HMAC-SHA256算法对以下数据进行签名：

```
signature = HMAC-SHA256(timestamp + nonce + body, secret_key)
```

## API接口

### 服务器端

- `SendBusinessMessage(storeID, action, data)`: 向指定商店发送业务消息

### 客户端

- `SendBusinessMessage(action, data)`: 向服务器发送业务消息

## 配置说明

### 服务器配置

- `server.host`: 服务器监听地址
- `server.port`: 服务器监听端口
- `database.*`: PostgreSQL数据库配置
- `heartbeat.interval`: 心跳检查间隔（秒）
- `heartbeat.timeout`: 心跳超时时间（秒）

### 客户端配置

- `server.host`: 服务器地址
- `server.port`: 服务器端口
- `auth.ak`: 客户端访问密钥
- `auth.sk`: 客户端密钥
- `database.*`: PostgreSQL数据库配置
- `heartbeat.*`: 心跳相关配置

## 扩展开发

### 添加新的业务消息类型

1. 在 `pkg/message/types.go` 中添加新的消息结构体
2. 在 `pkg/protocol/handler.go` 中添加对应的处理逻辑
3. 在客户端或服务器中实现具体的业务处理

### 自定义签名算法

实现 `pkg/crypto/signer.go` 中的 `Signer` 接口即可。

## 注意事项

1. 生产环境中请使用强密码和密钥
2. 建议使用HTTPS或其他加密传输层
3. 定期更新AK/SK密钥
4. 合理设置心跳间隔和超时时间
-- 服务器数据库初始化脚本
-- 创建数据库
CREATE
DATABASE IF NOT EXISTS yl_server;

-- 使用数据库
\c
yl_server;

-- 创建商店认证表
CREATE TABLE IF NOT EXISTS store_auth
(
    id
    SERIAL
    PRIMARY
    KEY,
    store_id
    VARCHAR
(
    100
) UNIQUE NOT NULL,
    ak VARCHAR
(
    100
) UNIQUE NOT NULL,
    sk VARCHAR
(
    255
) NOT NULL,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
    );

-- 创建消息日志表
CREATE TABLE IF NOT EXISTS message_log
(
    id
    SERIAL
    PRIMARY
    KEY,
    store_id
    VARCHAR
(
    100
) NOT NULL,
    message_type VARCHAR
(
    50
) NOT NULL,
    direction VARCHAR
(
    10
) NOT NULL, -- 'in' or 'out'
    content JSONB,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
    );

-- 创建连接状态表
CREATE TABLE IF NOT EXISTS connection_status
(
    id
    SERIAL
    PRIMARY
    KEY,
    store_id
    VARCHAR
(
    100
) UNIQUE NOT NULL,
    last_heartbeat TIMESTAMP,
    status VARCHAR
(
    20
) DEFAULT 'offline',
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
    );

-- 创建索引
CREATE INDEX IF NOT EXISTS idx_store_auth_store_id ON store_auth(store_id);
CREATE INDEX IF NOT EXISTS idx_store_auth_ak ON store_auth(ak);
CREATE INDEX IF NOT EXISTS idx_message_log_store_id ON message_log(store_id);
CREATE INDEX IF NOT EXISTS idx_message_log_created_at ON message_log(created_at);
CREATE INDEX IF NOT EXISTS idx_connection_status_store_id ON connection_status(store_id);

-- 插入测试数据
INSERT INTO store_auth (store_id, ak, sk)
VALUES ('store-001', 'client-ak-001', 'client-secret-key-001'),
       ('store-002', 'client-ak-002', 'client-secret-key-002') ON CONFLICT (store_id) DO NOTHING;

-- 客户端数据库初始化脚本
-- 创建数据库
CREATE
DATABASE IF NOT EXISTS yl_client;

-- 使用数据库
\c
yl_client;

-- 创建配置表
CREATE TABLE IF NOT EXISTS client_config
(
    id
    SERIAL
    PRIMARY
    KEY,
    key
    VARCHAR
(
    100
) UNIQUE NOT NULL,
    value TEXT,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
    );

-- 创建业务数据表
CREATE TABLE IF NOT EXISTS business_data
(
    id
    SERIAL
    PRIMARY
    KEY,
    data_type
    VARCHAR
(
    100
) NOT NULL,
    content JSONB,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
    );

-- 创建消息日志表
CREATE TABLE IF NOT EXISTS message_log
(
    id
    SERIAL
    PRIMARY
    KEY,
    message_type
    VARCHAR
(
    50
) NOT NULL,
    direction VARCHAR
(
    10
) NOT NULL, -- 'in' or 'out'
    content JSONB,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
    );

-- 插入测试配置
INSERT INTO client_config (key, value)
VALUES ('server.host', '127.0.0.1'),
       ('server.port', '8080'),
       ('auth.ak', 'client-ak-001'),
       ('auth.sk', 'client-secret-key-001') ON CONFLICT (key) DO NOTHING;
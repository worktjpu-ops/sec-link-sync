# YL System - TCP通信系统

一个基于TCP的客户端-服务器通信系统，包含身份认证、消息签名、心跳机制等功能。

## 功能特性

- **身份认证**: 基于AK/SK的身份验证机制
- **消息签名**: 使用HMAC-SHA256算法对消息进行签名和验证
- **心跳机制**: 自动心跳检测和重连机制
- **消息类型**: 支持认证、心跳、业务三种消息类型
- **连接管理**: 服务器端连接池管理
- **定时任务**: 服务器可定时向客户端发送业务消息

```sql
IF EXISTS (SELECT 1 FROM sys.tables WHERE name = 'df_store_task' AND schema_id = SCHEMA_ID('dbo'))
BEGIN
    DROP TABLE [dbo].[df_store_task];
END
GO

-- 2. 重新创建表（关键：task_data/req/resp 改为 NVARCHAR(MAX)）
CREATE TABLE [dbo].[df_store_task] (
    [id]           INT IDENTITY(1,1) NOT NULL,
    [task_id]      VARCHAR(100) NOT NULL,
    [store_id]     INT NOT NULL,
    [cli_id]     INT NOT NULL,
    [task_action]  SMALLINT NOT NULL DEFAULT 0,
    -- 核心修正：TEXT → NVARCHAR(MAX)（支持默认值、Unicode、驱动正确识别）
    [task_data]    NVARCHAR(MAX) NOT NULL DEFAULT '{}',
    [req]          NVARCHAR(MAX) NOT NULL DEFAULT '{}',
    [req_at]       DATETIME,
    [resp]         NVARCHAR(MAX) NOT NULL DEFAULT '{}',
    [resp_at]      DATETIME,
    [status]       SMALLINT NOT NULL DEFAULT 0,
    [created_at]   DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    [updated_at]   DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    CONSTRAINT [PK_df_store_task_id] PRIMARY KEY CLUSTERED ([id])
);
GO
```

```shell

gf gen dao -l "mssql:fy:a@12345678@tcp(106.53.201.152:1433)/UCdfsp?" -t df_store_task --removePrefix df_ -j Snake

gf gen dao -l "mssql:fy:a@12345678@tcp(106.53.201.152:1433)/UCdfsp?" -t StorHouse -j Snake
gf gen dao -l "mssql:fy:a@12345678@tcp(106.53.201.152:1433)/UCdfsp?" -t Units -j Snake
gf gen dao -l "mssql:fy:a@12345678@tcp(106.53.201.152:1433)/UCdfsp?" -t Employee -j Snake
gf gen dao -l "mssql:fy:a@12345678@tcp(106.53.201.152:1433)/UCdfsp?" -t Product -j Snake
gf gen dao -l "mssql:fy:a@12345678@tcp(106.53.201.152:1433)/UCdfsp?" -t ProductPrice -j Snake
gf gen dao -l "mssql:fy:a@12345678@tcp(106.53.201.152:1433)/UCdfsp?" -t CommonInfo -j Snake
gf gen dao -l "mssql:fy:a@12345678@tcp(106.53.201.152:1433)/UCdfsp?" -t MasterBill -j Snake
gf gen dao -l "mssql:fy:a@12345678@tcp(106.53.201.152:1433)/UCdfsp?" -t MasterBillDft -j Snake
gf gen dao -l "mssql:fy:a@12345678@tcp(106.53.201.152:1433)/UCdfsp?" -t ListSale -j Snake
gf gen dao -l "mssql:fy:a@12345678@tcp(106.53.201.152:1433)/UCdfsp?" -t ListSaleDft -j Snake

gf gen dao -l "mssql:fy:a@12345678@tcp(106.53.201.152:1433)/UCdfsp?" -t BillSNDay -j Snake
gf gen dao -l "mssql:fy:a@12345678@tcp(106.53.201.152:1433)/UCdfsp?" -t BillType -j Snake
gf gen dao -l "mssql:fy:a@12345678@tcp(106.53.201.152:1433)/UCdfsp?" -t Users -j Snake
```
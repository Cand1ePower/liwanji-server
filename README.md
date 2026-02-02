## 轻量级后端服务（Go + Gin + GORM + SQLite）

### 1. 概述
- 目标：为移动端（Uni-app）提供基础后端能力，包括版本检查与日志上传。
- 技术栈：Go 1.25、Gin、GORM、SQLite（开发期），可无缝切换 MySQL（生产）。
- 特点：单二进制 + 本地 SQLite 文件，开箱即用。

### 2. 目录结构
- `main.go`：入口，初始化数据库、启动 HTTP。
- `routers/router.go`：路由注册，中间件（CORS）。
- `controllers/`：业务接口
  - `app_controller.go`：版本检查
  - `log_controller.go`：日志上传
- `models/`：数据与数据库
  - `db.go`：DB 初始化、自动迁移
  - `log_entry.go`：日志模型
- `middlewares/cors.go`：跨域中间件
- `data/app.db`：SQLite 数据文件（运行后生成）

### 3. 环境要求
- Go ≥ 1.20（go.mod 指定 1.25）。
- Windows：需有与 Go 架构匹配的 MinGW/GCC（64 位 Go 推荐 64 位 MinGW-w64），否则 `go build` 可能报 `cannot find -lmingw32/-lmingwex`。

### 4. 数据库设计
- 默认 SQLite，文件：`data/app.db`。
- 表 `log_entries`：
  - `id` (uint, PK, auto)
  - `uuid` (string)
  - `content` (string)
  - `timestamp` (int64，前端时间戳)
  - `mode` (string，例：AVIATION)
  - `created_at` (datetime，GORM 自动填充)
- 迁移：启动时 `AutoMigrate(&LogEntry{})` 自动创建/更新。

#### 切换 MySQL（示例）
- 导入 `gorm.io/driver/mysql`
- 连接示例：
  ```go
  dsn := "user:pass@tcp(host:3306)/db?charset=utf8mb4&parseTime=True&loc=Local"
  db, err := gorm.Open(mysql.Open(dsn), &gorm.Config{})
  ```

### 5. 中间件
- CORS：允许任意 Origin，方法 `GET, POST, PUT, PATCH, DELETE, OPTIONS`，头 `Content-Type, Authorization`，预检直接 204。

### 6. 接口设计

#### 6.1 版本检查
- 路径：`POST /api/app/check_update`
- 请求 JSON：
  - `platform` (string, required) 例：`android`
  - `version` (string, required) 例：`1.0.0`
- 响应（当前写死用于测试）：
  ```json
  {
    "code": 0,
    "data": {
      "hasUpdate": true,
      "wgtUrl": "https://example.com/app/update.wgt",
      "note": "优化性能并修复若干已知问题。"
    }
  }
  ```

#### 6.2 日志上传
- 路径：`POST /api/log/upload`
- 请求 JSON：
  - `uuid` (string, required)
  - `content` (string, required)
  - `timestamp` (int64, required)
  - `mode` (string, required) 例：`AVIATION`
- 逻辑：写入 SQLite 表 `log_entries`
- 响应：
  - 成功：`{"code":0,"msg":"success"}`
  - 失败：`{"code":500,"msg":"failed to save log"}` 或 400（请求体验证失败）

### 7. 错误码约定
- 0：成功
- 400：请求体错误/缺必填字段
- 500：服务内部错误（含数据库写入失败）

### 8. 运行与调试
1) 依赖（已执行过）：`go mod tidy`
2) 启动：
   ```bash
   go run main.go
   ```
   - 端口：默认 8080，可用环境变量 `PORT` 修改（PowerShell 示例：`$env:PORT="9000"`）。
3) 验证：
   - 版本检查：
     ```bash
     curl -X POST http://localhost:8080/api/app/check_update \
       -H "Content-Type: application/json" \
       -d "{\"platform\":\"android\",\"version\":\"1.0.0\"}"
     ```
   - 日志上传：
     ```bash
     curl -X POST http://localhost:8080/api/log/upload \
       -H "Content-Type: application/json" \
       -d "{\"uuid\":\"u1\",\"content\":\"log...\",\"timestamp\":1735800000,\"mode\":\"AVIATION\"}"
     ```

### 9. Uni-app 联调建议
- 前端设置 `Content-Type: application/json`。
- 若跨域报错，检查基座/浏览器预检；本服务已放行 OPTIONS 并允许全部 Origin。
- 大量日志可前端聚合批量上报；当前接口为单条写入，如需批量可新增接口。

### 10. 部署与持久化
- 开发/测试：直接用 SQLite `data/app.db`。
- 生产：建议 MySQL，做好持久化和备份。
- 进程守护：systemd 或其他进程管理器；注意设置 `PORT`、数据库 DSN。

### 11. 后续扩展
- 版本检查：改写死数据为配置/数据库驱动，支持灰度、渠道区分。
- 日志：批量写入、查询检索、告警、归档/清理策略。
- 安全：为日志接口增加 Token/签名校验。
- 观测：接入请求日志、Prometheus 指标。


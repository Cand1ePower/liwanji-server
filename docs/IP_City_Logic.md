# 用户 IP 与城市获取逻辑文档

本文档描述了 Flight Sage 系统中用于获取用户地理位置（城市）的完整流程，涵盖前端数据收集与后端 IP 解析逻辑。

## 1. 总体流程图

```mermaid
graph TD
    A[前端 App 上传日志] -->|携带 city 字段| B{后端接收}
    B -->|city 有值| C[直接使用前端提供的 city]
    B -->|city为空 OR 'Unknown'| D[获取客户端 IP]
    D --> E{使用 ip2region 解析 IP}
    E -->|解析成功| F[提取城市名称]
    E -->|解析失败 OR 内网IP| G{检查是否为内网IP}
    G -->|是 (192.168.x / 127.x)| H[强制标记为 '本地测试']
    G -->|否| I[保持为空]
    C --> J[存入数据库]
    F --> J
    H --> J
    I --> J
```

## 2. 前端逻辑 (Client)

*   **文件**: `client/flight-sage/src/common/db.js`
*   **行为**: 
    在上传日志 (`saveLog`) 时，前端会检查日志对象中是否包含定位信息。
    *   如果 `logData.location.cityName` 存在，则发送该名称。
    *   如果不存在，则发送**空字符串 `""`**。
    *   *历史版本兼容*: 如果发送了字符串 `"Unknown"`，后端也会将其视为空值处理。

```javascript
// db.js 核心代码片段
const plain = {
    // ...
    city: logData.location?.cityName || '', // 优先使用定位城市，否则为空
    // ...
};
```

## 3. 后端逻辑 (Server)

*   **文件**: `server/go_flight/controllers/log_controller.go`
*   **工具**: `server/go_flight/utils/ip2region.go`（基于 IP2Region 离线库）

### 3.1 触发可以条件
后端在接收到 `/log/upload` 请求时，会检查请求体中的 `city` 字段：
*   如果 `city` 为空字符串 `""` 
*   或者 `city` 为 `"Unknown"`

满足上述任一条件，即触发后端自动 IP 定位逻辑。

### 3.2 IP 解析流程
1.  **获取 IP**: 使用 `c.ClientIP()` 获取发起请求的客户端 IP 地址。
2.  **查询数据库**: 调用 `utils.GetCityByIP(clientIP)`，在 `data/ip2region.xdb` 离线库中检索。
3.  **解析结果**: 
    *   库返回格式通常为：`国家|区域|省份|城市|ISP` (例如 `中国|0|广东省|深圳市|电信`)。
    *   优先提取 **城市** 字段 (索引 3)。
    *   如果城市为 `0` 或空，降级提取 **省份** 字段 (索引 2)。

### 3.3 本地调试回退 (Local Fallback)
为了便于开发和调试，如果解析结果为空（常见于本地局域网环境），后端增加了特殊处理：

```go
// log_controller.go
if city == "" && (strings.HasPrefix(clientIP, "192.168.") || strings.HasPrefix(clientIP, "127.") || clientIP == "::1") {
    city = "本地测试"
}
```
*   **判定条件**: IP 以 `192.168.` 或 `127.` 开头，或是 IPv6 本地地址 `::1`。
*   **结果**: 强制将城市字段设为 **"本地测试"**，以便开发者直观确认 IP 逻辑已通过但无法定位地理位置。

## 4. 依赖资源
*   **数据文件**: `server/go_flight/data/ip2region.xdb`
*   **第三方库**: `github.com/lionsoul2014/ip2region/binding/golang/xdb`

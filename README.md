# Connection Pool 连接池管理服务

纯 Go 标准库实现的连接池管理后端服务，支持连接池、连接、租借记录、等待事件、监控指标的完整生命周期管理。

## 运行说明

### 环境要求
- Go 1.22+

### 启动服务
```bash
cd origin
go run ./cmd/server
```

服务默认监听 `:8080`，可通过环境变量调整：
- `PORT`：端口号（默认 8080）
- `ADDR`：完整监听地址（如 `:8080`）
- `MAX_PAGE_SIZE`：最大分页大小（默认 100）
- `LOG_LEVEL`：日志级别 debug/info/warn/error（默认 info）

### 编译与测试
```bash
go build ./...
go vet ./...
go test ./...
```

## API 列表

### 连接池 Pool
| 方法 | 路径 | 说明 |
|------|------|------|
| POST | /api/pools | 创建连接池 |
| GET | /api/pools | 连接池列表（支持 ?status=&keyword=） |
| GET | /api/pools/{id} | 获取连接池详情 |
| PUT | /api/pools/{id} | 更新连接池（含状态流转） |
| DELETE | /api/pools/{id} | 删除连接池 |

### 连接 Connection
| 方法 | 路径 | 说明 |
|------|------|------|
| POST | /api/connections | 创建连接 |
| GET | /api/connections | 连接列表（支持 ?pool_id=&status=&addr=） |
| GET | /api/connections/{id} | 获取连接详情 |
| PUT | /api/connections/{id} | 更新连接 |
| DELETE | /api/connections/{id} | 删除连接 |
| POST | /api/connections/batch | 批量创建连接 |
| POST | /api/connections/batch-close | 按池批量关闭连接 |

### 租借记录 BorrowRecord
| 方法 | 路径 | 说明 |
|------|------|------|
| POST | /api/borrow-records | 创建租借记录 |
| GET | /api/borrow-records | 租借记录列表（支持 ?pool_id=&status=&client_id=） |
| GET | /api/borrow-records/{id} | 获取租借记录详情 |
| PUT | /api/borrow-records/{id} | 更新租借记录 |
| DELETE | /api/borrow-records/{id} | 删除租借记录 |
| POST | /api/borrow-records/batch-delete | 批量删除租借记录 |
| POST | /api/borrow-records/borrow | 租借连接（自动取空闲连接） |
| POST | /api/borrow-records/{id}/return | 归还连接 |

### 等待事件 WaitEvent
| 方法 | 路径 | 说明 |
|------|------|------|
| POST | /api/wait-events | 创建等待事件 |
| GET | /api/wait-events | 等待事件列表（支持 ?pool_id=&client_id=&event_type=） |
| GET | /api/wait-events/{id} | 获取等待事件详情 |
| DELETE | /api/wait-events/{id} | 删除等待事件 |

### 监控指标 PoolMetric
| 方法 | 路径 | 说明 |
|------|------|------|
| POST | /api/pool-metrics | 创建监控指标 |
| GET | /api/pool-metrics | 监控指标列表（支持 ?pool_id=） |
| GET | /api/pool-metrics/{id} | 获取监控指标详情 |
| DELETE | /api/pool-metrics/{id} | 删除监控指标 |

### 统计接口
| 方法 | 路径 | 说明 |
|------|------|------|
| GET | /api/stats/overview | 全局聚合统计：池/连接状态分组、总租借、总超时、平均等待、Top 池 |

## 状态机

连接池状态流转：
- running → paused
- paused → running
- running → draining
- draining → closed

连接状态：idle / active / closed

租借记录状态：active / returned / timeout

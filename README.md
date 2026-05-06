# goconfigvalue

一个 Go 语言配置值解析库，支持带单位的字节大小和时间间隔解析。

## 功能特性

- **ByteSizeValue**: 支持带单位的字节大小解析
  - 支持单位: `e`/`eb`, `p`/`pb`, `t`/`tb`, `g`/`gb`, `m`/`mb`, `k`/`kb`, `b`
  - 支持小数: `"1.5m"`, `"2.5k"`
  - 不区分大小写

- **DurationValue**: 支持带单位的时间间隔解析
  - 支持单位: `ns`, `us`/`µs`, `ms`, `s`, `m`, `h`, `d`, `w`, `mo`, `y`
  - 纯数字视为秒
  - 支持小数: `"1.5m"`, `"2.5s"`

## 安装

```bash
go get github.com/yourusername/go-configvalue
```

## 使用示例

### 字节大小配置

```go
package main

import (
    "fmt"
    "github.com/mmmdbybyd/goconfigvalue"
)

type Config struct {
    BufferSize goconfigvalue.ByteSizeValue `json:"bufferSize"`
    MaxSize    goconfigvalue.ByteSizeValue `json:"maxSize"`
}

func main() {
    // JSON 解析
    jsonData := []byte(`{"bufferSize": "8192", "maxSize": "1.5m"}`)
    var cfg Config
    json.Unmarshal(jsonData, &cfg)
    
    // 解析为字节数
    bufferSize := cfg.BufferSize.Parse("8192", 1024)
    maxSize := cfg.MaxSize.Parse("1m", 1024)
    
    fmt.Printf("BufferSize: %d bytes\n", bufferSize)  // 8192
    fmt.Printf("MaxSize: %d bytes\n", maxSize)        // 1572864 (1.5 * 1024 * 1024)
}
```

### 时间间隔配置

```go
package main

import (
    "fmt"
    "time"
    "github.com/mmmdbybyd/goconfigvalue"
)

type Config struct {
    Timeout  goconfigvalue.DurationValue `json:"timeout"`
    Interval goconfigvalue.DurationValue `json:"interval"`
}

func main() {
    // JSON 解析
    jsonData := []byte(`{"timeout": 60, "interval": "1.5m"}`)
    var cfg Config
    json.Unmarshal(jsonData, &cfg)
    
    // 解析为 time.Duration
    timeout := cfg.Timeout.Parse("30s", time.Second)
    interval := cfg.Interval.Parse("1m", time.Second)
    
    fmt.Printf("Timeout: %v\n", timeout)    // 1m0s
    fmt.Printf("Interval: %v\n", interval)  // 1m30s
}
```

## 支持的格式

### 字节大小

| 输入 | 输出 (字节) |
|------|------------|
| `"1024"` | 1024 |
| `"1k"` / `"1kb"` | 1024 |
| `"1m"` / `"1mb"` | 1048576 |
| `"1g"` / `"1gb"` | 1073741824 |
| `"1t"` / `"1tb"` | 1099511627776 |
| `"1p"` / `"1pb"` | 1125899906842624 |
| `"1e"` / `"1eb"` | 1152921504606846976 |
| `"1.5m"` | 1572864 |

### 时间间隔

| 输入 | 输出 |
|------|------|
| `60` (纯数字) | 60s |
| `"60s"` | 1m0s |
| `"1.5m"` | 1m30s |
| `"100ms"` | 100ms |
| `"1h"` | 1h0m0s |
| `"1d"` | 24h0m0s |
| `"1w"` | 168h0m0s (7天) |
| `"1mo"` | 720h0m0s (30天) |
| `"1y"` | 8760h0m0s (365天) |

## API 文档

### ByteSizeValue

```go
type ByteSizeValue string

func (v *ByteSizeValue) UnmarshalJSON(data []byte) error
func (v *ByteSizeValue) UnmarshalYAML(node *yaml.Node) error
func (v ByteSizeValue) Parse(fallback ByteSizeValue, minValue int) int
```

### DurationValue

```go
type DurationValue string

func (v *DurationValue) UnmarshalJSON(data []byte) error
func (v *DurationValue) UnmarshalYAML(node *yaml.Node) error
func (v DurationValue) Parse(fallback DurationValue, minValue time.Duration) time.Duration
```

### 辅助函数

```go
func ParseByteSizeValue(raw, fallback ByteSizeValue, minValue int) int
func ParseByteSizeValueInt64(raw, fallback ByteSizeValue, minValue int64) int64
func ParseDurationValue(raw, fallback DurationValue, minValue time.Duration) time.Duration
```

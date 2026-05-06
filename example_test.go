package goconfigvalue_test

import (
	"encoding/json"
	"fmt"
	"time"

	"github.com/mmmdbybyd/goconfigvalue"
)

func ExampleByteSizeValue() {
	type Config struct {
		BufferSize goconfigvalue.ByteSizeValue `json:"bufferSize"`
		MaxSize    goconfigvalue.ByteSizeValue `json:"maxSize"`
	}

	jsonData := []byte(`{"bufferSize": "8192", "maxSize": "1.5m"}`)
	var cfg Config
	json.Unmarshal(jsonData, &cfg)

	bufferSize := cfg.BufferSize.Parse("8192", 1024)
	maxSize := cfg.MaxSize.Parse("1m", 1024)

	fmt.Printf("BufferSize: %d bytes\n", bufferSize)
	fmt.Printf("MaxSize: %d bytes\n", maxSize)
	// Output:
	// BufferSize: 8192 bytes
	// MaxSize: 1572864 bytes
}

func ExampleDurationValue() {
	type Config struct {
		Timeout  goconfigvalue.DurationValue `json:"timeout"`
		Interval goconfigvalue.DurationValue `json:"interval"`
	}

	jsonData := []byte(`{"timeout": 60, "interval": "1.5m"}`)
	var cfg Config
	json.Unmarshal(jsonData, &cfg)

	timeout := cfg.Timeout.Parse("30s", time.Second)
	interval := cfg.Interval.Parse("1m", time.Second)

	fmt.Printf("Timeout: %v\n", timeout)
	fmt.Printf("Interval: %v\n", interval)
	// Output:
	// Timeout: 1m0s
	// Interval: 1m30s
}

func ExampleParseByteSizeValue() {
	// 使用字符串值
	size1 := goconfigvalue.ParseByteSizeValue("1.5m", "1m", 1024)
	fmt.Printf("1.5m = %d bytes\n", size1)

	// 使用纯数字（字节）
	size2 := goconfigvalue.ParseByteSizeValue("2048", "1024", 1024)
	fmt.Printf("2048 = %d bytes\n", size2)

	// 解析失败时使用 fallback
	size3 := goconfigvalue.ParseByteSizeValue("invalid", "2k", 1024)
	fmt.Printf("invalid -> fallback 2k = %d bytes\n", size3)

	// Output:
	// 1.5m = 1572864 bytes
	// 2048 = 2048 bytes
	// invalid -> fallback 2k = 2048 bytes
}

func ExampleParseDurationValue() {
	// 使用字符串值
	d1 := goconfigvalue.ParseDurationValue("1.5m", "1m", time.Second)
	fmt.Printf("1.5m = %v\n", d1)

	// 使用纯数字（视为秒）
	d2 := goconfigvalue.ParseDurationValue("90", "60s", time.Second)
	fmt.Printf("90 = %v\n", d2)

	// 解析失败时使用 fallback
	d3 := goconfigvalue.ParseDurationValue("invalid", "30s", time.Second)
	fmt.Printf("invalid -> fallback 30s = %v\n", d3)

	// Output:
	// 1.5m = 1m30s
	// 90 = 1m30s
	// invalid -> fallback 30s = 30s
}

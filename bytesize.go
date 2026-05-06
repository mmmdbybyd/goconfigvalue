package goconfigvalue

import (
	"bytes"
	"encoding/json"
	"errors"
	"math"
	"strconv"
	"strings"

	"gopkg.in/yaml.v3"
)

// ByteSizeValue 是一个支持带单位字节大小的配置值类型
// 支持 JSON 和 YAML 反序列化，可以解析数值或带单位的字符串
// 支持的单位: e/eb, p/pb, t/tb, g/gb, m/mb, k/kb, b (不区分大小写)
// 支持小数，如 "1.5m", "2.5k"
type ByteSizeValue string

// UnmarshalJSON 实现 json.Unmarshaler 接口
func (v *ByteSizeValue) UnmarshalJSON(data []byte) error {
	data = bytes.TrimSpace(data)
	switch {
	case len(data) == 0 || bytes.Equal(data, []byte("null")):
		*v = ""
		return nil
	case len(data) >= 2 && data[0] == '"' && data[len(data)-1] == '"':
		var raw string
		if err := json.Unmarshal(data, &raw); err != nil {
			return err
		}
		*v = ByteSizeValue(strings.TrimSpace(raw))
		return nil
	default:
		*v = ByteSizeValue(string(data))
		return nil
	}
}

// UnmarshalYAML 实现 yaml.Unmarshaler 接口
func (v *ByteSizeValue) UnmarshalYAML(node *yaml.Node) error {
	if node == nil {
		*v = ""
		return nil
	}
	*v = ByteSizeValue(strings.TrimSpace(node.Value))
	return nil
}

// Parse 解析 ByteSizeValue 为 int64 字节数
// 如果解析失败，返回 fallback 的值
func (v ByteSizeValue) Parse(fallback ByteSizeValue, minValue int) int {
	return ParseByteSizeValue(v, fallback, minValue)
}

// ParseByteSizeValue 解析字节大小配置值
// raw: 原始配置值
// fallback: 解析失败时的回退值
// minValue: 最小值限制
// 返回值: 解析后的字节数（int 类型）
func ParseByteSizeValue(raw, fallback ByteSizeValue, minValue int) int {
	value, err := parseByteSizeText(strings.TrimSpace(string(raw)))
	if err != nil {
		value, err = parseByteSizeText(strings.TrimSpace(string(fallback)))
		if err != nil {
			value = int64(minValue)
		}
	}
	if value < int64(minValue) {
		value = int64(minValue)
	}
	if value > int64(math.MaxInt) {
		return math.MaxInt
	}
	return int(value)
}

// ParseByteSizeValueInt64 解析字节大小配置值，返回 int64
func ParseByteSizeValueInt64(raw, fallback ByteSizeValue, minValue int64) int64 {
	value, err := parseByteSizeText(strings.TrimSpace(string(raw)))
	if err != nil {
		value, err = parseByteSizeText(strings.TrimSpace(string(fallback)))
		if err != nil {
			value = minValue
		}
	}
	if value < minValue {
		value = minValue
	}
	return value
}

// parseByteSizeText 解析字节大小文本
// 支持的格式:
//   - 纯数字: "1024" (视为字节)
//   - 带单位: "1k", "1kb", "1m", "1mb", "1g", "1gb", "1t", "1tb", "1p", "1pb", "1e", "1eb"
//   - 带小数: "1.5m", "2.5k"
func parseByteSizeText(raw string) (int64, error) {
	raw = strings.TrimSpace(strings.ToLower(raw))
	if raw == "" {
		return 0, errors.New("empty size")
	}

	multiplier := int64(1)
	switch {
	case strings.HasSuffix(raw, "eb"):
		multiplier = 1 << 60
		raw = strings.TrimSpace(strings.TrimSuffix(raw, "eb"))
	case strings.HasSuffix(raw, "e"):
		multiplier = 1 << 60
		raw = strings.TrimSpace(strings.TrimSuffix(raw, "e"))
	case strings.HasSuffix(raw, "pb"):
		multiplier = 1 << 50
		raw = strings.TrimSpace(strings.TrimSuffix(raw, "pb"))
	case strings.HasSuffix(raw, "p"):
		multiplier = 1 << 50
		raw = strings.TrimSpace(strings.TrimSuffix(raw, "p"))
	case strings.HasSuffix(raw, "tb"):
		multiplier = 1 << 40
		raw = strings.TrimSpace(strings.TrimSuffix(raw, "tb"))
	case strings.HasSuffix(raw, "t"):
		multiplier = 1 << 40
		raw = strings.TrimSpace(strings.TrimSuffix(raw, "t"))
	case strings.HasSuffix(raw, "gb"):
		multiplier = 1 << 30
		raw = strings.TrimSpace(strings.TrimSuffix(raw, "gb"))
	case strings.HasSuffix(raw, "g"):
		multiplier = 1 << 30
		raw = strings.TrimSpace(strings.TrimSuffix(raw, "g"))
	case strings.HasSuffix(raw, "mb"):
		multiplier = 1 << 20
		raw = strings.TrimSpace(strings.TrimSuffix(raw, "mb"))
	case strings.HasSuffix(raw, "m"):
		multiplier = 1 << 20
		raw = strings.TrimSpace(strings.TrimSuffix(raw, "m"))
	case strings.HasSuffix(raw, "kb"):
		multiplier = 1 << 10
		raw = strings.TrimSpace(strings.TrimSuffix(raw, "kb"))
	case strings.HasSuffix(raw, "k"):
		multiplier = 1 << 10
		raw = strings.TrimSpace(strings.TrimSuffix(raw, "k"))
	case strings.HasSuffix(raw, "b"):
		raw = strings.TrimSpace(strings.TrimSuffix(raw, "b"))
	}

	if raw == "" {
		return 0, errors.New("empty size value")
	}

	value, err := strconv.ParseFloat(raw, 64)
	if err != nil {
		return 0, err
	}
	if value <= 0 {
		return 0, errors.New("size must be positive")
	}
	result := value * float64(multiplier)
	if result > float64(math.MaxInt64) {
		return 0, errors.New("size overflow")
	}
	return int64(result), nil
}

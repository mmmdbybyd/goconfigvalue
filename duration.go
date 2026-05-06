package goconfigvalue

import (
	"bytes"
	"encoding/json"
	"errors"
	"strconv"
	"strings"
	"time"

	"gopkg.in/yaml.v3"
)

// DurationValue 是一个支持带单位时间间隔的配置值类型
// 支持 JSON 和 YAML 反序列化，可以解析数值（视为秒）或带单位的字符串
// 支持的单位: ns, us/µs, ms, s, m, h, d, w, mo, y
// 支持小数，如 "1.5m", "2.5s"
type DurationValue string

// UnmarshalJSON 实现 json.Unmarshaler 接口
// 纯数字会被视为秒，自动添加 "s" 后缀
func (v *DurationValue) UnmarshalJSON(data []byte) error {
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
		*v = DurationValue(strings.TrimSpace(raw))
		return nil
	default:
		// 纯数字，视为秒
		*v = DurationValue(strings.TrimSpace(string(data)) + "s")
		return nil
	}
}

// UnmarshalYAML 实现 yaml.Unmarshaler 接口
// 纯数字会被视为秒，自动添加 "s" 后缀
func (v *DurationValue) UnmarshalYAML(node *yaml.Node) error {
	if node == nil {
		*v = ""
		return nil
	}
	raw := strings.TrimSpace(node.Value)
	if _, err := strconv.ParseFloat(raw, 64); err == nil {
		raw += "s"
	}
	*v = DurationValue(raw)
	return nil
}

// Parse 解析 DurationValue 为 time.Duration
// 如果解析失败，返回 fallback 的值
func (v DurationValue) Parse(fallback DurationValue, minValue time.Duration) time.Duration {
	return ParseDurationValue(v, fallback, minValue)
}

// ParseDurationValue 解析时间间隔配置值
// raw: 原始配置值
// fallback: 解析失败时的回退值
// minValue: 最小值限制
// 返回值: 解析后的 time.Duration
func ParseDurationValue(raw, fallback DurationValue, minValue time.Duration) time.Duration {
	value, err := parseDurationText(strings.TrimSpace(string(raw)))
	if err != nil {
		value, err = parseDurationText(strings.TrimSpace(string(fallback)))
		if err != nil {
			value = minValue
		}
	}
	if value < minValue {
		value = minValue
	}
	return value
}

// parseDurationText 解析时间间隔文本
// 支持的格式:
//   - 纯数字: "60" (视为秒，会被转换为 "60s")
//   - 带单位: "100ns", "100us"/"100µs", "100ms", "10s", "5m", "1h", "1d", "1w", "1mo", "1y" (大小写不敏感)
//   - 带小数: "1.5m", "2.5s"
func parseDurationText(raw string) (time.Duration, error) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return 0, errors.New("empty duration")
	}

	// 转换为小写以便处理（实现大小写不敏感）
	lowerRaw := strings.ToLower(raw)

	// 处理扩展单位：天、周、月、年
	// 注意：需要按长度从长到短匹配，避免 "mo" 被误认为是 "m"
	extendedUnits := []struct {
		suffix string
		days   float64
	}{
		{"mo", 30}, // 月 = 30天
		{"y", 365}, // 年 = 365天
		{"w", 7},   // 周 = 7天
		{"d", 1},   // 天
	}

	for _, unit := range extendedUnits {
		if strings.HasSuffix(lowerRaw, unit.suffix) {
			numStr := strings.TrimSpace(strings.TrimSuffix(lowerRaw, unit.suffix))
			if numStr == "" {
				return 0, errors.New("empty duration value")
			}
			value, err := strconv.ParseFloat(numStr, 64)
			if err != nil {
				return 0, err
			}
			if value <= 0 {
				return 0, errors.New("duration must be positive")
			}
			// 转换为小时数，再转为 Duration
			hours := value * unit.days * 24
			return time.Duration(hours) * time.Hour, nil
		}
	}

	// 处理标准时间单位（ns, us, µs, ms, s, m, h）
	// 使用小写形式调用 time.ParseDuration
	if _, err := strconv.ParseFloat(lowerRaw, 64); err == nil {
		lowerRaw += "s"
	}
	return time.ParseDuration(lowerRaw)
}

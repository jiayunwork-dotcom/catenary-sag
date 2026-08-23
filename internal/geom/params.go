// Package geom 实现柔索悬链线几何核算：给定档距、两端高差、单位长度
// 重量与水平张力，求解弧垂、索长与最低点位置。
//
// 模型为悬链线
//
//	y(x) = c·cosh((x−xa)/c) + d，c = H/w
//
// 其中 xa 是最低点（顶点）横坐标，d 由左支座高度归零的约定确定。
// 所有结果都来自双曲函数闭式解，不用抛物公式冒充悬链线。
package geom

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
)

// Params 是一次弧垂核算的输入参数，单位为一致的公制单位
// （档距 m、高差 m、张力 N、单位重量 N/m）。
type Params struct {
	Span       float64 `json:"span"`                 // 档距：两支座的水平距离，必须 > 0
	HeightDiff float64 `json:"height_diff,omitempty"` // 高差：右支座相对左支座的高度，可为负
	Tension    float64 `json:"tension"`              // 水平张力 H，必须 > 0
	Weight     float64 `json:"weight"`               // 单位长度重量 w，必须 > 0
}

// Case 是算例文件格式：参数之外还允许携带反解用的目标索长。
type Case struct {
	Params
	TargetLength float64 `json:"target_length,omitempty"` // 反解目标索长（可选）
}

// JSON 反序列化时缺失的数值字段保持 0，交给校验层报错而不是静默替换。

// LoadCaseFile 从路径读取算例 JSON。
func LoadCaseFile(path string) (*Case, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	return ParseCase(f)
}

// ParseCase 从 io.Reader 解析算例 JSON。
func ParseCase(r io.Reader) (*Case, error) {
	var c Case
	dec := json.NewDecoder(r)
	if err := dec.Decode(&c); err != nil {
		return nil, err
	}
	return &c, nil
}

// ParseParams 从 io.Reader 解析纯参数 JSON（不带 target_length）。
func ParseParams(r io.Reader) (*Params, error) {
	var p Params
	dec := json.NewDecoder(r)
	if err := dec.Decode(&p); err != nil {
		return nil, err
	}
	return &p, nil
}

// SpanDescribe 返回算例参数的一行描述。
func (c *Case) SpanDescribe() string {
	return fmt.Sprintf(
		"span=%.6g m, height_diff=%.6g m, H=%.6g N, w=%.6g N/m",
		c.Span, c.HeightDiff, c.Tension, c.Weight)
}

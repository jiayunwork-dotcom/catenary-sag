package geom

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
)

type Params struct {
	Span       float64 `json:"span"`
	HeightDiff float64 `json:"height_diff,omitempty"`
	Tension    float64 `json:"tension"`
	Weight     float64 `json:"weight"`
}

type Case struct {
	Params
	TargetLength float64 `json:"target_length,omitempty"`
}

func LoadCaseFile(path string) (*Case, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	return ParseCase(f)
}

func ParseCase(r io.Reader) (*Case, error) {
	var c Case
	dec := json.NewDecoder(r)
	if err := dec.Decode(&c); err != nil {
		return nil, err
	}
	return &c, nil
}

func ParseParams(r io.Reader) (*Params, error) {
	var p Params
	dec := json.NewDecoder(r)
	if err := dec.Decode(&p); err != nil {
		return nil, err
	}
	return &p, nil
}

func (c *Case) SpanDescribe() string {
	return fmt.Sprintf(
		"span=%.6g m, height_diff=%.6g m, H=%.6g N, w=%.6g N/m",
		c.Span, c.HeightDiff, c.Tension, c.Weight)
}

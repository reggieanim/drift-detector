package tfx

import (
	"encoding/json"
	"fmt"
	"os"
)

type tfState struct {
	Resources []tfStateResource `json:"resources"`
}

type tfStateResource struct {
	Mode      string            `json:"mode"`
	Type      string            `json:"type"`
	Name      string            `json:"name"`
	Module    string            `json:"module"`
	Instances []tfStateInstance `json:"instances"`
}

type tfStateInstance struct {
	Attributes map[string]any `json:"attributes"`
}

// LoadExpectedFromState returns expected configs keyed by instance_id.
// It matches aws_instance resources by attributes.id.
func LoadExpectedFromState(path string) (map[string]map[string]any, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("read state: %w", err)
	}
	var st tfState
	if err := json.Unmarshal(b, &st); err != nil {
		return nil, fmt.Errorf("parse state json: %w", err)
	}

	out := map[string]map[string]any{}
	for _, r := range st.Resources {
		if r.Mode != "managed" || r.Type != "aws_instance" {
			continue
		}
		for _, inst := range r.Instances {
			attrs := inst.Attributes
			id, _ := attrs["id"].(string)
			if id == "" {
				continue
			}
			out[id] = normalizeStateAttrs(attrs)
		}
	}
	return out, nil
}

func normalizeStateAttrs(attrs map[string]any) map[string]any {
	expected := map[string]any{}

	if v, ok := attrs["instance_type"].(string); ok {
		expected["instance_type"] = v
	}
	if v, ok := attrs["ami"].(string); ok {
		expected["image_id"] = v
	}
	if v, ok := attrs["subnet_id"].(string); ok {
		expected["subnet_id"] = v
	}
	if v, ok := attrs["key_name"].(string); ok {
		expected["key_name"] = v
	}
	if v, ok := attrs["tags"].(map[string]any); ok {
		m := map[string]string{}
		for k, raw := range v {
			if s, ok := raw.(string); ok {
				m[k] = s
			}
		}
		expected["tags"] = m
	}
	if v, ok := attrs["vpc_security_group_ids"].([]any); ok {
		expected["vpc_security_group_ids"] = toStringSlice(v)
	}
	if v, ok := attrs["id"].(string); ok {
		expected["id"] = v
	}

	return expected
}

func toStringSlice(in []any) []string {
	out := make([]string, 0, len(in))
	for _, x := range in {
		s, ok := x.(string)
		if ok && s != "" {
			out = append(out, s)
		}
	}
	return out
}

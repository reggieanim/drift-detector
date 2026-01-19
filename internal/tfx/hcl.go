package tfx

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/hashicorp/hcl/v2"
	"github.com/hashicorp/hcl/v2/hclparse"
	"github.com/hashicorp/hcl/v2/hclsyntax"
	"github.com/zclconf/go-cty/cty"
)

// LoadExpectedFromHCLDir parses literal-only Terraform HCL in a directory.
// It supports resource blocks: resource "aws_instance" "NAME" { ... }
// It only evaluates literal expressions (no variables, no functions).
// Returned map is keyed by "aws_instance.NAME".
func LoadExpectedFromHCLDir(dir string) (map[string]map[string]any, error) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, fmt.Errorf("read tf dir: %w", err)
	}
	parser := hclparse.NewParser()

	files := make([]*hcl.File, 0)
	var diags hcl.Diagnostics
	for _, e := range entries {
		if e.IsDir() {
			continue
		}
		name := e.Name()
		if !strings.HasSuffix(name, ".tf") {
			continue
		}
		p := filepath.Join(dir, name)
		f, d := parser.ParseHCLFile(p)
		diags = append(diags, d...)
		if f != nil {
			files = append(files, f)
		}
	}
	if diags.HasErrors() {
		return nil, fmt.Errorf("parse hcl: %s", diags.Error())
	}

	out := map[string]map[string]any{}
	for _, f := range files {
		body, ok := f.Body.(*hclsyntax.Body)
		if !ok {
			continue
		}
		for _, b := range body.Blocks {
			if b.Type != "resource" || len(b.Labels) != 2 {
				continue
			}
			rType := b.Labels[0]
			rName := b.Labels[1]
			if rType != "aws_instance" {
				continue
			}
			key := fmt.Sprintf("%s.%s", rType, rName)
			exp, err := parseAWSInstanceBlock(b)
			if err != nil {
				return nil, fmt.Errorf("%s: %w", key, err)
			}
			out[key] = exp
		}
	}
	return out, nil
}

func parseAWSInstanceBlock(b *hclsyntax.Block) (map[string]any, error) {
	ctx := &hcl.EvalContext{}

	getStr := func(attr string) (string, bool, error) {
		a, ok := b.Body.Attributes[attr]
		if !ok {
			return "", false, nil
		}
		v, diags := a.Expr.Value(ctx)
		if diags.HasErrors() {
			return "", true, fmt.Errorf("%s: %s", attr, diags.Error())
		}
		if v.Type() != cty.String {
			return "", true, fmt.Errorf("%s: expected string", attr)
		}
		return v.AsString(), true, nil
	}

	getStrSlice := func(attr string) ([]string, bool, error) {
		a, ok := b.Body.Attributes[attr]
		if !ok {
			return nil, false, nil
		}
		v, diags := a.Expr.Value(ctx)
		if diags.HasErrors() {
			return nil, true, fmt.Errorf("%s: %s", attr, diags.Error())
		}
		if !v.Type().IsTupleType() && !v.Type().IsListType() && !v.Type().IsSetType() {
			return nil, true, fmt.Errorf("%s: expected list/tuple/set", attr)
		}
		it := v.ElementIterator()
		out := []string{}
		for it.Next() {
			_, ev := it.Element()
			if ev.Type() != cty.String {
				return nil, true, fmt.Errorf("%s: expected list of strings", attr)
			}
			out = append(out, ev.AsString())
		}
		return out, true, nil
	}

	getTags := func(attr string) (map[string]string, bool, error) {
		a, ok := b.Body.Attributes[attr]
		if !ok {
			return nil, false, nil
		}
		v, diags := a.Expr.Value(ctx)
		if diags.HasErrors() {
			return nil, true, fmt.Errorf("%s: %s", attr, diags.Error())
		}
		if !(v.Type().IsObjectType() || v.Type().IsMapType()) {
			return nil, true, fmt.Errorf("%s: expected map/object", attr)
		}
		out := map[string]string{}
		it := v.ElementIterator()
		for it.Next() {
			k, ev := it.Element()
			key := k.AsString()
			if ev.Type() != cty.String {
				return nil, true, fmt.Errorf("%s: tag values must be strings", attr)
			}
			out[key] = ev.AsString()
		}
		return out, true, nil
	}

	exp := map[string]any{}
	if it, ok, err := getStr("instance_type"); err != nil {
		return nil, err
	} else if ok {
		exp["instance_type"] = it
	}
	if ami, ok, err := getStr("ami"); err != nil {
		return nil, err
	} else if ok {
		exp["image_id"] = ami
	}
	if subnet, ok, err := getStr("subnet_id"); err != nil {
		return nil, err
	} else if ok {
		exp["subnet_id"] = subnet
	}
	if keyName, ok, err := getStr("key_name"); err != nil {
		return nil, err
	} else if ok {
		exp["key_name"] = keyName
	}
	if sgs, ok, err := getStrSlice("vpc_security_group_ids"); err != nil {
		return nil, err
	} else if ok {
		exp["vpc_security_group_ids"] = sgs
	}
	if tags, ok, err := getTags("tags"); err != nil {
		return nil, err
	} else if ok {
		exp["tags"] = tags
	}
	return exp, nil
}

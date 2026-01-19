package detector

import (
	"bytes"
	"context"
	"log"
	"os"
	"path/filepath"
	"testing"
)

type nopEC2 struct{}

func (nopEC2) DescribeInstances(ctx context.Context, params interface{}, optFns ...interface{}) (interface{}, error) {
	return nil, nil
}

func TestNew_RequiresTerraformSource(t *testing.T) {
	_, err := New(WithEC2Client(&fakeEC2{}))
	if err == nil {
		t.Fatalf("expected error")
	}
}

func TestWithLogger_Nil(t *testing.T) {
	_, err := New(
		WithTerraformStateFile("x"),
		WithEC2Client(&fakeEC2{}),
		WithLogger(nil),
	)
	if err == nil {
		t.Fatalf("expected error")
	}
}

func TestWithLogger_AndRegion_SetFields(t *testing.T) {
	var buf bytes.Buffer
	l := log.New(&buf, "", 0)
	d, err := New(
		WithTerraformStateFile("x"),
		WithEC2Client(&fakeEC2{}),
		WithLogger(l),
		WithRegion("us-east-1"),
		WithSingleHCLResource("aws_instance.web"),
	)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if d.logger != l {
		t.Fatalf("logger not set")
	}
	if d.region != "us-east-1" {
		t.Fatalf("region not set")
	}
	if d.singleHCLResource != "aws_instance.web" {
		t.Fatalf("singleHCLResource not set")
	}
}

func TestNew_ConcurrencyFallbackToOne(t *testing.T) {
	custom := Option(func(d *Detector) error {
		d.concurrency = 0
		return nil
	})

	d, err := New(
		WithTerraformStateFile("x"),
		WithEC2Client(&fakeEC2{}),
		custom,
	)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if d.concurrency != 1 {
		t.Fatalf("expected concurrency 1, got %d", d.concurrency)
	}
}

func TestLoadExpected_HCLRequiresMapOrResource(t *testing.T) {
	d, err := New(
		WithTerraformHCLDir(os.TempDir()),
		WithEC2Client(&fakeEC2{}),
	)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	_, err = d.loadExpected([]string{"i-1"})
	if err == nil {
		t.Fatalf("expected error")
	}
}

func TestLoadExpected_HCLSingleResourceMapsAllInstances(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "main.tf")
	if err := os.WriteFile(path, []byte(`resource "aws_instance" "web" { instance_type = "t3.micro" }`), 0o600); err != nil {
		t.Fatalf("write tf: %v", err)
	}

	var buf bytes.Buffer
	l := log.New(&buf, "", 0)

	d, err := New(
		WithTerraformHCLDir(dir),
		WithSingleHCLResource("aws_instance.web"),
		WithLogger(l),
		WithEC2Client(&fakeEC2{}),
	)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	exp, err := d.loadExpected([]string{"i-1", "i-2"})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if exp["i-1"]["instance_type"] != "t3.micro" || exp["i-2"]["instance_type"] != "t3.micro" {
		t.Fatalf("unexpected expected map: %#v", exp)
	}
}

func TestLoadExpected_HCLMissingResourceLogsAndSkips(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "main.tf")
	if err := os.WriteFile(path, []byte(`resource "aws_instance" "web" { instance_type = "t3.micro" }`), 0o600); err != nil {
		t.Fatalf("write tf: %v", err)
	}

	var buf bytes.Buffer
	l := log.New(&buf, "", 0)

	d, err := New(
		WithTerraformHCLDir(dir),
		WithHCLMappings(map[string]string{"i-1": "aws_instance.nope"}),
		WithLogger(l),
		WithEC2Client(&fakeEC2{}),
	)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	exp, err := d.loadExpected([]string{"i-1"})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(exp) != 0 {
		t.Fatalf("expected empty map, got %#v", exp)
	}
	if buf.Len() == 0 {
		t.Fatalf("expected warning log")
	}
}

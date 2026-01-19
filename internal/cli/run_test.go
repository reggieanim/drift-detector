package cli

import (
	"bytes"
	"strings"
	"testing"
)

func TestRun_MissingInstances(t *testing.T) {
	var out, errOut bytes.Buffer
	exit := Run([]string{"--state", "x"}, &out, &errOut)
	if exit != 2 {
		t.Fatalf("expected exit 2, got %d", exit)
	}
	if errOut.Len() == 0 {
		t.Fatalf("expected error output")
	}
}

func TestRun_MissingTerraformSource(t *testing.T) {
	var out, errOut bytes.Buffer
	exit := Run([]string{"--instances", "i-1"}, &out, &errOut)
	if exit != 2 {
		t.Fatalf("expected exit 2, got %d", exit)
	}
}

func TestRun_UnknownFormat(t *testing.T) {
	var out, errOut bytes.Buffer
	exit := Run([]string{"--instances", "i-1", "--state", "x", "--format", "nope"}, &out, &errOut)
	if exit != 2 {
		t.Fatalf("expected exit 2, got %d", exit)
	}
}

func TestCSVFlag_Set(t *testing.T) {
	var c csvFlag
	if err := c.Set(" i-1, i-2 "); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got := strings.Join(c, ","); got != "i-1,i-2" {
		t.Fatalf("unexpected value: %q", got)
	}

	if err := c.Set(" "); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(c) != 0 {
		t.Fatalf("expected empty slice")
	}
}

func TestMappingFlag_SetAndString(t *testing.T) {
	var m mappingFlag
	if got := m.String(); got != "" {
		t.Fatalf("expected empty string, got %q", got)
	}

	if err := m.Set("i-1=aws_instance.web,i-2=aws_instance.api"); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if m["i-1"] != "aws_instance.web" || m["i-2"] != "aws_instance.api" {
		t.Fatalf("unexpected map contents: %#v", m)
	}
	str := m.String()
	if !strings.Contains(str, "i-1=aws_instance.web") || !strings.Contains(str, "i-2=aws_instance.api") {
		t.Fatalf("unexpected string output: %q", str)
	}

	if err := m.Set(""); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(m) != 0 {
		t.Fatalf("expected empty map")
	}
}

func TestMappingFlag_SetInvalid(t *testing.T) {
	var m mappingFlag
	if err := m.Set("nope"); err == nil {
		t.Fatalf("expected error")
	}
}

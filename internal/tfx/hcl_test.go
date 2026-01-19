package tfx

import (
	"os"
	"path/filepath"
	"testing"
)

func TestLoadExpectedFromHCLDir_LiteralAWSInstance(t *testing.T) {
	tmp := t.TempDir()
	p := filepath.Join(tmp, "main.tf")
	cfg := `resource "aws_instance" "web" {
  ami           = "ami-123"
  instance_type = "t3.micro"
  subnet_id     = "subnet-1"
  key_name      = "k1"
  vpc_security_group_ids = ["sg-1", "sg-2"]
  tags = {
    Name = "web"
  }
}`
	if err := os.WriteFile(p, []byte(cfg), 0o600); err != nil {
		t.Fatal(err)
	}

	m, err := LoadExpectedFromHCLDir(tmp)
	if err != nil {
		t.Fatalf("unexpected err: %v", err)
	}
	exp, ok := m["aws_instance.web"]
	if !ok {
		t.Fatalf("expected aws_instance.web")
	}
	if exp["instance_type"].(string) != "t3.micro" {
		t.Fatalf("bad instance_type")
	}
	if exp["image_id"].(string) != "ami-123" {
		t.Fatalf("bad image_id")
	}
	if exp["tags"].(map[string]string)["Name"] != "web" {
		t.Fatalf("bad tag")
	}
}

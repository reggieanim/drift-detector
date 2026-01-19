package tfx

import (
	"os"
	"path/filepath"
	"testing"
)

func TestLoadExpectedFromState_FindsAWSInstance(t *testing.T) {
	tmp := t.TempDir()
	p := filepath.Join(tmp, "terraform.tfstate")
	state := `{
  "version": 4,
  "resources": [
    {
      "mode": "managed",
      "type": "aws_instance",
      "name": "web",
      "instances": [
        {
          "attributes": {
            "id": "i-abc",
            "instance_type": "t3.micro",
            "ami": "ami-123",
            "subnet_id": "subnet-1",
            "key_name": "k1",
            "vpc_security_group_ids": ["sg-1","sg-2"],
            "tags": {"Name": "web"}
          }
        }
      ]
    }
  ]
}`
	if err := os.WriteFile(p, []byte(state), 0o600); err != nil {
		t.Fatal(err)
	}

	m, err := LoadExpectedFromState(p)
	if err != nil {
		t.Fatalf("unexpected err: %v", err)
	}
	exp, ok := m["i-abc"]
	if !ok {
		t.Fatalf("expected instance id key")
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

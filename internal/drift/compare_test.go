package drift

import "testing"

func TestCompare_SimpleString(t *testing.T) {
	exp := map[string]any{"instance_type": "t3.micro"}
	act := map[string]any{"instance_type": "t3.small"}
	changes := Compare(exp, act, []string{"instance_type"})
	if len(changes) != 1 {
		t.Fatalf("expected 1 change, got %d", len(changes))
	}
	if changes[0].Attribute != "instance_type" {
		t.Fatalf("unexpected attr: %s", changes[0].Attribute)
	}
}

func TestCompare_NestedTag(t *testing.T) {
	exp := map[string]any{"tags": map[string]string{"Name": "web"}}
	act := map[string]any{"tags": map[string]string{"Name": "api"}}
	changes := Compare(exp, act, []string{"tags.Name"})
	if len(changes) != 1 {
		t.Fatalf("expected 1 change, got %d", len(changes))
	}
}

func TestCompare_UnorderedSecurityGroups(t *testing.T) {
	exp := map[string]any{"vpc_security_group_ids": []string{"sg-2", "sg-1"}}
	act := map[string]any{"vpc_security_group_ids": []string{"sg-1", "sg-2"}}
	changes := Compare(exp, act, []string{"vpc_security_group_ids"})
	if len(changes) != 0 {
		t.Fatalf("expected no changes, got %d", len(changes))
	}
}

func TestCompare_MissingSideCountsAsDrift(t *testing.T) {
	exp := map[string]any{"instance_type": "t3.micro"}
	act := map[string]any{}
	changes := Compare(exp, act, []string{"instance_type"})
	if len(changes) != 1 {
		t.Fatalf("expected 1 change, got %d", len(changes))
	}
}

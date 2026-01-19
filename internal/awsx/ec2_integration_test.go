//go:build integration
// +build integration

package awsx

import (
	"context"
	"encoding/json"
	"os"
	"testing"
	"time"
)

func TestIntegration_FetchInstanceConfig(t *testing.T) {
	instanceID := os.Getenv("DRIFTTEST_INSTANCE_ID")
	region := os.Getenv("DRIFTTEST_REGION")
	if region == "" {
		region = os.Getenv("AWS_REGION")
	}

	if instanceID == "" || region == "" {
		t.Skip("set DRIFTTEST_INSTANCE_ID and DRIFTTEST_REGION (or AWS_REGION) to run integration test")
	}

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	client, err := NewEC2Client(region)
	if err != nil {
		t.Fatalf("NewEC2Client: %v", err)
	}

	cfg, err := FetchInstanceConfig(ctx, client, instanceID)
	if err != nil {
		t.Fatalf("FetchInstanceConfig: %v", err)
	}

	if b, err := json.MarshalIndent(cfg, "", "  "); err == nil {
		t.Logf("FetchInstanceConfig response (normalized):\n%s", string(b))
	} else {
		t.Logf("FetchInstanceConfig response (normalized): %#v", cfg)
	}
	if cfg["id"] != instanceID {
		t.Fatalf("expected id %q, got %#v", instanceID, cfg["id"])
	}
	if cfg["instance_type"] == "" {
		t.Fatalf("expected instance_type to be non-empty")
	}
}

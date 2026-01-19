//go:build integration
// +build integration

package detector

import (
	"context"
	"encoding/json"
	"os"
	"testing"
	"time"

	"github.com/reggieanim/drift-detector/internal/awsx"
	"github.com/reggieanim/drift-detector/internal/drift"
)

func TestIntegration_DriftDetectedAgainstRealAWS(t *testing.T) {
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

	client, err := awsx.NewEC2Client(region)
	if err != nil {
		t.Fatalf("NewEC2Client: %v", err)
	}

	actual, err := awsx.FetchInstanceConfig(ctx, client, instanceID)
	if err != nil {
		t.Fatalf("FetchInstanceConfig: %v", err)
	}

	if b, err := json.MarshalIndent(actual, "", "  "); err == nil {
		t.Logf("AWS actual (normalized):\n%s", string(b))
	}

	expected := map[string]any{
		"id":            instanceID,
		"instance_type": "definitely-not-real",
	}

	changes := drift.Compare(expected, actual, []string{"instance_type"})
	if len(changes) == 0 {
		t.Fatalf("expected drift changes, got none")
	}
	if changes[0].Attribute != "instance_type" {
		t.Fatalf("expected first change to be instance_type, got %q", changes[0].Attribute)
	}
	if b, err := json.MarshalIndent(changes, "", "  "); err == nil {
		t.Logf("Detected changes:\n%s", string(b))
	}
}

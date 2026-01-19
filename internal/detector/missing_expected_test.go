package detector

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/ec2"
	"github.com/aws/aws-sdk-go-v2/service/ec2/types"
)

type fakeEC2Missing struct {
	out *ec2.DescribeInstancesOutput
}

func (f fakeEC2Missing) DescribeInstances(ctx context.Context, params *ec2.DescribeInstancesInput, optFns ...func(*ec2.Options)) (*ec2.DescribeInstancesOutput, error) {
	return f.out, nil
}

func TestDetector_ResultErrorWhenExpectedMissing(t *testing.T) {
	tmp := t.TempDir()
	statePath := filepath.Join(tmp, "terraform.tfstate")
	state := "{\n" +
		"  \"version\": 4,\n" +
		"  \"resources\": [\n" +
		"    {\n" +
		"      \"mode\": \"managed\",\n" +
		"      \"type\": \"aws_instance\",\n" +
		"      \"name\": \"one\",\n" +
		"      \"instances\": [\n" +
		"        {\n" +
		"          \"attributes\": {\n" +
		"            \"id\": \"i-1\",\n" +
		"            \"instance_type\": \"t3.micro\"\n" +
		"          }\n" +
		"        }\n" +
		"      ]\n" +
		"    }\n" +
		"  ]\n" +
		"}\n"
	if err := os.WriteFile(statePath, []byte(state), 0o600); err != nil {
		t.Fatal(err)
	}

	api := fakeEC2Missing{
		out: &ec2.DescribeInstancesOutput{
			Reservations: []types.Reservation{
				{
					Instances: []types.Instance{
						{
							InstanceId:   aws.String("i-1"),
							InstanceType: types.InstanceTypeT3Micro,
						},
					},
				},
			},
		},
	}

	d, err := New(
		WithEC2Client(api),
		WithTerraformStateFile(statePath),
		WithAttributes([]string{"instance_type"}),
	)
	if err != nil {
		t.Fatalf("New: %v", err)
	}

	report, err := d.Detect(context.Background(), []string{"i-1", "i-2"})
	if err != nil {
		t.Fatalf("Detect: %v", err)
	}
	if len(report.Results) != 2 {
		t.Fatalf("expected 2 results")
	}

	var missing *InstanceDrift
	for i := range report.Results {
		r := &report.Results[i]
		if r.InstanceID == "i-2" {
			missing = r
		}
	}
	if missing == nil {
		t.Fatalf("expected result for i-2")
	}
	if missing.Error == "" {
		t.Fatalf("expected error for missing expected config")
	}
}

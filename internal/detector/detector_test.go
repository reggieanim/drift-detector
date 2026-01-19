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

type fakeEC2 struct {
	out *ec2.DescribeInstancesOutput
}

func (f fakeEC2) DescribeInstances(ctx context.Context, params *ec2.DescribeInstancesInput, optFns ...func(*ec2.Options)) (*ec2.DescribeInstancesOutput, error) {
	return f.out, nil
}

func TestDetector_DetectsDriftFromState(t *testing.T) {
	tmp := t.TempDir()
	statePath := filepath.Join(tmp, "terraform.tfstate")
	state := "{\n" +
		"  \"version\": 4,\n" +
		"  \"resources\": [\n" +
		"    {\n" +
		"      \"mode\": \"managed\",\n" +
		"      \"type\": \"aws_instance\",\n" +
		"      \"name\": \"web\",\n" +
		"      \"instances\": [\n" +
		"        {\n" +
		"          \"attributes\": {\n" +
		"            \"id\": \"i-abc\",\n" +
		"            \"instance_type\": \"t3.micro\",\n" +
		"            \"tags\": {\"Name\": \"web\"}\n" +
		"          }\n" +
		"        }\n" +
		"      ]\n" +
		"    }\n" +
		"  ]\n" +
		"}\n"
	if err := os.WriteFile(statePath, []byte(state), 0o600); err != nil {
		t.Fatal(err)
	}

	api := fakeEC2{out: &ec2.DescribeInstancesOutput{Reservations: []types.Reservation{
		{Instances: []types.Instance{{
			InstanceId:   aws.String("i-abc"),
			InstanceType: types.InstanceTypeT3Small,
			Tags:         []types.Tag{{Key: aws.String("Name"), Value: aws.String("web")}},
		}}},
	}}}

	d, err := New(
		WithEC2Client(api),
		WithTerraformStateFile(statePath),
		WithAttributes([]string{"instance_type", "tags.Name"}),
		WithConcurrency(2),
	)
	if err != nil {
		t.Fatalf("New: %v", err)
	}

	report, err := d.Detect(context.Background(), []string{"i-abc"})
	if err != nil {
		t.Fatalf("Detect: %v", err)
	}
	if len(report.Results) != 1 {
		t.Fatalf("expected 1 result")
	}
	r := report.Results[0]
	if !r.DriftDetected {
		t.Fatalf("expected drift")
	}
	if len(r.Changes) != 1 {
		t.Fatalf("expected 1 change, got %d", len(r.Changes))
	}
	if r.Changes[0].Attribute != "instance_type" {
		t.Fatalf("expected drift on instance_type")
	}
}

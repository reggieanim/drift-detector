package detector

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/ec2"
	"github.com/aws/aws-sdk-go-v2/service/ec2/types"

	"github.com/reggieanim/drift-detector/internal/tfx"
)

// fakeEC2HCL returns instance details based on the provided reservation list.
type fakeEC2HCL struct {
	out *ec2.DescribeInstancesOutput
}

func (f fakeEC2HCL) DescribeInstances(ctx context.Context, params *ec2.DescribeInstancesInput, optFns ...func(*ec2.Options)) (*ec2.DescribeInstancesOutput, error) {
	// If caller requested specific InstanceIds, return only matching instances.
	if params != nil && len(params.InstanceIds) > 0 {
		want := params.InstanceIds[0]
		out := &ec2.DescribeInstancesOutput{}
		for _, r := range f.out.Reservations {
			var matched []types.Instance
			for _, i := range r.Instances {
				if aws.ToString(i.InstanceId) == want {
					matched = append(matched, i)
				}
			}
			if len(matched) > 0 {
				out.Reservations = append(out.Reservations, types.Reservation{Instances: matched})
			}
		}
		return out, nil
	}
	return f.out, nil
}

func TestDetector_HCLMode_Mapping(t *testing.T) {
	tmp := t.TempDir()
	// create two simple tf files
	p1 := filepath.Join(tmp, "web.tf")
	cfg1 := `resource "aws_instance" "web" {
  ami = "ami-1"
  instance_type = "t3.micro"
  tags = { Name = "web" }
}`
	if err := os.WriteFile(p1, []byte(cfg1), 0o600); err != nil {
		t.Fatal(err)
	}

	p2 := filepath.Join(tmp, "db.tf")
	cfg2 := `resource "aws_instance" "db" {
  ami = "ami-2"
  instance_type = "t3.small"
  tags = { Name = "db" }
}`
	if err := os.WriteFile(p2, []byte(cfg2), 0o600); err != nil {
		t.Fatal(err)
	}

	// fake EC2 returns instances that differ for web (drift) and match for db (no drift)
	api := fakeEC2HCL{out: &ec2.DescribeInstancesOutput{Reservations: []types.Reservation{
		{Instances: []types.Instance{{
			InstanceId:   aws.String("i-web"),
			InstanceType: types.InstanceTypeT3Small, // drift (expected t3.micro)
			Tags:         []types.Tag{{Key: aws.String("Name"), Value: aws.String("web")}},
		}},
		},
		{Instances: []types.Instance{{
			InstanceId:   aws.String("i-db"),
			InstanceType: types.InstanceTypeT3Small, // matches expected
			Tags:         []types.Tag{{Key: aws.String("Name"), Value: aws.String("db")}},
		}},
		},
	}}}

	mappings := map[string]string{
		"i-web": "aws_instance.web",
		"i-db":  "aws_instance.db",
	}

	// Sanity-check parsed HCL before running detector.
	parsed, err := tfx.LoadExpectedFromHCLDir(tmp)
	if err != nil {
		t.Fatalf("parse hcl dir: %v", err)
	}
	if parsed["aws_instance.db"]["instance_type"].(string) != "t3.small" {
		t.Fatalf("hcl parsing returned wrong instance_type for aws_instance.db: %+v", parsed)
	}

	d, err := New(
		WithEC2Client(api),
		WithTerraformHCLDir(tmp),
		WithHCLMappings(mappings),
		WithAttributes([]string{"instance_type", "tags.Name"}),
		WithConcurrency(2),
	)
	if err != nil {
		t.Fatalf("New: %v", err)
	}

	report, err := d.Detect(context.Background(), []string{"i-web", "i-db"})
	if err != nil {
		t.Fatalf("Detect: %v", err)
	}

	if len(report.Results) != 2 {
		t.Fatalf("expected 2 results, got %d", len(report.Results))
	}

	var webRes, dbRes *InstanceDrift
	for i := range report.Results {
		r := &report.Results[i]
		switch r.InstanceID {
		case "i-web":
			webRes = r
		case "i-db":
			dbRes = r
		}
	}
	if webRes == nil || dbRes == nil {
		t.Fatalf("missing results")
	}
	if !webRes.DriftDetected {
		t.Fatalf("expected drift for i-web; changes=%+v", webRes.Changes)
	}
	if dbRes.DriftDetected {
		t.Fatalf("did not expect drift for i-db; changes=%+v", dbRes.Changes)
	}
}

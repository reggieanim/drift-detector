package awsx

import (
	"context"
	"testing"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/ec2"
	"github.com/aws/aws-sdk-go-v2/service/ec2/types"
)

type fakeEC2 struct {
	out *ec2.DescribeInstancesOutput
	err error
}

func (f fakeEC2) DescribeInstances(ctx context.Context, params *ec2.DescribeInstancesInput, optFns ...func(*ec2.Options)) (*ec2.DescribeInstancesOutput, error) {
	return f.out, f.err
}

func TestFetchInstanceConfig_NormalizesFields(t *testing.T) {
	api := fakeEC2{out: &ec2.DescribeInstancesOutput{Reservations: []types.Reservation{
		{Instances: []types.Instance{
			{
				InstanceId:   aws.String("i-1"),
				InstanceType: types.InstanceTypeT3Micro,
				ImageId:      aws.String("ami-1"),
				SubnetId:     aws.String("subnet-1"),
				KeyName:      aws.String("k1"),
				SecurityGroups: []types.GroupIdentifier{
					{GroupId: aws.String("sg-1")},
					{GroupId: aws.String("sg-2")},
				},
				Tags: []types.Tag{{Key: aws.String("Name"), Value: aws.String("web")}},
			},
		}},
	}}}

	m, err := FetchInstanceConfig(context.Background(), api, "i-1")
	if err != nil {
		t.Fatalf("unexpected err: %v", err)
	}
	if m["instance_type"].(string) != "t3.micro" {
		t.Fatalf("bad instance_type")
	}
	if m["tags"].(map[string]string)["Name"] != "web" {
		t.Fatalf("bad tags")
	}
	if len(m["vpc_security_group_ids"].([]string)) != 2 {
		t.Fatalf("expected 2 security groups")
	}
}

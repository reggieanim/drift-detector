package awsx

import (
	"context"
	"errors"
	"testing"

	"github.com/aws/aws-sdk-go-v2/service/ec2"
)

type errEC2 struct{ err error }

func (e errEC2) DescribeInstances(ctx context.Context, params *ec2.DescribeInstancesInput, optFns ...func(*ec2.Options)) (*ec2.DescribeInstancesOutput, error) {
	return nil, e.err
}

type emptyEC2 struct{}

func (e emptyEC2) DescribeInstances(ctx context.Context, params *ec2.DescribeInstancesInput, optFns ...func(*ec2.Options)) (*ec2.DescribeInstancesOutput, error) {
	return &ec2.DescribeInstancesOutput{}, nil
}

func TestFetchInstanceConfig_DescribeError(t *testing.T) {
	_, err := FetchInstanceConfig(context.Background(), errEC2{err: errors.New("boom")}, "i-1")
	if err == nil {
		t.Fatalf("expected error")
	}
}

func TestFetchInstanceConfig_InstanceNotFound(t *testing.T) {
	_, err := FetchInstanceConfig(context.Background(), emptyEC2{}, "i-1")
	if err == nil {
		t.Fatalf("expected error")
	}
}

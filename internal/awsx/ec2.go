package awsx

import (
	"context"
	"fmt"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/service/ec2"
	"github.com/aws/aws-sdk-go-v2/service/ec2/types"
)

type EC2API interface {
	DescribeInstances(ctx context.Context, params *ec2.DescribeInstancesInput, optFns ...func(*ec2.Options)) (*ec2.DescribeInstancesOutput, error)
}

func NewEC2Client(region string) (*ec2.Client, error) {
	opts := []func(*config.LoadOptions) error{}
	if region != "" {
		opts = append(opts, config.WithRegion(region))
	}
	cfg, err := config.LoadDefaultConfig(context.Background(), opts...)
	if err != nil {
		return nil, fmt.Errorf("load aws config: %w", err)
	}
	return ec2.NewFromConfig(cfg), nil
}

func FetchInstanceConfig(ctx context.Context, api EC2API, instanceID string) (map[string]any, error) {
	out, err := api.DescribeInstances(ctx, &ec2.DescribeInstancesInput{InstanceIds: []string{instanceID}})
	if err != nil {
		return nil, fmt.Errorf("describe instances %s: %w", instanceID, err)
	}
	inst, ok := firstInstance(out)
	if !ok {
		return nil, fmt.Errorf("instance not found: %s", instanceID)
	}
	return normalizeInstance(inst), nil
}

func firstInstance(out *ec2.DescribeInstancesOutput) (types.Instance, bool) {
	if out == nil {
		return types.Instance{}, false
	}
	for _, r := range out.Reservations {
		for _, i := range r.Instances {
			return i, true
		}
	}
	return types.Instance{}, false
}

func normalizeInstance(i types.Instance) map[string]any {
	tags := map[string]string{}
	for _, t := range i.Tags {
		k := aws.ToString(t.Key)
		if k == "" {
			continue
		}
		tags[k] = aws.ToString(t.Value)
	}

	sgIDs := make([]string, 0, len(i.SecurityGroups))
	for _, sg := range i.SecurityGroups {
		id := aws.ToString(sg.GroupId)
		if id != "" {
			sgIDs = append(sgIDs, id)
		}
	}

	return map[string]any{
		"id":                     aws.ToString(i.InstanceId),
		"instance_type":          string(i.InstanceType),
		"image_id":               aws.ToString(i.ImageId),
		"subnet_id":              aws.ToString(i.SubnetId),
		"key_name":               aws.ToString(i.KeyName),
		"vpc_security_group_ids": sgIDs,
		"tags":                   tags,
	}
}

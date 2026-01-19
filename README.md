# drift-detector — EC2/Terraform drift detector

A small Go (1.19+) CLI that compares selected AWS EC2 instance attributes against Terraform configuration (state JSON or literal-only HCL) and reports drift.

## Features

- AWS SDK for Go v2 (`DescribeInstances`)
- Terraform input:
  - State JSON (`--state`)
  - Literal-only HCL parsing for `resource "aws_instance" "NAME" { ... }` (`--tfdir`)
- Attribute-path comparisons with dot notation (e.g. `tags.Name`)
- Multi-instance detection with configurable concurrency
- Output formats: `json` (default) or `text`

## Install

```bash
go test ./...
go build ./cmd/driftdetect
```

## Usage

### Terraform state mode

```bash
./driftdetect \
  --region us-east-1 \
  --state samples/terraform/terraform.tfstate \
  --instances i-0123456789abcdef0 \
  --attrs instance_type,image_id,subnet_id,key_name,vpc_security_group_ids,tags.Name \
  --format json
```

### Terraform HCL mode

HCL mode needs either:
- `--resource aws_instance.NAME` to apply one resource config to all `--instances`, or
- `--map i-...=aws_instance.NAME[,i-...=aws_instance.OTHER]` to map each instance ID to a resource.

```bash
./driftdetect \
  --region us-east-1 \
  --tfdir samples/terraform \
  --resource aws_instance.web \
  --instances i-0123456789abcdef0 \
  --attrs instance_type,tags.Name \
  --format text
```

### Concurrency

```bash
./driftdetect --state samples/terraform/terraform.tfstate --instances i-1,i-2,i-3 --concurrency 10
```

## Output

`json` output is a report with:
- `attributes`: the compared attribute paths
- `results[]`:
  - `instance_id`
  - `drift_detected`
  - `changes[]` (`attribute`, `expected`, `actual`)
  - `error` (if the instance could not be checked)

## Supported attributes

This project normalizes both Terraform and AWS into a flat-ish map and compares only the attributes you request:

- `instance_type`
- `image_id`
- `subnet_id`
- `key_name`
- `vpc_security_group_ids` (order-insensitive)
- `tags` and nested tags via `tags.<Key>` (e.g. `tags.Name`)

## Samples

- `samples/terraform/main.tf`: example `aws_instance` config
- `samples/terraform/terraform.tfstate`: minimal state JSON used by the parser
- `samples/aws/describe-instances.json`: example AWS CLI-style response

## Notes / trade-offs

- HCL parsing is intentionally **literal-only** (no variables, functions, or interpolation). For real-world use, prefer state mode.
- Drift is evaluated only for selected attributes; missing keys on either side count as drift for that attribute.

## Tests

```bash
go test ./... -coverprofile=cover.out
go tool cover -func=cover.out | tail -n 1
```

Current total coverage should be >= 70%.

## Integration test (real AWS)

There is an opt-in integration test that calls AWS EC2 using your configured credentials. It is excluded from normal test runs.

```bash
export DRIFTTEST_REGION=us-east-1
export DRIFTTEST_INSTANCE_ID=i-0123456789abcdef0

go test -tags=integration ./internal/awsx -run TestIntegration
```

To run the integration test that asserts drift detection (without mutating AWS), use:

```bash
export DRIFTTEST_REGION=us-east-1
export DRIFTTEST_INSTANCE_ID=i-0123456789abcdef0

go test -tags=integration -v -count=1 ./internal/detector -run TestIntegration_DriftDetected
```

Notes:
- You can use `AWS_REGION` instead of `DRIFTTEST_REGION`.
- The test will `Skip` if the env vars aren’t set.

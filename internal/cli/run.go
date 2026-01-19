package cli

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"log"
	"strings"
	"time"

	"github.com/reggieanim/drift-detector/internal/detector"
)

type csvFlag []string

func (c *csvFlag) String() string { return strings.Join(*c, ",") }

func (c *csvFlag) Set(v string) error {
	v = strings.TrimSpace(v)
	if v == "" {
		*c = nil
		return nil
	}
	parts := strings.Split(v, ",")
	out := make([]string, 0, len(parts))
	for _, p := range parts {
		p = strings.TrimSpace(p)
		if p != "" {
			out = append(out, p)
		}
	}
	*c = out
	return nil
}

type mappingFlag map[string]string

func (m *mappingFlag) String() string {
	if m == nil || len(*m) == 0 {
		return ""
	}
	pairs := make([]string, 0, len(*m))
	for k, v := range *m {
		pairs = append(pairs, k+"="+v)
	}
	return strings.Join(pairs, ",")
}

func (m *mappingFlag) Set(v string) error {
	v = strings.TrimSpace(v)
	if v == "" {
		*m = map[string]string{}
		return nil
	}
	pairs := strings.Split(v, ",")
	out := map[string]string{}
	for _, p := range pairs {
		p = strings.TrimSpace(p)
		if p == "" {
			continue
		}
		kv := strings.SplitN(p, "=", 2)
		if len(kv) != 2 {
			return fmt.Errorf("invalid mapping %q (expected i-...=aws_instance.NAME)", p)
		}
		out[strings.TrimSpace(kv[0])] = strings.TrimSpace(kv[1])
	}
	*m = out
	return nil
}

// Run executes the CLI and returns a process exit code.
func Run(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("driftdetect", flag.ContinueOnError)
	fs.SetOutput(stderr)

	var (
		region      = fs.String("region", "", "AWS region (or use AWS_REGION)")
		statePath   = fs.String("state", "", "Path to Terraform state JSON (preferred)")
		tfDir       = fs.String("tfdir", "", "Path to directory containing .tf files (literal-only parsing)")
		resource    = fs.String("resource", "", "Terraform resource name for HCL mode (e.g., aws_instance.web)")
		concurrency = fs.Int("concurrency", 5, "Max concurrent AWS calls")
		format      = fs.String("format", "json", "Output format: json or text")
		timeout     = fs.Duration("timeout", 30*time.Second, "Overall timeout")

		instances csvFlag
		attrs     csvFlag
		mappings  mappingFlag
	)

	fs.Var(&instances, "instances", "Comma-separated instance IDs (e.g., i-123,i-456)")
	fs.Var(&attrs, "attrs", "Comma-separated attribute paths (default: instance_type)")
	fs.Var(&mappings, "map", "HCL mode mapping: i-...=aws_instance.NAME[,i-...=aws_instance.OTHER]")

	if err := fs.Parse(args); err != nil {
		return 2
	}

	logger := log.New(stderr, "", log.LstdFlags)

	if len(attrs) == 0 {
		attrs = []string{"instance_type"}
	}
	if len(instances) == 0 {
		fmt.Fprintln(stderr, "missing --instances")
		return 2
	}
	if *statePath == "" && *tfDir == "" {
		fmt.Fprintln(stderr, "must set either --state or --tfdir")
		return 2
	}
	if *tfDir != "" {
		if len(mappings) == 0 && *resource == "" {
			fmt.Fprintln(stderr, "HCL mode requires --map or --resource")
			return 2
		}
	}

	fmtLower := strings.ToLower(*format)
	if fmtLower != "json" && fmtLower != "text" {
		fmt.Fprintf(stderr, "unknown --format %q\n", *format)
		return 2
	}

	ctx, cancel := context.WithTimeout(context.Background(), *timeout)
	defer cancel()

	opts := []detector.Option{
		detector.WithLogger(logger),
		detector.WithRegion(*region),
		detector.WithConcurrency(*concurrency),
		detector.WithAttributes(attrs),
	}
	if *statePath != "" {
		opts = append(opts, detector.WithTerraformStateFile(*statePath))
	}
	if *tfDir != "" {
		opts = append(opts, detector.WithTerraformHCLDir(*tfDir))
		if *resource != "" {
			opts = append(opts, detector.WithSingleHCLResource(*resource))
		}
		if len(mappings) > 0 {
			opts = append(opts, detector.WithHCLMappings(mappings))
		}
	}

	d, err := detector.New(opts...)
	if err != nil {
		logger.Printf("init: %v", err)
		return 1
	}

	report, err := d.Detect(ctx, instances)
	if err != nil {
		logger.Printf("detect: %v", err)
		return 1
	}

	switch fmtLower {
	case "json":
		enc := json.NewEncoder(stdout)
		enc.SetIndent("", "  ")
		_ = enc.Encode(report)
	case "text":
		for _, r := range report.Results {
			status := "OK"
			if r.DriftDetected {
				status = "DRIFT"
			}
			fmt.Fprintf(stdout, "%s: %s\n", r.InstanceID, status)
			for _, c := range r.Changes {
				fmt.Fprintf(stdout, "  - %s: expected=%v actual=%v\n", c.Attribute, c.Expected, c.Actual)
			}
		}
	default:
		fmt.Fprintf(stderr, "unknown --format %q\n", *format)
		return 2
	}

	return 0
}

package detector

import (
	"context"
	"errors"
	"fmt"
	"log"
	"os"
	"runtime"
	"sync"

	"github.com/reggieanim/drift-detector/internal/awsx"
	"github.com/reggieanim/drift-detector/internal/drift"
	"github.com/reggieanim/drift-detector/internal/tfx"
)

type Detector struct {
	logger      *log.Logger
	region      string
	concurrency int
	attrs       []string

	ec2 awsx.EC2API

	statePath string
	tfDir     string

	singleHCLResource string
	hclMappings       map[string]string
}

type Option func(*Detector) error

func WithLogger(l *log.Logger) Option {
	return func(d *Detector) error {
		if l == nil {
			return errors.New("logger is nil")
		}
		d.logger = l
		return nil
	}
}

func WithRegion(region string) Option {
	return func(d *Detector) error {
		d.region = region
		return nil
	}
}

func WithConcurrency(n int) Option {
	return func(d *Detector) error {
		if n <= 0 {
			return fmt.Errorf("concurrency must be > 0")
		}
		d.concurrency = n
		return nil
	}
}

func WithAttributes(attrs []string) Option {
	return func(d *Detector) error {
		if len(attrs) == 0 {
			return fmt.Errorf("attributes list is empty")
		}
		d.attrs = append([]string(nil), attrs...)
		return nil
	}
}

func WithEC2Client(api awsx.EC2API) Option {
	return func(d *Detector) error {
		if api == nil {
			return errors.New("EC2 client is nil")
		}
		d.ec2 = api
		return nil
	}
}

func WithTerraformStateFile(path string) Option {
	return func(d *Detector) error {
		d.statePath = path
		return nil
	}
}

func WithTerraformHCLDir(dir string) Option {
	return func(d *Detector) error {
		d.tfDir = dir
		return nil
	}
}

func WithSingleHCLResource(resource string) Option {
	return func(d *Detector) error {
		d.singleHCLResource = resource
		return nil
	}
}

func WithHCLMappings(m map[string]string) Option {
	return func(d *Detector) error {
		if m == nil {
			return errors.New("mappings is nil")
		}
		d.hclMappings = map[string]string{}
		for k, v := range m {
			d.hclMappings[k] = v
		}
		return nil
	}
}

func New(opts ...Option) (*Detector, error) {
	d := &Detector{
		logger:      log.New(os.Stderr, "", log.LstdFlags),
		concurrency: runtime.NumCPU(),
		attrs:       []string{"instance_type"},
	}
	for _, opt := range opts {
		if opt == nil {
			continue
		}
		if err := opt(d); err != nil {
			return nil, err
		}
	}

	if d.statePath == "" && d.tfDir == "" {
		return nil, fmt.Errorf("must configure terraform source (state or hcl dir)")
	}
	if d.ec2 == nil {
		client, err := awsx.NewEC2Client(d.region)
		if err != nil {
			return nil, err
		}
		d.ec2 = client
	}
	if d.concurrency <= 0 {
		d.concurrency = 1
	}
	return d, nil
}

type Report struct {
	Attributes []string        `json:"attributes"`
	Results    []InstanceDrift `json:"results"`
}

type InstanceDrift struct {
	InstanceID    string         `json:"instance_id"`
	DriftDetected bool           `json:"drift_detected"`
	Changes       []drift.Change `json:"changes"`
	Error         string         `json:"error,omitempty"`
}

func (d *Detector) Detect(ctx context.Context, instanceIDs []string) (Report, error) {
	expected, err := d.loadExpected(instanceIDs)
	if err != nil {
		return Report{}, err
	}

	jobs := make(chan string)
	results := make(chan InstanceDrift)

	workerCount := d.concurrency
	if workerCount > len(instanceIDs) {
		workerCount = len(instanceIDs)
	}
	if workerCount <= 0 {
		workerCount = 1
	}

	var wg sync.WaitGroup
	for i := 0; i < workerCount; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for id := range jobs {
				exp, ok := expected[id]
				if !ok {
					results <- InstanceDrift{InstanceID: id, Error: "no expected config found"}
					continue
				}
				act, err := awsx.FetchInstanceConfig(ctx, d.ec2, id)
				if err != nil {
					results <- InstanceDrift{InstanceID: id, Error: err.Error()}
					continue
				}

				changes := drift.Compare(exp, act, d.attrs)
				results <- InstanceDrift{InstanceID: id, DriftDetected: len(changes) > 0, Changes: changes}
			}
		}()
	}

	go func() {
		defer close(jobs)
		for _, id := range instanceIDs {
			select {
			case <-ctx.Done():
				return
			case jobs <- id:
			}
		}
	}()

	go func() {
		wg.Wait()
		close(results)
	}()

	out := make([]InstanceDrift, 0, len(instanceIDs))
	for r := range results {
		out = append(out, r)
	}
	return Report{Attributes: append([]string(nil), d.attrs...), Results: out}, nil
}

func (d *Detector) loadExpected(instanceIDs []string) (map[string]map[string]any, error) {
	if d.statePath != "" {
		return tfx.LoadExpectedFromState(d.statePath)
	}

	// HCL mode needs an explicit mapping from instance ID to resource name.
	mappings := d.hclMappings
	if len(mappings) == 0 {
		if d.singleHCLResource == "" {
			return nil, fmt.Errorf("HCL mode requires --map or --resource")
		}
		m := map[string]string{}
		for _, id := range instanceIDs {
			m[id] = d.singleHCLResource
		}
		mappings = m
	}

	byResource, err := tfx.LoadExpectedFromHCLDir(d.tfDir)
	if err != nil {
		return nil, err
	}

	out := map[string]map[string]any{}
	for id, res := range mappings {
		exp, ok := byResource[res]
		if !ok {
			d.logger.Printf("warning: expected config not found for resource %q (instance %s)", res, id)
			continue
		}
		out[id] = exp
	}
	return out, nil
}

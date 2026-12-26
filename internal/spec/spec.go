// Package spec holds the versioned contract between a game and its AI players.
package spec

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"reflect"
	"slices"

	"github.com/google/jsonschema-go/jsonschema"
)

type Example struct {
	Stage  string         `json:"stage"`
	Note   string         `json:"note,omitempty"`
	Input  map[string]any `json:"input"`
	Output any            `json:"output"`
}

// Spec describes what a player reads and may answer. Field meanings live in the
// schemas, so the text players read is the text the server checks against.
type Spec struct {
	Game       string            `json:"game"`
	Version    int               `json:"version"`
	Title      string            `json:"title"`
	Rules      []string          `json:"rules"`
	Visibility map[string]string `json:"visibility"`
	Failure    []string          `json:"failure"`
	// Script tells how to write a player for the simulator.
	Script   []string        `json:"script,omitempty"`
	Input    json.RawMessage `json:"input_schema"`
	Output   json.RawMessage `json:"output_schema"`
	Examples []Example       `json:"examples"`

	input, output *jsonschema.Resolved
}

// Stages every game must show, in play order.
var Stages = []string{"opening", "middle", "ending"}

func Parse(data []byte) (*Spec, error) {
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.DisallowUnknownFields()
	s := &Spec{}
	if err := decoder.Decode(s); err != nil {
		return nil, fmt.Errorf("spec: %w", err)
	}
	return s, s.Prepare()
}

// Prepare compiles the schemas and holds the spec to its own examples.
func (s *Spec) Prepare() error {
	if s.Game == "" || s.Version < 1 || s.Title == "" {
		return errors.New("spec: game, version and title are required")
	}
	if len(s.Rules) == 0 || len(s.Failure) == 0 {
		return errors.New("spec: rules and failure handling are required")
	}
	for _, key := range []string{"public", "own_seat", "hidden"} {
		if s.Visibility[key] == "" {
			return fmt.Errorf("spec: visibility.%s is required", key)
		}
	}
	var err error
	if s.input, err = compile(s.Input); err != nil {
		return fmt.Errorf("spec: input_schema: %w", err)
	}
	if s.output, err = compile(s.Output); err != nil {
		return fmt.Errorf("spec: output_schema: %w", err)
	}
	for _, stage := range Stages {
		if !slices.ContainsFunc(s.Examples, func(e Example) bool { return e.Stage == stage }) {
			return fmt.Errorf("spec: an example for the %s is required", stage)
		}
	}
	for i, example := range s.Examples {
		if err := s.CheckInput(example.Input); err != nil {
			return fmt.Errorf("spec: example %d input: %w", i+1, err)
		}
		if err := s.CheckOutput(example.Output); err != nil {
			return fmt.Errorf("spec: example %d output: %w", i+1, err)
		}
		if !offered(example.Input["legal_actions"], example.Output) {
			return fmt.Errorf("spec: example %d output is not one of its legal_actions", i+1)
		}
	}
	return nil
}

func compile(raw json.RawMessage) (*jsonschema.Resolved, error) {
	if len(raw) == 0 {
		return nil, errors.New("missing")
	}
	// A schema that refers to itself could keep the validator busy forever.
	if bytes.Contains(raw, []byte("Ref\"")) || bytes.Contains(raw, []byte("$ref")) || bytes.Contains(raw, []byte("\\u")) {
		return nil, errors.New("references are not available; write each part out")
	}
	var schema jsonschema.Schema
	if err := json.Unmarshal(raw, &schema); err != nil {
		return nil, err
	}
	if schema.Type != "object" && len(schema.OneOf) == 0 {
		return nil, errors.New("must describe an object")
	}
	return schema.Resolve(nil)
}

func (s *Spec) CheckInput(view map[string]any) error {
	if view["game"] != s.Game {
		return fmt.Errorf("game is %v, not %s", view["game"], s.Game)
	}
	return s.input.Validate(view)
}

func (s *Spec) CheckOutput(action any) error { return s.output.Validate(action) }

// offered reports whether the action is listed, or fits a "choose N from" entry
// or a free one, which leaves the rest to the output schema.
func offered(legal, action any) bool {
	options, _ := legal.([]any)
	chosen, _ := action.(map[string]any)
	return slices.ContainsFunc(options, func(option any) bool {
		o, _ := option.(map[string]any)
		from, choosing := o["from"].([]any)
		if o["free"] == true {
			return o["type"] == chosen["type"]
		}
		if !choosing {
			return reflect.DeepEqual(option, action)
		}
		cards, _ := chosen["cards"].([]any)
		for i, card := range cards {
			if !slices.Contains(from, card) || slices.Contains(cards[:i], card) {
				return false
			}
		}
		return o["type"] == chosen["type"] && o["choose"] == float64(len(cards))
	})
}

// Decoded passes a value through JSON, which is the form players receive.
func Decoded(value any) (map[string]any, error) {
	data, err := json.Marshal(value)
	if err != nil {
		return nil, err
	}
	var result map[string]any
	return result, json.Unmarshal(data, &result)
}

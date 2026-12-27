package modules_test

import (
	"encoding/json"
	"os"
	"slices"
	"testing"

	"github.com/coltoneshaw/homedashboard/internal/moduletest"
)

// outputKeysIn collects the output keys the frontend's manifests name: what
// a ready tile follows, what a widget needs, and what a showWhen output
// suggestion or follow names. docs/catalogue.json is the manifests as data.
func outputKeysIn(node any, found map[string][]string, path string) {
	switch v := node.(type) {
	case map[string]any:
		for k, child := range v {
			switch k {
			case "follows", "follow", "output":
				if s, ok := child.(string); ok && s != "" {
					found[s] = append(found[s], path+"."+k)
				}
			case "needsOutputs":
				if list, ok := child.([]any); ok {
					for _, each := range list {
						if s, ok := each.(string); ok {
							found[s] = append(found[s], path+"."+k)
						}
					}
				}
			}
			outputKeysIn(child, found, path+"."+k)
		}
	case []any:
		for _, child := range v {
			outputKeysIn(child, found, path+"[]")
		}
	}
}

// TestEveryOutputKeyTheFrontendNamesIsRegistered holds the keys the web
// manifests name (ready tiles, needsOutputs, showWhen and follow keys) to
// the outputs the modules register: a key no module offers would save a
// tile that can never show a number.
func TestEveryOutputKeyTheFrontendNamesIsRegistered(t *testing.T) {
	t.Parallel()
	raw, err := os.ReadFile("../../docs/catalogue.json")
	if err != nil {
		t.Fatal(err)
	}
	var catalogue any
	if err := json.Unmarshal(raw, &catalogue); err != nil {
		t.Fatal(err)
	}
	named := map[string][]string{}
	outputKeysIn(catalogue, named, "catalogue")
	if len(named) == 0 {
		t.Fatal("the catalogue names no output key: the reader is looking in the wrong place")
	}
	env := moduletest.New(t)
	outputs := env.Modules.Deps().Src.Outputs
	registered := make([]string, 0, len(outputs))
	for _, o := range outputs {
		registered = append(registered, o.Key)
	}
	for key, where := range named {
		if !slices.Contains(registered, key) {
			t.Errorf("the frontend names the output %q (%v), which no module registers", key, where[0])
		}
	}
}

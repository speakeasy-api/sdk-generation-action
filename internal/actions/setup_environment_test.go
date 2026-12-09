package actions

import (
	"testing"

	"github.com/speakeasy-api/sdk-gen-config/workflow"
)

func TestSelectsRust(t *testing.T) {
	mixed := &workflow.Workflow{Targets: map[string]workflow.Target{
		"client": {Target: "rust"},
		"rust":   {Target: "python"},
	}}
	python := &workflow.Workflow{Targets: map[string]workflow.Target{"rust": {Target: "python"}}}
	for _, tt := range []struct {
		name    string
		wf      *workflow.Workflow
		targets []string
		want    bool
	}{
		{"source only", &workflow.Workflow{}, []string{"all"}, false},
		{"all non-Rust targets", python, []string{"all"}, false},
		{"all targets including Rust", mixed, []string{"all"}, true},
		{"Rust target by ID", mixed, []string{"client"}, true},
		{"only Python in a mixed workflow", mixed, []string{"rust"}, false},
		{"multiple selected targets", mixed, []string{"rust", " client"}, true},
		{"no selected tests", mixed, nil, false},
	} {
		t.Run(tt.name, func(t *testing.T) {
			if got := selectsRust(tt.wf, tt.targets); got != tt.want {
				t.Errorf("selectsRust() = %v, want %v", got, tt.want)
			}
		})
	}
}

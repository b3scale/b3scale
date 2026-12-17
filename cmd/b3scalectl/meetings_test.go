package main

import (
	"context"
	"strings"
	"testing"
)

func TestCreateMeetingRequiresExactlyOneTarget(t *testing.T) {
	tests := []struct {
		name string
		args []string
	}{
		{name: "missing target"},
		{
			name: "both targets",
			args: []string{
				"--frontend", "example-frontend",
				"--backend", "https://bbb.example.org/bigbluebutton/api/",
			},
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			args := append([]string{"b3scalectl", "cm"}, test.args...)
			err := NewCli().Run(context.Background(), args)
			if err == nil || !strings.Contains(err.Error(), "specify exactly one") {
				t.Fatalf("expected target selection error, got %v", err)
			}
		})
	}
}

func TestCreateMeetingSubcommandsRequireTarget(t *testing.T) {
	for _, target := range []string{"frontend", "backend"} {
		t.Run(target, func(t *testing.T) {
			err := NewCli().Run(context.Background(), []string{
				"b3scalectl", "cm", target,
			})
			if err == nil || !strings.Contains(err.Error(), "usage: cm "+target) {
				t.Fatalf("expected target usage error, got %v", err)
			}
		})
	}
}

func TestCreateMeetingTargetFormsRemainAvailable(t *testing.T) {
	tests := [][]string{
		{"b3scalectl", "cm", "frontend", "--help"},
		{"b3scalectl", "cm", "backend", "--help"},
		{"b3scalectl", "cm", "--frontend", "example-frontend", "--help"},
		{"b3scalectl", "cm", "--backend", "https://bbb.example.org/bigbluebutton/api/", "--help"},
	}
	for _, args := range tests {
		t.Run(strings.Join(args[1:], "_"), func(t *testing.T) {
			if err := NewCli().Run(context.Background(), args); err != nil {
				t.Fatalf("meeting target form failed: %v", err)
			}
		})
	}
}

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
package domain_test

import (
	"slices"
	"testing"

	"github.com/larsartmann/complaints-mcp/internal/domain"
)

func TestLabels(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name   string
		values []domain.Severity
		want   []string
	}{
		{name: "no values", values: []domain.Severity{}, want: []string{}},
		{
			name:   "wire labels in order",
			values: []domain.Severity{domain.SeverityHigh, domain.SeverityLow},
			want:   []string{"high", "low"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			if got := domain.Labels(tt.values); !slices.Equal(got, tt.want) {
				t.Errorf("Labels() = %q, want %q", got, tt.want)
			}
		})
	}
}

package domain

import "strings"

// Labels lists the wire labels of values in their order.
func Labels[T ~string](values []T) []string {
	labels := make([]string, 0, len(values))
	for _, value := range values {
		labels = append(labels, string(value))
	}

	return labels
}

// oneOfRule describes the accepted labels of a closed set of values.
func oneOfRule[T ~string](values []T) string {
	return "must be one of: " + strings.Join(Labels(values), ", ")
}

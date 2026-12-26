package alerts

import (
	"slices"
	"testing"
)

func TestMissing(t *testing.T) {
	if got := missing([]Flag{{"A-1001", ""}, {"A-2001", ""}}, []string{"A-1001"}); !slices.Equal(got, []string{"A-2001"}) {
		t.Fatal(got)
	}
}

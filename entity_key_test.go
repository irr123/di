package di_test

import (
	"testing"

	"github.com/irr123/di"
	first "github.com/irr123/di/internal/testtypes/first"
	second "github.com/irr123/di/internal/testtypes/second"
)

func TestSameTypeNameInDifferentPackages(t *testing.T) {
	c := di.New()
	di.Set(c, di.OptSetup(func() (first.Value, error) {
		return first.Value(di.Get[second.Value](c)) + 1, nil
	}))
	di.Set(c, di.OptSetup(func() (second.Value, error) { return 2, nil }))

	if got := di.Get[first.Value](c); got != 3 {
		t.Errorf("first.Value = %v; want 3", got)
	}
	if got := di.Get[second.Value](c); got != 2 {
		t.Errorf("second.Value = %v; want 2", got)
	}
}

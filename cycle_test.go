package di_test

import (
	"errors"
	"strings"
	"testing"

	"github.com/irr123/di"
)

func TestDependencyCycle(t *testing.T) {
	type a struct{}
	type b struct{}
	c := di.New()
	di.Set(c, di.OptSetup(func() (a, error) {
		di.Get[b](c)
		return a{}, nil
	}))
	di.Set(c, di.OptSetup(func() (b, error) {
		di.Get[a](c)
		return b{}, nil
	}))

	defer func() {
		p := recover()
		err, ok := p.(error)
		if !ok || !strings.HasPrefix(err.Error(), "cyclic dependency: ") {
			t.Errorf("Get[a] panic = %v; want a cyclic dependency error", p)
		}
	}()
	di.Get[a](c)
}

func TestSetupCanRetryAfterError(t *testing.T) {
	c := di.New()
	setupErr := errors.New("setup failed")
	attempts := 0
	di.Set(c, di.OptSetup(func() (int, error) {
		attempts++
		if attempts == 1 {
			return 0, setupErr
		}
		return 42, nil
	}))

	func() {
		defer func() {
			p := recover()
			err, ok := p.(error)
			if !ok || !errors.Is(err, setupErr) {
				t.Fatalf("first Get[int] panic = %v; want %v", p, setupErr)
			}
		}()
		di.Get[int](c)
	}()
	if got := di.Get[int](c); got != 42 {
		t.Errorf("second Get[int] = %d; want 42", got)
	}
}

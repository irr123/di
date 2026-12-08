package di_test

import (
	"errors"
	"testing"

	"github.com/irr123/di"
)

func TestMiddlewareErrorCleansUpInput(t *testing.T) {
	c := di.New()
	middlewareErr := errors.New("middleware error")
	cleanupErr := errors.New("cleanup error")
	var cleaned []string

	di.Set(c,
		di.OptSetup(func() (string, error) { return "initial", nil }),
		di.OptMiddleware(func(value string) (string, error) { return value + "-first", nil }),
		di.OptMiddleware(func(string) (string, error) { return "", middlewareErr }),
		di.OptMiddleware(func(string) (string, error) {
			t.Fatal("middleware after an error must not run")
			return "", nil
		}),
		di.OptCleanup(func(value string) error {
			cleaned = append(cleaned, value)
			return cleanupErr
		}),
	)

	func() {
		defer func() {
			got := recover()
			err, ok := got.(error)
			if !ok || !errors.Is(err, middlewareErr) || !errors.Is(err, cleanupErr) {
				t.Fatalf("panic = %v; want middleware and cleanup errors", got)
			}
		}()
		di.Get[string](c)
	}()

	if len(cleaned) != 1 || cleaned[0] != "initial-first" {
		t.Fatalf("cleaned = %v; want [initial-first]", cleaned)
	}
	if err := c.Cleanup(); err != nil {
		t.Fatalf("Cleanup() = %v; want nil", err)
	}
	if len(cleaned) != 1 {
		t.Fatalf("cleanup called %d times; want once", len(cleaned))
	}
}

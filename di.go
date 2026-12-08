package di

import (
	"errors"
	"fmt"
	"reflect"
)

type (
	Container struct {
		entities map[entityKey]entity
		inflight map[entityKey]struct{}
		cleanup  []cleanup
	}
	entityKey struct {
		name string
		typ  reflect.Type
	}
	entity interface {
		setup() (cleanup, error)
	}
	cleanup func() error
)

func New() *Container {
	return &Container{
		entities: make(map[entityKey]entity),
		inflight: make(map[entityKey]struct{}),
		cleanup:  make([]cleanup, 0),
	}
}

// Cleanup will deinitialize entities in opposite order as it was setuped.
func (c *Container) Cleanup() error {
	errs := make([]error, 0, len(c.cleanup))
	for i := len(c.cleanup) - 1; i >= 0; i-- {
		errs = append(errs, c.cleanup[i]())
	}

	return errors.Join(errs...)
}

type entityImpl[T any] struct {
	setupFn   func() (T, error)
	cleanupFn func(T) error

	noReuse bool
	val     T
}

func (e *entityImpl[T]) setup() (cleanup, error) {
	if e.setupFn == nil {
		return nil, nil
	}

	val, err := e.setupFn()
	if err != nil {
		return nil, err
	}

	e.val = val

	if !e.noReuse {
		e.setupFn = nil
	}

	if cleanupFn := e.cleanupFn; cleanupFn != nil {
		return func() error { return cleanupFn(val) }, nil
	}

	return nil, nil
}

func empty[T any]() (t T) { return }

func keyFor[T any](name string) entityKey {
	return entityKey{name: name, typ: reflect.TypeFor[T]()}
}

func (k entityKey) String() string {
	return fmt.Sprintf("%s<%s>", k.name, k.typ)
}

// Set entity into container
func Set[T any](c *Container, opts ...func(*entityImpl[T])) {
	SetNamed(c, "", opts...)
}

// SetNamed entity to manually resolve collisions
func SetNamed[T any](c *Container, name string, opts ...func(*entityImpl[T])) {
	key := keyFor[T](name)
	entity, ok := c.entities[key].(*entityImpl[T])
	if !ok {
		entity = new(entityImpl[T])
	}

	for _, opt := range opts {
		opt(entity)
	}

	c.entities[key] = entity
}

// Get entity from container
func Get[T any](c *Container) T {
	return GetNamed[T](c, "")
}

// GetNamed enntity to manually resolve collisions
func GetNamed[T any](c *Container, name string) T {
	key := keyFor[T](name)
	entity, ok := c.entities[key]
	if !ok {
		panic(fmt.Errorf("dependency not found: %s", key))
	}

	if _, ok := c.inflight[key]; ok {
		panic(fmt.Errorf("cyclic dependency: %s", key))
	}
	c.inflight[key] = struct{}{}
	defer delete(c.inflight, key)

	cleanup, err := entity.setup()
	if err != nil {
		panic(fmt.Errorf("setup dependency %s: %w", key, err))
	}

	if cleanup != nil {
		c.cleanup = append(c.cleanup, cleanup)
	}

	return entity.(*entityImpl[T]).val
}

// OptSetup entity "constructor"
func OptSetup[T any](f func() (T, error)) func(*entityImpl[T]) {
	return func(s *entityImpl[T]) { s.setupFn = f }
}

// OptNoReuse will recreate entity on each call
func OptNoReuse[T any]() func(*entityImpl[T]) {
	return func(s *entityImpl[T]) { s.noReuse = true }
}

// OptMiddleware allows to provide additional configuration
// while entity already preserved in container
func OptMiddleware[T any](f func(T) (T, error)) func(*entityImpl[T]) {
	return func(s *entityImpl[T]) {
		setupFn := s.setupFn
		s.setupFn = func() (T, error) {
			val, err := setupFn()
			if err != nil {
				return empty[T](), err
			}

			result, err := f(val)
			if err != nil {
				if s.cleanupFn != nil {
					err = errors.Join(err, s.cleanupFn(val))
				}
				return empty[T](), err
			}

			return result, nil
		}
	}
}

// OptCleanup entity "destructor"
func OptCleanup[T any](f func(T) error) func(*entityImpl[T]) {
	return func(s *entityImpl[T]) { s.cleanupFn = f }
}

package benchmarks

import "testing"

type GetPutEngine interface {
	Get(key string) (string, error)
	Put(key, value string) error
}

type GetPutDeleteEngine interface {
	GetPutEngine
	Delete(key string) (bool, error)
}

type ClearEngine func()

func BenchEngine(
	b *testing.B,
	e GetPutEngine,
	clearEngine ClearEngine,
) {
	e.Put("3", "Three")
}

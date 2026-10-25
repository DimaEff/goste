package types

type (
	Get         func(key string) (string, error)
	Put         func(key, value string) error
	Delete      func(key string) (bool, error)
	ClearDB     func() error
	InitIndexes func()
	SetDataDestination func(path string) error
)

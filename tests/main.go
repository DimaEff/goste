package tests

import (
	"fmt"
	"testing"
)

type GetPutEngine interface {
	Get(key string) (string, error)
	Put(key, value string) error
}

type GetPutDeleteEngine interface {
	GetPutEngine
	Delete(key string) (bool, error)
}

type ClearEngine func()

func StartGetPutEngineTest(
	t *testing.T,
	e GetPutEngine,
	clearEngine ClearEngine,
) {
	fmt.Println("Start testing")

	err := e.Put("1", "One")
	if err != nil {
		t.Error(err)
	}
	err = e.Put("2", "Two")
	if err != nil {
		t.Error(err)
	}

	v1, err := e.Get("1")
	if err != nil {
		t.Error(err)
	}
	if v1 != "One" {
		t.Errorf("key '1' must have a value 'One', but have value %v", v1)
	}
	v2, err := e.Get("2")
	if err != nil {
		t.Error(err)
	}
	if v2 != "Two" {
		t.Errorf("key '2' must have a value 'One', but have value %v", v2)
	}
}

package main

import (
	"testing"

	"github.com/DimaEff/goste/benchmarks"
	"github.com/DimaEff/goste/tests"
)

func TestEngineV0(t *testing.T) {
	engine, err := OpenV0StorageEngine(Options{
		dataLogFilePath: dataFilePath,
	})
	if err != nil {
		panic(err)
	}
	tests.StartGetPutEngineTest(t, engine, func(){})
}

func BenchmarkEngineV0(b *testing.B) {
	engine, err := OpenV0StorageEngine(Options{
		dataLogFilePath: dataFilePath,
	})
	if err != nil {
		panic(err)
	}
	benchmarks.BenchEngine(b, engine, func(){})
}

package main

import (
	"testing"

	// "github.com/DimaEff/goste/benchmarks"
	"github.com/DimaEff/goste/tests"
)

func TestEngineV0(t *testing.T) {
	engine, err := OpenV0StorageEngine(Options{
		dataLogFilePath: dataFilePath,
	})
	if err != nil {
		panic(err)
	}
	tests.StartGetPutEngineTest(t, engine, func() {})
}

func BenchmarkEngineV0(b *testing.B) {
	engine, err := OpenV0StorageEngine(Options{
		dataLogFilePath: dataFilePath,
	})
	if err != nil {
		panic(err)
	}
	// benchmarks.FillDB()
	// benchmarks.BenchPut(b, engine.Put, func(){})
	// benchmarks.BenchGet(b, engine.Get, func(){})
	// benchmarks.BenchIndexCreating(b, func(){}, func(){})
}

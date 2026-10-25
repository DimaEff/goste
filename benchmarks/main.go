package benchmarks

import (
	"context"
	"fmt"
	"testing"

	"github.com/DimaEff/goste/benchmarks/dbfiller"
	"github.com/DimaEff/goste/benchmarks/types"
)

// Изначальное состояние, уже собранные файлы для каждого движка, которые заполняем или копируем(если уже есть заполненные эталонные) для бенчмарков(если хотим тестировать изменения, чтение можно и из оригиналов)
// Количество ключей — 0 | 1K | 100K | 1M | 10M
// Перезаписи ключей – добавить потом
// Распределение размеров значений — small(100B) | medium(1KB) | large(100KB)
// Рандомные/нерандомные значения
// Чистый файл
// ???. Паралельные

type initState[T any] struct {
	Name string
	State T
}

var (
	keysCounts = [5]initState[uint]{{ "0", 0 }, {"1k", 1_000}, {"100k",100_000}, {"1M", 1_000_000}, {"10M", 10_000_000}}
	valuesLens = [3]initState[dbfiller.ValueLenInBytes]{{"S", dbfiller.SmallValueLen}, {"M", dbfiller.MediumValueLen}, {"L",dbfiller.LargeValueLen}}
	randVariants = [2]initState[dbfiller.ValuesGenerationMode]{{"NR", dbfiller.NonRandom}, {"R", dbfiller.Random}}
)

func getInitStates(putFn types.Put) []initState[dbfiller.FillOptions] {
	initStates := make([]initState[dbfiller.FillOptions], 0, len(keysCounts) * len(valuesLens) * len(randVariants))

	for _, kk := range keysCounts {
		for _, vl := range valuesLens {
		for _, rv := range randVariants {
			initStates = append(
				initStates,
				initState[dbfiller.FillOptions]{
					Name: fmt.Sprintf("%s %s %s", kk.Name, vl.Name, rv.Name),
					State: dbfiller.FillOptions{
						PutFn: putFn,
						KeysCount: kk.State,
						ValueLenInBytes: vl.State,
						ValuesGenerationMode: rv.State,
					},
				},
			)
		}
		}
	}

	return initStates
}

// 1. Длинные ключи, короткие значение
// 2. Длинные ключи, длинные значения
// 3. Короткие ключи, короткие значения
// 4. Короткие ключи, длинные значения
func BenchPut(
	b *testing.B,
	putFn types.Put,
	clearDBFn types.ClearDB,
) {
	ctx := context.Background()

	initStates := getInitStates(putFn)
	cases := []struct{}{} // здесь уже случаи конкретного бенчмарка


	for _, initState = range initStates {
		for _, c := range cases {
			// сама логика тестов
		}
	}
}

// 1. Последовательный доступ
// 2. Рандомный доступ
// 3. zipfian?
func BenchGet(
	b *testing.B,
	getFn types.Get,
) {
}

func BenchDelete(
	b *testing.B,
	deleteFn types.Delete,
) {
}

func BenchIndexCreating(
	b *testing.B,
	createIndexFn types.InitIndexes,
) {
}

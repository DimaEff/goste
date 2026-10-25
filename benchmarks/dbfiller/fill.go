package dbfiller

import (
	"context"
	"errors"
	"fmt"
	"math/rand/v2"
	"os"

	"github.com/DimaEff/goste/benchmarks/types"
)

type ValueLenInBytes int

const (
	SmallValueLen  ValueLenInBytes = ValueLenInBytes(100)        // 100B
	MediumValueLen ValueLenInBytes = ValueLenInBytes(1024)       // 1KB
	LargeValueLen  ValueLenInBytes = ValueLenInBytes(1024 * 100) // 100KB
)

type ValuesGenerationMode int

const (
	NonRandom ValuesGenerationMode = iota + 1
	Random
)

type FillOptions struct {
	KeysCount            uint
	// KeysDuplicatesCount
	ValueLenInBytes      ValueLenInBytes
	ValuesGenerationMode ValuesGenerationMode
}

type DBFiller struct {
	putFn                types.Put
	setDataDestination   types.SetDataDestination
	testID string
	storagePath string
}

// Позволяет эффективно заполнять базу даннных ключами с учетом различных параметров. Кэширует различные состояния бд для эффективного заполнения.
func NewDBFiller(putFn types.Put, setDataDestination types.SetDataDestination) *DBFiller {
	filler := DBFiller {
		putFn: putFn,
		setDataDestination: setDataDestination,
		testID: getRandString(),
		storagePath: "./",
	}

	return &filler
}

func (f *DBFiller)Fill(ctx context.Context, options FillOptions) error {
	err := validateFillDBOptions(options)
	if err != nil {
		return err
	}

	originOptionsDataDestinationPath := fmt.Sprintf(
		"%s/%s%s",
		f.storagePath,
		f.testID,
		getOptionsName(options),
	)
	copyOptionsDataDestinationPath := fmt.Sprint(originOptionsDataDestinationPath, getRandString())

	if options.KeysCount == 0 {
		err = f.setDataDestination(copyOptionsDataDestinationPath)
		if err != nil {
			return err
		}

		return nil
	}

	isDirExists, err := checkIsDirectoryExists(originOptionsDataDestinationPath)

	if !isDirExists {
		err = f.setDataDestination(originOptionsDataDestinationPath)
		if err != nil {
			return err
		}

		err = putKeysToDB(
			ctx,
			f.putFn,
			options.KeysCount,
			options.ValueLenInBytes,
			options.ValuesGenerationMode,
		)
		if err != nil {
			return err
		}
	}

	err := copyData(originOptionsDataDestinationPath, copyOptionsDataDestinationPath)
	if err != nil {
		return err
	}

	err = f.setDataDestination(copyOptionsDataDestinationPath)
	if err != nil {
		return err
	}

	return nil
}

func validateFillDBOptions(o FillOptions) error {
	var errs []error

	if o.ValuesGenerationMode == 0 {
		errs = append(errs, errors.New("ValuesGenerationMode must be set (NonRandom or Random)"))
	}
	if o.ValuesGenerationMode != NonRandom && o.ValuesGenerationMode != Random {
		errs = append(errs, fmt.Errorf("bad ValuesGenerationMode: %d", o.ValuesGenerationMode))
	}

	return errors.Join(errs...)
}

func getOptionsName(o FillOptions) string {
	return fmt.Sprintf("%v_%v_%v", o.KeysCount, o.ValueLenInBytes, o.ValuesGenerationMode)
}

func putKeysToDB(
	ctx context.Context,
	putFn types.Put,
	keysCount uint,
	valueLenInBytes ValueLenInBytes,
	valuesGenerationMode ValuesGenerationMode,
) error {
	if keysCount == 0 {
		return nil
	}

	kg := keyGenerator{}
	nonRandomValue := generateValue(valueLenInBytes)

	for curr := range keysCount {
		select {
		case <-ctx.Done():
			fmt.Printf("cancel ctx with timeout, filled %v values\n", curr)
			return ctx.Err()
		default:
			if (curr+1)%10_000 == 0 {
				fmt.Printf("%v/%v\n", curr+1, keysCount)
			}

			key := kg.Next()
			value := nonRandomValue
			if valuesGenerationMode == Random {
				value = generateValue(valueLenInBytes)
			}
			err := putFn(key, value)
			if err != nil {
				return err
			}
		}
	}

	return nil
}

type keyGenerator struct {
	currKey uint64
}

func (k *keyGenerator) Next() string {
	k.currKey++
	return fmt.Sprint(k.currKey)
}

const (
	charset    = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789"
	charsetLen = len(charset)
)

func generateValue(valueLenInBytes ValueLenInBytes) string {
	b := make([]byte, valueLenInBytes)
	for i := range valueLenInBytes {
		b[i] = charset[rand.N(charsetLen)]
	}
	return string(b)
}

func getRandString() string {
	return fmt.Sprint(rand.Int64())
}

func checkIsDirectoryExists(path string) (bool, error) {
	_, err := os.Stat(path)

	if err == nil {
		return true, nil
	}

	if os.IsNotExist(err) {
		return false, nil
	}


	return false, err
}

package main

import (
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"os"
)

const dataFilePath = "./data.log"

const (
	lenLenInBytes       = 4
	keyValueLensInBytes = lenLenInBytes * 2
)

// TODO: научиться создавать константы-ошибки
// const (
// 	KeyIndexNotFoundError = errors.New("not found position by key in index")
// )

func main() {
	engine, err := OpenV0StorageEngine(Options{
		dataLogFilePath: dataFilePath,
	})
	if err != nil {
		panic(err)
	}

	// ctx, cancel := context.WithTimeout(context.Background(), time.Second * 30)
	// defer cancel()

	// engine.Put("1", "One")
	// engine.Put("2", "Two")
	// engine.Put("3", "Three")

	// v1, err := engine.Get("1")
	// if err != nil {
	// 	panic(err)
	// }
	// fmt.Println(v1)
	// v2, err := engine.Get("2")
	// if err != nil {
	// 	panic(err)
	// }
	// fmt.Println(v2)
	// v3, err := engine.Get("3")
	// if err != nil {
	// 	panic(err)
	// }
	// fmt.Println(v3)

	// engine.Put("2", "TwoV2")
	// v4, err := engine.Get("2")
	// if err != nil {
	// 	panic(err)
	// }
	// fmt.Println(v4)
}

type V0StorageEngine struct {
	dataLogFile *os.File
	indexes     map[string]int64
}

type Options struct {
	dataLogFilePath string
}

func OpenV0StorageEngine(options Options) (*V0StorageEngine, error) {
	if options.dataLogFilePath == "" {
		return nil, errors.New("dataLogFilePath must be provided")
	}

	dataLogFile, err := openDataLogFile(options.dataLogFilePath)
	if err != nil {
		return nil, err
	}

	indexes, err := initIndexesFromDataFile(dataLogFile)
	if err != nil {
		return nil, err
	}

	storage := V0StorageEngine{
		dataLogFile: dataLogFile,
		indexes:     indexes,
	}

	return &storage, nil
}

func (e *V0StorageEngine) Put(key, value string) error {
	// FIX: может произойти такое, что я запишу ключ-значение в файл, а потом не смогу обновить индекс
	dataLogFileStat, err := e.dataLogFile.Stat()
	if err != nil {
		return err
	}
	recordStartPosition := dataLogFileStat.Size()

	err = e.writeValueByKey(key, value)
	if err != nil {
		return err
	}

	err = e.updateIndex(key, recordStartPosition)
	if err != nil {
		return err
	}

	return nil
}

func (e *V0StorageEngine) Get(key string) (string, error) {
	recordStartPosition, ok := e.indexes[key]
	if !ok {
		return "", errors.New("not found position by key in index")
	}

	keyValueLensBuffer := make([]byte, keyValueLensInBytes)
	_, err := e.dataLogFile.ReadAt(keyValueLensBuffer, recordStartPosition)
	// TODO: подумать, как обрабатывать EOF
	if err != nil {
		return "", err
	}
	keyLen, valueLen, err := parseKeyValueLens(keyValueLensBuffer)
	if err != nil {
		return "", err
	}

	keyValueBuffer := make([]byte, keyLen+valueLen)
	_, err = e.dataLogFile.ReadAt(keyValueBuffer, recordStartPosition+keyValueLensInBytes)
	if err != nil {
		return "", err
	}

	return string(keyValueBuffer[keyLen:]), nil
}

func (e *V0StorageEngine) updateIndex(key string, position int64) error {
	if e.indexes == nil {
		return errors.New("indexes were not initialized")
	}

	e.indexes[key] = position

	return nil
}

// openDataLogFile opens a data log file(and creates if not exists) with read-write, append flags. WARN openDataLogFile doesnt close the file automatically
func openDataLogFile(path string) (*os.File, error) {
	file, err := os.OpenFile(path, os.O_RDWR|os.O_CREATE|os.O_APPEND, 0o666)
	if err != nil {
		return nil, err
	}

	return file, nil
}

func (e *V0StorageEngine) writeValueByKey(key, value string) error {
	keyLen := len(key)
	valueLen := len(value)

	fullRecordLength := keyValueLensInBytes + keyLen + valueLen
	recordBytes := make([]byte, 0, fullRecordLength)
	recordBytes = binary.NativeEndian.AppendUint32(recordBytes, uint32(keyLen))
	recordBytes = binary.NativeEndian.AppendUint32(recordBytes, uint32(valueLen))
	recordBytes = append(recordBytes, []byte(key)...)
	recordBytes = append(recordBytes, []byte(value)...)

	_, err := e.dataLogFile.Write(recordBytes)
	if err != nil {
		return err
	}

	return nil
}

func initIndexesFromDataFile(dataFile *os.File) (map[string]int64, error) {
	dataFile.Seek(0, io.SeekStart)
	content, err := io.ReadAll(dataFile)
	if err != nil {
		return nil, err
	}

	indexes := make(map[string]int64)

	offset := 0
	for offset != len(content) {
		lenStart := offset
		lensEnd := offset + keyValueLensInBytes
		keyLen, valueLen, err := parseKeyValueLens(
			content[lenStart:lensEnd],
		)
		if err != nil {
			return nil, err
		}

		keyValuesEnd := lensEnd + int(keyLen) + int(valueLen)
		key, _, err := parseKeyValue(content[lensEnd:keyValuesEnd], keyLen, valueLen)
		if err != nil {
			return nil, err
		}

		indexes[string(key)] = int64(offset)
		offset = keyValuesEnd
	}

	return indexes, nil
}

func parseKeyValueLens(keyValueLensBuffer []byte) (uint32, uint32, error) {
	if len(keyValueLensBuffer) != keyValueLensInBytes {
		return 0, 0, fmt.Errorf("wrong keyValueLensContent len in bytes, current: %v, must be %v", len(keyValueLensBuffer), keyValueLensInBytes)
	}

	keyLenBytes := keyValueLensBuffer[:lenLenInBytes]
	valuesLenBytes := keyValueLensBuffer[lenLenInBytes:]

	return binary.NativeEndian.Uint32(keyLenBytes),
		binary.NativeEndian.Uint32(valuesLenBytes),
		nil
}

func parseKeyValue(keyValueBuffer []byte, keyLen, valueLen uint32) (string, string, error) {
	commonKeyValueLen := int(keyLen) + int(valueLen)
	if len(keyValueBuffer) != commonKeyValueLen {
		return "", "", fmt.Errorf("wrong keyValueContent len in bytes, current: %v, must be %v", len(keyValueBuffer), commonKeyValueLen)
	}

	keyInBytes := keyValueBuffer[:keyLen]
	valueInBytes := keyValueBuffer[keyLen:]

	return string(keyInBytes), string(valueInBytes), nil
}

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
	lenLenInBytes = 4
	keyValueLensInBytes = lenLenInBytes * 2
)

func main() {
	dataFile, err := openDataLogFile(dataFilePath)
	if err != nil {
		panic(err)
	}
	defer func() {
		err := dataFile.Close()
		if err != nil {
			panic(err)
		}
	}()
}

type V0StorageEngine struct {
	dataLogFile *os.File
	indexes map[string]int64
}

type NewV0StorageEngineOptions struct {
	dataLogFilePath string
}

func NewV0StorageEngine(options NewV0StorageEngineOptions) (*V0StorageEngine, error) {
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
		indexes: indexes,
	}

	return &storage, nil
}

func (e *V0StorageEngine)Put(key, value string) error {
	err := e.writeValueByKey(key, value)
	if err != nil {
		return err
	}

	// FIX: может произойти такое, что я запишу ключ-значение в файл, а потом не смогу обновить индекс
	dataLogFileStat, err := e.dataLogFile.Stat()
	if err != nil {
		return err
	}

	err = e.updateIndex(key, dataLogFileStat.Size())
	if err != nil {
		return err
	}

	return nil
}

func (e *V0StorageEngine)Get(key string) (string, error) {
	return "", errors.New("not implemented")
}

func (e *V0StorageEngine)updateIndex(key string, position int64) error {
	if e.indexes == nil {
		return errors.New("indexes were not initialized")
	}

	e.indexes[key] = position

	return nil
}

// openDataLogFile opens a data log file(and creates if not exists) with read-write, append flags. WARN openDataLogFile doesnt close the file automatically
func openDataLogFile(path string) (*os.File, error) {
	file, err := os.OpenFile(path, os.O_RDWR | os.O_CREATE | os.O_APPEND, 0666)
	if err != nil {
		return nil, err
	}

	return file, nil
}

func (e *V0StorageEngine)writeValueByKey(key, value string) (error) {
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
		lensEnd := offset+keyValueLensInBytes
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

func parseKeyValueLens(keyValueLensContent []byte) (uint32, uint32, error) {
	if (len(keyValueLensContent) != keyValueLensInBytes) {
		return 0, 0, fmt.Errorf("wrong keyValueLensContent len in bytes, current: %v, must be %v", len(keyValueLensContent), keyValueLensInBytes)
	}

	keyLenBytes := keyValueLensContent[:lenLenInBytes]
	valuesLenBytes := keyValueLensContent[lenLenInBytes:]

	return binary.NativeEndian.Uint32(keyLenBytes),
		binary.NativeEndian.Uint32(valuesLenBytes),
		nil
}

func parseKeyValue(keyValueContent []byte, keyLen, valueLen uint32) (string, string, error) {
	commonKeyValueLen := int(keyLen) + int(valueLen)
	if (len(keyValueContent) != commonKeyValueLen) {
		return "", "", fmt.Errorf("wrong keyValueContent len in bytes, current: %v, must be %v", len(keyValueContent), commonKeyValueLen)
	}

	keyInBytes := keyValueContent[:keyLen]
	valueInBytes := keyValueContent[keyLen:]

	return string(keyInBytes), string(valueInBytes), nil
}

package main

import (
	"encoding/binary"
	"fmt"
	"io"
	"os"
)

const dataFilePath = "./data.log"
const uint32Len = 4
const keyValueLensInBytes = 8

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

	// stringBytes := []byte("Мир,")
	// dataFile.Write(stringBytes)

	n1, _ := writeValueByKey(dataFile, 0, "1", "v1Me: Hello, World!")
	n2, _ := writeValueByKey(dataFile, int64(n1), "2", "v1World: Hello! Have a good day!")
	n3, _ := writeValueByKey(dataFile, int64(n1+n2), "3", "v1Me: Thx!")
	writeValueByKey(dataFile, int64(n1+n2+n3), "2", "v2World: Hello! Have a good day!")

	indexes := initIndexesFromDataFile(dataFile)
	fmt.Println(indexes)
}

// openDataLogFile opens a data log file(and creates if not exists) with read-write, append flags. WARN openDataLogFile doesnt close the file automatically
func openDataLogFile(path string) (*os.File, error) {
	file, err := os.OpenFile(path, os.O_RDWR | os.O_CREATE, 0666)
	if err != nil {
		return nil, err
	}

	return file, nil
}

func writeValueByKey(dataFile *os.File, position int64, key, value string) (int, error) {
	keyLen := len(key)
	valueLen := len(value)

	recordBytes := make([]byte, 0, 4*2 + keyLen + valueLen)
	recordBytes = binary.NativeEndian.AppendUint32(recordBytes, uint32(keyLen))
	recordBytes = binary.NativeEndian.AppendUint32(recordBytes, uint32(valueLen))
	recordBytes = append(recordBytes, []byte(key)...)
	recordBytes = append(recordBytes, []byte(value)...)

	n, err := dataFile.WriteAt(recordBytes, position)
	if err != nil {
		return 0, err
	}

	return n, nil
}

func initIndexesFromDataFile(dataFile *os.File) map[string]int {
	dataFile.Seek(0, io.SeekStart)
	content, _ := io.ReadAll(dataFile)

	indexes := make(map[string]int)

	offset := 0
	for offset != len(content) {
		lenStart := offset
		lensEnd := offset+keyValueLensInBytes
		keyLen, valueLen, _ := parseKeyValueLens(
			content[lenStart:lensEnd],
		)

		keyValuesEnd := lensEnd + int(keyLen) + int(valueLen)
		key, value, _ := parseKeyValue(content[lensEnd:keyValuesEnd], keyLen, valueLen)
		fmt.Println(key, value)

		indexes[string(key)] = offset
		offset = keyValuesEnd
	}

	return indexes
}

func parseKeyValueLens(keyValueLensContent []byte) (uint32, uint32, error) {
	if (len(keyValueLensContent) != keyValueLensInBytes) {
		return 0, 0, fmt.Errorf("wrong keyValueLensContent len in bytes, current: %v, must be %v", len(keyValueLensContent), keyValueLensInBytes)
	}

	keyLenBytes := keyValueLensContent[:4]
	valuesLenBytes := keyValueLensContent[4:]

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

package main

import (
	"encoding/binary"
	"fmt"
	"io"
	"os"
)

const dataFilePath = "./data.log"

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

	writeValueByKey(dataFile, "10", "World!")
	dataFile.Seek(0, io.SeekStart)
	content, _ := io.ReadAll(dataFile)

	keyLen := binary.NativeEndian.Uint32(content[:4])
	valueLen := binary.NativeEndian.Uint32(content[4:8])

	keyEnd := 8+keyLen
	key := content[8:keyEnd]
	value := content[keyEnd:keyEnd+valueLen]
	fmt.Println(string (key), string(value))
}

// openDataLogFile opens a data log file(and creates if not exists) with read-write, append flags. WARN openDataLogFile doesnt close the file automatically
func openDataLogFile(path string) (*os.File, error) {
	file, err := os.OpenFile(path, os.O_RDWR | os.O_CREATE, 0666)
	if err != nil {
		return nil, err
	}

	return file, nil
}

func writeValueByKey(dataFile *os.File, key, value string) (int, error) {
	keyLen := len(key)
	valueLen := len(value)

	recordBytes := make([]byte, 0, 4*2 + keyLen + valueLen)
	recordBytes = binary.NativeEndian.AppendUint32(recordBytes, uint32(keyLen))
	recordBytes = binary.NativeEndian.AppendUint32(recordBytes, uint32(valueLen))
	recordBytes = append(recordBytes, []byte(key)...)
	recordBytes = append(recordBytes, []byte(value)...)

	dataFile.Write(recordBytes)

	return 0, nil
}

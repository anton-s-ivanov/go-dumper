package files

import (
	"fmt"
	"os"
	"path"
)

// Создать файл на локальном сервере.
func CreateLocalFile(filepath string) (localFile *os.File, err error) {
	localPath := os.ExpandEnv(filepath)

	if err := os.MkdirAll(path.Dir(localPath), 0755); err != nil {
		return nil, fmt.Errorf("CreateLocalFile - failed make dir: %v", err)
	}

	localFile, err = os.Create(localPath)
	if err != nil {
		return nil, fmt.Errorf("CreateLocalFile - failed create file: %v", err)
	}

	return
}

// Создать файл если не существует на локальном сервере.
func CreateLocalFileIfNotExists(filepath string) (localFile *os.File, err error) {
	localPath := os.ExpandEnv(filepath)

	if err := os.MkdirAll(path.Dir(localPath), 0755); err != nil {
		return nil, fmt.Errorf("CreateLocalFileIfNotExists - failed make dir: %v", err)
	}

	if _, err := os.Stat(localPath); os.IsNotExist(err) {
		localFile, err = os.Create(localPath)
		if err != nil {
			return nil, fmt.Errorf("CreateLocalFileIfNotExists - failed create file %s: %v", filepath, err)
		}
	} else {
		localFile, err = os.OpenFile(localPath, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0666)
		if err != nil {
			return nil, fmt.Errorf("CreateLocalFileIfNotExists - failed open file %s: %v", filepath, err)
		}
	}

	return
}

package files

import (
	"fmt"
	"io"
	"os"
)

// Скопировать файл в рамках локального сервера.
func CopyFileFromLocalToLocal(fromPath string, toPath string) error {
	localPathFrom := os.ExpandEnv(fromPath)
	localPathTo := os.ExpandEnv(toPath)

	fileFrom, err := os.Open(localPathFrom)
	if err != nil {
		return fmt.Errorf("open file filed: %v", err)
	}
	defer fileFrom.Close()

	fileTo, err := CreateLocalFile(localPathTo)
	if err != nil {
		return err
	}

	_, err = io.Copy(fileTo, fileFrom)

	return err
}

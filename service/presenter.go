package service

import (
	"bufio"
	"os"
)

type presenter interface {
	present([]string) error
}

type FilePresenter struct {
	Path string
}

func (f *FilePresenter) present(lines []string) (err error) {
	file, err := os.Create(f.Path)
	if err != nil {
		return err
	}

	defer func() {
		if closeErr := file.Close(); closeErr != nil && err == nil {
			err = closeErr
		}
	}()

	w := bufio.NewWriter(file)

	for _, line := range lines {
		_, err := w.WriteString(line + "\n")
		if err != nil {
			return err
		}
	}

	if err = w.Flush(); err != nil {
		return err
	}

	return nil
}

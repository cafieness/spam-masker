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

func (f *FilePresenter) present(lines []string) error {
	file, err := os.Create(f.Path)
	if err != nil {
		return err
	}

	defer file.Close()

	w := bufio.NewWriter(file)

	for _, line := range lines {
		_, err := w.WriteString(line + "\n")
		if err != nil {
			return err
		}
	}

	return w.Flush()
}

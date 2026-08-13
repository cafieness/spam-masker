package service

import (
	"bufio"
	"io"
	"os"
)

type producer interface {
	produce() ([]string, error)
}
type FileProducer struct {
	Path string
}

func (f *FileProducer) produce() (lines []string, err error) {
	file, err := os.Open(f.Path)
	if err != nil {
		return nil, err
	}
	defer func() {
		if closeErr := file.Close(); closeErr != nil && err == nil {
			err = closeErr
		}
	}()

	r := bufio.NewReader(file)

	for {
		line, _, readErr := r.ReadLine()

		if len(line) > 0 {
			lines = append(lines, string(line))
		}

		if readErr != nil {
			if err == io.EOF {
				break
			}
			return nil, err
		}
	}

	return lines, nil
}

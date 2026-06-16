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

func (f *FileProducer) produce() ([]string, error) {
	file, err := os.Open(f.Path)
	if err != nil {
		return nil, err
	}
	defer file.Close()

	var lines []string
	r := bufio.NewReader(file)

	for {
		line, _, err := r.ReadLine()

		if len(line) > 0 {
			lines = append(lines, string(line))
		}

		if err != nil {
			if err == io.EOF {
				break
			}
			return nil, err
		}
	}

	return lines, nil
}

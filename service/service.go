package service

import (
	"bytes"
	"context"
	"sync"
)

type Service struct {
	prod producer
	pres presenter
	log  logger
}

func NewService(prod producer, pres presenter, log logger) *Service {
	return &Service{
		prod: prod,
		pres: pres,
		log:  log,
	}
}

func (s *Service) Run(ctx context.Context) error {
	select {
	case <-ctx.Done():
		s.log.Error("failed to process")
		return ctx.Err()
	default:
	}
	lines, err := s.prod.produce()
	if err != nil {
		s.log.Error("failed to process", "error", err)
		return err
	}
	var wg sync.WaitGroup

	result := make(chan string, len(lines))
	jobs := make(chan string, len(lines))

	for _, line := range lines {
		jobs <- line
	}
	close(jobs)
	workers := min(10, len(lines))
	s.log.Info("starting workers", "count", workers)
	for i := 0; i < workers; i++ {
		wg.Add(1)

		go func() {

			defer wg.Done()
			s.log.Debug("worker started", "worker_id", i)
			defer s.log.Debug("worker stopped", "worker_id", i)
			for {
				select {
				case <-ctx.Done():
					s.log.Warn("user cancelled", "error", ctx.Err())
					return
				case l, ok := <-jobs:
					if !ok {
						return
					}
					masked := s.LinkMask([]byte(l))
					result <- string(masked)

				}
			}

		}()
	}
	go func() {
		wg.Wait()
		close(result)
		s.log.Info("all workers done")
	}()

	var results []string
	for r := range result {
		results = append(results, r)
	}
	err = s.pres.present(results)
	if err != nil {
		s.log.Error("failed to write output file", "error", err)
		return err
	}
	s.log.Info("file written succefully")
	return nil
}

func (s *Service) LinkMask(b []byte) []byte {
	result := make([]byte, 0, len(b))
	prefix := []byte("http://")

	for i := 0; i < len(b); {
		if bytes.HasPrefix(b[i:], prefix) {

			result = append(result, prefix...)
			i = i + len(prefix)
			for i < len(b) && b[i] != ' ' && b[i] != '\n' {
				result = append(result, '*')
				i++
			}

		} else {
			result = append(result, b[i])
			i++
		}
	}
	return result
}

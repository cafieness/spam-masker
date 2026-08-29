package service

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

type MockProducer struct {
	mock.Mock
}

func (m *MockProducer) produce() ([]string, error) {
	args := m.Called()
	return args.Get(0).([]string), args.Error(1)
}

type MockPresenter struct {
	mock.Mock
}

type MockLogger struct {
	mock.Mock
}

func (m *MockLogger) Debug(msg string, args ...any) {}
func (m *MockLogger) Info(msg string, args ...any)  {}
func (m *MockLogger) Warn(msg string, args ...any)  {}
func (m *MockLogger) Error(msg string, args ...any) {}

func (m *MockPresenter) present(lines []string) error {
	args := m.Called(lines)
	return args.Error(0)
}

func TestLinkMask(t *testing.T) {
	svc := NewService(nil, nil, new(MockLogger))

	tests := []struct {
		input    string
		expected string
	}{
		{"no links here", "no links here"},
		{"visit http://example.com now", "visit http://*********** now"},
		{"http://a.com http://b.com", "http://***** http://*****"},
	}

	for _, tt := range tests {
		result := svc.LinkMask([]byte(tt.input))
		assert.Equal(t, tt.expected, string(result))
	}
}

func TestRun_Success(t *testing.T) {
	prod := new(MockProducer)
	pres := new(MockPresenter)
	ctx := context.Background()

	prod.On("produce").Return([]string{"visit http://spam.com please"}, nil)
	pres.On("present", []string{"visit http://******** please"}).Return(nil)

	svc := NewService(prod, pres, new(MockLogger))
	err := svc.Run(ctx)

	assert.NoError(t, err)
	prod.AssertExpectations(t)
	pres.AssertExpectations(t)
}

func TestRun_ProduceError(t *testing.T) {
	prod := new(MockProducer)
	pres := new(MockPresenter)
	ctx := context.Background()

	prod.On("produce").Return([]string{}, errors.New("file not found"))

	svc := NewService(prod, pres, new(MockLogger))
	err := svc.Run(ctx)

	assert.Error(t, err)
	assert.EqualError(t, err, "file not found")
	pres.AssertNotCalled(t, "present")
}

func TestRun_PresentError(t *testing.T) {
	prod := new(MockProducer)
	pres := new(MockPresenter)
	ctx := context.Background()

	prod.On("produce").Return([]string{"hello"}, nil)
	pres.On("present", []string{"hello"}).Return(errors.New("disk full"))

	svc := NewService(prod, pres, new(MockLogger))
	err := svc.Run(ctx)

	assert.Error(t, err)
	assert.EqualError(t, err, "disk full")
	prod.AssertExpectations(t)
	pres.AssertExpectations(t)
}

func TestRun_EmptyInput(t *testing.T) {
	prod := new(MockProducer)
	pres := new(MockPresenter)
	ctx := context.Background()

	prod.On("produce").Return([]string{}, nil)
	pres.On("present", mock.AnythingOfType("[]string")).Return(nil)

	svc := NewService(prod, pres, new(MockLogger))
	err := svc.Run(ctx)

	assert.NoError(t, err)
	prod.AssertExpectations(t)
	pres.AssertExpectations(t)
}

func TestRun_ContextCancelled(t *testing.T) {

	prod := new(MockProducer)
	pres := new(MockPresenter)
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	svc := NewService(prod, pres, new(MockLogger))
	err := svc.Run(ctx)
	assert.Error(t, err)
}

func TestFileProducer_ReadsRealFile(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "input.txt")

	want := []string{
		"first line",
		"visit http://spam.com please",
	}

	err := os.WriteFile(
		path,
		[]byte("first line\nvisit http://spam.com please"),
		0o600,
	)
	require.NoError(t, err)

	producer := &FileProducer{Path: path}
	got, err := producer.produce()

	require.NoError(t, err)
	assert.Equal(t, want, got)
}

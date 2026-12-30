package server

import (
	"context"
	"strings"
	"sync"
	"testing"
	"time"
)

type syncBuffer struct {
	mu sync.Mutex
	b  strings.Builder
}

func (s *syncBuffer) Write(p []byte) (int, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.b.Write(p)
}

func (s *syncBuffer) String() string {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.b.String()
}

func TestConsole(t *testing.T) {
	s, _ := stopped(t, Options{})
	out := &syncBuffer{}
	Console(context.Background(), func() *Server { return s }, strings.NewReader("\n /nada \nparar\n"), out)
	drain(s.coord) // the command runs on the coordinator
	if !strings.Contains(out.String(), "Comando desconhecido") {
		t.Fatal(out.String())
	}
	out = &syncBuffer{}
	Console(context.Background(), func() *Server { return nil }, strings.NewReader("x\nstop\n"), out)
	if !strings.Contains(out.String(), "servidor desligado") {
		t.Fatal(out.String())
	}
	// The end of the input does not end the console; the context does.
	ctx, cancel := context.WithTimeout(context.Background(), 50*time.Millisecond)
	defer cancel()
	Console(ctx, func() *Server { return nil }, strings.NewReader(""), &syncBuffer{})
	if ctx.Err() == nil {
		t.Fatal("returned before the context ended")
	}
}

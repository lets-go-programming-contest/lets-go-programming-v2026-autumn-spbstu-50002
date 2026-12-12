package conveyer

import (
	"context"
	"sync"
)

type Conveyer struct {
	mu       sync.Mutex
	size     int
	channels map[string]chan string
	handlers []func(context.Context) error
	started  bool
	done     chan struct{}
	senders  sync.WaitGroup
}

func New(size int) *Conveyer {
	return &Conveyer{
		size:     size,
		channels: make(map[string]chan string),
		done:     make(chan struct{}),
	}
}

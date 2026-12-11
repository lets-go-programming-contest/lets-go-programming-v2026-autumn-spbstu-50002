package conveyer

import (
	"context"
	"errors"
	"sync"
)

const undefined = "undefined"

var (
	errChanNotFound = errors.New("chan not found")
	errChanClosed   = errors.New("chan closed")
)

type Conveyer struct {
	size     int
	mu       sync.RWMutex
	channels map[string]chan string
	tasks    []func(ctx context.Context) error
}

func New(size int) *Conveyer {
	return &Conveyer{
		size:     size,
		channels: make(map[string]chan string),
	}
}

func (c *Conveyer) getOrCreate(name string) chan string {
	c.mu.Lock()
	defer c.mu.Unlock()

	ch, ok := c.channels[name]
	if !ok {
		ch = make(chan string, c.size)
		c.channels[name] = ch
	}
	return ch
}

func (c *Conveyer) get(name string) (chan string, bool) {
	c.mu.RLock()
	defer c.mu.RUnlock()

	ch, ok := c.channels[name]
	return ch, ok
}

func (c *Conveyer) addTask(task func(ctx context.Context) error) {
	c.mu.Lock()
	defer c.mu.Unlock()

	c.tasks = append(c.tasks, task)
}

func (c *Conveyer) Run(ctx context.Context) error {
	c.mu.RLock()
	tasks := make([]func(ctx context.Context) error, len(c.tasks))
	copy(tasks, c.tasks)
	c.mu.RUnlock()

	runCtx, cancel := context.WithCancel(ctx)
	defer cancel()

	errCh := make(chan error, len(tasks))
	var wg sync.WaitGroup
	wg.Add(len(tasks))

	for _, task := range tasks {
		go func(t func(ctx context.Context) error) {
			defer wg.Done()
			if err := t(runCtx); err != nil {
				errCh <- err
			}
		}(task)
	}

	var result error
	select {
	case <-ctx.Done():
	case result = <-errCh:
	}

	cancel()
	wg.Wait()
	c.closeAll()

	return result
}

func (c *Conveyer) closeAll() {
	c.mu.Lock()
	defer c.mu.Unlock()

	for name, ch := range c.channels {
		close(ch)
		delete(c.channels, name)
	}
}

func (c *Conveyer) Send(input string, data string) (err error) {
	ch, ok := c.get(input)
	if !ok {
		return errChanNotFound
	}

	defer func() {
		if recover() != nil {
			err = errChanClosed
		}
	}()

	ch <- data
	return nil
}

func (c *Conveyer) Recv(output string) (string, error) {
	ch, ok := c.get(output)
	if !ok {
		return "", errChanNotFound
	}

	data, ok := <-ch
	if !ok {
		return undefined, nil
	}
	return data, nil
}

package conveyer

import (
	"errors"
	"fmt"
)

const undefined = "undefined"

var (
	errChanNotFound = errors.New("chan not found")
	errStopped      = errors.New("conveyer stopped")
)

func (c *Conveyer) Send(input, data string) error {
	c.mu.Lock()
	ch, exists := c.channels[input]
	if !exists {
		c.mu.Unlock()

		return fmt.Errorf("%w: %q", errChanNotFound, input)
	}

	select {
	case <-c.done:
		c.mu.Unlock()

		return errStopped
	default:
		c.senders.Add(1)
		c.mu.Unlock()
	}
	defer c.senders.Done()

	select {
	case <-c.done:
		return errStopped
	case ch <- data:
		return nil
	}
}

func (c *Conveyer) Recv(output string) (string, error) {
	c.mu.Lock()
	ch, exists := c.channels[output]
	c.mu.Unlock()

	if !exists {
		return "", fmt.Errorf("%w: %q", errChanNotFound, output)
	}

	value, open := <-ch
	if !open {
		return undefined, nil
	}

	return value, nil
}

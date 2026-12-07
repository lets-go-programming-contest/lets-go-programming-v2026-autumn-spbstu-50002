package handlers

import (
	"context"
	"strings"
	"sync"
)

func MultiplexerFunc(ctx context.Context, inputs []chan string, output chan string) error {
	var wg sync.WaitGroup

	wg.Add(len(inputs))

	for _, input := range inputs {
		go func() {
			defer wg.Done()
			forward(ctx, input, output)
		}()
	}

	wg.Wait()

	return nil
}

func forward(ctx context.Context, input <-chan string, output chan<- string) {
	for {
		data, ok := receive(ctx, input)
		if !ok {
			return
		}

		if strings.Contains(data, "no multiplexer") {
			continue
		}

		if !send(ctx, output, data) {
			return
		}
	}
}

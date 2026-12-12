package main

import (
	"context"
	"fmt"
	"log"

	"github.com/Dadnsall/task-5/pkg/conveyer"
	"github.com/Dadnsall/task-5/pkg/handlers"
)

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}

func run() error {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	c := conveyer.New(2)
	branches := []string{"left", "right"}
	c.RegisterSeparator(handlers.SeparatorFunc, "input", branches)
	c.RegisterMultiplexer(handlers.MultiplexerFunc, branches, "merged")
	c.RegisterDecorator(handlers.PrefixDecoratorFunc, "merged", "output")

	done := make(chan error, 1)
	go func() {
		done <- c.Run(ctx)
	}()

	values := []string{"one", "two", "three"}
	for _, value := range values {
		if err := c.Send("input", value); err != nil {
			return fmt.Errorf("send example value: %w", err)
		}
	}

	for range values {
		value, err := c.Recv("output")
		if err != nil {
			return fmt.Errorf("read example output: %w", err)
		}

		fmt.Println(value)
	}

	cancel()

	return <-done
}

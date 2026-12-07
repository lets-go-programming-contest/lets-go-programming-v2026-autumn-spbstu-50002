package main

import (
	"context"
	"fmt"
	"log"

	"github.com/shokerchannel2007-stack/task-5/pkg/conveyer"
	"github.com/shokerchannel2007-stack/task-5/pkg/handlers"
	"golang.org/x/sync/errgroup"
)

func main() {
	c := conveyer.New(1)
	branches := []string{"left", "right"}
	c.RegisterDecorator(handlers.PrefixDecoratorFunc, "input", "decorated")
	c.RegisterSeparator(handlers.SeparatorFunc, "decorated", branches)
	c.RegisterMultiplexer(handlers.MultiplexerFunc, branches, "output")

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	group, ctx := errgroup.WithContext(ctx)
	group.Go(func() error {
		if err := c.Run(ctx); err != nil {
			return fmt.Errorf("run pipeline: %w", err)
		}

		return nil
	})
	group.Go(func() error {
		defer cancel()

		if err := c.Send("input", "hello"); err != nil {
			return fmt.Errorf("send message: %w", err)
		}

		data, err := c.Recv("output")
		if err != nil {
			return fmt.Errorf("receive message: %w", err)
		}

		log.Print(data)

		return nil
	})

	if err := group.Wait(); err != nil {
		log.Print(err)
	}
}

package main

import (
	"context"
	"fmt"

	"github.com/ssealzz/task-5/pkg/conveyer"
	"github.com/ssealzz/task-5/pkg/handlers"
)

func start(c *conveyer.Conveyer) (context.CancelFunc, <-chan error) {
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan error, 1)
	go func() {
		done <- c.Run(ctx)
	}()
	return cancel, done
}

func recv(c *conveyer.Conveyer, name string) {
	data, err := c.Recv(name)
	fmt.Printf("  recv %s: %q err=%v\n", name, data, err)
}

func testDecorator() {
	fmt.Println("decorator:")
	c := conveyer.New(10)
	c.RegisterDecorator(handlers.PrefixDecoratorFunc, "in", "out")
	cancel, done := start(c)

	c.Send("in", "hello")
	c.Send("in", "decorated: world")
	recv(c, "out")
	recv(c, "out")

	c.Send("in", "no decorator here")
	fmt.Printf("  run error: %v\n", <-done)
	cancel()
}

func testMultiplexer() {
	fmt.Println("multiplexer:")
	c := conveyer.New(10)
	c.RegisterMultiplexer(handlers.MultiplexerFunc, []string{"in1", "in2"}, "out")
	cancel, done := start(c)

	c.Send("in1", "a")
	c.Send("in2", "no multiplexer b")
	c.Send("in2", "c")
	recv(c, "out")
	recv(c, "out")

	cancel()
	fmt.Printf("  run error: %v\n", <-done)
	recv(c, "out")
}

func testSeparator() {
	fmt.Println("separator:")
	c := conveyer.New(10)
	c.RegisterSeparator(handlers.SeparatorFunc, "in", []string{"out1", "out2"})
	cancel, done := start(c)

	c.Send("in", "1")
	c.Send("in", "2")
	c.Send("in", "3")
	recv(c, "out1")
	recv(c, "out2")
	recv(c, "out1")

	cancel()
	fmt.Printf("  run error: %v\n", <-done)
}

func main() {
	testDecorator()
	testMultiplexer()
	testSeparator()

	c := conveyer.New(1)
	fmt.Println("unknown chan:")
	fmt.Printf("  send err: %v\n", c.Send("missing", "x"))
	_, err := c.Recv("missing")
	fmt.Printf("  recv err: %v\n", err)
}

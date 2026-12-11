package conveyer

import "context"

func (c *Conveyer) RegisterDecorator(
	fn func(
		ctx context.Context,
		input chan string,
		output chan string,
	) error,
	input string,
	output string,
) {
	in := c.getOrCreate(input)
	out := c.getOrCreate(output)

	c.addTask(func(ctx context.Context) error {
		return fn(ctx, in, out)
	})
}

func (c *Conveyer) RegisterMultiplexer(
	fn func(
		ctx context.Context,
		inputs []chan string,
		output chan string,
	) error,
	inputs []string,
	output string,
) {
	ins := make([]chan string, len(inputs))
	for i, name := range inputs {
		ins[i] = c.getOrCreate(name)
	}
	out := c.getOrCreate(output)

	c.addTask(func(ctx context.Context) error {
		return fn(ctx, ins, out)
	})
}

func (c *Conveyer) RegisterSeparator(
	fn func(
		ctx context.Context,
		input chan string,
		outputs []chan string,
	) error,
	input string,
	outputs []string,
) {
	in := c.getOrCreate(input)
	outs := make([]chan string, len(outputs))
	for i, name := range outputs {
		outs[i] = c.getOrCreate(name)
	}

	c.addTask(func(ctx context.Context) error {
		return fn(ctx, in, outs)
	})
}

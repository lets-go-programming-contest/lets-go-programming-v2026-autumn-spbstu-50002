package conveyer

import "context"

func (c *Conveyer) RegisterDecorator(
	fn func(context.Context, chan string, chan string) error,
	input string,
	output string,
) {
	c.register(func() func(context.Context) error {
		in, out := c.channel(input), c.channel(output)

		return func(ctx context.Context) error {
			return fn(ctx, in, out)
		}
	})
}

func (c *Conveyer) RegisterMultiplexer(
	fn func(context.Context, []chan string, chan string) error,
	inputs []string,
	output string,
) {
	c.register(func() func(context.Context) error {
		in, out := c.channelList(inputs), c.channel(output)

		return func(ctx context.Context) error {
			return fn(ctx, in, out)
		}
	})
}

func (c *Conveyer) RegisterSeparator(
	fn func(context.Context, chan string, []chan string) error,
	input string,
	outputs []string,
) {
	c.register(func() func(context.Context) error {
		in, out := c.channel(input), c.channelList(outputs)

		return func(ctx context.Context) error {
			return fn(ctx, in, out)
		}
	})
}

func (c *Conveyer) register(bind func() func(context.Context) error) {
	c.mu.Lock()
	defer c.mu.Unlock()

	if c.started {
		return
	}

	c.handlers = append(c.handlers, bind())
}

func (c *Conveyer) channel(name string) chan string {
	ch, exists := c.channels[name]
	if !exists {
		ch = make(chan string, c.size)
		c.channels[name] = ch
	}

	return ch
}

func (c *Conveyer) channelList(names []string) []chan string {
	channels := make([]chan string, 0, len(names))
	for _, name := range names {
		channels = append(channels, c.channel(name))
	}

	return channels
}

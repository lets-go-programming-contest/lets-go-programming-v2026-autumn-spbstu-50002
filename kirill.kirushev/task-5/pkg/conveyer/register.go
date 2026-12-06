package conveyer

import "context"

func (p *Pipeline) RegisterDecorator(
    fn func(context.Context, chan string, chan string) error,
    input string,
    output string,
) {
    inputCh := p.getOrCreateChannel(input)
    outputCh := p.getOrCreateChannel(output)

    p.handlers = append(p.handlers, func(ctx context.Context) error {
        return fn(ctx, inputCh, outputCh)
    })
}

func (p *Pipeline) RegisterMultiplexer(
    fn func(context.Context, []chan string, chan string) error,
    inputs []string,
    output string,
) {
    inputChs := make([]chan string, 0, len(inputs))

    for _, name := range inputs {
        inputChs = append(inputChs, p.getOrCreateChannel(name))
    }

    outputCh := p.getOrCreateChannel(output)

    p.handlers = append(p.handlers, func(ctx context.Context) error {
        return fn(ctx, inputChs, outputCh)
    })
}

func (p *Pipeline) RegisterSeparator(
    fn func(context.Context, chan string, []chan string) error,
    input string,
    outputs []string,
) {
    inputCh := p.getOrCreateChannel(input)
    outputChs := make([]chan string, 0, len(outputs))

    for _, name := range outputs {
        outputChs = append(outputChs, p.getOrCreateChannel(name))
    }

    p.handlers = append(p.handlers, func(ctx context.Context) error {
        return fn(ctx, inputCh, outputChs)
    })
}

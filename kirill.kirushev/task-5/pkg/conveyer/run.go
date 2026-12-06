package conveyer

import (
    "context"
    "errors"
    "sync"
)

var errAlreadyStarted = errors.New("pipeline already started")

func (p *Pipeline) Run(ctx context.Context) error {
    p.runMu.Lock()

    if p.started {
        p.runMu.Unlock()

        return errAlreadyStarted
    }

    p.started = true
    p.runMu.Unlock()

    runCtx, cancel := context.WithCancel(ctx)
    defer cancel()

    errCh := make(chan error, 1)
    var wg sync.WaitGroup

    for _, handler := range p.handlers {
        wg.Add(1)

        go func(run handlerRunner) {
            defer wg.Done()

            if err := run(runCtx); err != nil {
                select {
                case errCh <- err:
                default:
                }
            }
        }(handler)
    }

    var resultErr error

    select {
    case <-ctx.Done():
        resultErr = ctx.Err()
    case resultErr = <-errCh:
    }

    cancel()
    close(p.done)

    wg.Wait()

    p.sendMu.Lock()

    for _, ch := range p.channels {
        close(ch)
    }

    p.sendMu.Unlock()

    return resultErr
}

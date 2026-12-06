package conveyer

import "errors"

var (
    errChanNotFound    = errors.New("chan not found")
    errPipelineStopped = errors.New("pipeline stopped")
)

func (p *Pipeline) Send(input string, data string) error {
    p.sendMu.RLock()
    defer p.sendMu.RUnlock()

    ch, exists := p.channels[input]
    if !exists {
        return errChanNotFound
    }

    select {
    case <-p.done:
        return errPipelineStopped
    default:
    }

    select {
    case <-p.done:
        return errPipelineStopped
    case ch <- data:
        return nil
    }
}

func (p *Pipeline) Recv(output string) (string, error) {
    ch, exists := p.channels[output]
    if !exists {
        return "", errChanNotFound
    }

    data, ok := <-ch
    if !ok {
        return "undefined", nil
    }

    return data, nil
}

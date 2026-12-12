package handlers

import (
	"context"
	"errors"
	"strings"
)

const decoratorPrefix = "decorated: "

var ErrCantBeDecorated = errors.New("can't be decorated")

func PrefixDecoratorFunc(ctx context.Context, input chan string, output chan string) error {
	if ctx == nil {

		ctx = context.Background()
	}

	for {
		select {
		case <-ctx.Done():
			return nil
		case value, ok := <-input:
			if !ok {
				return nil
			}

			if strings.Contains(value, "no decorator") {
				return ErrCantBeDecorated
			}
			if !strings.HasPrefix(value, decoratorPrefix) {
				value = decoratorPrefix + value
			}

			select {
			case <-ctx.Done():
				return nil
			case output <- value:
			}
		}
	}
}

package collector

import (
	"context"

	"connpool/internal/discovery"
)

func Collect(ctx context.Context, addresses []string) ([]string, error) {
	results, errors := discovery.Start(addresses)
	collected := []string{}
	for {
		select {
		case value, ok := <-results:
			if !ok {
				select {
				case err := <-errors:
					return nil, err
				default:
					return collected, nil
				}
			}
			collected = append(collected, value)
		case <-ctx.Done():
			return nil, ctx.Err()
		}
	}
}

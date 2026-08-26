package requestctx

import (
	"context"

	"connpool/internal/probe"
)

func Check(ctx context.Context, client *probe.Client) error {
	client.Bind(context.Background())
	return client.Check(ctx)
}

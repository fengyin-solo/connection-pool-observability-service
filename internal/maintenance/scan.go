package maintenance

import (
	"fmt"

	"connpool/internal/leasefile"
)

func Scan(limiter *leasefile.Limiter, addresses []string) error {
	for _, address := range addresses {
		handle, err := limiter.Open()
		if err != nil {
			return err
		}
		defer handle.Close()
		if address == "broken" {
			return fmt.Errorf("probe failed for %s", address)
		}
		handle.Complete()
	}
	return nil
}

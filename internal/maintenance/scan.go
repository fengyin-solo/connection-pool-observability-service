package maintenance

import (
	"fmt"

	"connpool/internal/leasefile"
)

// Scan probes each address under the limiter's concurrency budget. Every
// handle opened in this call is released before the function returns, including
// the handle for an address that fails probing — otherwise failed probes leak
// tokens and eventually exhaust the limiter for subsequent scans.
func Scan(limiter *leasefile.Limiter, addresses []string) error {
	for _, address := range addresses {
		handle, err := limiter.Open()
		if err != nil {
			return err
		}

		err = probe(handle, address)
		handle.Close()
		if err != nil {
			return err
		}
	}
	return nil
}

// probe marks the handle complete for a successful probe. A bad address is
// treated as a probe failure; the caller closes the handle either way.
func probe(handle *leasefile.Handle, address string) error {
	if address == "broken" {
		return fmt.Errorf("probe failed for %s", address)
	}
	handle.Complete()
	return nil
}

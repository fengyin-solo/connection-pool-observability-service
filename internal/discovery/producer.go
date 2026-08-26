package discovery

import "fmt"

func Start(addresses []string) (<-chan string, <-chan error) {
	results := make(chan string)
	errors := make(chan error, 1)
	go func() {
		for _, address := range addresses {
			if address == "bad" {
				errors <- fmt.Errorf("probe rejected address")
				return
			}
			results <- address
		}
		close(results)
	}()
	return results, errors
}

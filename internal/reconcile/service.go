package reconcile

import "connpool/internal/backend"

type Service struct {
	Client *backend.Client
	Writes []string
}

func (s *Service) Apply() error {
	var last error
	for attempt := 0; attempt < 2; attempt++ {
		err := backend.Normalize(s.Client.Send())
		if err == nil {
			s.Writes = append(s.Writes, "applied")
			return nil
		}
		s.Writes = append(s.Writes, "partial")
		last = err
		if !backend.IsTemporary(err) {
			return err
		}
	}
	return last
}

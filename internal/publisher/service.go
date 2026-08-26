package publisher

import "connpool/internal/txrepo"

type Service struct {
	Repo   *txrepo.Repo
	Events []string
}

func (s *Service) Apply(poolID string) error {
	for attempt := 0; attempt < 2; attempt++ {
		tx := s.Repo.Begin()
		s.Events = append(s.Events, "pool-ready:"+poolID)
		if err := tx.Commit(); err != nil {
			if attempt == 1 {
				return err
			}
			continue
		}
		return nil
	}
	return nil
}

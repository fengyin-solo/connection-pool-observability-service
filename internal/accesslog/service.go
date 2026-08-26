package accesslog

import "connpool/internal/requestlease"

type Service struct {
	Pool    *requestlease.Pool
	Entries chan string
}

func (s *Service) FinishLater(lease *requestlease.Lease, release <-chan struct{}) {
	s.Pool.Release(lease)
	go func() {
		<-release
		s.Entries <- lease.ClientID
	}()
}

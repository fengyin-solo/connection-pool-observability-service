package sessionbuild

import (
	"fmt"

	"connpool/internal/sessioncache"
)

type Builder struct{ Cache *sessioncache.Cache }

func (b Builder) Build(id, address string, fail bool) (session *sessioncache.Session, err error) {
	session = &sessioncache.Session{ID: id}
	b.Cache.Store(session)
	defer func() {
		if recovered := recover(); recovered != nil {
			err = fmt.Errorf("build session: %v", recovered)
		}
	}()
	if fail {
		panic("dial plan unavailable")
	}
	session.Address = address
	session.Steps = []string{"resolve", "dial"}
	return session, nil
}

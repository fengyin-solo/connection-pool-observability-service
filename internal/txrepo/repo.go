package txrepo

import "fmt"

type Repo struct {
	Failures int
	Writes   int
}

type Tx struct{ repo *Repo }

func (r *Repo) Begin() *Tx     { return &Tx{repo: r} }
func (tx *Tx) Rollback() error { return nil }

func (tx *Tx) Commit() (err error) {
	defer func() { err = tx.Rollback() }()
	if tx.repo.Failures > 0 {
		tx.repo.Failures--
		return fmt.Errorf("commit unavailable")
	}
	tx.repo.Writes++
	return nil
}

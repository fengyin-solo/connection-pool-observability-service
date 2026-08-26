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
	// 仅在提交失败时回滚，且不得用 Rollback 的返回值覆盖真正的提交错误，
	// 否则失败的提交会被伪装成成功。
	defer func() {
		if err != nil {
			_ = tx.Rollback()
		}
	}()
	if tx.repo.Failures > 0 {
		tx.repo.Failures--
		return fmt.Errorf("commit unavailable")
	}
	tx.repo.Writes++
	return nil
}

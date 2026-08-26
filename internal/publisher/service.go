package publisher

import "connpool/internal/txrepo"

type Service struct {
	Repo   *txrepo.Repo
	Events []string
}

func (s *Service) Apply(poolID string) error {
	for attempt := 0; attempt < 2; attempt++ {
		tx := s.Repo.Begin()
		if err := tx.Commit(); err != nil {
			// 提交失败：事务回滚，已暂存的事件绝不能落库/发布。
			_ = tx.Rollback()
			if attempt == 1 {
				return err
			}
			continue
		}
		// 只有真正提交成功的那次，才发布一条 ready 事件。
		s.Events = append(s.Events, "pool-ready:"+poolID)
		return nil
	}
	return nil
}

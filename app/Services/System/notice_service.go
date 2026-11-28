// Package services 通知公告业务层（对应 SysNoticeServiceImpl + SysNoticeReadServiceImpl）。
package services

import (
	"unicode/utf8"

	"ruoyi/app/Support/exception"
	"ruoyi/app/Support/text"

	models "ruoyi/app/Models/System"
	repos "ruoyi/app/Repositories/System"
)

// SysNoticeService 通知公告业务
type SysNoticeService struct {
	repo *repos.NoticeRepo
}

// NewSysNoticeService 构造
func NewSysNoticeService() *SysNoticeService {
	return &SysNoticeService{repo: repos.NewNoticeRepo(newDB())}
}

// SelectNoticeList 查询公告列表（对应 selectNoticeList）
func (s *SysNoticeService) SelectNoticeList(q *models.SysNotice, params map[string]string) ([]models.SysNotice, error) {
	return s.repo.SelectNoticeList(q, params)
}

// SelectNoticeById 主键查询公告（对应 selectNoticeById）
func (s *SysNoticeService) SelectNoticeById(noticeId int64) (*models.SysNotice, error) {
	return s.repo.SelectNoticeById(noticeId)
}

// InsertNotice 新增公告（对应 insertNotice）
func (s *SysNoticeService) InsertNotice(n *models.SysNotice) (int64, error) {
	validateNotice(n)
	n.CreateTime = ptrTime()
	return s.repo.InsertNotice(n)
}

// UpdateNotice 修改公告（对应 updateNotice）
func (s *SysNoticeService) UpdateNotice(n *models.SysNotice) (int64, error) {
	validateNotice(n)
	return s.repo.UpdateNotice(n)
}

// validateNotice 必填与长度校验（对应 SysNotice.noticeTitle 上的 @NotBlank/@Size）
func validateNotice(n *models.SysNotice) {
	if text.IsEmpty(n.NoticeTitle) {
		panic(exception.NewBizError("公告标题不能为空"))
	}
	if utf8.RuneCountInString(n.NoticeTitle) > 50 {
		panic(exception.NewBizError("公告标题不能超过50个字符"))
	}
}

// DeleteNoticeByIds 批量删除公告（对应 deleteNoticeByIds）
func (s *SysNoticeService) DeleteNoticeByIds(ids []int64) (int64, error) {
	if err := s.repo.DeleteNoticeByIds(ids); err != nil {
		return 0, err
	}
	return int64(len(ids)), nil
}

// SysNoticeReadService 公告已读记录业务（对应 SysNoticeReadServiceImpl）
type SysNoticeReadService struct {
	repo *repos.NoticeReadRepo
}

// NewSysNoticeReadService 构造
func NewSysNoticeReadService() *SysNoticeReadService {
	return &SysNoticeReadService{repo: repos.NewNoticeReadRepo(newDB())}
}

// MarkRead 标记已读（对应 markRead）
func (s *SysNoticeReadService) MarkRead(noticeId, userId int64) {
	_ = s.repo.InsertNoticeRead(noticeId, userId)
}

// MarkReadBatch 批量标记已读（对应 markReadBatch）
func (s *SysNoticeReadService) MarkReadBatch(userId int64, noticeIds []int64) {
	if len(noticeIds) == 0 {
		return
	}
	_ = s.repo.InsertNoticeReadBatch(userId, noticeIds)
}

// SelectUnreadCount 查询未读数量（对应 selectUnreadCount）
func (s *SysNoticeReadService) SelectUnreadCount(userId int64) int64 {
	return s.repo.SelectUnreadCount(userId)
}

// SelectNoticeListWithReadStatus 查询带已读状态的公告列表（对应 selectNoticeListWithReadStatus）
func (s *SysNoticeReadService) SelectNoticeListWithReadStatus(userId int64, limit int) ([]models.SysNotice, error) {
	return s.repo.SelectNoticeListWithReadStatus(userId, limit)
}

// SelectReadUsersByNoticeId 查询已阅读公告的用户列表（对应 selectReadUsersByNoticeId）
func (s *SysNoticeReadService) SelectReadUsersByNoticeId(noticeId int64, searchValue string) ([]map[string]any, error) {
	return s.repo.SelectReadUsersByNoticeId(noticeId, searchValue)
}

// DeleteByNoticeIds 删除公告时清理已读记录（对应 deleteByNoticeIds）
func (s *SysNoticeReadService) DeleteByNoticeIds(noticeIds []int64) {
	_ = s.repo.DeleteByNoticeIds(noticeIds)
}

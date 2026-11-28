// Package repositories 通知公告仓储（对应 SysNoticeMapper + SysNoticeReadMapper）。
package repositories

import (
	"database/sql"
	"strings"
	"time"

	"gorm.io/gorm"

	models "ruoyi/app/Models/System"
)

// NoticeRepo 通知公告仓储
type NoticeRepo struct {
	db *gorm.DB
}

// NewNoticeRepo 构造
func NewNoticeRepo(db *gorm.DB) *NoticeRepo { return &NoticeRepo{db: db} }

// SelectNoticeList 查询公告列表（对应 selectNoticeList）
func (r *NoticeRepo) SelectNoticeList(q *models.SysNotice, params map[string]string) ([]models.SysNotice, error) {
	tx := r.db.Model(&models.SysNotice{})
	if q.NoticeTitle != "" {
		tx.Where("notice_title like ?", "%"+q.NoticeTitle+"%")
	}
	if q.NoticeType != "" {
		tx.Where("notice_type = ?", q.NoticeType)
	}
	if q.CreateBy != "" {
		tx.Where("create_by like ?", "%"+q.CreateBy+"%")
	}
	if params["beginTime"] != "" {
		tx.Where("date_format(create_time,'%Y%m%d') >= date_format(?, '%Y%m%d')", params["beginTime"])
	}
	if params["endTime"] != "" {
		tx.Where("date_format(create_time,'%Y%m%d') <= date_format(?, '%Y%m%d')", params["endTime"])
	}
	var list []models.SysNotice
	err := tx.Order("notice_id desc").Find(&list).Error
	return list, err
}

// SelectNoticeById 主键查询公告
func (r *NoticeRepo) SelectNoticeById(noticeId int64) (*models.SysNotice, error) {
	var n models.SysNotice
	err := r.db.First(&n, noticeId).Error
	if err != nil {
		return nil, err
	}
	return &n, nil
}

// InsertNotice 新增公告
func (r *NoticeRepo) InsertNotice(n *models.SysNotice) (int64, error) {
	err := r.db.Create(n).Error
	return n.NoticeId, err
}

// UpdateNotice 修改公告（对应 SysNoticeMapper.updateNotice：动态列 + update_time=sysdate()，不改 remark）
func (r *NoticeRepo) UpdateNotice(n *models.SysNotice) (int64, error) {
	sets := []string{}
	args := []any{}
	if n.NoticeTitle != "" {
		sets = append(sets, "notice_title = ?")
		args = append(args, n.NoticeTitle)
	}
	if n.NoticeType != "" {
		sets = append(sets, "notice_type = ?")
		args = append(args, n.NoticeType)
	}
	if n.NoticeContent != "" {
		sets = append(sets, "notice_content = ?")
		args = append(args, n.NoticeContent)
	}
	if n.Status != "" {
		sets = append(sets, "status = ?")
		args = append(args, n.Status)
	}
	if n.UpdateBy != "" {
		sets = append(sets, "update_by = ?")
		args = append(args, n.UpdateBy)
	}
	sets = append(sets, "update_time = sysdate()")
	args = append(args, n.NoticeId)
	result := r.db.Exec("update sys_notice set "+strings.Join(sets, ", ")+" where notice_id = ?", args...)
	return result.RowsAffected, result.Error
}

// DeleteNoticeByIds 批量删除公告
func (r *NoticeRepo) DeleteNoticeByIds(ids []int64) error {
	return r.db.Delete(&models.SysNotice{}, ids).Error
}

// NoticeReadRepo 公告已读记录仓储（对应 SysNoticeReadMapper）
type NoticeReadRepo struct {
	db *gorm.DB
}

// NewNoticeReadRepo 构造
func NewNoticeReadRepo(db *gorm.DB) *NoticeReadRepo { return &NoticeReadRepo{db: db} }

// InsertNoticeRead 标记已读（对应 insertNoticeRead：insert ignore）
func (r *NoticeReadRepo) InsertNoticeRead(noticeId, userId int64) error {
	return r.db.Exec("insert ignore into sys_notice_read (notice_id, user_id, read_time) values (?, ?, ?)",
		noticeId, userId, time.Now()).Error
}

// InsertNoticeReadBatch 批量标记已读（对应 insertNoticeReadBatch）
func (r *NoticeReadRepo) InsertNoticeReadBatch(userId int64, noticeIds []int64) error {
	if len(noticeIds) == 0 {
		return nil
	}
	now := time.Now()
	for _, noticeId := range noticeIds {
		if err := r.db.Exec("insert ignore into sys_notice_read (notice_id, user_id, read_time) values (?, ?, ?)",
			noticeId, userId, now).Error; err != nil {
			return err
		}
	}
	return nil
}

// SelectUnreadCount 查询某用户未读公告数量（对应 selectUnreadCount）
func (r *NoticeReadRepo) SelectUnreadCount(userId int64) int64 {
	var count int64
	r.db.Raw(`select count(*) from sys_notice n
		where n.status = '0' and not exists (select 1 from sys_notice_read r where r.notice_id = n.notice_id and r.user_id = ?)`, userId).Scan(&count)
	return count
}

// SelectNoticeListWithReadStatus 查询公告列表并标记当前用户已读状态（对应 selectNoticeListWithReadStatus）
func (r *NoticeReadRepo) SelectNoticeListWithReadStatus(userId int64, limit int) ([]models.SysNotice, error) {
	var list []models.SysNotice
	err := r.db.Raw(`select n.notice_id, n.notice_title, n.notice_type, n.status, n.create_by, n.create_time,
			case when r.notice_id is not null then 1 else 0 end as is_read
		from sys_notice n
		left join sys_notice_read r on r.notice_id = n.notice_id and r.user_id = ?
		where n.status = '0'
		order by n.notice_id desc
		limit ?`, userId, limit).Scan(&list).Error
	return list, err
}

// SelectReadUsersByNoticeId 查询已阅读某公告的用户列表（对应 selectReadUsersByNoticeId）
func (r *NoticeReadRepo) SelectReadUsersByNoticeId(noticeId int64, searchValue string) ([]map[string]any, error) {
	sql := `select u.user_id as userId, u.user_name as userName, u.nick_name as nickName,
			d.dept_name as deptName, u.phonenumber as phonenumber, r.read_time as readTime
		from sys_notice_read r
		inner join sys_user u on u.user_id = r.user_id and u.del_flag = '0'
		left join sys_dept d on d.dept_id = u.dept_id
		where r.notice_id = ?`
	args := []any{noticeId}
	if searchValue != "" {
		sql += " and (u.user_name like ? or u.nick_name like ?)"
		args = append(args, "%"+searchValue+"%", "%"+searchValue+"%")
	}
	sql += " order by r.read_time desc"

	rows, err := r.db.Raw(sql, args...).Rows()
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	return scanRowsToMaps(rows)
}

// DeleteByNoticeIds 删除公告时清理已读记录（对应 deleteByNoticeIds）
func (r *NoticeReadRepo) DeleteByNoticeIds(noticeIds []int64) error {
	if len(noticeIds) == 0 {
		return nil
	}
	return r.db.Where("notice_id in ?", noticeIds).Delete(&models.SysNoticeRead{}).Error
}

// scanRowsToMaps 将查询结果转换为 map 列表（对应 resultType="java.util.Map"）
func scanRowsToMaps(rows *sql.Rows) ([]map[string]any, error) {
	columns, err := rows.Columns()
	if err != nil {
		return nil, err
	}
	result := make([]map[string]any, 0)
	for rows.Next() {
		values := make([]any, len(columns))
		ptrs := make([]any, len(columns))
		for i := range values {
			ptrs[i] = &values[i]
		}
		if err := rows.Scan(ptrs...); err != nil {
			return nil, err
		}
		item := make(map[string]any, len(columns))
		for i, col := range columns {
			v := values[i]
			if b, ok := v.([]byte); ok {
				item[col] = string(b)
			} else {
				item[col] = v
			}
		}
		result = append(result, item)
	}
	return result, nil
}

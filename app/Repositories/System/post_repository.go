// Package repositories 数据访问层。
// 对应 Java 版 SysPostMapper.xml。
package repositories

import (
	"strings"

	"gorm.io/gorm"

	"ruoyi/app/Support/page"

	models "ruoyi/app/Models/System"
)

// PostRepo 岗位仓储
type PostRepo struct {
	db *gorm.DB
}

// NewPostRepo 构造
func NewPostRepo(db *gorm.DB) *PostRepo { return &PostRepo{db: db} }

const selectPostVo = `select post_id, post_code, post_name, post_sort, status, create_by, create_time, remark
		from sys_post`

// SelectPostList 查询岗位信息集合（对应 selectPostList）
// pd 为 nil 时不分页
func (r *PostRepo) SelectPostList(q *models.SysPost, pd *page.Domain) ([]models.SysPost, int64, error) {
	sql := selectPostVo + " where 1 = 1"
	args := []any{}
	if q.PostCode != "" {
		sql += " and post_code like concat('%', ?, '%')"
		args = append(args, q.PostCode)
	}
	if q.Status != "" {
		sql += " and status = ?"
		args = append(args, q.Status)
	}
	if q.PostName != "" {
		sql += " and post_name like concat('%', ?, '%')"
		args = append(args, q.PostName)
	}
	var posts []models.SysPost
	total, err := listQuery(r.db, &posts, sql, args, "", pd)
	return posts, total, err
}

// SelectPostAll 查询所有岗位（对应 selectPostAll）
func (r *PostRepo) SelectPostAll() ([]models.SysPost, error) {
	var posts []models.SysPost
	err := r.db.Raw(selectPostVo).Scan(&posts).Error
	return posts, err
}

// SelectPostById 通过岗位ID查询岗位（对应 selectPostById）
func (r *PostRepo) SelectPostById(postId int64) (*models.SysPost, error) {
	var post models.SysPost
	err := r.db.Raw(selectPostVo+" where post_id = ?", postId).Scan(&post).Error
	if err != nil {
		return nil, err
	}
	if post.PostId == 0 {
		return nil, nil
	}
	return &post, nil
}

// SelectPostListByUserId 根据用户ID获取岗位选择框列表（对应 selectPostListByUserId）
func (r *PostRepo) SelectPostListByUserId(userId int64) ([]int64, error) {
	var postIds []int64
	err := r.db.Raw(`select p.post_id
		from sys_post p
		left join sys_user_post up on up.post_id = p.post_id
		left join sys_user u on u.user_id = up.user_id
		where u.user_id = ?`, userId).Scan(&postIds).Error
	return postIds, err
}

// SelectPostsByUserName 根据用户名查询岗位（对应 selectPostsByUserName）
func (r *PostRepo) SelectPostsByUserName(userName string) ([]models.SysPost, error) {
	var posts []models.SysPost
	err := r.db.Raw(`select p.post_id, p.post_name, p.post_code
		from sys_post p
		left join sys_user_post up on up.post_id = p.post_id
		left join sys_user u on u.user_id = up.user_id
		where u.user_name = ?`, userName).Scan(&posts).Error
	return posts, err
}

// CheckPostNameUnique 校验岗位名称是否唯一（对应 checkPostNameUnique）
func (r *PostRepo) CheckPostNameUnique(postName string) *models.SysPost {
	var post models.SysPost
	r.db.Raw(selectPostVo+" where post_name = ? limit 1", postName).Scan(&post)
	if post.PostId == 0 {
		return nil
	}
	return &post
}

// CheckPostCodeUnique 校验岗位编码是否唯一（对应 checkPostCodeUnique）
func (r *PostRepo) CheckPostCodeUnique(postCode string) *models.SysPost {
	var post models.SysPost
	r.db.Raw(selectPostVo+" where post_code = ? limit 1", postCode).Scan(&post)
	if post.PostId == 0 {
		return nil
	}
	return &post
}

// InsertPost 新增岗位（对应 insertPost，动态列插入）
func (r *PostRepo) InsertPost(post *models.SysPost) (int64, error) {
	cols := []string{}
	vals := []any{}
	if post.PostId != 0 {
		cols = append(cols, "post_id")
		vals = append(vals, post.PostId)
	}
	if post.PostCode != "" {
		cols = append(cols, "post_code")
		vals = append(vals, post.PostCode)
	}
	if post.PostName != "" {
		cols = append(cols, "post_name")
		vals = append(vals, post.PostName)
	}
	cols = append(cols, "post_sort")
	vals = append(vals, post.PostSort)
	if post.Status != "" {
		cols = append(cols, "status")
		vals = append(vals, post.Status)
	}
	if post.Remark != "" {
		cols = append(cols, "remark")
		vals = append(vals, post.Remark)
	}
	if post.CreateBy != "" {
		cols = append(cols, "create_by")
		vals = append(vals, post.CreateBy)
	}
	cols = append(cols, "create_time")

	placeholders := strings.TrimSuffix(strings.Repeat("?, ", len(vals)), ", ")
	sql := "insert into sys_post(" + strings.Join(cols, ", ") + ") values (" + placeholders + ", sysdate())"
	res := r.db.Exec(sql, vals...)
	if res.Error != nil {
		return 0, res.Error
	}
	return res.RowsAffected, nil
}

// UpdatePost 修改岗位（对应 updatePost，动态 set）
func (r *PostRepo) UpdatePost(post *models.SysPost) (int64, error) {
	sets := []string{}
	args := []any{}
	if post.PostCode != "" {
		sets = append(sets, "post_code = ?")
		args = append(args, post.PostCode)
	}
	if post.PostName != "" {
		sets = append(sets, "post_name = ?")
		args = append(args, post.PostName)
	}
	sets = append(sets, "post_sort = ?")
	args = append(args, post.PostSort)
	if post.Status != "" {
		sets = append(sets, "status = ?")
		args = append(args, post.Status)
	}
	if post.Remark != "" {
		sets = append(sets, "remark = ?")
		args = append(args, post.Remark)
	}
	if post.UpdateBy != "" {
		sets = append(sets, "update_by = ?")
		args = append(args, post.UpdateBy)
	}
	if len(sets) == 0 {
		return 0, nil
	}
	sets = append(sets, "update_time = sysdate()")
	sql := "update sys_post set " + strings.Join(sets, ", ") + " where post_id = ?"
	args = append(args, post.PostId)
	res := r.db.Exec(sql, args...)
	if res.Error != nil {
		return 0, res.Error
	}
	return res.RowsAffected, nil
}

// DeletePostById 通过岗位ID删除岗位（对应 deletePostById，物理删除）
func (r *PostRepo) DeletePostById(postId int64) (int64, error) {
	res := r.db.Exec("delete from sys_post where post_id = ?", postId)
	return res.RowsAffected, res.Error
}

// DeletePostByIds 批量删除岗位（对应 deletePostByIds，物理删除）
func (r *PostRepo) DeletePostByIds(postIds []int64) (int64, error) {
	if len(postIds) == 0 {
		return 0, nil
	}
	res := r.db.Exec("delete from sys_post where post_id in ("+placeholders(len(postIds))+")", int64s(postIds)...)
	return res.RowsAffected, res.Error
}

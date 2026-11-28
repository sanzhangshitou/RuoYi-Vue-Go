// Package services 业务逻辑层。
// 本文件对应 Java 版 com.ruoyi.system.service.impl.SysPostServiceImpl。
package services

import (
	"fmt"

	"ruoyi/app/Support/exception"
	"ruoyi/app/Support/page"

	models "ruoyi/app/Models/System"
	repos "ruoyi/app/Repositories/System"
)

// SysPostService 岗位业务（对应 SysPostServiceImpl）
type SysPostService struct {
	postRepo *repos.PostRepo
	userRepo *repos.UserRepo
}

// NewSysPostService 构造
func NewSysPostService() *SysPostService {
	db := newDB()
	return &SysPostService{
		postRepo: repos.NewPostRepo(db),
		userRepo: repos.NewUserRepo(db),
	}
}

// SelectPostList 查询岗位信息集合（对应 selectPostList）
// pd 为 nil 时不分页
func (s *SysPostService) SelectPostList(post *models.SysPost, pd *page.Domain) ([]models.SysPost, int64, error) {
	return s.postRepo.SelectPostList(post, pd)
}

// SelectPostAll 查询所有岗位（对应 selectPostAll）
func (s *SysPostService) SelectPostAll() ([]models.SysPost, error) {
	return s.postRepo.SelectPostAll()
}

// SelectPostById 通过岗位ID查询岗位（对应 selectPostById）
func (s *SysPostService) SelectPostById(postId int64) (*models.SysPost, error) {
	return s.postRepo.SelectPostById(postId)
}

// SelectPostListByUserId 根据用户ID获取岗位选择框列表（对应 selectPostListByUserId）
func (s *SysPostService) SelectPostListByUserId(userId int64) ([]int64, error) {
	return s.postRepo.SelectPostListByUserId(userId)
}

// CheckPostNameUnique 校验岗位名称是否唯一（对应 checkPostNameUnique）
func (s *SysPostService) CheckPostNameUnique(post *models.SysPost) bool {
	postId := post.PostId
	if postId == 0 {
		postId = -1
	}
	info := s.postRepo.CheckPostNameUnique(post.PostName)
	if info != nil && info.PostId != postId {
		return false
	}
	return true
}

// CheckPostCodeUnique 校验岗位编码是否唯一（对应 checkPostCodeUnique）
func (s *SysPostService) CheckPostCodeUnique(post *models.SysPost) bool {
	postId := post.PostId
	if postId == 0 {
		postId = -1
	}
	info := s.postRepo.CheckPostCodeUnique(post.PostCode)
	if info != nil && info.PostId != postId {
		return false
	}
	return true
}

// CountUserPostById 通过岗位ID查询岗位使用数量（对应 countUserPostById）
func (s *SysPostService) CountUserPostById(postId int64) int {
	return s.userRepo.CountUserPostById(postId)
}

// DeletePostById 删除岗位信息（对应 deletePostById）
func (s *SysPostService) DeletePostById(postId int64) (int64, error) {
	return s.postRepo.DeletePostById(postId)
}

// DeletePostByIds 批量删除岗位信息（对应 deletePostByIds）
func (s *SysPostService) DeletePostByIds(postIds []int64) (int64, error) {
	for _, postId := range postIds {
		post, _ := s.SelectPostById(postId)
		if s.CountUserPostById(postId) > 0 {
			postName := ""
			if post != nil {
				postName = post.PostName
			}
			panic(exception.NewBizError(fmt.Sprintf("%s已分配,不能删除", postName)))
		}
	}
	return s.postRepo.DeletePostByIds(postIds)
}

// InsertPost 新增保存岗位信息（对应 insertPost）
func (s *SysPostService) InsertPost(post *models.SysPost) (int64, error) {
	return s.postRepo.InsertPost(post)
}

// UpdatePost 修改保存岗位信息（对应 updatePost）
func (s *SysPostService) UpdatePost(post *models.SysPost) (int64, error) {
	return s.postRepo.UpdatePost(post)
}

// ValidatePost 岗位字段校验（对应 SysPost 上的 Bean Validation 注解）
func (s *SysPostService) ValidatePost(post *models.SysPost) {
	if post.PostCode == "" {
		panic(exception.NewBizError("岗位编码不能为空"))
	}
	if utf8Len(post.PostCode) > 64 {
		panic(exception.NewBizError("岗位编码长度不能超过64个字符"))
	}
	if post.PostName == "" {
		panic(exception.NewBizError("岗位名称不能为空"))
	}
	if utf8Len(post.PostName) > 50 {
		panic(exception.NewBizError("岗位名称长度不能超过50个字符"))
	}
}

// ---------------- 导出转换（对应 @Excel 注解与 readConverterExp 字典转换） ----------------

// 岗位状态字典转换（对应 @Excel readConverterExp）
var postStatusExportMap = map[string]string{"0": "正常", "1": "停用"}

// PostExportRow 岗位导出行（对应 SysPost 的 @Excel 导出列，含字典转换）
type PostExportRow struct {
	PostId   int64  `excel:"岗位序号"`
	PostCode string `excel:"岗位编码"`
	PostName string `excel:"岗位名称"`
	PostSort int    `excel:"岗位排序"`
	Status   string `excel:"状态"`
}

// BuildPostExportRows 构建岗位导出数据（对应 ExcelUtil.exportExcel 的数据转换）
func (s *SysPostService) BuildPostExportRows(list []models.SysPost) []PostExportRow {
	rows := make([]PostExportRow, 0, len(list))
	for _, post := range list {
		status := post.Status
		if v, ok := postStatusExportMap[status]; ok {
			status = v
		}
		rows = append(rows, PostExportRow{
			PostId:   post.PostId,
			PostCode: post.PostCode,
			PostName: post.PostName,
			PostSort: post.PostSort,
			Status:   status,
		})
	}
	return rows
}

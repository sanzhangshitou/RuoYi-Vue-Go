// Package services 业务逻辑层。
// 本文件对应 Java 版 com.ruoyi.system.service.impl.SysUserServiceImpl。
package services

import (
	"fmt"
	"strconv"
	"strings"

	"gorm.io/gorm"

	"ruoyi/app/Support/exception"
	"ruoyi/app/Support/page"
	"ruoyi/app/Support/text"

	models "ruoyi/app/Models/System"
	repos "ruoyi/app/Repositories/System"
)

// SysUserService 用户业务（对应 SysUserServiceImpl）
type SysUserService struct {
	db       *gorm.DB
	userRepo *repos.UserRepo
	roleRepo *repos.RoleRepo
	deptRepo *repos.DeptRepo
	postRepo *repos.PostRepo
}

// NewSysUserService 构造
func NewSysUserService() *SysUserService {
	db := newDB()
	return &SysUserService{
		db:       db,
		userRepo: repos.NewUserRepo(db),
		roleRepo: repos.NewRoleRepo(db),
		deptRepo: repos.NewDeptRepo(db),
		postRepo: repos.NewPostRepo(db),
	}
}

// SelectUserList 根据条件分页查询用户列表（对应 selectUserList，@DataScope(deptAlias="d", userAlias="u")）
// loginUser 为当前登录用户；pd 为 nil 时不分页
func (s *SysUserService) SelectUserList(user *models.SysUser, loginUser *models.SysUser, pd *page.Domain) ([]models.SysUser, int64, error) {
	dataScope := buildDataScope(loginUser, "d", "u")
	return s.userRepo.SelectUserList(user, dataScope, pd)
}

// SelectAllocatedList 根据条件分页查询已分配用户角色列表（对应 selectAllocatedList）
func (s *SysUserService) SelectAllocatedList(user *models.SysUser, loginUser *models.SysUser, pd *page.Domain) ([]models.SysUser, int64, error) {
	dataScope := buildDataScope(loginUser, "d", "u")
	return s.userRepo.SelectAllocatedList(user, dataScope, pd)
}

// SelectUnallocatedList 根据条件分页查询未分配用户角色列表（对应 selectUnallocatedList）
func (s *SysUserService) SelectUnallocatedList(user *models.SysUser, loginUser *models.SysUser, pd *page.Domain) ([]models.SysUser, int64, error) {
	dataScope := buildDataScope(loginUser, "d", "u")
	return s.userRepo.SelectUnallocatedList(user, dataScope, pd)
}

// SelectUserByUserName 通过用户名查询用户（对应 selectUserByUserName）
func (s *SysUserService) SelectUserByUserName(userName string) (*models.SysUser, error) {
	return s.userRepo.SelectUserByUserName(userName)
}

// SelectUserById 通过用户ID查询用户（对应 selectUserById）
func (s *SysUserService) SelectUserById(userId int64) (*models.SysUser, error) {
	return s.userRepo.SelectUserById(userId)
}

// SelectUserRoleGroup 查询用户所属角色组（对应 selectUserRoleGroup）
func (s *SysUserService) SelectUserRoleGroup(userName string) string {
	roles, err := s.roleRepo.SelectRolesByUserName(userName)
	if err != nil || len(roles) == 0 {
		return ""
	}
	names := make([]string, 0, len(roles))
	for _, role := range roles {
		names = append(names, role.RoleName)
	}
	return strings.Join(names, ",")
}

// SelectUserPostGroup 查询用户所属岗位组（对应 selectUserPostGroup）
func (s *SysUserService) SelectUserPostGroup(userName string) string {
	posts, err := s.postRepo.SelectPostsByUserName(userName)
	if err != nil || len(posts) == 0 {
		return ""
	}
	names := make([]string, 0, len(posts))
	for _, post := range posts {
		names = append(names, post.PostName)
	}
	return strings.Join(names, ",")
}

// CheckUserNameUnique 校验用户名称是否唯一（对应 checkUserNameUnique）
func (s *SysUserService) CheckUserNameUnique(user *models.SysUser) bool {
	userId := user.UserId
	if userId == 0 {
		userId = -1
	}
	info := s.userRepo.CheckUserNameUnique(user.UserName)
	if info != nil && info.UserId != userId {
		return false
	}
	return true
}

// CheckPhoneUnique 校验手机号码是否唯一（对应 checkPhoneUnique）
func (s *SysUserService) CheckPhoneUnique(user *models.SysUser) bool {
	userId := user.UserId
	if userId == 0 {
		userId = -1
	}
	info := s.userRepo.CheckPhoneUnique(user.Phonenumber)
	if info != nil && info.UserId != userId {
		return false
	}
	return true
}

// CheckEmailUnique 校验email是否唯一（对应 checkEmailUnique）
func (s *SysUserService) CheckEmailUnique(user *models.SysUser) bool {
	userId := user.UserId
	if userId == 0 {
		userId = -1
	}
	info := s.userRepo.CheckEmailUnique(user.Email)
	if info != nil && info.UserId != userId {
		return false
	}
	return true
}

// CheckUserAllowed 校验用户是否允许操作（对应 checkUserAllowed）
func (s *SysUserService) CheckUserAllowed(user *models.SysUser) {
	if user.UserId != 0 && user.IsAdmin() {
		panic(exception.NewBizError("不允许操作超级管理员用户"))
	}
}

// CheckUserDataScope 校验用户是否有数据权限（对应 checkUserDataScope）
func (s *SysUserService) CheckUserDataScope(userId int64, loginUser *models.SysUser) {
	if !loginUser.IsAdmin() {
		users, _, _ := s.SelectUserList(&models.SysUser{UserId: userId}, loginUser, nil)
		if len(users) == 0 {
			panic(exception.NewBizError("没有权限访问用户数据！"))
		}
	}
}

// ValidateUser 用户字段校验（对应 SysUser 上的 Bean Validation 注解，
// add/edit 的 @Validated 与 import 的 BeanValidators.validateWithException 共用）
func (s *SysUserService) ValidateUser(user *models.SysUser) {
	if user.UserName == "" {
		panic(exception.NewBizError("用户账号不能为空"))
	}
	if utf8Len(user.UserName) > 30 {
		panic(exception.NewBizError("用户账号长度不能超过30个字符"))
	}
	if utf8Len(user.NickName) > 30 {
		panic(exception.NewBizError("用户昵称长度不能超过30个字符"))
	}
	if user.Email != "" && !text.EmailValid(user.Email) {
		panic(exception.NewBizError("邮箱格式不正确"))
	}
	if utf8Len(user.Email) > 50 {
		panic(exception.NewBizError("邮箱长度不能超过50个字符"))
	}
	if utf8Len(user.Phonenumber) > 11 {
		panic(exception.NewBizError("手机号码长度不能超过11个字符"))
	}
}

// utf8Len 字符长度（按字符数而非字节数，对应 String.length 的中文语义）
func utf8Len(s string) int {
	return len([]rune(s))
}

// InsertUser 新增保存用户信息（对应 insertUser，事务）
func (s *SysUserService) InsertUser(user *models.SysUser) (int64, error) {
	var rows int64
	err := s.db.Transaction(func(tx *gorm.DB) error {
		userRepo := repos.NewUserRepo(tx)
		// 新增用户信息
		r, err := userRepo.InsertUser(user)
		if err != nil {
			return err
		}
		rows = r
		// 新增用户岗位关联
		if _, err := userRepo.BatchUserPost(user.UserId, user.PostIds); err != nil {
			return err
		}
		// 新增用户与角色管理
		if _, err := userRepo.BatchUserRole(user.UserId, user.RoleIds); err != nil {
			return err
		}
		return nil
	})
	return rows, err
}

// UpdateUser 修改保存用户信息（对应 updateUser，事务）
func (s *SysUserService) UpdateUser(user *models.SysUser) (int64, error) {
	var rows int64
	err := s.db.Transaction(func(tx *gorm.DB) error {
		userRepo := repos.NewUserRepo(tx)
		// 删除用户与角色关联
		if err := userRepo.DeleteUserRoleByUserId(user.UserId); err != nil {
			return err
		}
		// 新增用户与角色管理
		if _, err := userRepo.BatchUserRole(user.UserId, user.RoleIds); err != nil {
			return err
		}
		// 删除用户与岗位关联
		if err := userRepo.DeleteUserPostByUserId(user.UserId); err != nil {
			return err
		}
		// 新增用户与岗位管理
		if _, err := userRepo.BatchUserPost(user.UserId, user.PostIds); err != nil {
			return err
		}
		r, err := userRepo.UpdateUser(user)
		if err != nil {
			return err
		}
		rows = r
		return nil
	})
	return rows, err
}

// InsertUserAuth 用户授权角色（对应 insertUserAuth，事务）
func (s *SysUserService) InsertUserAuth(userId int64, roleIds []int64) error {
	return s.db.Transaction(func(tx *gorm.DB) error {
		userRepo := repos.NewUserRepo(tx)
		if err := userRepo.DeleteUserRoleByUserId(userId); err != nil {
			return err
		}
		_, err := userRepo.BatchUserRole(userId, roleIds)
		return err
	})
}

// UpdateUserStatus 修改用户状态（对应 updateUserStatus）
func (s *SysUserService) UpdateUserStatus(user *models.SysUser) (int64, error) {
	return s.userRepo.UpdateUserStatus(user.UserId, user.Status)
}

// ResetPwd 重置用户密码（对应 resetPwd）
func (s *SysUserService) ResetPwd(user *models.SysUser) (int64, error) {
	return s.userRepo.ResetUserPwd(user.UserId, user.Password)
}

// ResetUserPwd 重置用户密码（对应 resetUserPwd）
func (s *SysUserService) ResetUserPwd(userId int64, password string) (int64, error) {
	return s.userRepo.ResetUserPwd(userId, password)
}

// UpdateUserProfile 修改用户个人信息（对应 updateUserProfile）
func (s *SysUserService) UpdateUserProfile(user *models.SysUser) (int64, error) {
	return s.userRepo.UpdateUserProfile(user)
}

// UpdateUserAvatar 修改用户头像（对应 updateUserAvatar）
func (s *SysUserService) UpdateUserAvatar(userId int64, avatar string) (int64, error) {
	return s.userRepo.UpdateUserAvatar(userId, avatar)
}

// DeleteUserById 通过用户ID删除用户（对应 deleteUserById，事务）
func (s *SysUserService) DeleteUserById(userId int64) (int64, error) {
	var rows int64
	err := s.db.Transaction(func(tx *gorm.DB) error {
		userRepo := repos.NewUserRepo(tx)
		// 删除用户与角色关联
		if err := userRepo.DeleteUserRoleByUserId(userId); err != nil {
			return err
		}
		// 删除用户与岗位关联
		if err := userRepo.DeleteUserPostByUserId(userId); err != nil {
			return err
		}
		r, err := userRepo.DeleteUserById(userId)
		if err != nil {
			return err
		}
		rows = r
		return nil
	})
	return rows, err
}

// DeleteUserByIds 批量删除用户信息（对应 deleteUserByIds，事务）
func (s *SysUserService) DeleteUserByIds(userIds []int64, loginUser *models.SysUser) (int64, error) {
	for _, userId := range userIds {
		s.CheckUserAllowed(&models.SysUser{UserId: userId})
		s.CheckUserDataScope(userId, loginUser)
	}
	var rows int64
	err := s.db.Transaction(func(tx *gorm.DB) error {
		userRepo := repos.NewUserRepo(tx)
		// 删除用户与角色关联
		if err := userRepo.DeleteUserRole(userIds); err != nil {
			return err
		}
		// 删除用户与岗位关联
		if err := userRepo.DeleteUserPost(userIds); err != nil {
			return err
		}
		r, err := userRepo.DeleteUserByIds(userIds)
		if err != nil {
			return err
		}
		rows = r
		return nil
	})
	return rows, err
}

// ImportUser 导入用户数据（对应 importUser）
// loginUser 为当前登录用户（用于数据权限校验）
func (s *SysUserService) ImportUser(userList []models.SysUser, isUpdateSupport bool, operName string, loginUser *models.SysUser) string {
	if len(userList) == 0 {
		panic(exception.NewBizError("导入用户数据不能为空！"))
	}
	successNum := 0
	failureNum := 0
	successMsg := strings.Builder{}
	failureMsg := strings.Builder{}
	deptSvc := NewSysDeptService()
	for i := range userList {
		user := &userList[i]
		func() {
			// 捕获单条数据的校验/权限异常，记录为导入失败（对应 Java try/catch）
			defer func() {
				if r := recover(); r != nil {
					failureNum++
					failureMsg.WriteString("<br/>" + strconv.Itoa(failureNum) + "、账号 " + user.UserName + " 导入失败：" + panicMessage(r))
				}
			}()
			// 验证是否存在这个用户
			u, _ := s.userRepo.SelectUserByUserName(user.UserName)
			if u == nil {
				s.ValidateUser(user)
				deptSvc.CheckDeptDataScope(derefInt64(user.DeptId), loginUser)
				password := ConfigServiceInstance().SelectConfigByKey("sys.user.initPassword")
				user.Password = encryptPassword(password)
				user.CreateBy = operName
				_, _ = s.userRepo.InsertUser(user)
				successNum++
				successMsg.WriteString("<br/>" + strconv.Itoa(successNum) + "、账号 " + user.UserName + " 导入成功")
			} else if isUpdateSupport {
				s.ValidateUser(user)
				s.CheckUserAllowed(u)
				s.CheckUserDataScope(u.UserId, loginUser)
				deptSvc.CheckDeptDataScope(derefInt64(user.DeptId), loginUser)
				user.UserId = u.UserId
				user.DeptId = u.DeptId
				user.UpdateBy = operName
				_, _ = s.userRepo.UpdateUser(user)
				successNum++
				successMsg.WriteString("<br/>" + strconv.Itoa(successNum) + "、账号 " + user.UserName + " 更新成功")
			} else {
				failureNum++
				failureMsg.WriteString("<br/>" + strconv.Itoa(failureNum) + "、账号 " + user.UserName + " 已存在")
			}
		}()
	}
	if failureNum > 0 {
		msg := "很抱歉，导入失败！共 " + strconv.Itoa(failureNum) + " 条数据格式不正确，错误如下：" + failureMsg.String()
		panic(exception.NewBizError(msg))
	}
	return "恭喜您，数据已全部导入成功！共 " + strconv.Itoa(successNum) + " 条，数据如下：" + successMsg.String()
}

// panicMessage 提取 panic 的错误消息（对应 e.getMessage()）
func panicMessage(r any) string {
	if be, ok := r.(*exception.BizError); ok {
		return be.Msg
	}
	if err, ok := r.(error); ok {
		return err.Error()
	}
	return fmt.Sprintf("%v", r)
}

// ---------------- 导入/导出转换（对应 @Excel 注解与 readConverterExp 字典转换） ----------------

// UserImportRow 用户导入行（对应 SysUser 的 @Excel 导入列，type=IMPORT/ALL）
type UserImportRow struct {
	DeptId      int64  `excel:"部门编号"`
	UserName    string `excel:"登录名称"`
	NickName    string `excel:"用户名称"`
	Email       string `excel:"用户邮箱"`
	Phonenumber string `excel:"手机号码"`
	Sex         string `excel:"用户性别"`
	Status      string `excel:"账号状态"`
}

// ToSysUser 转为用户实体（含字典反向转换：男/女/未知、正常/停用）
func (row UserImportRow) ToSysUser() models.SysUser {
	user := models.SysUser{
		UserName:    row.UserName,
		NickName:    row.NickName,
		Email:       row.Email,
		Phonenumber: row.Phonenumber,
		Sex:         reverseSex(row.Sex),
		Status:      reverseUserStatus(row.Status),
	}
	if row.DeptId != 0 {
		deptId := row.DeptId
		user.DeptId = &deptId
	}
	return user
}

// 用户性别/账号状态字典转换（对应 @Excel readConverterExp）
var (
	sexExportMap        = map[string]string{"0": "男", "1": "女", "2": "未知"}
	sexImportMap        = map[string]string{"男": "0", "女": "1", "未知": "2"}
	userStatusExportMap = map[string]string{"0": "正常", "1": "停用"}
	userStatusImportMap = map[string]string{"正常": "0", "停用": "1"}
)

// convertSex 性别字典转换（导出）
func convertSex(sex string) string {
	if v, ok := sexExportMap[sex]; ok {
		return v
	}
	return sex
}

// reverseSex 性别字典反向转换（导入）
func reverseSex(sex string) string {
	if v, ok := sexImportMap[sex]; ok {
		return v
	}
	return sex
}

// convertUserStatus 账号状态字典转换（导出）
func convertUserStatus(status string) string {
	if v, ok := userStatusExportMap[status]; ok {
		return v
	}
	return status
}

// reverseUserStatus 账号状态字典反向转换（导入）
func reverseUserStatus(status string) string {
	if v, ok := userStatusImportMap[status]; ok {
		return v
	}
	return status
}

// UserExportRow 用户导出行（对应 SysUser 的 @Excel 导出列，含字典转换）
type UserExportRow struct {
	UserId      int64  `excel:"用户序号"`
	UserName    string `excel:"登录名称"`
	NickName    string `excel:"用户名称"`
	Email       string `excel:"用户邮箱"`
	Phonenumber string `excel:"手机号码"`
	Sex         string `excel:"用户性别"`
	Status      string `excel:"账号状态"`
	LoginIp     string `excel:"最后登录IP"`
	LoginDate   string `excel:"最后登录时间"`
}

// BuildUserExportRows 构建用户导出数据（对应 ExcelUtil.exportExcel 的数据转换）
func (s *SysUserService) BuildUserExportRows(list []models.SysUser) []UserExportRow {
	rows := make([]UserExportRow, 0, len(list))
	for _, user := range list {
		loginDate := ""
		if user.LoginDate != nil {
			loginDate = user.LoginDate.Format("2006-01-02 15:04:05")
		}
		rows = append(rows, UserExportRow{
			UserId:      user.UserId,
			UserName:    user.UserName,
			NickName:    user.NickName,
			Email:       user.Email,
			Phonenumber: user.Phonenumber,
			Sex:         convertSex(user.Sex),
			Status:      convertUserStatus(user.Status),
			LoginIp:     user.LoginIp,
			LoginDate:   loginDate,
		})
	}
	return rows
}

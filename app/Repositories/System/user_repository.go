// Package repositories 数据访问层（对应 Java 版 SysUserMapper + SysUserMapper.xml + SysUserRoleMapper + SysUserPostMapper）。
package repositories

import (
	"strings"

	"gorm.io/gorm"

	"ruoyi/app/Support/page"

	models "ruoyi/app/Models/System"
)

// UserRepo 用户仓储
type UserRepo struct {
	db *gorm.DB
}

// NewUserRepo 构造
func NewUserRepo(db *gorm.DB) *UserRepo { return &UserRepo{db: db} }

// userJoinRow 对应 selectUserVo 的多表联查行结构
type userJoinRow struct {
	UserId        int64        `gorm:"column:user_id"`
	DeptId        *int64       `gorm:"column:dept_id"`
	UserName      string       `gorm:"column:user_name"`
	NickName      string       `gorm:"column:nick_name"`
	Email         string       `gorm:"column:email"`
	Avatar        string       `gorm:"column:avatar"`
	Phonenumber   string       `gorm:"column:phonenumber"`
	Password      string       `gorm:"column:password"`
	Sex           string       `gorm:"column:sex"`
	Status        string       `gorm:"column:status"`
	DelFlag       string       `gorm:"column:del_flag"`
	LoginIp       string       `gorm:"column:login_ip"`
	LoginDate     *models.Time `gorm:"column:login_date"`
	PwdUpdateDate *models.Time `gorm:"column:pwd_update_date"`
	CreateBy      string       `gorm:"column:create_by"`
	CreateTime    *models.Time `gorm:"column:create_time"`
	UpdateBy      string       `gorm:"column:update_by"`
	UpdateTime    *models.Time `gorm:"column:update_time"`
	Remark        string       `gorm:"column:remark"`
	// dept
	ParentId   int64  `gorm:"column:parent_id"`
	Ancestors  string `gorm:"column:ancestors"`
	DeptName   string `gorm:"column:dept_name"`
	OrderNum   int    `gorm:"column:order_num"`
	Leader     string `gorm:"column:leader"`
	DeptStatus string `gorm:"column:dept_status"`
	// role
	RoleId     *int64 `gorm:"column:role_id"`
	RoleName   string `gorm:"column:role_name"`
	RoleKey    string `gorm:"column:role_key"`
	RoleSort   int    `gorm:"column:role_sort"`
	DataScope  string `gorm:"column:data_scope"`
	RoleStatus string `gorm:"column:role_status"`
}

const selectUserVo = `select u.user_id, u.dept_id, u.user_name, u.nick_name, u.email, u.avatar, u.phonenumber, u.password, u.sex, u.status, u.del_flag, u.login_ip, u.login_date, u.pwd_update_date, u.create_by, u.create_time, u.update_by, u.update_time, u.remark,
		d.dept_id, d.parent_id, d.ancestors, d.dept_name, d.order_num, d.leader, d.status as dept_status,
		r.role_id, r.role_name, r.role_key, r.role_sort, r.data_scope, r.status as role_status
		from sys_user u
		left join sys_dept d on u.dept_id = d.dept_id
		left join sys_user_role ur on u.user_id = ur.user_id
		left join sys_role r on r.role_id = ur.role_id`

// rowsToUser 将联查行组装为用户（含部门/角色）
func rowsToUser(rows []userJoinRow) *models.SysUser {
	if len(rows) == 0 {
		return nil
	}
	first := rows[0]
	user := &models.SysUser{
		UserId:        first.UserId,
		DeptId:        first.DeptId,
		UserName:      first.UserName,
		NickName:      first.NickName,
		UserType:      "00",
		Email:         first.Email,
		Avatar:        first.Avatar,
		Phonenumber:   first.Phonenumber,
		Password:      first.Password,
		Sex:           first.Sex,
		Status:        first.Status,
		DelFlag:       first.DelFlag,
		LoginIp:       first.LoginIp,
		LoginDate:     first.LoginDate,
		PwdUpdateDate: first.PwdUpdateDate,
		Base: models.Base{
			CreateBy:   first.CreateBy,
			CreateTime: first.CreateTime,
			UpdateBy:   first.UpdateBy,
			UpdateTime: first.UpdateTime,
			Remark:     first.Remark,
		},
	}
	if first.DeptId != nil {
		user.Dept = &models.SysDept{
			DeptId:    *first.DeptId,
			ParentId:  first.ParentId,
			Ancestors: first.Ancestors,
			DeptName:  first.DeptName,
			OrderNum:  first.OrderNum,
			Leader:    first.Leader,
			Status:    first.DeptStatus,
		}
	}
	// 角色集合（去重）
	seen := map[int64]bool{}
	for _, rw := range rows {
		if rw.RoleId != nil && !seen[*rw.RoleId] {
			seen[*rw.RoleId] = true
			user.Roles = append(user.Roles, models.SysRole{
				RoleId:    *rw.RoleId,
				RoleName:  rw.RoleName,
				RoleKey:   rw.RoleKey,
				RoleSort:  rw.RoleSort,
				DataScope: rw.DataScope,
				Status:    rw.RoleStatus,
			})
		}
	}
	return user
}

// SelectUserByUserName 根据用户名查询用户（含部门与角色，对应 selectUserByUserName）
func (r *UserRepo) SelectUserByUserName(userName string) (*models.SysUser, error) {
	var rows []userJoinRow
	err := r.db.Raw(selectUserVo+" where u.user_name = ? and u.del_flag = '0'", userName).Scan(&rows).Error
	if err != nil {
		return nil, err
	}
	return rowsToUser(rows), nil
}

// SelectUserById 根据用户ID查询用户（对应 selectUserById）
func (r *UserRepo) SelectUserById(userId int64) (*models.SysUser, error) {
	var rows []userJoinRow
	err := r.db.Raw(selectUserVo+" where u.user_id = ?", userId).Scan(&rows).Error
	if err != nil {
		return nil, err
	}
	return rowsToUser(rows), nil
}

// UpdateLoginInfo 更新用户登录信息（对应 updateLoginInfo）
func (r *UserRepo) UpdateLoginInfo(userId int64, ip string, loginDate interface{}) error {
	return r.db.Exec("update sys_user set login_ip = ?, login_date = ? where user_id = ?",
		ip, loginDate, userId).Error
}

// UpdatePwdUpdateDate 更新密码最后更新时间
func (r *UserRepo) UpdatePwdUpdateDate(userId int64, t interface{}) error {
	return r.db.Exec("update sys_user set pwd_update_date = ? where user_id = ?", t, userId).Error
}

// RegisterUser 注册用户（对应 SysUserServiceImpl.registerUser：默认部门100? 无——直接插入用户）
func (r *UserRepo) RegisterUser(user *models.SysUser) error {
	return r.db.Exec(`insert into sys_user (user_name, nick_name, password, status, del_flag, create_by, create_time, pwd_update_date, remark)
		values (?, ?, ?, '0', '0', ?, now(), ?, ?)`,
		user.UserName, user.NickName, user.Password, user.UserName, user.PwdUpdateDate, user.Remark).Error
}

// UpdateUserProfile 修改用户个人信息（对应 updateUserProfile：仅昵称/邮箱/手机号/性别）
func (r *UserRepo) UpdateUserProfile(user *models.SysUser) (int64, error) {
	result := r.db.Exec(`update sys_user set nick_name = ?, email = ?, phonenumber = ?, sex = ?, update_time = now() where user_id = ?`,
		user.NickName, user.Email, user.Phonenumber, user.Sex, user.UserId)
	return result.RowsAffected, result.Error
}

// UpdateUserAvatar 修改用户头像（对应 updateUserAvatar）
func (r *UserRepo) UpdateUserAvatar(userId int64, avatar string) (int64, error) {
	result := r.db.Exec("update sys_user set avatar = ? where user_id = ?", avatar, userId)
	return result.RowsAffected, result.Error
}

// ---------------- 用户管理 CRUD（对应 selectUserList / insertUser / updateUser / deleteUser* ----------------

// userListRow 用户列表查询行（对应 selectUserList 的 select 列）
type userListRow struct {
	UserId      int64        `gorm:"column:user_id"`
	DeptId      *int64       `gorm:"column:dept_id"`
	NickName    string       `gorm:"column:nick_name"`
	UserName    string       `gorm:"column:user_name"`
	Email       string       `gorm:"column:email"`
	Avatar      string       `gorm:"column:avatar"`
	Phonenumber string       `gorm:"column:phonenumber"`
	Sex         string       `gorm:"column:sex"`
	Status      string       `gorm:"column:status"`
	DelFlag     string       `gorm:"column:del_flag"`
	LoginIp     string       `gorm:"column:login_ip"`
	LoginDate   *models.Time `gorm:"column:login_date"`
	CreateBy    string       `gorm:"column:create_by"`
	CreateTime  *models.Time `gorm:"column:create_time"`
	Remark      string       `gorm:"column:remark"`
	DeptName    string       `gorm:"column:dept_name"`
	Leader      string       `gorm:"column:leader"`
}

func (row userListRow) toModel() models.SysUser {
	u := models.SysUser{
		UserId:      row.UserId,
		DeptId:      row.DeptId,
		UserName:    row.UserName,
		NickName:    row.NickName,
		Email:       row.Email,
		Avatar:      row.Avatar,
		Phonenumber: row.Phonenumber,
		Sex:         row.Sex,
		Status:      row.Status,
		DelFlag:     row.DelFlag,
		LoginIp:     row.LoginIp,
		LoginDate:   row.LoginDate,
		Base: models.Base{
			CreateBy:   row.CreateBy,
			CreateTime: row.CreateTime,
			Remark:     row.Remark,
		},
	}
	if row.DeptId != nil {
		// 部门对象（对应 resultMap dept 关联，仅 dept_name/leader 有值）
		u.Dept = &models.SysDept{DeptId: *row.DeptId, DeptName: row.DeptName, Leader: row.Leader}
	}
	return u
}

// paramOf 读取 params 附加参数（对应 BaseEntity.params.get）
func paramOf(params map[string]any, key string) string {
	if params == nil {
		return ""
	}
	v, _ := params[key].(string)
	return v
}

// SelectUserList 根据条件分页查询用户列表（对应 selectUserList）
// dataScope 为数据权限 SQL 片段（对应 ${params.dataScope}）；pd 为 nil 时不分页
func (r *UserRepo) SelectUserList(q *models.SysUser, dataScope string, pd *page.Domain) ([]models.SysUser, int64, error) {
	sql := `select u.user_id, u.dept_id, u.nick_name, u.user_name, u.email, u.avatar, u.phonenumber, u.sex, u.status, u.del_flag, u.login_ip, u.login_date, u.create_by, u.create_time, u.remark, d.dept_name, d.leader
		from sys_user u
		left join sys_dept d on u.dept_id = d.dept_id
		where u.del_flag = '0'`
	args := []any{}
	if q.UserId != 0 {
		sql += " and u.user_id = ?"
		args = append(args, q.UserId)
	}
	if q.UserName != "" {
		sql += " and u.user_name like concat('%', ?, '%')"
		args = append(args, q.UserName)
	}
	if q.Status != "" {
		sql += " and u.status = ?"
		args = append(args, q.Status)
	}
	if q.Phonenumber != "" {
		sql += " and u.phonenumber like concat('%', ?, '%')"
		args = append(args, q.Phonenumber)
	}
	if beginTime := paramOf(q.Params, "beginTime"); beginTime != "" {
		sql += " and date_format(u.create_time,'%Y%m%d') >= date_format(?,'%Y%m%d')"
		args = append(args, beginTime)
	}
	if endTime := paramOf(q.Params, "endTime"); endTime != "" {
		sql += " and date_format(u.create_time,'%Y%m%d') <= date_format(?,'%Y%m%d')"
		args = append(args, endTime)
	}
	if q.DeptId != nil && *q.DeptId != 0 {
		sql += " and (u.dept_id = ? or u.dept_id in ( select t.dept_id from sys_dept t where find_in_set(?, ancestors) ))"
		args = append(args, *q.DeptId, *q.DeptId)
	}
	// 数据范围过滤
	sql += dataScope

	var rows []userListRow
	total, err := listQuery(r.db, &rows, sql, args, "", pd)
	if err != nil {
		return nil, 0, err
	}
	list := make([]models.SysUser, 0, len(rows))
	for _, row := range rows {
		list = append(list, row.toModel())
	}
	return list, total, nil
}

// userAuthRow 已分配/未分配用户列表查询行（对应 selectAllocatedList / selectUnallocatedList 的 select 列）
type userAuthRow struct {
	UserId      int64        `gorm:"column:user_id"`
	DeptId      *int64       `gorm:"column:dept_id"`
	UserName    string       `gorm:"column:user_name"`
	NickName    string       `gorm:"column:nick_name"`
	Email       string       `gorm:"column:email"`
	Phonenumber string       `gorm:"column:phonenumber"`
	Status      string       `gorm:"column:status"`
	CreateTime  *models.Time `gorm:"column:create_time"`
}

func (row userAuthRow) toModel() models.SysUser {
	return models.SysUser{
		UserId:      row.UserId,
		DeptId:      row.DeptId,
		UserName:    row.UserName,
		NickName:    row.NickName,
		Email:       row.Email,
		Phonenumber: row.Phonenumber,
		Status:      row.Status,
		Base:        models.Base{CreateTime: row.CreateTime},
	}
}

// SelectAllocatedList 根据条件分页查询已分配用户角色列表（对应 selectAllocatedList）
func (r *UserRepo) SelectAllocatedList(q *models.SysUser, dataScope string, pd *page.Domain) ([]models.SysUser, int64, error) {
	sql := `select distinct u.user_id, u.dept_id, u.user_name, u.nick_name, u.email, u.phonenumber, u.status, u.create_time
		from sys_user u
		left join sys_dept d on u.dept_id = d.dept_id
		left join sys_user_role ur on u.user_id = ur.user_id
		left join sys_role r on r.role_id = ur.role_id
		where u.del_flag = '0' and r.role_id = ?`
	args := []any{deref(q.RoleId)}
	if q.UserName != "" {
		sql += " and u.user_name like concat('%', ?, '%')"
		args = append(args, q.UserName)
	}
	if q.Phonenumber != "" {
		sql += " and u.phonenumber like concat('%', ?, '%')"
		args = append(args, q.Phonenumber)
	}
	sql += dataScope

	var rows []userAuthRow
	total, err := listQuery(r.db, &rows, sql, args, "", pd)
	if err != nil {
		return nil, 0, err
	}
	list := make([]models.SysUser, 0, len(rows))
	for _, row := range rows {
		list = append(list, row.toModel())
	}
	return list, total, nil
}

// SelectUnallocatedList 根据条件分页查询未分配用户角色列表（对应 selectUnallocatedList）
func (r *UserRepo) SelectUnallocatedList(q *models.SysUser, dataScope string, pd *page.Domain) ([]models.SysUser, int64, error) {
	roleId := deref(q.RoleId)
	sql := `select distinct u.user_id, u.dept_id, u.user_name, u.nick_name, u.email, u.phonenumber, u.status, u.create_time
		from sys_user u
		left join sys_dept d on u.dept_id = d.dept_id
		left join sys_user_role ur on u.user_id = ur.user_id
		left join sys_role r on r.role_id = ur.role_id
		where u.del_flag = '0' and (r.role_id != ? or r.role_id is null)
		and u.user_id not in (select u.user_id from sys_user u inner join sys_user_role ur on u.user_id = ur.user_id and ur.role_id = ?)`
	args := []any{roleId, roleId}
	if q.UserName != "" {
		sql += " and u.user_name like concat('%', ?, '%')"
		args = append(args, q.UserName)
	}
	if q.Phonenumber != "" {
		sql += " and u.phonenumber like concat('%', ?, '%')"
		args = append(args, q.Phonenumber)
	}
	sql += dataScope

	var rows []userAuthRow
	total, err := listQuery(r.db, &rows, sql, args, "", pd)
	if err != nil {
		return nil, 0, err
	}
	list := make([]models.SysUser, 0, len(rows))
	for _, row := range rows {
		list = append(list, row.toModel())
	}
	return list, total, nil
}

// CheckUserNameUnique 校验用户名称是否唯一（对应 checkUserNameUnique）
func (r *UserRepo) CheckUserNameUnique(userName string) *models.SysUser {
	var u models.SysUser
	r.db.Raw("select user_id, user_name from sys_user where user_name = ? and del_flag = '0' limit 1", userName).Scan(&u)
	if u.UserId == 0 {
		return nil
	}
	return &u
}

// CheckPhoneUnique 校验手机号码是否唯一（对应 checkPhoneUnique）
func (r *UserRepo) CheckPhoneUnique(phonenumber string) *models.SysUser {
	var u models.SysUser
	r.db.Raw("select user_id, phonenumber from sys_user where phonenumber = ? and del_flag = '0' limit 1", phonenumber).Scan(&u)
	if u.UserId == 0 {
		return nil
	}
	return &u
}

// CheckEmailUnique 校验邮箱是否唯一（对应 checkEmailUnique）
func (r *UserRepo) CheckEmailUnique(email string) *models.SysUser {
	var u models.SysUser
	r.db.Raw("select user_id, email from sys_user where email = ? and del_flag = '0' limit 1", email).Scan(&u)
	if u.UserId == 0 {
		return nil
	}
	return &u
}

// InsertUser 新增用户（对应 insertUser，动态列插入并回填自增主键）
func (r *UserRepo) InsertUser(user *models.SysUser) (int64, error) {
	cols := []string{}
	vals := []any{}
	if user.UserId != 0 {
		cols = append(cols, "user_id")
		vals = append(vals, user.UserId)
	}
	if user.DeptId != nil && *user.DeptId != 0 {
		cols = append(cols, "dept_id")
		vals = append(vals, *user.DeptId)
	}
	if user.UserName != "" {
		cols = append(cols, "user_name")
		vals = append(vals, user.UserName)
	}
	if user.NickName != "" {
		cols = append(cols, "nick_name")
		vals = append(vals, user.NickName)
	}
	if user.Email != "" {
		cols = append(cols, "email")
		vals = append(vals, user.Email)
	}
	if user.Avatar != "" {
		cols = append(cols, "avatar")
		vals = append(vals, user.Avatar)
	}
	if user.Phonenumber != "" {
		cols = append(cols, "phonenumber")
		vals = append(vals, user.Phonenumber)
	}
	if user.Sex != "" {
		cols = append(cols, "sex")
		vals = append(vals, user.Sex)
	}
	if user.Password != "" {
		cols = append(cols, "password")
		vals = append(vals, user.Password)
	}
	if user.Status != "" {
		cols = append(cols, "status")
		vals = append(vals, user.Status)
	}
	if user.PwdUpdateDate != nil {
		cols = append(cols, "pwd_update_date")
		vals = append(vals, *user.PwdUpdateDate)
	}
	if user.CreateBy != "" {
		cols = append(cols, "create_by")
		vals = append(vals, user.CreateBy)
	}
	if user.Remark != "" {
		cols = append(cols, "remark")
		vals = append(vals, user.Remark)
	}
	cols = append(cols, "create_time")

	placeholders := strings.TrimSuffix(strings.Repeat("?, ", len(vals)), ", ")
	sql := "insert into sys_user(" + strings.Join(cols, ", ") + ") values (" + placeholders + ", sysdate())"
	if err := r.db.Exec(sql, vals...).Error; err != nil {
		return 0, err
	}
	// 回填自增主键（对应 useGeneratedKeys，事务内同连接有效）
	r.db.Raw("select last_insert_id()").Scan(&user.UserId)
	return 1, nil
}

// UpdateUser 修改用户（对应 updateUser，动态 set）
func (r *UserRepo) UpdateUser(user *models.SysUser) (int64, error) {
	sets := []string{}
	args := []any{}
	if user.DeptId != nil && *user.DeptId != 0 {
		sets = append(sets, "dept_id = ?")
		args = append(args, *user.DeptId)
	}
	if user.NickName != "" {
		sets = append(sets, "nick_name = ?")
		args = append(args, user.NickName)
	}
	if user.Email != "" {
		sets = append(sets, "email = ?")
		args = append(args, user.Email)
	}
	if user.Phonenumber != "" {
		sets = append(sets, "phonenumber = ?")
		args = append(args, user.Phonenumber)
	}
	if user.Sex != "" {
		sets = append(sets, "sex = ?")
		args = append(args, user.Sex)
	}
	if user.Avatar != "" {
		sets = append(sets, "avatar = ?")
		args = append(args, user.Avatar)
	}
	if user.Password != "" {
		sets = append(sets, "password = ?")
		args = append(args, user.Password)
	}
	if user.Status != "" {
		sets = append(sets, "status = ?")
		args = append(args, user.Status)
	}
	if user.LoginIp != "" {
		sets = append(sets, "login_ip = ?")
		args = append(args, user.LoginIp)
	}
	if user.LoginDate != nil {
		sets = append(sets, "login_date = ?")
		args = append(args, *user.LoginDate)
	}
	if user.UpdateBy != "" {
		sets = append(sets, "update_by = ?")
		args = append(args, user.UpdateBy)
	}
	if user.Remark != "" {
		sets = append(sets, "remark = ?")
		args = append(args, user.Remark)
	}
	if len(sets) == 0 {
		return 0, nil
	}
	sets = append(sets, "update_time = sysdate()")
	sql := "update sys_user set " + strings.Join(sets, ", ") + " where user_id = ?"
	args = append(args, user.UserId)
	res := r.db.Exec(sql, args...)
	if res.Error != nil {
		return 0, res.Error
	}
	return res.RowsAffected, nil
}

// UpdateUserStatus 修改用户状态（对应 updateUserStatus）
func (r *UserRepo) UpdateUserStatus(userId int64, status string) (int64, error) {
	res := r.db.Exec("update sys_user set status = ?, update_time = sysdate() where user_id = ?", status, userId)
	return res.RowsAffected, res.Error
}

// ResetUserPwd 重置用户密码（对应 resetUserPwd）
func (r *UserRepo) ResetUserPwd(userId int64, password string) (int64, error) {
	res := r.db.Exec("update sys_user set pwd_update_date = sysdate(), password = ?, update_time = sysdate() where user_id = ?",
		password, userId)
	return res.RowsAffected, res.Error
}

// DeleteUserById 通过用户ID删除用户（对应 deleteUserById，逻辑删除）
func (r *UserRepo) DeleteUserById(userId int64) (int64, error) {
	res := r.db.Exec("update sys_user set del_flag = '2' where user_id = ?", userId)
	return res.RowsAffected, res.Error
}

// DeleteUserByIds 批量删除用户（对应 deleteUserByIds，逻辑删除）
func (r *UserRepo) DeleteUserByIds(userIds []int64) (int64, error) {
	if len(userIds) == 0 {
		return 0, nil
	}
	res := r.db.Exec("update sys_user set del_flag = '2' where user_id in ("+placeholders(len(userIds))+")", int64s(userIds)...)
	return res.RowsAffected, res.Error
}

// ---------------- sys_user_role 关联（对应 SysUserRoleMapper.xml ----------------

// DeleteUserRoleByUserId 通过用户ID删除用户角色关联（对应 deleteUserRoleByUserId）
func (r *UserRepo) DeleteUserRoleByUserId(userId int64) error {
	return r.db.Exec("delete from sys_user_role where user_id = ?", userId).Error
}

// CountUserRoleByRoleId 通过角色ID查询角色使用数量（对应 countUserRoleByRoleId）
func (r *UserRepo) CountUserRoleByRoleId(roleId int64) int {
	var count int
	r.db.Raw("select count(1) from sys_user_role where role_id = ?", roleId).Scan(&count)
	return count
}

// DeleteUserRole 批量删除用户角色关联（对应 deleteUserRole）
func (r *UserRepo) DeleteUserRole(userIds []int64) error {
	if len(userIds) == 0 {
		return nil
	}
	return r.db.Exec("delete from sys_user_role where user_id in ("+placeholders(len(userIds))+")", int64s(userIds)...).Error
}

// BatchUserRole 批量新增用户角色关联（对应 batchUserRole：一个用户关联多个角色）
func (r *UserRepo) BatchUserRole(userId int64, roleIds []int64) (int64, error) {
	if len(roleIds) == 0 {
		return 0, nil
	}
	values := make([]string, 0, len(roleIds))
	args := make([]any, 0, len(roleIds)*2)
	for _, roleId := range roleIds {
		values = append(values, "(?, ?)")
		args = append(args, userId, roleId)
	}
	res := r.db.Exec("insert into sys_user_role(user_id, role_id) values "+strings.Join(values, ", "), args...)
	return res.RowsAffected, res.Error
}

// BatchAuthUsers 批量选择授权用户角色（对应 batchUserRole：多个用户关联一个角色）
func (r *UserRepo) BatchAuthUsers(roleId int64, userIds []int64) (int64, error) {
	if len(userIds) == 0 {
		return 0, nil
	}
	values := make([]string, 0, len(userIds))
	args := make([]any, 0, len(userIds)*2)
	for _, userId := range userIds {
		values = append(values, "(?, ?)")
		args = append(args, userId, roleId)
	}
	res := r.db.Exec("insert into sys_user_role(user_id, role_id) values "+strings.Join(values, ", "), args...)
	return res.RowsAffected, res.Error
}

// DeleteUserRoleInfo 取消用户角色关联（对应 deleteUserRoleInfo）
func (r *UserRepo) DeleteUserRoleInfo(userId, roleId int64) (int64, error) {
	res := r.db.Exec("delete from sys_user_role where user_id = ? and role_id = ?", userId, roleId)
	return res.RowsAffected, res.Error
}

// DeleteUserRoleInfos 批量取消授权用户角色（对应 deleteUserRoleInfos）
func (r *UserRepo) DeleteUserRoleInfos(roleId int64, userIds []int64) (int64, error) {
	if len(userIds) == 0 {
		return 0, nil
	}
	args := []any{roleId}
	for _, userId := range userIds {
		args = append(args, userId)
	}
	res := r.db.Exec("delete from sys_user_role where role_id = ? and user_id in ("+placeholders(len(userIds))+")", args...)
	return res.RowsAffected, res.Error
}

// ---------------- sys_user_post 关联（对应 SysUserPostMapper.xml ----------------

// DeleteUserPostByUserId 通过用户ID删除用户岗位关联（对应 deleteUserPostByUserId）
func (r *UserRepo) DeleteUserPostByUserId(userId int64) error {
	return r.db.Exec("delete from sys_user_post where user_id = ?", userId).Error
}

// CountUserPostById 通过岗位ID查询岗位使用数量（对应 countUserPostById）
func (r *UserRepo) CountUserPostById(postId int64) int {
	var count int
	r.db.Raw("select count(1) from sys_user_post where post_id = ?", postId).Scan(&count)
	return count
}

// DeleteUserPost 批量删除用户岗位关联（对应 deleteUserPost）
func (r *UserRepo) DeleteUserPost(userIds []int64) error {
	if len(userIds) == 0 {
		return nil
	}
	return r.db.Exec("delete from sys_user_post where user_id in ("+placeholders(len(userIds))+")", int64s(userIds)...).Error
}

// BatchUserPost 批量新增用户岗位关联（对应 batchUserPost）
func (r *UserRepo) BatchUserPost(userId int64, postIds []int64) (int64, error) {
	if len(postIds) == 0 {
		return 0, nil
	}
	values := make([]string, 0, len(postIds))
	args := make([]any, 0, len(postIds)*2)
	for _, postId := range postIds {
		values = append(values, "(?, ?)")
		args = append(args, userId, postId)
	}
	res := r.db.Exec("insert into sys_user_post(user_id, post_id) values "+strings.Join(values, ", "), args...)
	return res.RowsAffected, res.Error
}

// ---------------- 通用工具 ----------------

// listQuery 分页查询通用封装（对应 PageHelper 分页 + 排序注入）。
// baseSQL 为含 where 条件与数据权限片段的完整 SQL（不含 order by / limit）；
// staticOrder 为 mapper 中的静态排序子句（空串表示无）；pd 为 nil 时不分页；
// pd.OrderBy() 非空时动态排序覆盖静态排序（对应 PageHelper 的 OrderBy 解析）。
func listQuery(db *gorm.DB, dest any, baseSQL string, args []any, staticOrder string, pd *page.Domain) (int64, error) {
	orderClause := staticOrder
	if pd != nil {
		if ob := pd.OrderBy(); ob != "" {
			orderClause = "order by " + ob
		}
	}
	if pd != nil {
		// 分页：先查总数再取当页数据（对应 PageHelper 的 count + limit 查询）
		var total int64
		if err := db.Raw("select count(*) from ("+baseSQL+") _page_count_", args...).Scan(&total).Error; err != nil {
			return 0, err
		}
		sql := baseSQL
		if orderClause != "" {
			sql += " " + orderClause
		}
		sql += " limit ? offset ?"
		full := make([]any, 0, len(args)+2)
		full = append(full, args...)
		full = append(full, pd.Limit(), pd.Offset())
		if err := db.Raw(sql, full...).Scan(dest).Error; err != nil {
			return 0, err
		}
		return total, nil
	}
	sql := baseSQL
	if orderClause != "" {
		sql += " " + orderClause
	}
	if err := db.Raw(sql, args...).Scan(dest).Error; err != nil {
		return 0, err
	}
	return 0, nil
}

// placeholders 生成 n 个问号占位符
func placeholders(n int) string {
	if n <= 0 {
		return ""
	}
	return strings.TrimSuffix(strings.Repeat("?, ", n), ", ")
}

// int64s 切片转参数
func int64s(ids []int64) []any {
	args := make([]any, 0, len(ids))
	for _, id := range ids {
		args = append(args, id)
	}
	return args
}

// deref 解引用 *int64
func deref(v *int64) int64 {
	if v == nil {
		return 0
	}
	return *v
}

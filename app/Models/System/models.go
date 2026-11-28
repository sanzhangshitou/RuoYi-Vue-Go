// Package models GORM 模型（对应 Java 版 domain 实体类）。
// 表结构来自 sql/ry_20260417.sql 与 quartz.sql。
package models

import "time"

// Time 时间别名（仓储扫描行时使用）
type Time = time.Time

// Base 基础实体字段（对应 Java 版 BaseEntity）
type Base struct {
	CreateBy   string     `json:"createBy,omitempty" gorm:"column:create_by"`
	CreateTime *time.Time `json:"createTime,omitempty" gorm:"column:create_time"`
	UpdateBy   string     `json:"updateBy,omitempty" gorm:"column:update_by"`
	UpdateTime *time.Time `json:"updateTime,omitempty" gorm:"column:update_time"`
	Remark     string     `json:"remark,omitempty" gorm:"column:remark"`
	// params 承载数据权限等附加参数（对应 BaseEntity.params，非表字段）
	Params map[string]any `json:"params,omitempty" gorm:"-"`
}

// Update 通用更新字段赋值
func (b *Base) FillCreate(user string) {
	b.CreateBy = user
	b.CreateTime = ptrTime()
}

func (b *Base) FillUpdate(user string) {
	b.UpdateBy = user
	b.UpdateTime = ptrTime()
}

func ptrTime() *time.Time {
	t := time.Now()
	return &t
}

// SysUser 用户实体（对应 common/core/domain/entity/SysUser）
type SysUser struct {
	UserId        int64      `json:"userId" form:"userId" gorm:"column:user_id;primaryKey"`
	DeptId        *int64     `json:"deptId" form:"deptId" gorm:"column:dept_id" excel:"部门编号"`
	UserName      string     `json:"userName" form:"userName" gorm:"column:user_name" excel:"登录名称"`
	NickName      string     `json:"nickName" form:"nickName" gorm:"column:nick_name" excel:"用户名称"`
	UserType      string     `json:"userType" gorm:"column:user_type"`
	Email         string     `json:"email" form:"email" gorm:"column:email" excel:"用户邮箱"`
	Phonenumber   string     `json:"phonenumber" form:"phonenumber" gorm:"column:phonenumber" excel:"手机号码"`
	Sex           string     `json:"sex" gorm:"column:sex" excel:"用户性别"`
	Avatar        string     `json:"avatar" gorm:"column:avatar"`
	Password      string     `json:"-" gorm:"column:password"` // 密码不序列化输出（对应 @JsonProperty WRITE_ONLY）
	Status        string     `json:"status" form:"status" gorm:"column:status" excel:"账号状态"`
	DelFlag       string     `json:"delFlag" gorm:"column:del_flag"`
	LoginIp       string     `json:"loginIp" gorm:"column:login_ip"`
	LoginDate     *time.Time `json:"loginDate" gorm:"column:login_date"`
	PwdUpdateDate *time.Time `json:"pwdUpdateDate" gorm:"column:pwd_update_date"`
	Base
	// 非表字段：部门对象、角色集合、选中的角色/岗位
	Dept      *SysDept  `json:"dept,omitempty" gorm:"-"`
	Roles     []SysRole `json:"roles,omitempty" gorm:"-"`
	RoleIds   []int64   `json:"roleIds,omitempty" gorm:"-"`
	PostIds   []int64   `json:"postIds,omitempty" gorm:"-"`
	RoleId    *int64    `json:"roleId,omitempty" form:"roleId" gorm:"-"`
	PostGroup string    `json:"postGroup,omitempty" gorm:"-"`
}

func (SysUser) TableName() string { return "sys_user" }

// IsAdmin 是否管理员（对应 SysUser.isAdmin，userId==1）
func (u *SysUser) IsAdmin() bool { return u.UserId == 1 }

// SysDept 部门实体
type SysDept struct {
	DeptId     int64     `json:"deptId" form:"deptId" gorm:"column:dept_id;primaryKey"`
	ParentId   int64     `json:"parentId" form:"parentId" gorm:"column:parent_id"`
	Ancestors  string    `json:"ancestors" gorm:"column:ancestors"`
	DeptName   string    `json:"deptName" form:"deptName" gorm:"column:dept_name"`
	OrderNum   int       `json:"orderNum" gorm:"column:order_num"`
	Leader     string    `json:"leader" gorm:"column:leader"`
	Phone      string    `json:"phone" gorm:"column:phone"`
	Email      string    `json:"email" gorm:"column:email"`
	Status     string    `json:"status" form:"status" gorm:"column:status"`
	DelFlag    string    `json:"delFlag" gorm:"column:del_flag"`
	ParentName string    `json:"parentName,omitempty" gorm:"-"`
	Children   []SysDept `json:"children,omitempty" gorm:"-"`
	Base
}

func (SysDept) TableName() string { return "sys_dept" }

// SysRole 角色实体
type SysRole struct {
	RoleId            int64    `json:"roleId" form:"roleId" gorm:"column:role_id;primaryKey" excel:"角色序号"`
	RoleName          string   `json:"roleName" form:"roleName" gorm:"column:role_name" excel:"角色名称"`
	RoleKey           string   `json:"roleKey" form:"roleKey" gorm:"column:role_key" excel:"角色权限"`
	RoleSort          int      `json:"roleSort" gorm:"column:role_sort" excel:"角色排序"`
	DataScope         string   `json:"dataScope" gorm:"column:data_scope" excel:"数据范围"`
	MenuCheckStrictly bool     `json:"menuCheckStrictly" gorm:"column:menu_check_strictly"`
	DeptCheckStrictly bool     `json:"deptCheckStrictly" gorm:"column:dept_check_strictly"`
	Status            string   `json:"status" form:"status" gorm:"column:status" excel:"角色状态"`
	DelFlag           string   `json:"delFlag" gorm:"column:del_flag"`
	Flag              bool     `json:"flag" gorm:"-"` // 是否管理员角色标识
	MenuIds           []int64  `json:"menuIds,omitempty" gorm:"-"`
	DeptIds           []int64  `json:"deptIds,omitempty" gorm:"-"`
	Permissions       []string `json:"permissions,omitempty" gorm:"-"`
	Base
}

func (SysRole) TableName() string { return "sys_role" }

// IsAdmin 是否管理员（对应 SysRole.isAdmin，roleId==1）
func (r *SysRole) IsAdmin() bool { return r.RoleId == 1 }

// SysMenu 菜单实体
type SysMenu struct {
	MenuId     int64     `json:"menuId" gorm:"column:menu_id;primaryKey"`
	MenuName   string    `json:"menuName" form:"menuName" gorm:"column:menu_name"`
	ParentName string    `json:"parentName,omitempty" gorm:"column:parent_name"`
	ParentId   int64     `json:"parentId" gorm:"column:parent_id"`
	OrderNum   int       `json:"orderNum" gorm:"column:order_num"`
	Path       string    `json:"path" gorm:"column:path"`
	Component  string    `json:"component,omitempty" gorm:"column:component"`
	Query      string    `json:"query,omitempty" gorm:"column:query;"`
	RouteName  string    `json:"routeName,omitempty" gorm:"column:route_name"`
	IsFrame    string    `json:"isFrame" gorm:"column:is_frame"`
	IsCache    string    `json:"isCache" gorm:"column:is_cache"`
	MenuType   string    `json:"menuType" gorm:"column:menu_type"`
	Visible    string    `json:"visible" form:"visible" gorm:"column:visible"`
	Status     string    `json:"status" form:"status" gorm:"column:status"`
	Perms      string    `json:"perms" gorm:"column:perms"`
	Icon       string    `json:"icon" gorm:"column:icon"`
	Children   []SysMenu `json:"children,omitempty" gorm:"-"`
	Base
}

func (SysMenu) TableName() string { return "sys_menu" }

// SysPost 岗位实体
type SysPost struct {
	PostId   int64  `json:"postId" form:"postId" gorm:"column:post_id;primaryKey" excel:"岗位序号"`
	PostCode string `json:"postCode" form:"postCode" gorm:"column:post_code" excel:"岗位编码"`
	PostName string `json:"postName" form:"postName" gorm:"column:post_name" excel:"岗位名称"`
	PostSort int    `json:"postSort" gorm:"column:post_sort" excel:"岗位排序"`
	Status   string `json:"status" form:"status" gorm:"column:status" excel:"状态"`
	Base
}

func (SysPost) TableName() string { return "sys_post" }

// SysDictType 字典类型实体
type SysDictType struct {
	DictId   int64  `json:"dictId" gorm:"column:dict_id;primaryKey"`
	DictName string `json:"dictName" gorm:"column:dict_name"`
	DictType string `json:"dictType" gorm:"column:dict_type"`
	Status   string `json:"status" gorm:"column:status"`
	Base
}

func (SysDictType) TableName() string { return "sys_dict_type" }

// SysDictData 字典数据实体
type SysDictData struct {
	DictCode  int64  `json:"dictCode" gorm:"column:dict_code;primaryKey"`
	DictSort  int    `json:"dictSort" gorm:"column:dict_sort"`
	DictLabel string `json:"dictLabel" gorm:"column:dict_label"`
	DictValue string `json:"dictValue" gorm:"column:dict_value"`
	DictType  string `json:"dictType" gorm:"column:dict_type"`
	CssClass  string `json:"cssClass" gorm:"column:css_class"`
	ListClass string `json:"listClass" gorm:"column:list_class"`
	IsDefault string `json:"isDefault" gorm:"column:is_default"`
	Status    string `json:"status" gorm:"column:status"`
	Base
}

func (SysDictData) TableName() string { return "sys_dict_data" }

// SysConfig 参数配置实体
type SysConfig struct {
	ConfigId    int64  `json:"configId" gorm:"column:config_id;primaryKey"`
	ConfigName  string `json:"configName" gorm:"column:config_name"`
	ConfigKey   string `json:"configKey" gorm:"column:config_key"`
	ConfigValue string `json:"configValue" gorm:"column:config_value"`
	ConfigType  string `json:"configType" gorm:"column:config_type"`
	Base
}

func (SysConfig) TableName() string { return "sys_config" }

// SysNotice 通知公告实体
type SysNotice struct {
	NoticeId      int64  `json:"noticeId" gorm:"column:notice_id;primaryKey"`
	NoticeTitle   string `json:"noticeTitle" gorm:"column:notice_title"`
	NoticeType    string `json:"noticeType" gorm:"column:notice_type"`
	NoticeContent string `json:"noticeContent,omitempty" gorm:"column:notice_content"`
	Status        string `json:"status" gorm:"column:status"`
	// 已读人数/未读数（自定义扩展字段）
	ReadCount   *int64 `json:"readCount,omitempty" gorm:"-"`
	UnReadCount *int64 `json:"unReadCount,omitempty" gorm:"-"`
	// IsRead 当前用户是否已读（公告已读功能，对应 SysNotice 查询列的 isRead）
	IsRead     bool       `json:"isRead" gorm:"column:is_read"`
	CreateBy   string     `json:"createBy" gorm:"column:create_by"`
	CreateTime *time.Time `json:"createTime" gorm:"column:create_time"`
	UpdateBy   string     `json:"updateBy" gorm:"column:update_by"`
	UpdateTime *time.Time `json:"updateTime" gorm:"column:update_time"`
	Remark     string     `json:"remark" gorm:"column:remark"`
}

func (SysNotice) TableName() string { return "sys_notice" }

// SysNoticeRead 公告已读记录实体（自定义表）
type SysNoticeRead struct {
	ReadId   int64     `json:"readId" gorm:"column:read_id;primaryKey"`
	NoticeId int64     `json:"noticeId" gorm:"column:notice_id"`
	UserId   int64     `json:"userId" gorm:"column:user_id"`
	ReadTime time.Time `json:"readTime" gorm:"column:read_time"`
}

func (SysNoticeRead) TableName() string { return "sys_notice_read" }

// SysOperLog 操作日志实体
type SysOperLog struct {
	OperId        int64      `json:"operId" gorm:"column:oper_id;primaryKey"`
	Title         string     `json:"title" gorm:"column:title"`
	BusinessType  int        `json:"businessType" gorm:"column:business_type"`
	Method        string     `json:"method" gorm:"column:method"`
	RequestMethod string     `json:"requestMethod" gorm:"column:request_method"`
	OperatorType  int        `json:"operatorType" gorm:"column:operator_type"`
	OperName      string     `json:"operName" gorm:"column:oper_name"`
	DeptName      string     `json:"deptName" gorm:"column:dept_name"`
	OperUrl       string     `json:"operUrl" gorm:"column:oper_url"`
	OperIp        string     `json:"operIp" gorm:"column:oper_ip"`
	OperLocation  string     `json:"operLocation" gorm:"column:oper_location"`
	OperParam     string     `json:"operParam,omitempty" gorm:"column:oper_param"`
	JsonResult    string     `json:"jsonResult,omitempty" gorm:"column:json_result"`
	Status        *int       `json:"status" gorm:"column:status"`
	ErrorMsg      string     `json:"errorMsg,omitempty" gorm:"column:error_msg"`
	OperTime      *time.Time `json:"operTime" gorm:"column:oper_time"`
	CostTime      int64      `json:"costTime" gorm:"column:cost_time"`
}

func (SysOperLog) TableName() string { return "sys_oper_log" }

// SysLogininfor 登录日志实体
type SysLogininfor struct {
	InfoId        int64      `json:"infoId" gorm:"column:info_id;primaryKey"`
	UserName      string     `json:"userName" gorm:"column:user_name"`
	Ipaddr        string     `json:"ipaddr" gorm:"column:ipaddr"`
	LoginLocation string     `json:"loginLocation" gorm:"column:login_location"`
	Browser       string     `json:"browser" gorm:"column:browser"`
	Os            string     `json:"os" gorm:"column:os"`
	Status        string     `json:"status" gorm:"column:status"`
	Msg           string     `json:"msg" gorm:"column:msg"`
	LoginTime     *time.Time `json:"loginTime" gorm:"column:login_time"`
}

func (SysLogininfor) TableName() string { return "sys_logininfor" }

// SysJob 定时任务实体
type SysJob struct {
	JobId          int64      `json:"jobId" gorm:"column:job_id;primaryKey"`
	JobName        string     `json:"jobName" gorm:"column:job_name"`
	JobGroup       string     `json:"jobGroup" gorm:"column:job_group"`
	InvokeTarget   string     `json:"invokeTarget" gorm:"column:invoke_target"`
	CronExpression string     `json:"cronExpression" gorm:"column:cron_expression"`
	MisfirePolicy  string     `json:"misfirePolicy" gorm:"column:misfire_policy"`
	Concurrent     string     `json:"concurrent" gorm:"column:concurrent"`
	Status         string     `json:"status" gorm:"column:status"`
	CreateBy       string     `json:"createBy" gorm:"column:create_by"`
	CreateTime     *time.Time `json:"createTime" gorm:"column:create_time"`
	UpdateBy       string     `json:"updateBy" gorm:"column:update_by"`
	UpdateTime     *time.Time `json:"updateTime" gorm:"column:update_time"`
	Remark         string     `json:"remark" gorm:"column:remark"`
}

func (SysJob) TableName() string { return "sys_job" }

// SysJobLog 任务日志实体
type SysJobLog struct {
	JobLogId      int64      `json:"jobLogId" gorm:"column:job_log_id;primaryKey"`
	JobName       string     `json:"jobName" gorm:"column:job_name"`
	JobGroup      string     `json:"jobGroup" gorm:"column:job_group"`
	InvokeTarget  string     `json:"invokeTarget" gorm:"column:invoke_target"`
	JobMessage    string     `json:"jobMessage" gorm:"column:job_message"`
	Status        string     `json:"status" gorm:"column:status"`
	ExceptionInfo string     `json:"exceptionInfo,omitempty" gorm:"column:exception_info"`
	CreateTime    *time.Time `json:"createTime" gorm:"column:create_time"`
}

func (SysJobLog) TableName() string { return "sys_job_log" }

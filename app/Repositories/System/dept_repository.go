// Package repositories 数据访问层。
// 对应 Java 版 SysDeptMapper.xml。
package repositories

import (
	"strings"

	"gorm.io/gorm"

	models "ruoyi/app/Models/System"
)

// DeptRepo 部门仓储
type DeptRepo struct {
	db *gorm.DB
}

// NewDeptRepo 构造
func NewDeptRepo(db *gorm.DB) *DeptRepo { return &DeptRepo{db: db} }

const selectDeptVo = `select d.dept_id, d.parent_id, d.ancestors, d.dept_name, d.order_num, d.leader, d.phone, d.email, d.status, d.del_flag, d.create_by, d.create_time
		from sys_dept d`

// SelectDeptList 根据条件查询部门列表（对应 selectDeptList）。
// dataScope 为数据权限 SQL 片段（对应 ${params.dataScope}）。Java 部门列表不启用分页。
func (r *DeptRepo) SelectDeptList(q *models.SysDept, dataScope string) ([]models.SysDept, error) {
	sql := selectDeptVo + " where d.del_flag = '0'"
	args := []any{}
	if q.DeptId != 0 {
		sql += " and dept_id = ?"
		args = append(args, q.DeptId)
	}
	if q.ParentId != 0 {
		sql += " and parent_id = ?"
		args = append(args, q.ParentId)
	}
	if q.DeptName != "" {
		sql += " and dept_name like concat('%', ?, '%')"
		args = append(args, q.DeptName)
	}
	if q.Status != "" {
		sql += " and status = ?"
		args = append(args, q.Status)
	}
	// 数据范围过滤
	sql += dataScope
	sql += " order by d.parent_id, d.order_num"

	var depts []models.SysDept
	err := r.db.Raw(sql, args...).Scan(&depts).Error
	return depts, err
}

// SelectDeptListByRoleId 根据角色ID查询部门（对应 selectDeptListByRoleId）
// deptCheckStrictly 为 true 时排除父节点（对应菜单树勾选关联展示）
func (r *DeptRepo) SelectDeptListByRoleId(roleId int64, deptCheckStrictly bool) ([]int64, error) {
	sql := `select d.dept_id
		from sys_dept d
		left join sys_role_dept rd on d.dept_id = rd.dept_id
		where rd.role_id = ?`
	args := []any{roleId}
	if deptCheckStrictly {
		sql += " and d.dept_id not in (select d.parent_id from sys_dept d inner join sys_role_dept rd on d.dept_id = rd.dept_id and rd.role_id = ?)"
		args = append(args, roleId)
	}
	sql += " order by d.parent_id, d.order_num"
	var deptIds []int64
	err := r.db.Raw(sql, args...).Scan(&deptIds).Error
	return deptIds, err
}

// SelectDeptById 根据部门ID查询部门（对应 selectDeptById，含上级部门名称）
func (r *DeptRepo) SelectDeptById(deptId int64) (*models.SysDept, error) {
	sql := `select d.dept_id, d.parent_id, d.ancestors, d.dept_name, d.order_num, d.leader, d.phone, d.email, d.status,
		(select dept_name from sys_dept where dept_id = d.parent_id) parent_name
		from sys_dept d
		where d.dept_id = ?`
	var dept models.SysDept
	err := r.db.Raw(sql, deptId).Scan(&dept).Error
	if err != nil {
		return nil, err
	}
	if dept.DeptId == 0 {
		return nil, nil
	}
	return &dept, nil
}

// CheckDeptExistUser 查询部门是否存在用户（对应 checkDeptExistUser）
func (r *DeptRepo) CheckDeptExistUser(deptId int64) bool {
	var count int
	r.db.Raw("select count(1) from sys_user where dept_id = ? and del_flag = '0'", deptId).Scan(&count)
	return count > 0
}

// HasChildByDeptId 是否存在子节点（对应 hasChildByDeptId）
func (r *DeptRepo) HasChildByDeptId(deptId int64) bool {
	var count int
	r.db.Raw("select count(1) from sys_dept where del_flag = '0' and parent_id = ?", deptId).Scan(&count)
	return count > 0
}

// SelectChildrenDeptById 根据ID查询所有子部门（对应 selectChildrenDeptById）
func (r *DeptRepo) SelectChildrenDeptById(deptId int64) ([]models.SysDept, error) {
	var depts []models.SysDept
	err := r.db.Raw("select * from sys_dept where find_in_set(?, ancestors)", deptId).Scan(&depts).Error
	return depts, err
}

// SelectNormalChildrenDeptById 根据ID查询所有正常状态的子部门数量（对应 selectNormalChildrenDeptById）
func (r *DeptRepo) SelectNormalChildrenDeptById(deptId int64) (int, error) {
	var count int
	err := r.db.Raw("select count(*) from sys_dept where status = 0 and del_flag = '0' and find_in_set(?, ancestors)", deptId).Scan(&count).Error
	return count, err
}

// CheckDeptNameUnique 校验部门名称是否唯一（对应 checkDeptNameUnique）
func (r *DeptRepo) CheckDeptNameUnique(deptName string, parentId int64) *models.SysDept {
	var dept models.SysDept
	r.db.Raw(selectDeptVo+" where dept_name = ? and parent_id = ? and del_flag = '0' limit 1", deptName, parentId).Scan(&dept)
	if dept.DeptId == 0 {
		return nil
	}
	return &dept
}

// InsertDept 新增部门（对应 insertDept，动态列插入）
func (r *DeptRepo) InsertDept(dept *models.SysDept) (int64, error) {
	cols := []string{}
	vals := []any{}
	if dept.DeptId != 0 {
		cols = append(cols, "dept_id")
		vals = append(vals, dept.DeptId)
	}
	if dept.ParentId != 0 {
		cols = append(cols, "parent_id")
		vals = append(vals, dept.ParentId)
	}
	if dept.DeptName != "" {
		cols = append(cols, "dept_name")
		vals = append(vals, dept.DeptName)
	}
	if dept.Ancestors != "" {
		cols = append(cols, "ancestors")
		vals = append(vals, dept.Ancestors)
	}
	cols = append(cols, "order_num")
	vals = append(vals, dept.OrderNum)
	if dept.Leader != "" {
		cols = append(cols, "leader")
		vals = append(vals, dept.Leader)
	}
	if dept.Phone != "" {
		cols = append(cols, "phone")
		vals = append(vals, dept.Phone)
	}
	if dept.Email != "" {
		cols = append(cols, "email")
		vals = append(vals, dept.Email)
	}
	cols = append(cols, "status")
	vals = append(vals, dept.Status)
	if dept.CreateBy != "" {
		cols = append(cols, "create_by")
		vals = append(vals, dept.CreateBy)
	}
	cols = append(cols, "create_time")

	placeholders := strings.TrimSuffix(strings.Repeat("?, ", len(vals)), ", ")
	sql := "insert into sys_dept(" + strings.Join(cols, ", ") + ") values (" + placeholders + ", sysdate())"
	res := r.db.Exec(sql, vals...)
	if res.Error != nil {
		return 0, res.Error
	}
	return res.RowsAffected, nil
}

// UpdateDept 修改部门（对应 updateDept，动态 set）
func (r *DeptRepo) UpdateDept(dept *models.SysDept) (int64, error) {
	sets := []string{}
	args := []any{}
	if dept.ParentId != 0 {
		sets = append(sets, "parent_id = ?")
		args = append(args, dept.ParentId)
	}
	if dept.DeptName != "" {
		sets = append(sets, "dept_name = ?")
		args = append(args, dept.DeptName)
	}
	if dept.Ancestors != "" {
		sets = append(sets, "ancestors = ?")
		args = append(args, dept.Ancestors)
	}
	sets = append(sets, "order_num = ?")
	args = append(args, dept.OrderNum)
	// leader/phone/email 对应 Java 的 null 判断（非空判断），前端编辑表单始终传全量字段
	sets = append(sets, "leader = ?")
	args = append(args, dept.Leader)
	sets = append(sets, "phone = ?")
	args = append(args, dept.Phone)
	sets = append(sets, "email = ?")
	args = append(args, dept.Email)
	if dept.Status != "" {
		sets = append(sets, "status = ?")
		args = append(args, dept.Status)
	}
	if dept.UpdateBy != "" {
		sets = append(sets, "update_by = ?")
		args = append(args, dept.UpdateBy)
	}
	if len(sets) == 0 {
		return 0, nil
	}
	sets = append(sets, "update_time = sysdate()")
	sql := "update sys_dept set " + strings.Join(sets, ", ") + " where dept_id = ?"
	args = append(args, dept.DeptId)
	res := r.db.Exec(sql, args...)
	if res.Error != nil {
		return 0, res.Error
	}
	return res.RowsAffected, nil
}

// UpdateDeptChildren 修改子元素关系（对应 updateDeptChildren，逐行更新子部门祖级列表）
func (r *DeptRepo) UpdateDeptChildren(children []models.SysDept) error {
	for i := range children {
		if err := r.db.Exec("update sys_dept set ancestors = ? where dept_id = ?", children[i].Ancestors, children[i].DeptId).Error; err != nil {
			return err
		}
	}
	return nil
}

// UpdateDeptStatusNormal 修改该部门的父级部门状态为正常（对应 updateDeptStatusNormal）
func (r *DeptRepo) UpdateDeptStatusNormal(deptIds []int64) error {
	if len(deptIds) == 0 {
		return nil
	}
	return r.db.Exec("update sys_dept set status = '0' where dept_id in ("+placeholders(len(deptIds))+")", int64s(deptIds)...).Error
}

// UpdateDeptSort 保存部门排序（对应 updateDeptSort）
func (r *DeptRepo) UpdateDeptSort(deptId int64, orderNum int) error {
	return r.db.Exec("update sys_dept set order_num = ? where dept_id = ?", orderNum, deptId).Error
}

// DeleteDeptById 根据部门ID删除部门（对应 deleteDeptById，逻辑删除）
func (r *DeptRepo) DeleteDeptById(deptId int64) (int64, error) {
	res := r.db.Exec("update sys_dept set del_flag = '2' where dept_id = ?", deptId)
	return res.RowsAffected, res.Error
}

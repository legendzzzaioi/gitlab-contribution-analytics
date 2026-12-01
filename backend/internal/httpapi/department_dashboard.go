package httpapi

import (
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

// DepartmentStat 部门贡献统计
type DepartmentStat struct {
	DepartmentID          uint   `json:"departmentId"`
	DepartmentName        string `json:"departmentName"`
	DepartmentDescription string `json:"departmentDescription"`
	CommitCount           int64  `json:"commitCount"`
	Additions             int64  `json:"additions"`
	Deletions             int64  `json:"deletions"`
	NetAdditions          int64  `json:"netAdditions"`
	Contributors          int64  `json:"contributors"`
	ProjectCount          int64  `json:"projectCount"`
}

// DepartmentTrend 部门每日贡献趋势
type DepartmentTrend struct {
	Date                  string `json:"date"`
	DepartmentID          uint   `json:"departmentId"`
	DepartmentDescription string `json:"departmentDescription"`
	Additions             int64  `json:"additions"`
	Deletions             int64  `json:"deletions"`
}

// departmentDashboardResponse 部门统计响应
type departmentDashboardResponse struct {
	Departments []DepartmentStat  `json:"departments"`
	Trend       []DepartmentTrend `json:"trend"`
}

// departmentGroupsSQL 部门及其所有下级 Group
//
// 说明：
// 1. 以 is_department = 1 的 Group 作为部门根节点。
// 2. 通过 parent_git_lab_id 递归查找所有下级 Group。
// 3. department_id 使用 groups.id，即本地数据库主键。
// 4. 当前按照群组层级不存在嵌套部门的规则处理。
const departmentGroupsSQL = `
WITH RECURSIVE department_groups AS (
	SELECT
		id AS group_id,
		git_lab_id,
		parent_git_lab_id,
		id AS department_id,
		name AS department_name,
		description AS department_description
	FROM ` + "`groups`" + `
	WHERE is_department = 1

	UNION ALL

	SELECT
		child.id AS group_id,
		child.git_lab_id,
		child.parent_git_lab_id,
		parent.department_id,
		parent.department_name,
		parent.department_description
	FROM ` + "`groups`" + ` child
	INNER JOIN department_groups parent
		ON child.parent_git_lab_id = parent.git_lab_id
)
`

// departmentDashboard 部门代码贡献统计
func (s *Server) departmentDashboard(c *gin.Context) {
	f, err := parseFilters(c)
	if err != nil {
		badRequest(c, err.Error())
		return
	}

	// 复用现有 Dashboard 的过滤条件。
	// 只选择后续统计需要的字段，避免将无关字段带入子查询。
	filtered := filteredCommits(s.db, f).Select(`
		commits.id,
		commits.project_id,
		commits.user_id,
		commits.authored_at,
		commits.additions,
		commits.deletions
	`)

	result := departmentDashboardResponse{
		Departments: make([]DepartmentStat, 0),
		Trend:       make([]DepartmentTrend, 0),
	}

	if err := s.queryDepartmentStats(filtered, &result.Departments); err != nil {
		internalError(c, err)
		return
	}

	if err := s.queryDepartmentTrend(filtered, &result.Trend); err != nil {
		internalError(c, err)
		return
	}

	c.JSON(http.StatusOK, result)
}

// queryDepartmentStats 查询部门汇总统计
func (s *Server) queryDepartmentStats(
	filtered *gorm.DB,
	result *[]DepartmentStat,
) error {
	sql := departmentGroupsSQL + `
	SELECT
		COALESCE(dg.department_id, 0) AS department_id,
		COALESCE(dg.department_name, '未分配部门') AS department_name,
		COALESCE(dg.department_description, '') AS department_description,
		COUNT(DISTINCT fc.id) AS commit_count,
		COALESCE(SUM(fc.additions), 0) AS additions,
		COALESCE(SUM(fc.deletions), 0) AS deletions,
		COALESCE(SUM(fc.additions - fc.deletions), 0) AS net_additions,
		COUNT(DISTINCT fc.user_id) AS contributors,
		COUNT(DISTINCT p.id) AS project_count
	FROM (?) AS fc
	INNER JOIN projects p
		ON p.id = fc.project_id
	LEFT JOIN department_groups dg
		ON dg.group_id = p.group_id
	GROUP BY
		dg.department_id,
		dg.department_name,
		dg.department_description
	ORDER BY additions DESC
	`

	return s.db.Raw(sql, filtered).Scan(result).Error
}

// queryDepartmentTrend 查询部门每日贡献趋势
func (s *Server) queryDepartmentTrend(
	filtered *gorm.DB,
	result *[]DepartmentTrend,
) error {
	sql := departmentGroupsSQL + `
    SELECT
        DATE_FORMAT(fc.authored_at, '%Y-%m-%d') AS date,
        COALESCE(dg.department_id, 0) AS department_id,
        COALESCE(dg.department_description, '') AS department_description,
        COALESCE(SUM(fc.additions), 0) AS additions,
        COALESCE(SUM(fc.deletions), 0) AS deletions
    FROM (?) AS fc
    INNER JOIN projects p
        ON p.id = fc.project_id
    LEFT JOIN department_groups dg
        ON dg.group_id = p.group_id
    GROUP BY
        DATE_FORMAT(fc.authored_at, '%Y-%m-%d'),
        dg.department_id,
        dg.department_description
    ORDER BY date ASC, additions DESC
    `
	return s.db.Raw(sql, filtered).Scan(result).Error
}

// 确保 time 包在本文件中可用于时间字段相关扩展
var _ = time.Time{}

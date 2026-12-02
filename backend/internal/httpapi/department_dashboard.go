package httpapi

import (
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

// DepartmentStat 部门贡献统计
type DepartmentStat struct {
	DepartmentID          uint   `json:"departmentId"`
	DepartmentName        string `json:"departmentName"`
	DepartmentDescription string `json:"departmentDescription"`

	CommitCount  int64 `json:"commitCount"`
	Additions    int64 `json:"additions"`
	Deletions    int64 `json:"deletions"`
	NetAdditions int64 `json:"netAdditions"`
	Contributors int64 `json:"contributors"`
	ProjectCount int64 `json:"projectCount"`

	ContributorNames string                  `json:"contributorNames" gorm:"-"`
	ProjectDetails   []DepartmentProjectInfo `json:"projectDetails" gorm:"-"`
}

// DepartmentProjectInfo 部门项目详情
type DepartmentProjectInfo struct {
	ProjectID   uint   `json:"projectId"`
	Name        string `json:"name"`
	Path        string `json:"path"`
	WebURL      string `json:"webUrl"`
	Description string `json:"description"`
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
// 1. 以 is_department = 1 的 Group 作为部门群组。
// 2. 通过 parent_git_lab_id 递归查找所有下级 Group。
// 3. department_id 使用 groups.id，即本地数据库主键。
// 4. 同一条祖先-后代路径不允许重复标记部门。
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
	filtered := filteredCommits(s.db, f).Select(`
		commits.id,
		commits.project_id,
		commits.user_id,
		commits.author_name,
		commits.authored_at,
		commits.additions,
		commits.deletions
	`)

	result := departmentDashboardResponse{
		Departments: make([]DepartmentStat, 0),
		Trend:       make([]DepartmentTrend, 0),
	}

	// 1. 查询部门汇总数据
	if err := s.queryDepartmentStats(
		filtered,
		&result.Departments,
	); err != nil {
		internalError(c, err)
		return
	}

	// 2. 查询部门贡献者姓名（仅 GitLab 用户）
	if err := s.queryDepartmentContributors(
		filtered,
		&result.Departments,
	); err != nil {
		internalError(c, err)
		return
	}

	// 3. 查询部门项目详情
	if err := s.queryDepartmentProjects(
		filtered,
		&result.Departments,
	); err != nil {
		internalError(c, err)
		return
	}

	// 4. 查询部门每日贡献趋势
	if err := s.queryDepartmentTrend(
		filtered,
		&result.Trend,
	); err != nil {
		internalError(c, err)
		return
	}

	c.JSON(http.StatusOK, result)
}

// queryDepartmentStats 查询部门汇总统计
//
// 提交数、代码行数、项目数仍然统计全部符合条件的提交。
// 贡献者人数仅统计 is_git_lab_user = 1 的用户。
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
		COUNT(DISTINCT CASE
			WHEN u.is_git_lab_user = 1 THEN u.id
			ELSE NULL
		END) AS contributors,
		COUNT(DISTINCT p.id) AS project_count
	FROM (?) AS fc
	INNER JOIN projects p
		ON p.id = fc.project_id
	LEFT JOIN department_groups dg
		ON dg.group_id = p.group_id
	LEFT JOIN users u
		ON u.id = fc.user_id
	GROUP BY
		dg.department_id,
		dg.department_name,
		dg.department_description
	ORDER BY additions DESC
	`

	return s.db.Raw(sql, filtered).Scan(result).Error
}

// departmentContributorRow 部门贡献者查询结果
type departmentContributorRow struct {
	DepartmentID    uint   `gorm:"column:department_id"`
	UserID          uint   `gorm:"column:user_id"`
	ContributorName string `gorm:"column:contributor_name"`
}

// queryDepartmentContributors 查询部门贡献者姓名
//
// 仅显示 users.is_git_lab_user = 1 的用户。
// 按 user_id 去重，优先使用 users.name。
func (s *Server) queryDepartmentContributors(
	filtered *gorm.DB,
	result *[]DepartmentStat,
) error {
	sql := departmentGroupsSQL + `
	SELECT DISTINCT
		COALESCE(dg.department_id, 0) AS department_id,
		u.id AS user_id,
		COALESCE(
			NULLIF(u.name, ''),
			NULLIF(fc.author_name, ''),
			CONCAT('用户 #', u.id)
		) AS contributor_name
	FROM (?) AS fc
	INNER JOIN projects p
		ON p.id = fc.project_id
	LEFT JOIN department_groups dg
		ON dg.group_id = p.group_id
	INNER JOIN users u
		ON u.id = fc.user_id
		AND u.is_git_lab_user = 1
	ORDER BY
		department_id ASC,
		contributor_name ASC,
		user_id ASC
	`

	var rows []departmentContributorRow

	if err := s.db.Raw(sql, filtered).Scan(&rows).Error; err != nil {
		return err
	}

	// 按部门收集贡献者姓名
	namesMap := make(map[uint][]string)

	for _, row := range rows {
		name := strings.TrimSpace(row.ContributorName)
		if name == "" {
			continue
		}

		namesMap[row.DepartmentID] = append(
			namesMap[row.DepartmentID],
			name,
		)
	}

	// 组装为前端使用的“张三、李四”格式
	for i := range *result {
		departmentID := (*result)[i].DepartmentID

		(*result)[i].ContributorNames = strings.Join(
			namesMap[departmentID],
			"、",
		)
	}

	return nil
}

// departmentProjectRow 部门项目查询结果
type departmentProjectRow struct {
	DepartmentID uint   `gorm:"column:department_id"`
	ProjectID    uint   `gorm:"column:project_id"`
	Name         string `gorm:"column:name"`
	Path         string `gorm:"column:path"`
	WebURL       string `gorm:"column:web_url"`
	Description  string `gorm:"column:description"`
}

// queryDepartmentProjects 查询部门项目详情
//
// 项目范围与原来的 ProjectCount 保持一致：
// 只统计当前筛选时间范围内有提交记录的项目。
// Path 返回项目自身的完整路径，而不是所属 Group 的路径。
func (s *Server) queryDepartmentProjects(
	filtered *gorm.DB,
	result *[]DepartmentStat,
) error {
	sql := departmentGroupsSQL + `
	SELECT DISTINCT
		COALESCE(dg.department_id, 0) AS department_id,
		p.id AS project_id,
		p.name AS name,
		COALESCE(p.path_with_ns, '') AS path,
		p.web_url AS web_url,
		p.description AS description
	FROM (?) AS fc
	INNER JOIN projects p
		ON p.id = fc.project_id
	LEFT JOIN department_groups dg
		ON dg.group_id = p.group_id
	ORDER BY
		department_id ASC,
		p.name ASC
	`

	var rows []departmentProjectRow

	if err := s.db.Raw(sql, filtered).Scan(&rows).Error; err != nil {
		return err
	}

	// 建立 departmentId -> 统计结果下标的映射
	indexMap := make(map[uint]int, len(*result))

	for i := range *result {
		indexMap[(*result)[i].DepartmentID] = i

		// 保证 JSON 返回空数组而不是 null
		(*result)[i].ProjectDetails = make(
			[]DepartmentProjectInfo,
			0,
		)
	}

	// 按部门组装项目详情
	for _, row := range rows {
		index, exists := indexMap[row.DepartmentID]
		if !exists {
			continue
		}

		project := DepartmentProjectInfo{
			ProjectID:   row.ProjectID,
			Name:        row.Name,
			Path:        row.Path,
			WebURL:      row.WebURL,
			Description: row.Description,
		}

		(*result)[index].ProjectDetails = append(
			(*result)[index].ProjectDetails,
			project,
		)
	}

	return nil
}

// queryDepartmentTrend 查询部门每日贡献趋势
//
// 趋势仍然统计全部符合条件的提交，不受贡献者在职筛选影响。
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
	ORDER BY
		date ASC,
		additions DESC
	`

	return s.db.Raw(sql, filtered).Scan(result).Error
}

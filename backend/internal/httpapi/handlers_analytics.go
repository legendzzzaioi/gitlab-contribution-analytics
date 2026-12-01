package httpapi

import (
	"encoding/csv"
	"net/http"
	"strconv"
	"time"

	"gitlab-analytics/internal/model"

	"github.com/gin-gonic/gin"
)

// metricSummary 指标摘要
type metricSummary struct {
	Commits      int64 `json:"commits"`
	Additions    int64 `json:"additions"`
	Deletions    int64 `json:"deletions"`
	Contributors int64 `json:"contributors"`
	Projects     int64 `json:"projects"`
}

// trendPoint 趋势点
type trendPoint struct {
	Date      string `json:"date"`
	Commits   int64  `json:"commits"`
	Additions int64  `json:"additions"`
	Deletions int64  `json:"deletions"`
}

// contributorRow 贡献者行
type contributorRow struct {
	UserID         uint                       `json:"userId"`
	Name           string                     `json:"name"`
	Email          string                     `json:"email"`
	CommitCount    int64                      `json:"commitCount"`
	Additions      int64                      `json:"additions"`
	Deletions      int64                      `json:"deletions"`
	Projects       int64                      `json:"projects"`
	FirstCommit    *time.Time                 `json:"firstCommit"`
	LastCommit     *time.Time                 `json:"lastCommit"`
	ProjectDetails []contributorProjectDetail `json:"projectDetails" gorm:"-"`
}

// contributorProjectDetail 贡献者参与的项目明细
type contributorProjectDetail struct {
	ProjectID   uint   `json:"projectId"`
	Name        string `json:"name"`
	Path        string `json:"path"`
	WebURL      string `json:"webUrl"`
	GroupName   string `json:"groupName"`
	Description string `json:"description"`
}

// projectContributionRow 项目贡献行
type projectContributionRow struct {
	ProjectID        uint      `json:"projectId"`
	Name             string    `json:"name"`
	Path             string    `json:"path"`
	Description      string    `json:"description"`
	WebURL           string    `json:"webUrl"`
	GroupName        string    `json:"groupName"`
	CommitCount      int64     `json:"commitCount"`
	Contributors     int64     `json:"contributors"`
	ContributorNames string    `json:"contributorNames"`
	Additions        int64     `json:"additions"`
	Deletions        int64     `json:"deletions"`
	LastCommit       time.Time `json:"lastCommit"`
}

// projectRow 项目行
type projectRow struct {
	ProjectID    uint   `json:"projectId"`
	Name         string `json:"name"`
	Path         string `json:"path"`
	Description  string `json:"description"`
	GroupName    string `json:"groupName"`
	CommitCount  int64  `json:"commitCount"`
	Additions    int64  `json:"additions"`
	Deletions    int64  `json:"deletions"`
	Contributors int64  `json:"contributors"`
}

// projectTopRow 项目 Top 10 统计行
type projectTopRow struct {
	ProjectID    uint   `json:"projectId"`
	Name         string `json:"name"`
	Path         string `json:"path"`
	Description  string `json:"description"`
	GroupName    string `json:"groupName"`
	CommitCount  int64  `json:"commitCount"`
	Additions    int64  `json:"additions"`
	Deletions    int64  `json:"deletions"`
	NetChanges   int64  `json:"netChanges"`
	TotalChanges int64  `json:"totalChanges"`
	Contributors int64  `json:"contributors"`
}

// dashboard 获取仪表板数据
func (s *Server) dashboard(c *gin.Context) {
	f, err := parseFilters(c)
	if err != nil {
		badRequest(c, err.Error())
		return
	}

	var summary metricSummary
	if err := filteredCommits(s.db, f).
		Select(`
        COUNT(*) AS commits,
        COALESCE(SUM(commits.additions), 0) AS additions,
        COALESCE(SUM(commits.deletions), 0) AS deletions,
        COUNT(DISTINCT CASE
            WHEN users.is_git_lab_user = 1 THEN users.id
        END) AS contributors,
        COUNT(DISTINCT commits.project_id) AS projects
    `).
		Joins("LEFT JOIN users ON users.id = commits.user_id").
		Scan(&summary).Error; err != nil {
		internalError(c, err)
		return
	}

	var trend []trendPoint
	if err := filteredCommits(s.db, f).
		Select("DATE_FORMAT(commits.authored_at, '%Y-%m-%d') AS date, COUNT(*) AS commits, COALESCE(SUM(commits.additions),0) AS additions, COALESCE(SUM(commits.deletions),0) AS deletions").
		Group("date").
		Order("date").
		Scan(&trend).Error; err != nil {
		internalError(c, err)
		return
	}

	var contributors []contributorRow
	if err := filteredCommits(s.db, f).
		Joins("INNER JOIN users ON users.id = commits.user_id").
		Where("users.is_git_lab_user = ?", 1).
		Select(`
        users.id AS user_id,
        users.name AS name,
        users.email AS email,
        COUNT(*) AS commit_count,
        COALESCE(SUM(commits.additions), 0) AS additions,
        COALESCE(SUM(commits.deletions), 0) AS deletions,
        COUNT(DISTINCT commits.project_id) AS projects,
        MIN(commits.authored_at) AS first_commit,
        MAX(commits.authored_at) AS last_commit
    `).
		Group("users.id, users.name, users.email").
		Order("additions DESC, commit_count DESC").
		Limit(10).
		Scan(&contributors).Error; err != nil {
		internalError(c, err)
		return
	}

	var projects []projectRow
	if err := filteredCommits(s.db, f).
		Joins("LEFT JOIN users ON users.id = commits.user_id").
		Select(`
        projects.id AS project_id,
        projects.name AS name,
        projects.path_with_ns AS path,
        projects.description AS description,
        COALESCE(g.name, '未分组') AS group_name,
        COUNT(*) AS commit_count,
        COALESCE(SUM(commits.additions), 0) AS additions,
        COALESCE(SUM(commits.deletions), 0) AS deletions,
        COUNT(DISTINCT CASE
            WHEN users.is_git_lab_user = 1 THEN users.id
        END) AS contributors
    `).
		Group("projects.id, projects.name, projects.path_with_ns, g.name").
		Order("additions DESC, commit_count DESC").
		Limit(10).
		Scan(&projects).Error; err != nil {
		internalError(c, err)
		return
	}

	c.JSON(http.StatusOK, gin.H{"summary": summary, "trend": trend, "topContributors": contributors, "topProjects": projects})
}

// contributions 获取贡献数据
func (s *Server) contributions(c *gin.Context) {
	f, err := parseFilters(c)
	if err != nil {
		badRequest(c, err.Error())
		return
	}

	page, size := pageParams(c)

	// 统计贡献者总数
	var total int64
	if err := filteredCommits(s.db, f).
		Joins("INNER JOIN users ON users.id = commits.user_id").
		Where("users.is_git_lab_user = ?", 1).
		Select("COUNT(DISTINCT users.id)").
		Scan(&total).Error; err != nil {
		internalError(c, err)
		return
	}

	// 查询当前页贡献者统计
	var rows []contributorRow
	if err := filteredCommits(s.db, f).
		Joins("INNER JOIN users ON users.id = commits.user_id").
		Where("users.is_git_lab_user = ?", 1).
		Select(`
			users.id AS user_id,
			users.name AS name,
			users.email AS email,
			COUNT(*) AS commit_count,
			COALESCE(SUM(commits.additions), 0) AS additions,
			COALESCE(SUM(commits.deletions), 0) AS deletions,
			COUNT(DISTINCT commits.project_id) AS projects,
			MIN(commits.authored_at) AS first_commit,
			MAX(commits.authored_at) AS last_commit
		`).
		Group("users.id, users.name, users.email").
		Order("additions DESC, commit_count DESC").
		Offset((page - 1) * size).
		Limit(size).
		Scan(&rows).Error; err != nil {
		internalError(c, err)
		return
	}

	// 当前页没有贡献者时，直接返回
	if len(rows) == 0 {
		c.JSON(http.StatusOK, gin.H{
			"items":    rows,
			"page":     page,
			"pageSize": size,
			"total":    total,
		})
		return
	}

	// 提取当前页贡献者 ID
	userIDs := make([]uint, 0, len(rows))
	for _, row := range rows {
		userIDs = append(userIDs, row.UserID)
	}

	// 查询当前页贡献者与项目的对应关系
	type userProjectPair struct {
		UserID    uint `gorm:"column:user_id"`
		ProjectID uint `gorm:"column:project_id"`
	}

	var pairs []userProjectPair
	if err := filteredCommits(s.db, f).
		Joins("INNER JOIN users ON users.id = commits.user_id").
		Where("users.is_git_lab_user = ?", 1).
		Where("commits.user_id IN ?", userIDs).
		Select(`
			commits.user_id AS user_id,
			commits.project_id AS project_id
		`).
		Distinct().
		Scan(&pairs).Error; err != nil {
		internalError(c, err)
		return
	}

	// 提取项目 ID，并建立用户与项目的关联
	projectIDs := make([]uint, 0)
	userProjectMap := make(map[uint][]uint)

	projectIDSet := make(map[uint]struct{})

	for _, pair := range pairs {
		userProjectMap[pair.UserID] = append(
			userProjectMap[pair.UserID],
			pair.ProjectID,
		)

		if _, exists := projectIDSet[pair.ProjectID]; !exists {
			projectIDSet[pair.ProjectID] = struct{}{}
			projectIDs = append(projectIDs, pair.ProjectID)
		}
	}

	// 批量查询项目详情
	projectDetailMap := make(map[uint]contributorProjectDetail)

	if len(projectIDs) > 0 {
		var projects []model.Project

		if err := s.db.
			Preload("Group").
			Where("id IN ?", projectIDs).
			Find(&projects).Error; err != nil {
			internalError(c, err)
			return
		}

		for _, project := range projects {
			groupName := "未分组"
			if project.Group != nil {
				groupName = project.Group.Name
			}

			projectDetailMap[project.ID] = contributorProjectDetail{
				ProjectID:   project.ID,
				Name:        project.Name,
				Path:        project.PathWithNS,
				WebURL:      project.WebURL,
				GroupName:   groupName,
				Description: project.Description,
			}
		}
	}

	// 将项目明细组装到贡献者数据中
	for i := range rows {
		rows[i].ProjectDetails = []contributorProjectDetail{}

		for _, projectID := range userProjectMap[rows[i].UserID] {
			if detail, exists := projectDetailMap[projectID]; exists {
				rows[i].ProjectDetails = append(
					rows[i].ProjectDetails,
					detail,
				)
			}
		}
	}

	c.JSON(http.StatusOK, gin.H{
		"items":    rows,
		"page":     page,
		"pageSize": size,
		"total":    total,
	})
}

// commits 获取提交数据
func (s *Server) commits(c *gin.Context) {
	f, err := parseFilters(c)
	if err != nil {
		badRequest(c, err.Error())
		return
	}
	page, size := pageParams(c)

	q := filteredCommits(s.db, f).
		Joins("INNER JOIN users ON users.id = commits.user_id").
		Where("users.is_git_lab_user = ?", 1)

	var total int64
	if err := q.Count(&total).Error; err != nil {
		internalError(c, err)
		return
	}

	var commits []model.Commit
	if err := q.
		Preload("Project.Group").
		Preload("User").
		Order("commits.authored_at DESC").
		Offset((page - 1) * size).
		Limit(size).
		Find(&commits).Error; err != nil {
		internalError(c, err)
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"items":    commits,
		"page":     page,
		"pageSize": size,
		"total":    total,
	})
}

// exportCommits 导出提交数据
func (s *Server) exportCommits(c *gin.Context) {
	f, err := parseFilters(c)
	if err != nil {
		badRequest(c, err.Error())
		return
	}

	var commits []model.Commit
	if err := filteredCommits(s.db, f).
		Joins("INNER JOIN users ON users.id = commits.user_id").
		Where("users.is_git_lab_user = ?", 1).
		Preload("Project.Group").
		Preload("User").
		Order("commits.authored_at DESC").
		Limit(10000).
		Find(&commits).Error; err != nil {
		internalError(c, err)
		return
	}

	c.Header("Content-Disposition", "attachment; filename=gitlab-contributions.csv")
	c.Header("Content-Type", "text/csv; charset=utf-8")
	c.Writer.Write([]byte("\xEF\xBB\xBF"))

	writer := csv.NewWriter(c.Writer)
	defer writer.Flush()

	_ = writer.Write([]string{
		"提交时间", "贡献者", "邮箱", "项目组", "项目",
		"SHA", "标题", "新增行", "删除行", "净变化", "GitLab 链接",
	})

	for _, item := range commits {
		name := item.AuthorName
		email := item.AuthorEmail

		if item.User != nil {
			name = item.User.Name
			email = item.User.Email
		}

		group := ""
		if item.Project.Group != nil {
			group = item.Project.Group.Name
		}

		_ = writer.Write([]string{
			item.AuthoredAt.Format("2006-01-02 15:04:05"),
			name,
			email,
			group,
			item.Project.PathWithNS,
			item.ShortSHA,
			item.Title,
			strconv.Itoa(item.Additions),
			strconv.Itoa(item.Deletions),
			strconv.Itoa(item.Additions - item.Deletions),
			item.WebURL,
		})
	}
}

// projectContributions 获取项目贡献统计
func (s *Server) projectContributions(c *gin.Context) {
	f, err := parseFilters(c)
	if err != nil {
		badRequest(c, err.Error())
		return
	}

	page, size := pageParams(c)

	// 项目总数：按项目去重统计
	var total int64
	if err := filteredCommits(s.db, f).
		Distinct("commits.project_id").
		Count(&total).Error; err != nil {
		internalError(c, err)
		return
	}

	// 项目贡献统计
	var rows []projectContributionRow
	if err := filteredCommits(s.db, f).
		Joins("LEFT JOIN users ON users.id = commits.user_id").
		Select(`
			projects.id AS project_id,
			projects.name AS name,
			projects.path_with_ns AS path,
			projects.description AS description,
			projects.web_url AS web_url,
			COALESCE(g.name, '未分组') AS group_name,
			COUNT(*) AS commit_count,
			COUNT(DISTINCT CASE
				WHEN users.is_git_lab_user = 1 THEN users.id
			END) AS contributors,
			COALESCE(
				GROUP_CONCAT(
					DISTINCT CASE
						WHEN users.is_git_lab_user = 1
						THEN CONCAT(users.id, ':', users.name)
					END
					ORDER BY users.name
					SEPARATOR '、'
				),
				''
			) AS contributor_names,
			COALESCE(SUM(commits.additions), 0) AS additions,
			COALESCE(SUM(commits.deletions), 0) AS deletions,
			MAX(commits.authored_at) AS last_commit
		`).
		Group(`
			projects.id,
			projects.name,
			projects.path_with_ns,
			projects.description,
			projects.web_url,
			g.name
		`).
		Order("additions DESC, commit_count DESC").
		Offset((page - 1) * size).
		Limit(size).
		Scan(&rows).Error; err != nil {
		internalError(c, err)
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"items":    rows,
		"page":     page,
		"pageSize": size,
		"total":    total,
	})
}

// projectTop 获取项目 Top 10 统计
func (s *Server) projectTop(c *gin.Context) {
	f, err := parseFilters(c)
	if err != nil {
		badRequest(c, err.Error())
		return
	}

	// 按新增代码量排名，取前 10
	var topAdditions []projectTopRow

	if err := filteredCommits(s.db, f).
		Joins("LEFT JOIN users ON users.id = commits.user_id").
		Select(`
			projects.id AS project_id,
			projects.name AS name,
			projects.path_with_ns AS path,
			projects.description AS description,
			COALESCE(g.name, '未分组') AS group_name,
			COUNT(*) AS commit_count,
			COALESCE(SUM(commits.additions), 0) AS additions,
			COALESCE(SUM(commits.deletions), 0) AS deletions,
			COALESCE(SUM(commits.additions), 0) -
				COALESCE(SUM(commits.deletions), 0) AS net_changes,
			COALESCE(SUM(commits.additions), 0) +
				COALESCE(SUM(commits.deletions), 0) AS total_changes,
			COUNT(DISTINCT CASE
				WHEN users.is_git_lab_user = 1 THEN users.id
			END) AS contributors
		`).
		Group(`
			projects.id,
			projects.name,
			projects.path_with_ns,
			g.name
		`).
		Order("additions DESC, commit_count DESC").
		Limit(10).
		Scan(&topAdditions).Error; err != nil {
		internalError(c, err)
		return
	}

	// 按总代码变更量（新增 + 删除）排名，取前 10
	var topChanges []projectTopRow

	if err := filteredCommits(s.db, f).
		Joins("LEFT JOIN users ON users.id = commits.user_id").
		Select(`
			projects.id AS project_id,
			projects.name AS name,
			projects.path_with_ns AS path,
			projects.description AS description,
			COALESCE(g.name, '未分组') AS group_name,
			COUNT(*) AS commit_count,
			COALESCE(SUM(commits.additions), 0) AS additions,
			COALESCE(SUM(commits.deletions), 0) AS deletions,
			COALESCE(SUM(commits.additions), 0) -
				COALESCE(SUM(commits.deletions), 0) AS net_changes,
			COALESCE(SUM(commits.additions), 0) +
				COALESCE(SUM(commits.deletions), 0) AS total_changes,
			COUNT(DISTINCT CASE
				WHEN users.is_git_lab_user = 1 THEN users.id
			END) AS contributors
		`).
		Group(`
			projects.id,
			projects.name,
			projects.path_with_ns,
			g.name
		`).
		Order("total_changes DESC, additions DESC").
		Limit(10).
		Scan(&topChanges).Error; err != nil {
		internalError(c, err)
		return
	}

	// 保证无数据时返回空数组，而不是 null
	if topAdditions == nil {
		topAdditions = []projectTopRow{}
	}
	if topChanges == nil {
		topChanges = []projectTopRow{}
	}

	c.JSON(http.StatusOK, gin.H{
		"topAdditions": topAdditions,
		"topChanges":   topChanges,
	})
}

// syncRuns 获取同步运行记录
func (s *Server) syncRuns(c *gin.Context) {
	var runs []model.SyncRun
	if err := s.db.Order("started_at DESC").Limit(50).Find(&runs).Error; err != nil {
		internalError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"items": runs})
}

// syncStatus 获取同步状态
func (s *Server) syncStatus(c *gin.Context) {
	var run model.SyncRun
	_ = s.db.Order("started_at DESC").First(&run).Error
	var setting model.Setting
	_ = s.db.First(&setting, 1).Error
	c.JSON(http.StatusOK, gin.H{"lastRun": run, "lastSuccessAt": setting.LastSuccessAt})
}

// startSync 启动同步
func (s *Server) startSync(c *gin.Context) {
	var input struct {
		Full bool `json:"full"`
	}
	_ = c.ShouldBindJSON(&input)
	result := s.syncer.StartAsync(input.Full)
	status := http.StatusAccepted
	if !result.Started {
		status = http.StatusConflict
	}
	c.JSON(status, result)
}

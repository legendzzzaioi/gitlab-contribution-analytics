package httpapi

import (
	"errors"
	"net/http"
	"strconv"

	"gitlab-analytics/internal/model"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

var (
	errDepartmentAncestorExists   = errors.New("上级群组已经标记为部门，不能重复标记")
	errDepartmentDescendantExists = errors.New("下级群组已经标记为部门，不能重复标记")
)

// updateGroupDepartment 更新群组的部门标记。
// 允许任意层级群组标记，但同一条祖先-后代路径上只能存在一个部门标记。
func (s *Server) updateGroupDepartment(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil || id == 0 {
		badRequest(c, "群组 ID 不正确")
		return
	}

	var input struct {
		IsDepartment *bool `json:"isDepartment"`
	}

	if err := c.ShouldBindJSON(&input); err != nil {
		badRequest(c, "请求参数不正确")
		return
	}
	if input.IsDepartment == nil {
		badRequest(c, "请提供 isDepartment 参数")
		return
	}

	var updatedGroup model.Group

	err = s.db.Transaction(func(tx *gorm.DB) error {
		// 获取当前群组。
		if err := tx.First(&updatedGroup, uint(id)).Error; err != nil {
			return err
		}

		// 取消标记：只修改当前群组，不影响其他群组。
		if !*input.IsDepartment {
			if err := tx.Model(&updatedGroup).
				Update("is_department", false).Error; err != nil {
				return err
			}

			updatedGroup.IsDepartment = false
			return nil
		}

		// 已经标记过则直接返回。
		if updatedGroup.IsDepartment {
			return nil
		}

		// 读取所有群组，构建 GitLab ID -> Group 的索引。
		var groups []model.Group
		if err := tx.Find(&groups).Error; err != nil {
			return err
		}

		groupByGitLabID := make(map[int64]model.Group, len(groups))
		for _, group := range groups {
			groupByGitLabID[group.GitLabID] = group
		}

		// 检查所有祖先群组。
		parentID := updatedGroup.ParentGitLabID
		visited := make(map[int64]bool)

		for parentID != 0 {
			if visited[parentID] {
				break
			}
			visited[parentID] = true

			parent, exists := groupByGitLabID[parentID]
			if !exists {
				break
			}

			if parent.IsDepartment {
				return errDepartmentAncestorExists
			}

			parentID = parent.ParentGitLabID
		}

		// 检查所有下级群组。
		childrenByParent := make(map[int64][]model.Group)
		for _, group := range groups {
			childrenByParent[group.ParentGitLabID] = append(
				childrenByParent[group.ParentGitLabID],
				group,
			)
		}

		var checkDescendants func(parentGitLabID int64, visited map[int64]bool) error
		checkDescendants = func(parentGitLabID int64, visited map[int64]bool) error {
			for _, child := range childrenByParent[parentGitLabID] {
				if visited[child.GitLabID] {
					continue
				}
				visited[child.GitLabID] = true

				if child.IsDepartment {
					return errDepartmentDescendantExists
				}

				if err := checkDescendants(child.GitLabID, visited); err != nil {
					return err
				}
			}
			return nil
		}

		if err := checkDescendants(
			updatedGroup.GitLabID,
			make(map[int64]bool),
		); err != nil {
			return err
		}

		// 检查通过，设置当前群组为部门。
		if err := tx.Model(&updatedGroup).
			Update("is_department", true).Error; err != nil {
			return err
		}

		updatedGroup.IsDepartment = true
		return nil
	})

	if err != nil {
		switch {
		case errors.Is(err, gorm.ErrRecordNotFound):
			c.JSON(http.StatusNotFound, gin.H{
				"message": "群组不存在",
			})
		case errors.Is(err, errDepartmentAncestorExists),
			errors.Is(err, errDepartmentDescendantExists):
			c.JSON(http.StatusConflict, gin.H{
				"message": err.Error(),
			})
		default:
			internalError(c, err)
		}
		return
	}

	message := "部门标记已取消"
	if updatedGroup.IsDepartment {
		message = "部门标记设置成功"
	}

	c.JSON(http.StatusOK, gin.H{
		"message": message,
		"item":    updatedGroup,
	})
}

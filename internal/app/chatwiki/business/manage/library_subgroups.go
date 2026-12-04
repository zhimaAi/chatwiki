// Copyright © 2016- 2025 Wuhan Sesame Small Customer Service Network Technology Co., Ltd.

package manage

import (
	"chatwiki/internal/app/chatwiki/common"
	"chatwiki/internal/app/chatwiki/define"
	"chatwiki/internal/app/chatwiki/i18n"
	"database/sql"
	"errors"
	"slices"

	"github.com/gin-gonic/gin"
	"github.com/lib/pq"
	"github.com/zhimaAi/go_tools/logs"
	"github.com/zhimaAi/go_tools/msql"
	"github.com/zhimaAi/go_tools/tool"
)

type libraryGroupError string

func (e libraryGroupError) Error() string { return string(e) }

const (
	libraryGroupNotFound      = libraryGroupError("no_data")
	libraryGroupDuplicateName = libraryGroupError("library_group_duplicate")
	libraryGroupInvalidParent = libraryGroupError("library_group_invalid_parent")
	libraryGroupExamplesExist = libraryGroupError("library_group_examples_exist")
)

type libraryGroup struct {
	id       int
	parentID int
	name     string
}

func loadLibraryGroups(c *gin.Context, tx *sql.Tx, userID, libraryID, groupType int) ([]libraryGroup, error) {
	rows, err := tx.QueryContext(c.Request.Context(), `
		SELECT id, parent_id, group_name FROM chat_ai_library_group
		WHERE admin_user_id = $1 AND library_id = $2 AND group_type = $3 ORDER BY sort DESC, id ASC
	`, userID, libraryID, groupType)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var groups []libraryGroup
	for rows.Next() {
		var group libraryGroup
		if err := rows.Scan(&group.id, &group.parentID, &group.name); err != nil {
			return nil, err
		}
		groups = append(groups, group)
	}
	return groups, rows.Err()
}

func findLibraryGroup(groups []libraryGroup, id int) libraryGroup {
	for _, group := range groups {
		if group.id == id {
			return group
		}
	}
	return libraryGroup{}
}

func validateLibraryGroupChange(groups []libraryGroup, group libraryGroup, parentID int, name string) error {
	if group.parentID != parentID && parentID > 0 {
		parent := findLibraryGroup(groups, parentID)
		if parent.id == 0 || parent.id == group.id || parent.parentID > 0 {
			return libraryGroupInvalidParent
		}
		for _, candidate := range groups {
			if group.id > 0 && candidate.parentID == group.id {
				return libraryGroupInvalidParent
			}
		}
	}
	if group.id > 0 && group.parentID == parentID && group.name == name {
		return nil
	}
	for _, candidate := range groups {
		if candidate.id != group.id && candidate.parentID == parentID && candidate.name == name {
			return libraryGroupDuplicateName
		}
	}
	return nil
}

func editLibraryGroups(c *gin.Context, userID, libraryID int, change func(*sql.Tx) (any, error)) {
	result, err := func() (any, error) {
		db, err := msql.GetDB(define.Postgres)
		if err != nil {
			return nil, err
		}
		ctx := c.Request.Context()
		tx, err := db.BeginTx(ctx, nil)
		if err != nil {
			return nil, err
		}
		defer tx.Rollback()

		// Serialize hierarchy edits and name checks within the same library.
		var lockedID int
		err = tx.QueryRowContext(ctx, "SELECT id FROM chat_ai_library WHERE id = $1 AND admin_user_id = $2 FOR UPDATE", libraryID, userID).Scan(&lockedID)
		if errors.Is(err, sql.ErrNoRows) {
			return nil, libraryGroupNotFound
		}
		if err != nil {
			return nil, err
		}
		result, err := change(tx)
		if err != nil {
			return nil, err
		}
		return result, tx.Commit()
	}()
	if err == nil {
		common.FmtOk(c, result)
		return
	}
	var groupErr libraryGroupError
	if errors.As(err, &groupErr) {
		common.FmtError(c, string(groupErr))
		return
	}
	logs.Error(err.Error())
	common.FmtError(c, "sys_err")
}

func insertLibraryGroupExamples(c *gin.Context, tx *sql.Tx, userID, libraryID, groupType int) error {
	ctx := c.Request.Context()
	lang := common.GetLang(c)
	now := tool.Time2Int()
	var productID int
	err := tx.QueryRowContext(ctx, `
		INSERT INTO chat_ai_library_group (admin_user_id, library_id, group_type, group_name, sort, create_time, update_time)
		VALUES ($1, $2, $3, $4, 3, $5, $5) RETURNING id
	`, userID, libraryID, groupType, i18n.Show(lang, "library_group_sample_product"), now).Scan(&productID)
	if err != nil {
		return err
	}
	_, err = tx.ExecContext(ctx, `
		INSERT INTO chat_ai_library_group (admin_user_id, library_id, group_type, parent_id, group_name, sort, create_time, update_time)
		VALUES ($1, $2, $3, $4, $5, 1, $8, $8),
		       ($1, $2, $3, 0, $6, 2, $8, $8),
		       ($1, $2, $3, 0, $7, 1, $8, $8)
	`, userID, libraryID, groupType, productID, i18n.Show(lang, "library_group_sample_pricing"),
		i18n.Show(lang, "library_group_sample_support"), i18n.Show(lang, "library_group_sample_faq"), now)
	return err
}

func libraryGroupMove(groups []libraryGroup, id, targetID int, position string) (int, []int, error) {
	group := findLibraryGroup(groups, id)
	target := findLibraryGroup(groups, targetID)
	if group.id == 0 || target.id == 0 {
		return 0, nil, libraryGroupNotFound
	}
	if id == targetID || target.parentID == id {
		return 0, nil, libraryGroupInvalidParent
	}
	parentID := target.parentID
	if position == "inside" {
		parentID = target.id
	}
	if err := validateLibraryGroupChange(groups, group, parentID, group.name); err != nil {
		return 0, nil, err
	}
	var siblings []int
	for _, item := range groups {
		if item.id != id && item.parentID == parentID {
			siblings = append(siblings, item.id)
		}
	}
	if position == "inside" {
		return parentID, append(siblings, id), nil
	}
	index := slices.Index(siblings, targetID)
	if position == "after" {
		index++
	}
	return parentID, slices.Insert(siblings, index, id), nil
}

func MoveLibraryGroup(c *gin.Context) {
	userID := GetAdminUserId(c)
	if userID == 0 {
		return
	}
	var req struct {
		ID        int    `form:"id" binding:"gt=0"`
		TargetID  int    `form:"target_id" binding:"gt=0"`
		LibraryID int    `form:"library_id" binding:"gt=0"`
		GroupType int    `form:"group_type" binding:"oneof=0 1"`
		Position  string `form:"position" binding:"oneof=before after inside"`
	}
	if err := c.ShouldBind(&req); err != nil {
		common.FmtError(c, "param_err", "library_group")
		return
	}
	editLibraryGroups(c, userID, req.LibraryID, func(tx *sql.Tx) (any, error) {
		groups, err := loadLibraryGroups(c, tx, userID, req.LibraryID, req.GroupType)
		if err != nil {
			return nil, err
		}
		parentID, siblings, err := libraryGroupMove(groups, req.ID, req.TargetID, req.Position)
		if err != nil {
			return nil, err
		}
		_, err = tx.ExecContext(c.Request.Context(), `
			UPDATE chat_ai_library_group AS groups
			SET parent_id = $1, sort = $3 - positions.ordinality, update_time = $4
			FROM unnest($2::int[]) WITH ORDINALITY AS positions(id, ordinality)
			WHERE groups.id = positions.id AND (groups.parent_id <> $1 OR groups.sort <> $3 - positions.ordinality)
		`, parentID, pq.Array(siblings), len(siblings)+1, tool.Time2Int())
		return nil, err
	})
}

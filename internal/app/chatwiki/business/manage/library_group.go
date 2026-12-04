// Copyright © 2016- 2025 Wuhan Sesame Small Customer Service Network Technology Co., Ltd.

package manage

import (
	"chatwiki/internal/app/chatwiki/common"
	"chatwiki/internal/app/chatwiki/define"
	"chatwiki/internal/app/chatwiki/i18n"
	"chatwiki/internal/app/chatwiki/middlewares"
	"chatwiki/internal/pkg/lib_web"
	"database/sql"
	"errors"
	"net/http"
	"strings"
	"unicode/utf8"

	"github.com/gin-gonic/gin"
	"github.com/spf13/cast"
	"github.com/zhimaAi/go_tools/logs"
	"github.com/zhimaAi/go_tools/msql"
	"github.com/zhimaAi/go_tools/tool"
)

func GetLibraryGroup(c *gin.Context) {
	var adminUserId int
	if adminUserId = GetAdminUserId(c); adminUserId == 0 {
		return
	}
	userId := getLoginUserId(c)
	if userId <= 0 {
		common.FmtErrorWithCode(c, http.StatusUnauthorized, `user_no_login`)
		return
	}
	req := BridgeGetLibraryGroupReq{}
	err := common.RequestParamsBind(&req, c)
	if err != nil {
		common.FmtError(c, `param_err`, middlewares.GetValidateErr(req, err, common.GetLang(c)).Error())
		return
	}
	list, httpStatus, err := BridgeGetLibraryGroup(adminUserId, userId, common.GetLang(c), &req)
	common.FmtBridgeResponse(c, list, httpStatus, err)
}

func SaveLibraryGroup(c *gin.Context) {
	var userId int
	if userId = GetAdminUserId(c); userId == 0 {
		return
	}
	var req struct {
		ID          int     `form:"id" binding:"min=0"`
		LibraryID   int     `form:"library_id" binding:"gt=0"`
		GroupType   int     `form:"group_type" binding:"oneof=0 1"`
		ParentID    *int    `form:"parent_id" binding:"omitempty,min=0"`
		Name        string  `form:"group_name"`
		Description *string `form:"description" binding:"omitempty,max=255"`
		Examples    bool    `form:"examples"`
	}
	if err := c.ShouldBind(&req); err != nil {
		common.FmtError(c, "param_err", "library_group")
		return
	}
	groupName := strings.TrimSpace(req.Name)
	if !req.Examples && (groupName == "" || utf8.RuneCountInString(groupName) > 50) {
		common.FmtError(c, "param_invalid", "group_name")
		return
	}
	editLibraryGroups(c, userId, req.LibraryID, func(tx *sql.Tx) (any, error) {
		groups, err := loadLibraryGroups(c, tx, userId, req.LibraryID, req.GroupType)
		if err != nil {
			return nil, err
		}
		if req.Examples {
			if len(groups) > 0 {
				return nil, libraryGroupExamplesExist
			}
			return nil, insertLibraryGroupExamples(c, tx, userId, req.LibraryID, req.GroupType)
		}
		group := findLibraryGroup(groups, req.ID)
		if req.ID > 0 && group.id == 0 {
			return nil, libraryGroupNotFound
		}
		parentID := group.parentID
		if req.ParentID != nil {
			parentID = *req.ParentID
		}
		if err := validateLibraryGroupChange(groups, group, parentID, groupName); err != nil {
			return nil, err
		}
		ctx := c.Request.Context()
		now := tool.Time2Int()
		if group.id == 0 {
			var id int
			err := tx.QueryRowContext(ctx, `
				INSERT INTO chat_ai_library_group (admin_user_id, library_id, group_type, parent_id, group_name, description, sort, create_time, update_time)
				VALUES ($1, $2, $3, $4, $5, COALESCE($6, ''), CASE WHEN $3 = 1 THEN (
					SELECT COALESCE(MAX(sort), 0) + 1 FROM chat_ai_library_group
					WHERE admin_user_id = $1 AND library_id = $2 AND group_type = $3 AND parent_id = $4
				) ELSE 0 END, $7, $7) RETURNING id
			`, userId, req.LibraryID, req.GroupType, parentID, groupName, req.Description, now).Scan(&id)
			return id, err
		}
		_, err = tx.ExecContext(ctx, `
			UPDATE chat_ai_library_group SET group_name = $1, parent_id = $2, description = COALESCE($3, description),
				sort = CASE WHEN parent_id = $2 THEN sort ELSE 0 END, update_time = $4
			WHERE id = $5
		`, groupName, parentID, req.Description, now, group.id)
		return group.id, err
	})
}

func DeleteLibraryGroup(c *gin.Context) {
	var userId int
	if userId = GetAdminUserId(c); userId == 0 {
		return
	}
	var req struct {
		ID int `form:"id" binding:"gt=0"`
	}
	if err := c.ShouldBind(&req); err != nil {
		common.FmtError(c, "param_invalid", "id")
		return
	}
	m := msql.Model(`chat_ai_library_group`, define.Postgres)
	group, err := m.Where(`id`, cast.ToString(req.ID)).Where(`admin_user_id`, cast.ToString(userId)).
		Field(`library_id,group_type`).Find()
	if err != nil {
		logs.Error(err.Error())
		common.FmtError(c, `sys_err`)
		return
	}
	libraryId := cast.ToInt(group[`library_id`])
	if libraryId <= 0 {
		common.FmtError(c, `no_data`)
		return
	}
	groupType := cast.ToInt(group[`group_type`])
	ctx := c.Request.Context()
	editLibraryGroups(c, userId, libraryId, func(tx *sql.Tx) (any, error) {
		var exists bool
		if err := tx.QueryRowContext(ctx, "SELECT EXISTS (SELECT 1 FROM chat_ai_library_group WHERE id = $1 AND admin_user_id = $2 AND library_id = $3)", req.ID, userId, libraryId).Scan(&exists); err != nil {
			return nil, err
		}
		if !exists {
			return nil, libraryGroupNotFound
		}
		where := "admin_user_id = $1 AND library_id = $2 AND group_type = $3 AND (id = $4 OR parent_id = $4)"
		tables := []string{"chat_ai_library_file"}
		if groupType == define.LibraryGroupTypeQA {
			// QA imports store the group on both the source file and its individual questions.
			tables = append(tables, "chat_ai_library_file_data")
		}
		for _, table := range tables {
			if _, err := tx.ExecContext(ctx, `
				UPDATE `+table+` SET group_id = 0, update_time = $5
				WHERE admin_user_id = $1 AND library_id = $2
				AND group_id IN (SELECT id FROM chat_ai_library_group WHERE `+where+`)
			`, userId, libraryId, groupType, req.ID, tool.Time2Int()); err != nil {
				return nil, err
			}
		}
		_, err := tx.ExecContext(ctx, "DELETE FROM chat_ai_library_group WHERE "+where, userId, libraryId, groupType, req.ID)
		return nil, err
	})
}

func GetLibraryListGroup(c *gin.Context) {
	var adminUserId int
	if adminUserId = GetAdminUserId(c); adminUserId == 0 {
		return
	}
	userId := getLoginUserId(c)
	if userId <= 0 {
		common.FmtErrorWithCode(c, http.StatusUnauthorized, `user_no_login`)
		return
	}
	req := BridgeLibraryListGroupReq{}
	if err := c.ShouldBindQuery(&req); err != nil {
		common.FmtError(c, `param_err`, middlewares.GetValidateErr(req, err, common.GetLang(c)).Error())
		return
	}
	list, httpStatus, err := BridgeGetLibraryListGroup(adminUserId, userId, common.GetLang(c), &req)
	common.FmtBridgeResponse(c, list, httpStatus, err)
	return
}

func SaveLibraryListGroup(c *gin.Context) {
	var userId int
	if userId = GetAdminUserId(c); userId == 0 {
		return
	}
	var err error
	//get params
	id := cast.ToInt64(c.PostForm(`id`))
	groupName := strings.TrimSpace(c.PostForm(`group_name`))
	//check required
	if id < 0 || len(groupName) == 0 {
		c.String(http.StatusOK, lib_web.FmtJson(nil, errors.New(i18n.Show(common.GetLang(c), `param_lack`))))
		return
	}

	if utf8.RuneCountInString(groupName) > 50 {
		c.String(http.StatusOK, lib_web.FmtJson(nil, errors.New(i18n.Show(common.GetLang(c), `param_invalid`, `group_name`))))
		return
	}

	//data check
	m := msql.Model(`chat_ai_library_list_group`, define.Postgres)
	if id > 0 {
		groupId, err := m.Where(`id`, cast.ToString(id)).Where(`admin_user_id`, cast.ToString(userId)).Value(`id`)
		if err != nil {
			logs.Error(err.Error())
			c.String(http.StatusOK, lib_web.FmtJson(nil, errors.New(i18n.Show(common.GetLang(c), `sys_err`))))
			return
		}
		if cast.ToUint(groupId) == 0 {
			c.String(http.StatusOK, lib_web.FmtJson(nil, errors.New(i18n.Show(common.GetLang(c), `no_data`))))
			return
		}
	}

	//database dispose
	data := msql.Datas{
		`group_name`:  groupName,
		`update_time`: tool.Time2Int(),
	}
	if id > 0 {
		_, err = m.Where(`id`, cast.ToString(id)).Update(data)
		if err != nil {
			logs.Error(err.Error())
			c.String(http.StatusOK, lib_web.FmtJson(nil, errors.New(i18n.Show(common.GetLang(c), `sys_err`))))
			return
		}
	} else {
		sort, _ := m.Where(`admin_user_id`, cast.ToString(userId)).Max(`sort`)
		data[`admin_user_id`] = userId
		data[`sort`] = cast.ToInt(sort) + 1
		data[`create_time`] = data[`update_time`]
		id, err = m.Insert(data, `id`)
		if err != nil {
			logs.Error(err.Error())
			c.String(http.StatusOK, lib_web.FmtJson(nil, errors.New(i18n.Show(common.GetLang(c), `sys_err`))))
			return
		}
	}
	c.String(http.StatusOK, lib_web.FmtJson(id, nil))
}

func DeleteLibraryListGroup(c *gin.Context) {
	var userId int
	if userId = GetAdminUserId(c); userId == 0 {
		return
	}
	id := cast.ToInt(c.PostForm(`id`))
	if id <= 0 {
		c.String(http.StatusOK, lib_web.FmtJson(nil, errors.New(i18n.Show(common.GetLang(c), `param_lack`))))
		return
	}

	m := msql.Model(`chat_ai_library_list_group`, define.Postgres)
	// Check whether the group exists
	groupId, err := m.Where(`id`, cast.ToString(id)).Where(`admin_user_id`, cast.ToString(userId)).Value(`id`)
	if err != nil {
		logs.Error(err.Error())
		c.String(http.StatusOK, lib_web.FmtJson(nil, errors.New(i18n.Show(common.GetLang(c), `sys_err`))))
		return
	}
	if cast.ToUint(groupId) == 0 {
		c.String(http.StatusOK, lib_web.FmtJson(nil, errors.New(i18n.Show(common.GetLang(c), `no_data`))))
		return
	}

	// Move items under this group to Ungrouped
	_, err = msql.Model(`chat_ai_library`, define.Postgres).Where(`admin_user_id`, cast.ToString(userId)).
		Where(`group_id`, cast.ToString(id)).
		Update(msql.Datas{`group_id`: `0`, `update_time`: tool.Time2Int()})
	if err != nil {
		logs.Error(err.Error())
		c.String(http.StatusOK, lib_web.FmtJson(nil, errors.New(i18n.Show(common.GetLang(c), `sys_err`))))
		return
	}

	// Delete group
	_, err = m.Where(`id`, cast.ToString(id)).Where(`admin_user_id`, cast.ToString(userId)).Delete()
	if err != nil {
		logs.Error(err.Error())
		c.String(http.StatusOK, lib_web.FmtJson(nil, errors.New(i18n.Show(common.GetLang(c), `sys_err`))))
		return
	}
	c.String(http.StatusOK, lib_web.FmtJson(nil, nil))
}

func SortLibararyListGroup(c *gin.Context) {
	var userId int
	if userId = GetAdminUserId(c); userId == 0 {
		return
	}
	sortGroup := strings.TrimSpace(c.PostForm(`sort_group`))
	sortSense := cast.ToInt(c.DefaultPostForm(`sense`, `0`))
	if len(sortGroup) == 0 {
		c.String(http.StatusOK, lib_web.FmtJson(nil, errors.New(i18n.Show(common.GetLang(c), `param_lack`))))
		return
	}
	groupList := []msql.Datas{}
	tool.JsonDecode(sortGroup, &groupList)
	m := msql.Model(`chat_ai_library_list_group`, define.Postgres)
	if sortSense == define.LibraryGroupTypeFile {
		m = msql.Model(`chat_ai_library_group`, define.Postgres)
	}
	for _, item := range groupList {
		if cast.ToInt(item[`id`]) <= 0 {
			continue
		}
		_, err := m.Where(`admin_user_id`, cast.ToString(userId)).
			Where(`id`, cast.ToString(item[`id`])).
			Update(msql.Datas{`sort`: cast.ToInt(item[`sort`]), `update_time`: tool.Time2Int()})
		if err != nil {
			logs.Error(err.Error())
			c.String(http.StatusOK, lib_web.FmtJson(nil, errors.New(i18n.Show(common.GetLang(c), `sys_err`))))
			return
		}
	}
	c.String(http.StatusOK, lib_web.FmtJson(nil, nil))
}

func RelationLibraryGroup(c *gin.Context) {
	var userId int
	if userId = GetAdminUserId(c); userId == 0 {
		return
	}
	//get params
	libraryId := cast.ToInt64(c.PostForm(`library_id`))
	fileId := cast.ToInt64(c.PostForm(`file_id`))
	groupId := cast.ToInt64(c.PostForm(`group_id`))
	sense := cast.ToInt(c.DefaultPostForm(`sense`, `0`))
	//check required
	if libraryId <= 0 {
		c.String(http.StatusOK, lib_web.FmtJson(nil, errors.New(i18n.Show(common.GetLang(c), `param_lack`))))
		return
	}
	//data check
	// Check whether the library exists
	libraryInfo, err := msql.Model(`chat_ai_library`, define.Postgres).
		Where(`id`, cast.ToString(libraryId)).
		Where(`admin_user_id`, cast.ToString(userId)).
		Value(`id`)
	if err != nil {
		logs.Error(err.Error())
		c.String(http.StatusOK, lib_web.FmtJson(nil, errors.New(i18n.Show(common.GetLang(c), `sys_err`))))
		return
	}
	if cast.ToUint(libraryInfo) == 0 {
		c.String(http.StatusOK, lib_web.FmtJson(nil, errors.New(i18n.Show(common.GetLang(c), `no_data`))))
		return
	}

	// Update group
	if sense == define.LibraryGroupTypeFile {
		_, err = msql.Model(`chat_ai_library_file`, define.Postgres).
			Where(`id`, cast.ToString(fileId)).
			Where(`admin_user_id`, cast.ToString(userId)).
			Update(msql.Datas{`group_id`: cast.ToString(groupId), `update_time`: tool.Time2Int()})
		if err != nil {
			logs.Error(err.Error())
			c.String(http.StatusOK, lib_web.FmtJson(nil, errors.New(i18n.Show(common.GetLang(c), `sys_err`))))
			return
		}
	} else {
		_, err = msql.Model(`chat_ai_library`, define.Postgres).
			Where(`id`, cast.ToString(libraryId)).
			Where(`admin_user_id`, cast.ToString(userId)).
			Update(msql.Datas{`group_id`: cast.ToString(groupId), `update_time`: tool.Time2Int()})
		if err != nil {
			logs.Error(err.Error())
			c.String(http.StatusOK, lib_web.FmtJson(nil, errors.New(i18n.Show(common.GetLang(c), `sys_err`))))
			return
		}
	}
	c.String(http.StatusOK, lib_web.FmtJson(nil, nil))
}

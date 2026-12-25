// Copyright © 2016- 2025 Wuhan Sesame Small Customer Service Network Technology Co., Ltd.

package manage

import (
	"chatwiki/internal/app/chatwiki/common"
	"chatwiki/internal/app/chatwiki/define"
	"chatwiki/internal/app/chatwiki/middlewares"
	"chatwiki/internal/pkg/lib_redis"
	"fmt"
	"net/http"
	"os"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/spf13/cast"
	"github.com/zhimaAi/go_tools/logs"
	"github.com/zhimaAi/go_tools/msql"
	"github.com/zhimaAi/go_tools/tool"
)

func GetCatalog(c *gin.Context) {
	libraryKey := cast.ToString(c.Query(`library_key`))
	pid := cast.ToInt(c.Query(`pid`))
	info, err := common.GetLibraryDataByKey(libraryKey)
	if err != nil {
		logs.Error(err.Error())
		common.FmtError(c, `sys_err`)
		return
	}
	if len(info) == 0 {
		common.FmtError(c, `no_data`)
		return
	}
	if cast.ToInt(info[`type`]) != define.OpenLibraryType {
		common.FmtError(c, `library_ids_err`)
		return
	}
	libraryId := cast.ToInt(info[`id`])
	canEdit := canAccessOpenLibrary(c, info)
	fetchAll := canEdit
	// private access rights
	if cast.ToInt(info[`access_rights`]) != define.OpenLibraryAccessRights && !canEdit {
		common.FmtError(c, `query_no_permission`)
		return
	}

	docInfo := common.GetLibDocCateLog(pid, libraryId, fetchAll)
	common.FmtOk(c, docInfo)
}

func GetLibDocInfo(c *gin.Context) {
	//get params
	libraryKey := cast.ToString(c.Query(`library_key`))
	docId := cast.ToInt(c.Query(`doc_id`))
	isIndex := cast.ToInt(c.Query(`is_index`))
	info, err := common.GetLibraryDataByKey(libraryKey)
	if err != nil {
		logs.Error(err.Error())
		common.FmtError(c, `sys_err`)
		return
	}
	if len(info) == 0 {
		common.FmtError(c, `no_data`)
		return
	}
	libraryId := cast.ToInt(info[`id`])
	if cast.ToInt(info[`type`]) != define.OpenLibraryType {
		common.FmtError(c, `library_ids_err`)
		return
	}

	// Only the tenant owner or collaborators with edit permission can view private libraries, unpublished content, and drafts.
	canEdit := canAccessOpenLibrary(c, info)
	if cast.ToInt(info[`access_rights`]) != define.OpenLibraryAccessRights && !canEdit {
		if GetAdminUserId(c) <= 0 {
			return
		}
		common.FmtError(c, `query_no_permission`)
		return
	}

	var docInfo msql.Params
	if docId == 0 && isIndex == define.LibDocIndex {
		docInfo = common.GetLibDocIndex(libraryId)
	} else {
		docInfo = common.GetLibDocInfoByLibrary(docId, libraryId)
	}
	if len(docInfo) == 0 {
		common.FmtError(c, `no_data`)
		return
	}
	if !canEdit && cast.ToInt(docInfo[`is_pub`]) != define.IsPub {
		common.FmtError(c, `query_no_permission`)
		return
	}
	if canEdit {
		if cast.ToInt(docInfo[`is_draft`]) == define.IsDraft {
			docInfo[`content`] = docInfo[`draft_content`]
		}
	} else {
		// Published documents may also have an active draft; readers must only see the published content.
		delete(docInfo, `draft_content`)
	}

	// Set default banner
	if len(cast.ToString(docInfo[`banner_img_url`])) == 0 {
		docInfo[`banner_img_url`] = define.DefaultLibDocBanner
	}

	// Render quick docs content for the home page
	docInfo[`quick_doc_content_value`] = ""
	if len(cast.ToString(docInfo[`quick_doc_content`])) > 0 {
		quickDocArr := []msql.Datas{}
		quickDocIdArr := []msql.Datas{}
		quickDocIds := []int{}
		if err := tool.JsonDecode(cast.ToString(docInfo[`quick_doc_content`]), &quickDocIdArr); err != nil {
			logs.Error(err.Error())
			return
		}
		for _, quickDocId := range quickDocIdArr {
			if quickDocId[`doc_id`] != nil {
				quickDocIds = append(quickDocIds, int(cast.ToInt(quickDocId[`doc_id`])))
			}
		}
		for _, quickDocId := range quickDocIds {
			quickDocItem := msql.Datas{}
			quickDocInfo := common.GetLibDocInfoByLibrary(quickDocId, libraryId)
			if len(quickDocInfo) <= 0 || (!canEdit && cast.ToInt(quickDocInfo[`is_pub`]) != define.IsPub) {
				continue
			}
			quickDocItem[`id`] = quickDocInfo[`id`]
			quickDocItem[`pid`] = quickDocInfo[`pid`]
			quickDocItem[`doc_key`] = quickDocInfo[`doc_key`]
			quickDocItem[`is_dir`] = quickDocInfo[`is_dir`]
			quickDocItem[`doc_icon`] = quickDocInfo[`doc_icon`]
			quickDocItem[`is_draft`] = quickDocInfo[`is_draft`]
			quickDocItem[`title`] = quickDocInfo[`title`]
			quickDocItem[`content`] = quickDocInfo[`content`]
			quickDocItem[`create_time`] = quickDocInfo[`create_time`]
			quickDocItem[`update_time`] = quickDocInfo[`update_time`]
			quickDocItem[`children`] = common.GetLibDocCateLog(quickDocId, libraryId, false)
			quickDocArr = append(quickDocArr, quickDocItem)
		}
		docInfo[`quick_doc_content_value`], err = tool.JsonEncode(quickDocArr)
		if err != nil {
			logs.Error("json encode quick_doc_content_value error:%v", quickDocArr)
		}
	}

	common.FmtOk(c, docInfo)
}

func LibDocSearch(c *gin.Context) {
	libraryKey := cast.ToString(c.Query(`library_key`))
	info, err := common.GetLibraryDataByKey(libraryKey)
	if err != nil {
		logs.Error(err.Error())
		common.FmtError(c, `sys_err`)
		return
	}
	if len(info) == 0 {
		common.FmtError(c, `no_data`)
		return
	}
	if cast.ToInt(info[`type`]) != define.OpenLibraryType {
		common.FmtError(c, `library_ids_err`)
		return
	}
	// private access rights
	if cast.ToInt(info[`access_rights`]) != define.OpenLibraryAccessRights && !canAccessOpenLibrary(c, info) {
		if GetAdminUserId(c) <= 0 {
			return
		}
		common.FmtError(c, `query_no_permission`)
		return
	}
}

func DraftLibDoc(c *gin.Context) {
	var adminUserId int
	if adminUserId = GetAdminUserId(c); adminUserId == 0 {
		return
	}
	//get params
	libraryKey := cast.ToString(c.PostForm(`library_key`))
	pid := cast.ToInt(c.PostForm(`pid`))
	docId := cast.ToInt(c.PostForm(`doc_id`))
	isIndex := cast.ToInt(c.PostForm(`is_index`))
	title := strings.TrimSpace(c.PostForm(`title`))
	content := strings.TrimSpace(c.PostForm(`content`))
	isDir := cast.ToInt(c.PostForm(`is_dir`))
	docIcon := cast.ToString(c.PostForm(`doc_icon`))
	if len(title) <= 0 {
		column := `title`
		common.FmtError(c, `param_empty`, column)
		return
	}
	info, errCode, err := getOwnedOpenLibraryByKey(libraryKey, adminUserId)
	if err != nil {
		logs.Error(err.Error())
		common.FmtError(c, `sys_err`)
		return
	}
	if errCode != `` {
		common.FmtError(c, errCode)
		return
	}
	if !canAccessOpenLibrary(c, info) {
		common.FmtError(c, `auth_no_permission`)
		return
	}
	libraryId := cast.ToInt(info[`id`])
	if pid > 0 {
		docInfo := common.GetLibDocFieldsByLibrary(pid, libraryId, `id`)
		if len(docInfo) <= 0 {
			common.FmtError(c, `param_err`, `pid`)
			return
		}
	}
	if docId > 0 {
		docInfo := common.GetLibDocInfoByLibrary(docId, libraryId)
		if len(docInfo) == 0 {
			common.FmtError(c, `no_data`)
			return
		}
		editUser := cast.ToInt(docInfo[`edit_user`])
		if editUser > 0 && editUser != getLoginUserId(c) {
			data, err := msql.Model(define.TableUser, define.Postgres).Where("id", cast.ToString(editUser)).Field(`user_name`).Find()
			if err != nil {
				common.FmtError(c, `sys_err`)
				return
			}
			if data == nil {
				common.FmtError(c, `user_not_exist`)
				return
			}
			common.FmtError(c, `edit_lock`, data[`user_name`])
			return
		}
	}
	id, err := common.SaveLibDoc(adminUserId, getLoginUserId(c), libraryId, docId, 0, pid, isIndex, define.IsDraft, title, info, content, isDir, docIcon)
	if err != nil {
		logs.Error(err.Error())
		common.FmtError(c, `doc_save_err`)
		return
	}
	lib_redis.DelCacheData(define.Redis, &common.LibraryCatalogCacheBuildHandle{LibraryId: libraryId, PreviewKey: "preview"})
	common.FmtOk(c, map[string]any{"doc_id": id, `sort`: time.Now().UnixMilli()})
}

func SaveLibDoc(c *gin.Context) {
	// permission check
	var adminUserId int
	if adminUserId = GetAdminUserId(c); adminUserId == 0 {
		return
	}
	//add file params
	req := BridgeAddLibraryFileReq{}
	err := common.RequestParamsBind(&req, c)
	if err != nil {
		common.FmtError(c, `param_err`, middlewares.GetValidateErr(req, err, common.GetLang(c)).Error())
		return
	}
	req.DocType = c.DefaultPostForm(`doc_type`, cast.ToString(define.DocTypeLocal))
	//get params
	libraryKey := cast.ToString(c.PostForm(`library_key`))
	isIndex := cast.ToInt(c.PostForm(`is_index`))
	pid := cast.ToInt(c.PostForm(`pid`))
	docId := cast.ToInt(c.PostForm(`doc_id`))
	title := strings.TrimSpace(c.PostForm(`title`))
	content := strings.TrimSpace(c.PostForm(`content`))
	docKey := ""
	isDir := cast.ToInt(c.PostForm(`is_dir`))
	docIcon := cast.ToString(c.PostForm(`doc_icon`))

	if len(title) <= 0 {
		column := `title`
		common.FmtError(c, `param_empty`, column)
		return
	}
	info, errCode, err := getOwnedOpenLibraryByKey(libraryKey, adminUserId)
	if err != nil {
		logs.Error(err.Error())
		common.FmtError(c, `sys_err`)
		return
	}
	if errCode != `` {
		common.FmtError(c, errCode)
		return
	}
	if !canAccessOpenLibrary(c, info) {
		common.FmtError(c, `auth_no_permission`)
		return
	}
	libraryId := cast.ToInt(info[`id`])
	if pid > 0 {
		docPidInfo := common.GetLibDocFieldsByLibrary(pid, libraryId, `id,file_id`)
		if len(docPidInfo) <= 0 {
			common.FmtError(c, `param_err`, `pid`)
			return
		}
	}
	fileId := 0
	if docId > 0 {
		docInfo := common.GetLibDocFieldsByLibrary(docId, libraryId, `id,file_id,edit_user,doc_key,admin_user_id`)
		if len(docInfo) == 0 {
			common.FmtError(c, `no_data`)
			return
		}
		editUser := cast.ToInt(docInfo[`edit_user`])
		if editUser > 0 && editUser != getLoginUserId(c) {
			data, err := msql.Model(define.TableUser, define.Postgres).Where("id", cast.ToString(editUser)).Field(`user_name`).Find()
			if err != nil {
				common.FmtError(c, `sys_err`)
				return
			}
			if data == nil {
				common.FmtError(c, `user_not_exist`)
				return
			}
			common.FmtError(c, `edit_lock`, data[`user_name`])
			return
		}
		docKey = docInfo[`doc_key`]
		fileId = cast.ToInt(docInfo[`file_id`])
	}
	if isIndex != define.LibDocIndex {
		if fileId > 0 {
			err = common.DeleteLibDocRelationData(fileId)
			if err != nil {
				logs.Error(err.Error())
				common.FmtError(c, `sys_err`)
				return
			}
		}
		//common save
		fileIds, err := addLibFile(c.Request.MultipartForm, common.GetLang(c), adminUserId, libraryId, cast.ToInt(info[`type`]), nil, &req)
		if err != nil {
			logs.Error(err.Error())
			common.FmtError(c, `sys_err`)
			return
		}
		if len(fileIds) <= 0 {
			common.FmtError(c, `doc_save_err`)
			return
		}
		fileId = int(fileIds[0])
	}

	id, err := common.SaveLibDoc(adminUserId, getLoginUserId(c), libraryId, docId, fileId, pid, isIndex, 0, title, info, content, isDir, docIcon)
	if err != nil {
		logs.Error(err.Error())
		common.FmtError(c, `doc_save_err`)
		return
	}
	lib_redis.DelCacheData(define.Redis, &common.LibDocCacheBuildHandler{DocKey: docKey})
	lib_redis.DelCacheData(define.Redis, &common.LibraryCatalogCacheBuildHandle{LibraryId: libraryId})
	lib_redis.DelCacheData(define.Redis, &common.LibraryCatalogCacheBuildHandle{LibraryId: libraryId, PreviewKey: "preview"})
	common.FmtOk(c, map[string]any{"doc_id": id})
}

func ChangeLibDoc(c *gin.Context) {
	var adminUserId int
	if adminUserId = GetAdminUserId(c); adminUserId == 0 {
		return
	}
	//get params
	libraryKey := cast.ToString(c.PostForm(`library_key`))
	sort := cast.ToInt(c.PostForm(`sort`))
	top := cast.ToInt(c.PostForm(`top`)) // 1
	pid := cast.ToInt(c.PostForm(`pid`))
	docId := cast.ToInt(c.PostForm(`doc_id`))
	info, errCode, err := getOwnedOpenLibraryByKey(libraryKey, adminUserId)
	if err != nil {
		logs.Error(err.Error())
		common.FmtError(c, `sys_err`)
		return
	}
	if errCode != `` {
		common.FmtError(c, errCode)
		return
	}
	if !canAccessOpenLibrary(c, info) {
		common.FmtError(c, `auth_no_permission`)
		return
	}
	libraryId := cast.ToInt(info[`id`])
	docInfo := common.GetLibDocFieldsByLibrary(docId, libraryId, `pid,sort`)
	if len(docInfo) == 0 {
		common.FmtError(c, `no_data`)
		return
	}
	if pid > 0 {
		if pid == docId {
			common.FmtError(c, `param_err`, `pid`)
			return
		}
		pidInfo := common.GetLibDocFieldsByLibrary(pid, libraryId, `id`)
		if len(pidInfo) == 0 {
			common.FmtError(c, `param_err`, `pid`)
			return
		}
	}
	if top == 1 {
		sort += 1
	} else if sort == 0 {
		sort = int(time.Now().UnixMilli())
	} else {
		sort -= 1
	}
	updateData := msql.Datas{
		`pid`:  pid,
		`sort`: sort,
	}
	id, err := common.ChangeLibDoc(docId, libraryId, adminUserId, updateData)
	if err != nil {
		logs.Error(err.Error())
		common.FmtError(c, `doc_save_err`)
		return
	}
	lib_redis.DelCacheData(define.Redis, &common.LibraryCatalogCacheBuildHandle{LibraryId: libraryId})
	lib_redis.DelCacheData(define.Redis, &common.LibraryCatalogCacheBuildHandle{LibraryId: libraryId, PreviewKey: "preview"})
	common.FmtOk(c, map[string]any{"doc_id": id, `sort`: sort})
}

func PreviewLibDoc(c *gin.Context) {
	var adminUserId int
	if adminUserId = GetAdminUserId(c); adminUserId == 0 {
		return
	}
	//get params
	libraryKey := cast.ToString(c.PostForm(`library_key`))
	info, errCode, err := getOwnedOpenLibraryByKey(libraryKey, adminUserId)
	if err != nil {
		logs.Error(err.Error())
		common.FmtError(c, `sys_err`)
		return
	}
	if errCode != `` {
		common.FmtError(c, errCode)
		return
	}
	if !canAccessOpenLibrary(c, info) {
		common.FmtError(c, `auth_no_permission`)
		return
	}
	previewKey := tool.Random(12)
	expire := 600
	// cache save key
	redisClient := common.LibDocPreviewCacheBuildHandler{
		LibraryKey: libraryKey,
		PreviewKey: previewKey,
	}
	if err := redisClient.SaveCacheData(expire, time.Duration(expire)*time.Second); err != nil {
		logs.Error(err.Error())
		common.FmtError(c, `sys_err`)
		return
	}
	common.FmtOk(c, map[string]any{"preview_key": previewKey, `time_durcation`: expire})
}

func SaveLibDocSeo(c *gin.Context) {
	var adminUserId int
	if adminUserId = GetAdminUserId(c); adminUserId == 0 {
		return
	}
	//get params
	libraryKey := cast.ToString(c.PostForm(`library_key`))
	docId := cast.ToInt(c.PostForm(`doc_id`))
	info, errCode, err := getOwnedOpenLibraryByKey(libraryKey, adminUserId)
	if err != nil {
		logs.Error(err.Error())
		common.FmtError(c, `sys_err`)
		return
	}
	if errCode != `` {
		common.FmtError(c, errCode)
		return
	}
	if !canAccessOpenLibrary(c, info) {
		common.FmtError(c, `auth_no_permission`)
		return
	}
	libraryId := cast.ToInt(info[`id`])
	docInfo := common.GetLibDocFieldsByLibrary(docId, libraryId, `id,doc_key`)
	if len(docInfo) == 0 {
		common.FmtError(c, `no_data`)
		return
	}
	updateData := msql.Datas{
		`seo_title`:    strings.TrimSpace(c.PostForm(`seo_title`)),
		`seo_desc`:     strings.TrimSpace(c.PostForm(`seo_desc`)),
		`seo_keywords`: strings.TrimSpace(c.PostForm(`seo_keywords`)),
	}
	id, err := common.ChangeLibDoc(docId, libraryId, adminUserId, updateData)
	if err != nil {
		logs.Error(err.Error())
		common.FmtError(c, `doc_save_err`)
		return
	}
	if docKey := cast.ToString(docInfo[`doc_key`]); docKey != `` {
		lib_redis.DelCacheData(define.Redis, &common.LibDocCacheBuildHandler{DocKey: docKey})
	}
	common.FmtOk(c, map[string]any{"doc_id": id})
}

// Save home page quick docs for the public library
func SaveLibDocIndexQuickDoc(c *gin.Context) {
	var adminUserId int
	if adminUserId = GetAdminUserId(c); adminUserId == 0 {
		return
	}
	//get params
	libraryKey := cast.ToString(c.PostForm(`library_key`))
	docId := cast.ToInt(c.PostForm(`doc_id`))
	info, errCode, err := getOwnedOpenLibraryByKey(libraryKey, adminUserId)
	if err != nil {
		logs.Error(err.Error())
		common.FmtError(c, `sys_err`)
		return
	}
	if errCode != `` {
		common.FmtError(c, errCode)
		return
	}
	if !canAccessOpenLibrary(c, info) {
		common.FmtError(c, `auth_no_permission`)
		return
	}
	libraryId := cast.ToInt(info[`id`])
	docInfo := common.GetLibDocFieldsByLibrary(docId, libraryId, `id,doc_key`)
	if len(docInfo) == 0 {
		common.FmtError(c, `no_data`)
		return
	}
	updateData := msql.Datas{
		`quick_doc_content`: strings.TrimSpace(c.PostForm(`quick_doc_content`)),
	}
	id, err := common.ChangeLibDoc(docId, libraryId, adminUserId, updateData)
	if err != nil {
		logs.Error(err.Error())
		common.FmtError(c, `doc_save_err`)
		return
	}
	if docKey := cast.ToString(docInfo[`doc_key`]); docKey != `` {
		lib_redis.DelCacheData(define.Redis, &common.LibDocCacheBuildHandler{DocKey: docKey})
	}
	common.FmtOk(c, map[string]any{"doc_id": id})
}

// Save home page banner image for the public library
func SaveLibDocBannerImg(c *gin.Context) {
	var adminUserId int
	if adminUserId = GetAdminUserId(c); adminUserId == 0 {
		return
	}
	//get params
	libraryKey := cast.ToString(c.PostForm(`library_key`))
	docId := cast.ToInt(c.PostForm(`doc_id`))
	info, errCode, err := getOwnedOpenLibraryByKey(libraryKey, adminUserId)
	if err != nil {
		logs.Error(err.Error())
		common.FmtError(c, `sys_err`)
		return
	}
	if errCode != `` {
		common.FmtError(c, errCode)
		return
	}
	if !canAccessOpenLibrary(c, info) {
		common.FmtError(c, `auth_no_permission`)
		return
	}
	libraryId := cast.ToInt(info[`id`])
	docInfo := common.GetLibDocFieldsByLibrary(docId, libraryId, `id,doc_key`)
	if len(docInfo) == 0 {
		common.FmtError(c, `no_data`)
		return
	}

	updateData := msql.Datas{
		`banner_img_url`: strings.TrimSpace(c.PostForm(`banner_img_url`)),
	}
	id, err := common.ChangeLibDoc(docId, libraryId, adminUserId, updateData)
	if err != nil {
		logs.Error(err.Error())
		common.FmtError(c, `doc_save_err`)
		return
	}
	if docKey := cast.ToString(docInfo[`doc_key`]); docKey != `` {
		lib_redis.DelCacheData(define.Redis, &common.LibDocCacheBuildHandler{DocKey: docKey})
	}
	common.FmtOk(c, map[string]any{"doc_id": id})
}

func UploadLibDoc(c *gin.Context) {
	var adminUserId int
	if adminUserId = GetAdminUserId(c); adminUserId == 0 {
		return
	}
	//add file params
	req := BridgeAddLibraryFileReq{}
	err := common.RequestParamsBind(&req, c)
	if err != nil {
		common.FmtError(c, `param_err`, middlewares.GetValidateErr(req, err, common.GetLang(c)).Error())
		return
	}
	req.DocType = c.DefaultPostForm(`doc_type`, cast.ToString(define.DocTypeLocal))
	//get params
	libraryKey := cast.ToString(c.PostForm(`library_key`))
	pid := cast.ToInt(c.PostForm(`pid`))
	docId := cast.ToInt(c.PostForm(`doc_id`))
	info, errCode, err := getOwnedOpenLibraryByKey(libraryKey, adminUserId)
	if err != nil {
		logs.Error(err.Error())
		common.FmtError(c, `sys_err`)
		return
	}
	if errCode != `` {
		common.FmtError(c, errCode)
		return
	}
	if !canAccessOpenLibrary(c, info) {
		common.FmtError(c, `auth_no_permission`)
		return
	}
	libraryId := cast.ToInt(info[`id`])
	if pid > 0 {
		docInfo := common.GetLibDocFieldsByLibrary(pid, libraryId, `id`)
		if len(docInfo) <= 0 {
			common.FmtError(c, `param_err`, `pid`)
			return
		}
	}
	existingDocKey := ``
	if docId > 0 {
		existingDoc := common.GetLibDocFieldsByLibrary(docId, libraryId, `id,doc_key`)
		if len(existingDoc) == 0 {
			common.FmtError(c, `no_data`)
			return
		}
		existingDocKey = cast.ToString(existingDoc[`doc_key`])
	}
	//common save
	fileIds, err := addLibFile(c.Request.MultipartForm, common.GetLang(c), adminUserId, libraryId, cast.ToInt(info[`type`]), nil, &req)
	if err != nil {
		logs.Error(err.Error())
		common.FmtError(c, `sys_err`)
		return
	}
	if len(fileIds) <= 0 {
		common.FmtError(c, `upload_empty`)
		return
	}
	// save upload file
	if c.Request.MultipartForm == nil || len(c.Request.MultipartForm.File) == 0 {
		common.FmtError(c, `upload_empty`)
		return
	}
	for _, fileHeader := range c.Request.MultipartForm.File[`library_files`] {
		if fileHeader == nil {
			common.FmtError(c, `upload_empty`)
			return
		}
		uploadInfo, err := common.ReadUploadedFile(fileHeader, define.LibFileLimitSize, define.LibDocFileAllowExt)
		if err != nil {
			logs.Error(err.Error())
			common.FmtError(c, `file_err`)
			return
		}
		if uploadInfo == nil || uploadInfo.Columns == "" {
			common.FmtError(c, `file_data_err`)
			return
		}
		title := ""
		fileName := strings.Split(uploadInfo.Name, `.`)
		fileName = fileName[:len(fileName)-1]
		for _, item := range fileName {
			title += item
		}
		savedDocId, err := common.SaveLibDoc(adminUserId, getLoginUserId(c), libraryId, docId, int(fileIds[0]), pid, 0, 0, title, info, uploadInfo.Columns, define.IsFile, "")
		if err != nil {
			logs.Error(err.Error())
			common.FmtError(c, `file_data_err`)
			return
		}
		if existingDocKey != `` {
			lib_redis.DelCacheData(define.Redis, &common.LibDocCacheBuildHandler{DocKey: existingDocKey})
		}
		lib_redis.DelCacheData(define.Redis, &common.LibraryCatalogCacheBuildHandle{LibraryId: libraryId})
		lib_redis.DelCacheData(define.Redis, &common.LibraryCatalogCacheBuildHandle{LibraryId: libraryId, PreviewKey: "preview"})
		common.FmtOk(c, map[string]any{"doc_id": savedDocId})
		return
	}
}

func ExportLibDoc(c *gin.Context) {
	//get params
	var adminUserId int
	if adminUserId = GetAdminUserId(c); adminUserId == 0 {
		return
	}
	//get params
	libraryKey := cast.ToString(c.Query(`library_key`))
	docId := cast.ToInt(c.Query(`doc_id`))
	info, errCode, err := getOwnedOpenLibraryByKey(libraryKey, adminUserId)
	if err != nil {
		logs.Error(err.Error())
		common.FmtError(c, `sys_err`)
		return
	}
	if errCode != `` {
		common.FmtError(c, errCode)
		return
	}
	if !canAccessOpenLibrary(c, info) {
		common.FmtError(c, `auth_no_permission`)
		return
	}
	libraryId := cast.ToInt(info[`id`])
	docInfo := common.GetLibDocInfoByLibrary(docId, libraryId)
	if len(docInfo) <= 0 {
		common.FmtError(c, `param_err`, `doc_id`)
		return
	}
	filePath := fmt.Sprintf(`/tmp/%d-%d.md`, docId, time.Now().UnixNano())
	if err = tool.WriteFile(filePath, docInfo[`content`]); err != nil {
		logs.Error(err.Error())
		common.FmtError(c, `sys_err`)
		return
	}
	//download
	c.FileAttachment(filePath, docInfo[`title`]+".md")

	//delay delete file
	go func(filePath string) {
		time.Sleep(30 * time.Minute)
		_ = os.Remove(filePath)
	}(filePath)
}

func DeleteLibDoc(c *gin.Context) {
	//get params
	var adminUserId int
	if adminUserId = GetAdminUserId(c); adminUserId == 0 {
		return
	}
	//get params
	libraryKey := cast.ToString(c.PostForm(`library_key`))
	docId := cast.ToInt(c.PostForm(`doc_id`))
	info, errCode, err := getOwnedOpenLibraryByKey(libraryKey, adminUserId)
	if err != nil {
		logs.Error(err.Error())
		common.FmtError(c, `sys_err`)
		return
	}
	if errCode != `` {
		common.FmtError(c, errCode)
		return
	}
	if !canAccessOpenLibrary(c, info) {
		common.FmtError(c, `auth_no_permission`)
		return
	}
	libraryId := cast.ToInt(info[`id`])
	// check user operate rights creator admin rights=1

	docInfo := common.GetLibDocInfoByLibrary(docId, libraryId)
	if len(docInfo) == 0 {
		common.FmtError(c, `no_data`)
		return
	}
	children := common.GetLibDocAllChildrenByLibrary([]string{cast.ToString(docId)}, libraryId, true)
	children = append(children, docInfo)
	for _, item := range children {
		if err := common.DeleteLibDocInfo(cast.ToInt(item[`id`]), libraryId, adminUserId, item); err != nil {
			logs.Error(err.Error())
			common.FmtError(c, `sys_err`)
			return
		}
		if fileId := cast.ToInt(item[`file_id`]); fileId > 0 {
			if err := common.DeleteLibDocRelationData(fileId); err != nil {
				logs.Error(err.Error())
				common.FmtError(c, `sys_err`)
				return
			}
		}
	}
	for _, item := range children {
		if docKey := cast.ToString(item[`doc_key`]); docKey != `` {
			lib_redis.DelCacheData(define.Redis, &common.LibDocCacheBuildHandler{DocKey: docKey})
		}
	}
	lib_redis.DelCacheData(define.Redis, &common.LibraryCatalogCacheBuildHandle{LibraryId: libraryId})
	lib_redis.DelCacheData(define.Redis, &common.LibraryCatalogCacheBuildHandle{LibraryId: libraryId, PreviewKey: "preview"})

	common.FmtOk(c, docId)
}

func SaveQuestionGuide(c *gin.Context) {
	//get params
	var adminUserId int
	if adminUserId = GetAdminUserId(c); adminUserId == 0 {
		return
	}
	//get params
	qId := cast.ToInt64(c.PostForm(`id`))
	libraryKey := cast.ToString(c.PostForm(`library_key`))
	question := cast.ToString(c.PostForm(`question`))
	info, errCode, err := getOwnedOpenLibraryByKey(libraryKey, adminUserId)
	if err != nil {
		logs.Error(err.Error())
		common.FmtError(c, `sys_err`)
		return
	}
	if errCode != `` {
		common.FmtError(c, errCode)
		return
	}
	if !canAccessOpenLibrary(c, info) {
		common.FmtError(c, `auth_no_permission`)
		return
	}
	libraryId := cast.ToInt(info[`id`])
	if qId > 0 {
		existing, err := msql.Model(`chat_ai_library_question_guide`, define.Postgres).
			Where(`id`, cast.ToString(qId)).
			Where(`library_id`, cast.ToString(libraryId)).
			Where(`admin_user_id`, cast.ToString(adminUserId)).
			Field(`id`).Find()
		if err != nil {
			logs.Error(err.Error())
			common.FmtError(c, `sys_err`)
			return
		}
		if len(existing) == 0 {
			common.FmtError(c, `no_data`)
			return
		}
	} else {
		count, _ := msql.Model(`chat_ai_library_question_guide`, define.Postgres).
			Where(`library_id`, cast.ToString(libraryId)).
			Where(`admin_user_id`, cast.ToString(adminUserId)).
			Count()
		if count > 10 {
			common.FmtError(c, `over_limits`, `10`)
			return
		}
	}
	id, err := common.SaveQuestionGuide(int64(adminUserId), int64(libraryId), qId, question)
	if err != nil {
		logs.Error(err.Error())
		common.FmtError(c, `doc_save_err`)
		return
	}
	common.FmtOk(c, map[string]any{"qid": id})
}

func DeleteQuestionGuide(c *gin.Context) {
	//get params
	var adminUserId int
	if adminUserId = GetAdminUserId(c); adminUserId == 0 {
		return
	}
	//get params
	qId := cast.ToInt64(c.PostForm(`id`))
	libraryKey := cast.ToString(c.PostForm(`library_key`))
	info, errCode, err := getOwnedOpenLibraryByKey(libraryKey, adminUserId)
	if err != nil {
		logs.Error(err.Error())
		common.FmtError(c, `sys_err`)
		return
	}
	if errCode != `` {
		common.FmtError(c, errCode)
		return
	}
	if !canAccessOpenLibrary(c, info) {
		common.FmtError(c, `auth_no_permission`)
		return
	}
	if qId <= 0 {
		common.FmtError(c, `no_data`)
		return
	}
	libraryId := cast.ToInt(info[`id`])
	rows, err := msql.Model(`chat_ai_library_question_guide`, define.Postgres).
		Where(`id`, cast.ToString(qId)).
		Where(`library_id`, cast.ToString(libraryId)).
		Where(`admin_user_id`, cast.ToString(adminUserId)).
		Delete()
	if err != nil {
		logs.Error(err.Error())
		common.FmtError(c, `sys_err`)
		return
	}
	if rows == 0 {
		common.FmtError(c, `no_data`)
		return
	}
	common.FmtOk(c, map[string]any{"qid": qId})
}

func QuestionGuideList(c *gin.Context) {
	libraryKey := cast.ToString(c.Query(`library_key`))
	library, err := common.GetLibraryDataByKey(libraryKey)
	if err != nil {
		common.FmtError(c, `sys_err`)
		return
	}
	if len(library) == 0 {
		common.FmtError(c, `no_data`)
		return
	}
	if cast.ToInt(library[`type`]) != define.OpenLibraryType {
		common.FmtError(c, `library_ids_err`)
		return
	}
	if cast.ToInt(library[`access_rights`]) != define.OpenLibraryAccessRights && !canAccessOpenLibrary(c, library) {
		if GetAdminUserId(c) <= 0 {
			return
		}
		common.FmtError(c, `query_no_permission`)
		return
	}
	common.FmtOk(c, common.GetQuestionGuideList(cast.ToInt(library[`id`])))
}

func LibDocPartnerList(c *gin.Context) {
	//get params
	var (
		userId      int
		adminUserId int
	)
	if userId = getLoginUserId(c); userId == 0 {
		common.FmtError(c, `user_no_login`)
		return
	}
	if adminUserId = GetAdminUserId(c); adminUserId == 0 {
		return
	}
	page := cast.ToInt(c.Query(`page`))
	size := cast.ToInt(c.Query(`size`))
	libraryKey := cast.ToString(c.Query(`library_key`))
	library, errCode, err := getOwnedOpenLibraryByKey(libraryKey, adminUserId)
	if err != nil {
		logs.Error(err.Error())
		common.FmtError(c, `sys_err`)
		return
	}
	if errCode != `` {
		common.FmtError(c, errCode)
		return
	}
	if !canAccessOpenLibrary(c, library) {
		common.FmtError(c, `query_no_permission`)
		return
	}
	libraryId := cast.ToString(library[`id`])
	list, total, err := common.LibDocPartnerList([]string{libraryId}, page, size)
	if err != nil {
		logs.Error(err.Error())
		common.FmtError(c, `sys_err`)
		return
	}
	common.FmtOk(c, map[string]any{
		`list`:     list,
		`total`:    total,
		`has_more`: page*size < int(total),
	})
}

func SaveLibDocPartner(c *gin.Context) {
	//get params
	var (
		userId      int
		adminUserId int
	)
	if userId = getLoginUserId(c); userId == 0 {
		common.FmtError(c, `user_no_login`)
		return
	}
	if adminUserId = GetAdminUserId(c); adminUserId == 0 {
		return
	}
	libraryKey := cast.ToString(c.PostForm(`library_key`))
	operateRights := cast.ToInt(c.PostForm(`operate_rights`))
	typ := cast.ToInt(c.PostForm(`type`))
	rawUserIds := strings.Split(c.PostForm(`user_ids`), `,`)
	if !tool.InArray(operateRights, []int{define.PartnerRightsManage, define.PartnerRightsEdit}) {
		common.FmtError(c, `param_invalid`, `operate_rights`)
		return
	}
	info, errCode, err := getOwnedOpenLibraryByKey(libraryKey, adminUserId)
	if err != nil {
		logs.Error(err.Error())
		common.FmtError(c, `sys_err`)
		return
	}
	if errCode != `` {
		common.FmtError(c, errCode)
		return
	}
	if !common.CanAccessOpenLibrary(c, info, define.PartnerRightsManage) {
		common.FmtError(c, `auth_no_permission`)
		return
	}
	userIds := make([]string, 0, len(rawUserIds))
	for _, raw := range rawUserIds {
		uid := cast.ToInt(strings.TrimSpace(raw))
		if uid <= 0 {
			continue
		}
		targetUser, err := msql.Model(define.TableUser, define.Postgres).
			Where(`id`, cast.ToString(uid)).
			Where(`is_deleted`, define.Normal).
			Field(`id,parent_id`).Find()
		if err != nil {
			logs.Error(err.Error())
			common.FmtError(c, `sys_err`)
			return
		}
		if len(targetUser) == 0 || (cast.ToInt(targetUser[`id`]) != adminUserId && cast.ToInt(targetUser[`parent_id`]) != adminUserId) {
			common.FmtError(c, `param_invalid`, `user_ids`)
			return
		}
		userIds = append(userIds, cast.ToString(uid))
	}
	if len(userIds) == 0 {
		common.FmtError(c, `param_invalid`, `user_ids`)
		return
	}
	libraryId := cast.ToInt(info[`id`])
	err = common.SaveLibDocPartner(userId, libraryId, operateRights, typ, userIds)
	if err != nil {
		logs.Error(err.Error())
		common.FmtError(c, `sys_err`)
		return
	}
	common.FmtOk(c, nil)
}

func GetLibDocPartner(c *gin.Context) {
	//get params
	var (
		userId      int
		adminUserId int
	)
	if userId = getLoginUserId(c); userId == 0 {
		common.FmtError(c, `user_no_login`)
		return
	}
	if adminUserId = GetAdminUserId(c); adminUserId == 0 {
		return
	}
	libraryId := cast.ToInt(c.Query(`library_id`))
	partner := common.GetPartnerInfo(userId, libraryId)
	common.FmtOk(c, partner)
}

func SyncPartnerHistory(c *gin.Context) {
	list, err := msql.Model(`chat_ai_library`, define.Postgres).Where(`type`, cast.ToString(define.OpenLibraryType)).Select()
	if err != nil {
		logs.Error(err.Error())
		return
	}
	for _, item := range list {
		for _, user := range []string{item[`admin_user_id`], item[`creator`]} {
			data := common.GetPartnerInfo(cast.ToInt(user), cast.ToInt(item[`id`]))
			if len(data) > 0 {
				continue
			}
			common.SaveLibDocPartner(cast.ToInt(user), cast.ToInt(item[`id`]), define.PartnerRightsManage, 1, []string{user})
		}
	}
	common.FmtOk(c, nil)
}

func DeleteLibDocPartner(c *gin.Context) {
	//get params
	var (
		userId      int
		adminUserId int
	)
	if userId = getLoginUserId(c); userId == 0 {
		common.FmtError(c, `user_no_login`)
		return
	}
	if adminUserId = GetAdminUserId(c); adminUserId == 0 {
		return
	}
	libraryKey := cast.ToString(c.PostForm(`library_key`))
	id := cast.ToInt(c.PostForm(`id`))
	if id <= 0 {
		common.FmtError(c, `param_invalid`, `id`)
		return
	}
	info, errCode, err := getOwnedOpenLibraryByKey(libraryKey, adminUserId)
	if err != nil {
		logs.Error(err.Error())
		common.FmtError(c, `sys_err`)
		return
	}
	if errCode != `` {
		common.FmtError(c, errCode)
		return
	}
	if !common.CanAccessOpenLibrary(c, info, define.PartnerRightsManage) {
		common.FmtError(c, `auth_no_permission`)
		return
	}
	libraryId := cast.ToInt(info[`id`])
	rows, err := common.DeleteLibDocPartner(id, libraryId)
	if err != nil {
		logs.Error(err.Error())
		common.FmtError(c, `sys_err`)
		return
	}
	if rows == 0 {
		common.FmtError(c, `no_data`)
		return
	}
	common.FmtOk(c, nil)
}

func getOwnedOpenLibraryByKey(libraryKey string, adminUserId int) (msql.Params, string, error) {
	info, err := common.GetLibraryDataByKey(libraryKey)
	if err != nil {
		return msql.Params{}, ``, err
	}
	if len(info) == 0 || cast.ToInt(info[`admin_user_id`]) != adminUserId {
		return msql.Params{}, `no_data`, nil
	}
	if cast.ToInt(info[`type`]) != define.OpenLibraryType {
		return msql.Params{}, `library_ids_err`, nil
	}
	return info, ``, nil
}

func canAccessOpenLibrary(c *gin.Context, info msql.Params) bool {
	return common.CanAccessOpenLibrary(c, info, define.PartnerRightsEdit)
}

func checkPartnerRights(c *gin.Context, rights int) bool {
	libraryKey := cast.ToString(c.PostForm(`library_key`))
	if c.Request.Method == http.MethodGet {
		libraryKey = cast.ToString(c.Query(`library_key`))
	}
	library, err := common.GetLibraryDataByKey(libraryKey)
	if err != nil || len(library) == 0 {
		return false
	}
	return common.CanAccessOpenLibrary(c, library, rights)
}

func checkIsPartner2(loginUserId, libraryId, rights int) bool {
	partnerInfo := common.GetPartnerInfo(loginUserId, libraryId)
	// check user operate rights creator admin rights
	if len(partnerInfo) > 0 && cast.ToInt(partnerInfo[`operate_rights`]) >= rights {
		return true
	}
	return false
}

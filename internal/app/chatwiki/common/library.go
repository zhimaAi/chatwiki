// Copyright © 2016- 2025 Wuhan Sesame Small Customer Service Network Technology Co., Ltd.

package common

import (
	"chatwiki/internal/app/chatwiki/define"
	"chatwiki/internal/pkg/lib_define"
	"chatwiki/internal/pkg/lib_redis"
	"chatwiki/internal/pkg/lib_web"
	"fmt"
	"strings"

	"github.com/spf13/cast"
	"github.com/zhimaAi/go_tools/curl"
	"github.com/zhimaAi/go_tools/logs"
	"github.com/zhimaAi/go_tools/msql"
	"github.com/zhimaAi/go_tools/tool"
)

func EmbeddingNewVector(libraryId, adminUserId int) {
	//async task:convert vector
	var (
		vectorData = make(map[string][]int)
		m          = msql.Model(`chat_ai_library_file_data_index`, define.Postgres)
	)
	// get file data
	page := 1
	size := 200
	for {
		m := m.Where(`admin_user_id`, cast.ToString(adminUserId)).
			Where(`library_id`, cast.ToString(libraryId)).
			Field(`id,file_id`)
		list, _, err := m.Order(`id desc`).Paginate(page, size)
		if err != nil {
			logs.Error(err.Error())
			break
		}
		if len(list) == 0 {
			break
		}
		var ids, fileIds = []string{}, []string{}
		for _, item := range list {
			ids = append(ids, item[`id`])
			fileIds = append(fileIds, item[`file_id`])
		}
		if err := markVectorRebuildPending(fileIds, ids); err != nil {
			logs.Error("prepare vector rebuild for library %d page %d: %v", libraryId, page, err)
			break
		}
		for _, item := range list {
			vectorData[item[`file_id`]] = append(vectorData[item[`file_id`]], cast.ToInt(item[`id`]))
		}
		page++
	}
	for fileId, ids := range vectorData {
		for _, id := range ids {
			if message, err := tool.JsonEncode(map[string]any{`id`: id, `file_id`: fileId}); err != nil {
				logs.Error(err.Error())
			} else if err := AddJobs(define.ConvertVectorTopic, message); err != nil {
				logs.Error(err.Error())
			}
		}
	}
}

func markVectorRebuildPending(fileIDs, indexIDs []string) error {
	m := msql.Model(`chat_ai_library_file`, define.Postgres)
	if err := m.Begin(); err != nil {
		return err
	}
	defer func() { _ = m.Rollback() }()

	now := tool.Time2Int()
	if _, err := m.Where(`id`, `in`, strings.Join(fileIDs, `,`)).Update(msql.Datas{
		`status`:      define.FileStatusLearning,
		`update_time`: now,
	}); err != nil {
		return err
	}
	if _, err := m.Table(`chat_ai_library_file_data_index`).Where(`id`, `in`, strings.Join(indexIDs, `,`)).Update(msql.Datas{
		`status`:      define.VectorStatusInitial,
		`update_time`: now,
	}); err != nil {
		return err
	}
	return m.Commit()
}

func EmbeddingNewQAVector(libraryId, adminUserId, qaIndexType int) {
	if qaIndexType != define.QAIndexTypeQuestion {
		qaIndexType = define.QAIndexTypeQuestionAndAnswer
	}
	var lastID int64
	for {
		nextID, err := rebuildQAIndexBatch(libraryId, adminUserId, qaIndexType, lastID)
		if err != nil {
			logs.Error("rebuild QA indexes for library %d after paragraph %d: %v", libraryId, lastID, err)
			return
		}
		if nextID == lastID {
			return
		}
		lastID = nextID
	}
}

func rebuildQAIndexBatch(libraryID, adminID, mode int, lastID int64) (int64, error) {
	m := msql.Model("chat_ai_library", define.Postgres)
	if err := m.Begin(); err != nil {
		return lastID, err
	}
	defer func() { _ = m.Rollback() }()

	currentMode, err := LockQAIndexMode(m, adminID, cast.ToString(libraryID))
	if err != nil || currentMode != mode {
		return lastID, err
	}
	items, err := m.Table("chat_ai_library_file_data").
		WhereRaw("id IN (SELECT id FROM chat_ai_library_file_data WHERE admin_user_id=$1 AND library_id=$2 AND delete_time=0 AND type IN ($3,$4) AND id>$5 ORDER BY id LIMIT 200 FOR UPDATE)",
			adminID, libraryID, define.ParagraphTypeDocQA, define.ParagraphTypeExcelQA, lastID).
		Field("id,file_id,question,answer,similar_questions").Order("id").Select()
	if err != nil || len(items) == 0 {
		return lastID, err
	}

	jobs := make(map[int64][]int64)
	for _, row := range items {
		item := define.DocSplitItem{Question: row["question"], Answer: row["answer"]}
		_ = tool.JsonDecode(row["similar_questions"], &item.SimilarQuestionList)
		fileID, dataID := cast.ToInt64(row["file_id"]), cast.ToInt64(row["id"])
		ids, err := SaveQAIndexes(m, int64(adminID), int64(libraryID), fileID, dataID, mode, item)
		if err != nil {
			return lastID, err
		}
		jobs[fileID] = append(jobs[fileID], ids...)
		lastID = dataID
	}
	if err = m.Commit(); err != nil {
		return lastID, err
	}
	lib_redis.DelCacheData(define.Redis, &LibraryCacheBuildHandler{LibraryId: libraryID})
	for fileID, ids := range jobs {
		for _, id := range ids {
			message, err := tool.JsonEncode(map[string]any{"id": id, "file_id": fileID, "qa_index_type": mode})
			if err == nil {
				err = AddJobs(define.ConvertVectorTopic, message)
			}
			if err != nil {
				logs.Error("enqueue QA index %d for file %d: %v", id, fileID, err)
			}
		}
	}
	return lastID, nil
}

func AddFileDataIndex(libraryId, adminUserId int) error {
	dataIds, err := msql.Model(`chat_ai_library_file_data`, define.Postgres).Where(`admin_user_id`, cast.ToString(adminUserId)).
		Where(`library_id`, cast.ToString(libraryId)).
		Field(`id,file_id,content`).Select()
	if err != nil {
		logs.Error(err.Error())
		return err
	}
	indexIds, err := msql.Model(`chat_ai_library_file_data_index`, define.Postgres).Where(`admin_user_id`, cast.ToString(adminUserId)).
		Where(`library_id`, cast.ToString(libraryId)).
		ColumnArr(`data_id`)
	if err != nil {
		logs.Error(err.Error())
		return err
	}
	insertIds := []msql.Params{}
	for _, item := range dataIds {
		if !tool.InArrayString(item[`id`], indexIds) {
			insertIds = append(insertIds, item)
		}
	}
	for _, item := range insertIds {
		_, err := SaveVector(int64(adminUserId), int64(libraryId), cast.ToInt64(item[`file_id`]), cast.ToInt64(item[`id`]), cast.ToString(define.VectorTypeParagraph), item[`content`])
		if err != nil {
			logs.Error(err.Error())
		}
	}
	return err
}

func AddDefaultLibrary(lang string, token, robotName, libraryIds, robotKey string, adminUserId int) (int, error) {
	libraryData := map[string]string{
		`library_name`:                       robotName + lib_define.DefaultLibrary,
		`chunk_type`:                         cast.ToString(define.ChunkTypeNormal),
		`normal_chunk_default_separators_no`: `12,11`,
		`normal_chunk_default_chunk_size`:    `512`,
		`type`:                               cast.ToString(define.QALibraryType),
	}

	modelConfigId, useModel, exist := GetDefaultEmbeddingConfig(lang, adminUserId)
	if exist {
		libraryData[`use_model`] = useModel
		libraryData[`model_config_id`] = cast.ToString(modelConfigId)
	}

	var (
		res lib_web.Response
		err error
	)
	req := curl.Post(fmt.Sprintf(`http://127.0.0.1:%s/manage/createLibrary`, define.Config.WebService[`port`])).
		Header(`token`, token).Header(`lang`, lang)
	for key, item := range libraryData {
		req.Param(key, item)
	}
	if err = req.ToJSON(&res); err != nil {
		logs.Error(err.Error())
		return 0, err
	}
	if cast.ToInt(res.Res) != define.StatusOK {
		return 0, fmt.Errorf(`%s`, cast.ToString(res.Msg))
	}
	id := cast.ToInt(cast.ToStringMap(res.Data)[`id`])
	if len(libraryIds) > 0 {
		libraryIds = fmt.Sprintf(`%d,%s`, id, libraryIds)
	} else {
		libraryIds = cast.ToString(id)
	}
	// Update the robot's knowledge base association information
	if _, err = msql.Model(`chat_ai_robot`, define.Postgres).Where(`robot_key`, robotKey).Update(msql.Datas{
		`library_ids`:        libraryIds,
		`default_library_id`: id,
		`update_time`:        tool.Time2Int(),
	}); err != nil {
		logs.Error(err.Error())
		return 0, err
	}
	lib_redis.DelCacheData(define.Redis, &RobotCacheBuildHandler{RobotKey: robotKey})
	return id, err
}

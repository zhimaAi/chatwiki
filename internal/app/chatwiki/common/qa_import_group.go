// Copyright © 2016-2025 Wuhan Sesame Small Customer Service Network Technology Co., Ltd.

package common

import (
	"chatwiki/internal/app/chatwiki/define"
	"chatwiki/internal/app/chatwiki/i18n"
	"chatwiki/internal/pkg/lib_redis"
	"encoding/csv"
	"encoding/json"
	"errors"
	"io"
	"mime/multipart"
	"path/filepath"
	"slices"
	"strings"
	"unicode/utf8"

	"github.com/spf13/cast"
	"github.com/xuri/excelize/v2"
	"github.com/zhimaAi/go_tools/msql"
	"github.com/zhimaAi/go_tools/tool"
)

func ReadQAImportHeader(header *multipart.FileHeader) ([]string, error) {
	if header == nil || header.Size > int64(define.LibFileLimitSize) {
		return nil, errors.New("invalid QA import file")
	}
	file, err := header.Open()
	if err != nil {
		return nil, err
	}
	defer file.Close()

	switch strings.ToLower(filepath.Ext(header.Filename)) {
	case ".csv":
		content, err := io.ReadAll(file)
		if err != nil {
			return nil, err
		}
		return newTabCSVReader(string(content)).Read()
	case ".xlsx":
		book, err := excelize.OpenReader(file)
		if err != nil {
			return nil, err
		}
		defer book.Close()
		rows, err := book.Rows(book.GetSheetName(book.GetActiveSheetIndex()))
		if err != nil {
			return nil, err
		}
		defer rows.Close()
		if !rows.Next() {
			return nil, rows.Error()
		}
		return rows.Columns()
	default:
		return nil, errors.New("unsupported QA table format")
	}
}

func newTabCSVReader(content string) *csv.Reader {
	if !utf8.ValidString(content) {
		content = tool.Convert(content, "gbk", "utf-8")
	}
	reader := csv.NewReader(strings.NewReader(strings.TrimPrefix(content, "\uFEFF")))
	reader.FieldsPerRecord = -1
	return reader
}

// QAImportGroupForFile reads the persisted rules for local QA documents.
func QAImportGroupForFile(file msql.Params) (define.QAImportGroup, error) {
	var group define.QAImportGroup
	ext := file["file_ext"]
	if cast.ToInt(file["is_qa_doc"]) != define.DocTypeQa ||
		!(define.IsDocxFile(ext) || define.IsTableFile(ext)) || file["async_split_params"] == "" {
		return group, nil
	}
	err := json.Unmarshal([]byte(file["async_split_params"]), &group)
	return group, err
}

func StartQAGroupImport(adminUserID, fileID int, splitParams define.SplitParams, lang string) error {
	affected, err := msql.Model("chat_ai_library_file", define.Postgres).
		Where("admin_user_id", cast.ToString(adminUserID)).
		Where("id", cast.ToString(fileID)).
		Where("delete_time", "0").
		Where("status", "in", cast.ToString(define.FileStatusWaitSplit)+","+cast.ToString(define.FileStatusException)).
		Update(msql.Datas{"status": define.FileStatusChunking, "errmsg": ""})
	if err != nil {
		return err
	}
	if affected != 1 {
		return errors.New(i18n.Show(lang, "status_exception"))
	}
	lib_redis.DelCacheData(define.Redis, &LibFileCacheBuildHandler{FileId: fileID})
	go AutoSplitLibFile(adminUserID, fileID, splitParams)
	return nil
}

type qaGroupKey struct {
	parentID int64
	name     string
}

func qaImportGroupIDs(groups []msql.Params) map[qaGroupKey]int64 {
	ids := make(map[qaGroupKey]int64, len(groups))
	for _, group := range groups {
		name := strings.TrimSpace(group["group_name"])
		if name == "" {
			continue
		}
		key := qaGroupKey{parentID: cast.ToInt64(group["parent_id"]), name: name}
		if _, duplicate := ids[key]; duplicate {
			ids[key] = 0
		} else {
			ids[key] = cast.ToInt64(group["id"])
		}
	}
	return ids
}

// LockLibraryGroupChanges serializes QA group mutations on the caller's transaction.
func LockLibraryGroupChanges(m *msql.Builder, adminID int, libraryID string) error {
	id, err := m.Table("chat_ai_library").
		WhereRaw("id = (SELECT id FROM chat_ai_library WHERE id = $1 AND admin_user_id = $2 FOR NO KEY UPDATE)", libraryID, adminID).
		Value("id")
	if err == nil && id == "" {
		return errors.New("QA group library not found")
	}
	return err
}

func resolveQAImportGroupIDs(m *msql.Builder, adminID int, libraryID string, list define.DocSplitItems, createMissing bool) ([]int64, error) {
	groupIDs := make([]int64, len(list))
	if !slices.ContainsFunc(list, func(item define.DocSplitItem) bool { return item.QAGroupPath.Primary != "" }) {
		return groupIDs, nil
	}
	const groupTable = "chat_ai_library_group"
	groups, err := m.Table(groupTable).
		Where("admin_user_id", cast.ToString(adminID)).Where("library_id", libraryID).
		Where("group_type", cast.ToString(define.LibraryGroupTypeQA)).
		Field("id,parent_id,group_name").Select()
	if err != nil {
		return nil, err
	}
	ids := qaImportGroupIDs(groups)
	resolve := func(key qaGroupKey) (int64, error) {
		if id, found := ids[key]; found || !createMissing {
			return id, nil
		}
		now := tool.Time2Int()
		data := msql.Datas{
			"admin_user_id": adminID, "library_id": libraryID, "group_type": define.LibraryGroupTypeQA,
			"group_name": key.name, "create_time": now, "update_time": now,
		}
		if key.parentID != 0 {
			data["parent_id"] = key.parentID
		}
		id, err := m.Table(groupTable).Insert(data, "id")
		if err == nil {
			ids[key] = id
		}
		return id, err
	}

	for i, item := range list {
		path := item.QAGroupPath
		if path.Primary == "" {
			continue
		}
		id, err := resolve(qaGroupKey{name: path.Primary})
		if err != nil {
			return nil, err
		}
		if id != 0 && path.Secondary != "" {
			id, err = resolve(qaGroupKey{parentID: id, name: path.Secondary})
			if err != nil {
				return nil, err
			}
		}
		groupIDs[i] = id
	}
	return groupIDs, nil
}

// QAGroupColumnIndexes validates template columns against the actual header and QA mappings.
func QAGroupColumnIndexes(columns [2]string, columnCount int, reserved ...string) ([2]int, error) {
	indexes := [2]int{-1, -1}
	for level, column := range columns {
		if column == "" {
			continue
		}
		if len(column) > 6 || (level == 1 && column == columns[0]) || slices.Contains(reserved, column) {
			return indexes, errors.New("invalid QA group column")
		}
		index, err := ColumnIndexFromIdentifier(column)
		if err != nil || index >= columnCount {
			return indexes, errors.New("invalid QA group column")
		}
		indexes[level] = index
	}
	return indexes, nil
}

func matchQAGroupMarker(line string, markers [2]string) (int, string) {
	line = strings.TrimSpace(line)
	for level, marker := range markers {
		value, match := strings.CutPrefix(line, marker)
		if marker == "" || !match {
			continue
		}
		value = strings.TrimSpace(value)
		if !strings.HasSuffix(marker, ":") && !strings.HasSuffix(marker, "：") {
			if delimiter, size := utf8.DecodeRuneInString(value); delimiter == ':' || delimiter == '：' {
				value = strings.TrimSpace(value[size:])
			}
		}
		return level, value
	}
	return -1, ""
}

func splitQAWordSections(content, questionLabel, answerLabel string, markers [2]string) []string {
	if markers[0] == "" || questionLabel == "" {
		return strings.Split(content, questionLabel)
	}
	var sections []string
	start, offset := 0, 0
	beforeAnswer := false
	for line := range strings.SplitAfterSeq(content, "\n") {
		lineOffset := offset
		offset += len(line)
		// A group name can contain the question or answer label.
		if level, _ := matchQAGroupMarker(line, markers); beforeAnswer && level >= 0 {
			continue
		}
		for before, rest, found := strings.Cut(line, questionLabel); found; before, rest, found = strings.Cut(line, questionLabel) {
			end := lineOffset + len(before)
			sections = append(sections, content[start:end])
			start = end + len(questionLabel)
			lineOffset, line = start, rest
			beforeAnswer = true
		}
		if strings.Contains(line, answerLabel) {
			beforeAnswer = false
		}
	}
	return append(sections, content[start:])
}

func takeQAGroupLines(section, answerLabel string, markers [2]string) (string, define.QAImportGroupPath) {
	lines := strings.Split(section, "\n")
	kept := lines[:0]
	var names [2]string
	var seen [2]bool
	duplicate := false
	for i, line := range lines {
		if level, name := matchQAGroupMarker(line, markers); i > 0 && level >= 0 {
			duplicate = duplicate || seen[level]
			seen[level], names[level] = true, name
			continue
		}
		if strings.Contains(line, answerLabel) {
			kept = append(kept, lines[i:]...)
			break
		}
		kept = append(kept, line)
	}
	if duplicate {
		names = [2]string{}
	}
	return strings.Join(kept, "\n"), define.QAImportGroupPath{Primary: names[0], Secondary: names[1]}
}

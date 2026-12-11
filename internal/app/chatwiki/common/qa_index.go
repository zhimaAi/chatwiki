// Copyright © 2016-2025 Wuhan Sesame Small Customer Service Network Technology Co., Ltd.

package common

import (
	"fmt"
	"strings"

	"chatwiki/internal/app/chatwiki/define"

	"github.com/spf13/cast"
	"github.com/zhimaAi/go_tools/msql"
)

func NormalizeQAIndexMode(mode int) int {
	if mode == define.QAIndexTypeQuestion {
		return mode
	}
	return define.QAIndexTypeQuestionAndAnswer
}

// LockQAIndexMode reads the current mode in the writer's transaction. Zero
// means the library uses its document-level indexing rules.
func LockQAIndexMode(m *msql.Builder, adminID int, libraryID string) (int, error) {
	library, err := m.Table(`chat_ai_library`).Where(`id`, libraryID).
		Where(`admin_user_id`, cast.ToString(adminID)).Where(`type`, cast.ToString(define.QALibraryType)).
		Field(`(SELECT qa_index_type FROM chat_ai_library WHERE id = $1 AND admin_user_id = $2 FOR NO KEY UPDATE) AS qa_index_type`, libraryID, adminID).
		Find()
	if err != nil || library[`qa_index_type`] == "" {
		return 0, err
	}
	return NormalizeQAIndexMode(cast.ToInt(library[`qa_index_type`])), nil
}

// SaveQAIndexes replaces the index records in the same transaction as the
// paragraph. New IDs keep pending jobs for old text from updating new rows.
func SaveQAIndexes(m *msql.Builder, adminID, libraryID, fileID, dataID int64, mode int, item define.DocSplitItem) ([]int64, error) {
	indexTypes := fmt.Sprintf(`%d,%d,%d`, define.VectorTypeQuestion, define.VectorTypeSimilarQuestion, define.VectorTypeAnswer)
	if err := deleteLibraryFileDataIndex(m.Table(`chat_ai_library_file_data_index`), cast.ToString(dataID), indexTypes); err != nil {
		return nil, err
	}
	answer := strings.TrimSpace(item.Answer)
	ids := make([]int64, 0, 1+len(item.SimilarQuestionList))
	for i, question := range append([]string{item.Question}, item.SimilarQuestionList...) {
		content := strings.TrimSpace(question)
		if content == "" {
			continue
		}
		indexType := define.VectorTypeSimilarQuestion
		if i == 0 {
			indexType = define.VectorTypeQuestion
		}
		if mode == define.QAIndexTypeQuestionAndAnswer && answer != "" {
			content += "\n" + answer
		}
		id, err := saveVector(m, adminID, libraryID, fileID, dataID, cast.ToString(indexType), content)
		if err != nil {
			return nil, err
		}
		ids = append(ids, id)
	}
	return ids, nil
}

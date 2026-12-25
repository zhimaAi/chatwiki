// Copyright © 2016- 2025 Wuhan Sesame Small Customer Service Network Technology Co., Ltd.

package common

import (
	"chatwiki/internal/app/chatwiki/define"
	"encoding/json"
	"fmt"
	"sort"
	"strings"

	"github.com/spf13/cast"
	"github.com/zhimaAi/go_tools/logs"
	"github.com/zhimaAi/go_tools/msql"
	"github.com/zhimaAi/go_tools/tool"
)

func GetVectorDims(embedding string) int {
	result := make([]float64, 0)
	err := tool.JsonDecodeUseNumber(embedding, &result)
	if err != nil { // Exception handling uses compatibility logic
		logs.Error(err.Error())
		return len(strings.Split(embedding, `,`))
	} else {
		return len(result)
	}
}

func embeddingDims(raw string) (int, error) {
	var values []float32
	// JSON null decodes to zero in a float slice but is not a vector element.
	if strings.Contains(raw, "null") || json.Unmarshal([]byte(raw), &values) != nil || len(values) == 0 {
		return 0, fmt.Errorf("invalid embedding")
	}
	return len(values), nil
}

func vectorRecallQuery(libraryIds, embedding string, dims, fetchSize int) *msql.Builder {
	indexModel := msql.Model(`chat_ai_library_file_data_index i`, define.Postgres).
		Join(`chat_ai_library_file_data d`, `i.data_id = d.id`, `inner`).
		Where(`i.delete_time`, `0`).Where(`d.delete_time`, `0`).
		Where(`i.status`, cast.ToString(define.VectorStatusConverted)).
		Where(`i.library_id`, `in`, libraryIds)
	distance := `i.embedding <=> $1::vector`
	if dims == 2000 {
		distance = `i.embedding2000 <=> $1::vector`
	} else {
		indexModel.Where(`vector_dims(i.embedding)`, cast.ToString(dims))
	}
	return indexModel.Field(`i.data_id`).Field(`1-(`+distance+`) AS similarity`, embedding).
		Field(distance+` AS distance`, embedding).Order(`distance ASC`).Limit(fetchSize)
}

func VectorRecall(libraryIds, embedding string, size int) ([]msql.Params, error) {
	fetchSize := 10 * size // Since one segment corresponds to multiple vector indexes, ten times recall is used
	dims, err := embeddingDims(embedding)
	if err != nil {
		return nil, err
	}
	indexModel := vectorRecallQuery(libraryIds, embedding, dims, fetchSize)
	tempList, err := indexModel.Select()
	if err != nil {
		return nil, fmt.Errorf(`sql:%s,err:%s`, indexModel.GetLastSql(), err.Error())
	}
	dataIds, similarityMap := make([]string, 0), make(map[string]string)
	for _, one := range tempList {
		if _, ok := similarityMap[one[`data_id`]]; ok {
			continue // Skip segments that have already appeared
		}
		similarityMap[one[`data_id`]] = one[`similarity`]
		dataIds = append(dataIds, one[`data_id`])
		if len(dataIds) >= size {
			break // Segment count is sufficient
		}
	}
	if len(dataIds) == 0 {
		return nil, nil
	}
	// Get segment information
	dataModel := msql.Model(`chat_ai_library_file_data`, define.Postgres)
	subList, err := dataModel.Where(`delete_time`, `0`).
		Where(`id`, `in`, strings.Join(dataIds, `,`)).Select()
	if err != nil {
		return nil, fmt.Errorf(`sql:%s,err:%s`, dataModel.GetLastSql(), err.Error())
	}
	if len(subList) == 0 {
		return nil, nil
	}
	// Add similarity field to segments
	for i, one := range subList {
		subList[i][`similarity`] = similarityMap[one[`id`]]
	}
	// Sort by similarity and truncate return
	list := make(define.SimilarityResult, 0)
	list = append(list, subList...)
	sort.Sort(list)
	if len(list) > size {
		list = list[:size]
	}
	return list, nil
}

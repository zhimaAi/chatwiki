// Copyright © 2016- 2025 Wuhan Sesame Small Customer Service Network Technology Co., Ltd.

package common

import (
	"chatwiki/internal/app/chatwiki/define"
	"chatwiki/internal/app/chatwiki/i18n"
	"chatwiki/internal/pkg/lib_redis"
	"errors"
	"fmt"
	"slices"
	"time"

	"github.com/spf13/cast"
	"github.com/zhimaAi/go_tools/logs"
	"github.com/zhimaAi/go_tools/msql"
	"github.com/zhimaAi/go_tools/tool"
)

func LockWebToSkillTask(id int64) func() {
	key := define.LockPreKey + `WebToSkillTask.` + cast.ToString(id)
	if !lib_redis.AddLock(define.Redis, key, 10*time.Minute) {
		return nil
	}
	return func() { lib_redis.UnLock(define.Redis, key) }
}

func normalizeWebToSkillSchedule(lang string, cfg *define.WebToSkillAutoUpdate) error {
	var maxDay int
	switch cfg.AutoUpdateType {
	case define.WebToSkillAutoOff, define.WebToSkillAutoDaily:
		cfg.AutoUpdateDays = []int{}
		return nil
	case define.WebToSkillAutoWeekly:
		maxDay = 7
	case define.WebToSkillAutoMonthly:
		maxDay = 31
	default:
		return errors.New(i18n.Show(lang, `param_invalid`, `auto_update_type`))
	}
	days := slices.Clone(cfg.AutoUpdateDays)
	slices.Sort(days)
	if len(days) == 0 || days[0] < 1 || days[len(days)-1] > maxDay {
		return errors.New(i18n.Show(lang, `param_invalid`, `auto_update_days`))
	}
	cfg.AutoUpdateDays = slices.Compact(days)
	return nil
}

func webToSkillSchedule(row msql.Params) define.WebToSkillAutoUpdate {
	cfg := define.WebToSkillAutoUpdate{AutoUpdateType: cast.ToInt(row[`auto_update_type`])}
	if err := tool.JsonDecodeUseNumber(row[`auto_update_days`], &cfg.AutoUpdateDays); err != nil || cfg.AutoUpdateDays == nil {
		cfg.AutoUpdateDays = []int{}
	}
	return cfg
}

func SetWebToSkillAutoUpdate(lang string, adminUserId int, params define.WebToSkillAutoUpdateParams) error {
	if err := normalizeWebToSkillSchedule(lang, &params.WebToSkillAutoUpdate); err != nil {
		return err
	}
	m := msql.Model(define.TableWebToSkillTask, define.Postgres)
	affected, err := m.Where(`id`, cast.ToString(params.ID)).Where(`admin_user_id`, cast.ToString(adminUserId)).
		Update(msql.Datas{
			`auto_update_type`: params.AutoUpdateType,
			`auto_update_days`: tool.JsonEncodeNoError(params.AutoUpdateDays),
			`update_time`:      tool.Time2Int(),
		})
	if err != nil {
		logs.Error(`sql:%s,err:%s`, m.GetLastSql(), err.Error())
		return errors.New(i18n.Show(lang, `sys_err`))
	}
	if affected == 0 {
		return errors.New(i18n.Show(lang, `no_data`))
	}
	return nil
}

func webToSkillDue(cfg define.WebToSkillAutoUpdate, today time.Time) bool {
	switch cfg.AutoUpdateType {
	case define.WebToSkillAutoDaily:
		return true
	case define.WebToSkillAutoWeekly:
		return slices.Contains(cfg.AutoUpdateDays, (int(today.Weekday())+6)%7+1)
	case define.WebToSkillAutoMonthly:
		return slices.Contains(cfg.AutoUpdateDays, today.Day())
	}
	return false
}

func CronWebToSkillAutoUpdate() {
	today := time.Now()
	// Run one scan per day across instances. Manual and scheduled updates share the per-task lock.
	if !lib_redis.AddLock(define.Redis, define.LockPreKey+`WebToSkillAutoUpdate.`+today.Format(time.DateOnly), 24*time.Hour) {
		return
	}
	const batchSize = 100
	eligible := fmt.Sprintf(`%d,%d,%d`, define.WebToSkillTaskStatusSucceed, define.WebToSkillTaskStatusFailed, define.WebToSkillTaskStatusStopped)
	lastID := "0"
	for {
		m := msql.Model(define.TableWebToSkillTask, define.Postgres)
		rows, err := m.Field(`id,admin_user_id,auto_update_type,auto_update_days`).
			Where(`id`, `>`, lastID).Where(`auto_update_type`, `>`, `0`).
			Where(`file_url`, `<>`, ``).Where(`status`, `in`, eligible).
			Order(`id asc`).Limit(batchSize).Select()
		if err != nil {
			logs.Error(`sql:%s,err:%s`, m.GetLastSql(), err.Error())
			return
		}
		for _, row := range rows {
			lastID = row[`id`]
			if !webToSkillDue(webToSkillSchedule(row), today) {
				continue
			}
			id := cast.ToInt64(lastID)
			unlock := LockWebToSkillTask(id)
			if unlock == nil {
				continue
			}
			_, err = updateWebToSkillTask(define.LangZhCn, cast.ToInt(row[`admin_user_id`]), id, today)
			unlock()
			if err != nil {
				logs.Error(`auto update web-to-skill task:%d,err:%s`, id, err.Error())
			}
		}
		if len(rows) < batchSize {
			return
		}
	}
}

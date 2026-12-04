// Copyright © 2016- 2025 Wuhan Sesame Small Customer Service Network Technology Co., Ltd.

package manage

import (
	"chatwiki/internal/app/chatwiki/common"
	"chatwiki/internal/app/chatwiki/define"
	"chatwiki/internal/app/chatwiki/i18n"
	"chatwiki/internal/app/chatwiki/middlewares"
	"chatwiki/internal/pkg/lib_web"
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"
)

func GetChatReplyError(c *gin.Context) {
	adminUserID := GetAdminUserId(c)
	if adminUserID <= 0 {
		return
	}
	var query define.ChatReplyErrorQuery
	if err := common.RequestParamsBind(&query, c); err != nil {
		common.FmtError(c, "param_err", middlewares.GetValidateErr(query, err, common.GetLang(c)).Error())
		return
	}
	record, err := common.GetChatReplyError(common.GetLang(c), adminUserID, query)
	if err != nil {
		c.String(http.StatusOK, lib_web.FmtJson(nil, err))
		return
	}
	if record == nil {
		c.String(http.StatusOK, lib_web.FmtJson(map[string]bool{"found": false}, errors.New(i18n.Show(common.GetLang(c), "no_data"))))
		return
	}
	common.FmtOk(c, record)
}

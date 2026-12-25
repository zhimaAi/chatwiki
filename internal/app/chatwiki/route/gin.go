// Copyright © 2016- 2025 Wuhan Sesame Small Customer Service Network Technology Co., Ltd.

package route

import (
	"net/http"

	"chatwiki/internal/app/chatwiki/business"
	"chatwiki/internal/app/chatwiki/business/manage"
	"chatwiki/internal/pkg/lib_web"
)

var Route lib_web.Route

func init() {
	//step1:initialize
	Route = make(map[string]map[string]lib_web.Action)
	Route[http.MethodGet] = make(map[string]lib_web.Action)
	Route[http.MethodPost] = make(map[string]lib_web.Action)
	Route[http.MethodDelete] = make(map[string]lib_web.Action)
	Route[lib_web.NoMethod] = make(map[string]lib_web.Action)
	Route[lib_web.NoRoute] = make(map[string]lib_web.Action)
	//step2:define route
	noAuthFuns(Route[http.MethodGet], `/ping`, business.Ping)
	Route[lib_web.NoMethod][`/`] = business.NoMethod //NoMethod
	Route[lib_web.NoRoute][`/`] = business.NoRoute   //NoMethod
	noAuthFuns(Route[http.MethodGet], `/test/test`, business.Test)
	noAuthFuns(Route[http.MethodGet], `/test/domain`, business.TestDomain)
	Route[http.MethodGet][`/test/test1`] = business.Test1

	/* user API*/
	noAuthFuns(Route[http.MethodPost], `/manage/saveProfile`, manage.SaveProfile)
	Route[http.MethodPost]["/manage/refreshUserToken"] = manage.RefreshUserToken
	Route[http.MethodPost]["/manage/loginSwitch"] = manage.LoginSwitch
	Route[http.MethodPost]["/manage/saveUserConfig"] = manage.SaveUserConfig
	Route[http.MethodGet]["/manage/getUserConfig"] = manage.GetUserConfig
	Route[http.MethodPost]["/manage/saveSystemMode"] = manage.SaveSystemMode
	Route[http.MethodGet]["/manage/getSystemMode"] = manage.GetSystemMode

	/*admin API*/
	noAuthFuns(Route[http.MethodPost], `/manage/login`, manage.AdminLogin)
	Route[http.MethodGet][`/manage/checkLogin`] = manage.CheckLogin
	Route[http.MethodGet][`/manage/useGuideProcess`] = manage.UseGuideProcess
	/* permission API*/
	noAuthFuns(Route[http.MethodGet], "/manage/getMenu", manage.GetMenu)
	noAuthFuns(Route[http.MethodGet], "/manage/checkPermission", manage.CheckPermission)
	Route[http.MethodPost]["/manage/saveMenu"] = manage.SaveMenu
	Route[http.MethodPost]["/manage/delMenu"] = manage.DelMenu
	Route[http.MethodGet]["/manage/getUserList"] = manage.GetUserList
	Route[http.MethodPost]["/manage/saveUser"] = manage.SaveUser
	Route[http.MethodPost]["/manage/resetPass"] = manage.ResetPass
	Route[http.MethodPost]["/manage/delUser"] = manage.DeleteUser
	Route[http.MethodGet]["/manage/getUser"] = manage.GetUser
	Route[http.MethodPost]["/manage/saveUserManagedDataList"] = manage.SaveUserManagedDataList
	Route[http.MethodGet]["/manage/getRoleList"] = manage.GetRoleList
	Route[http.MethodPost]["/manage/saveRole"] = manage.SaveRole
	Route[http.MethodPost]["/manage/delRole"] = manage.DelRole
	Route[http.MethodGet]["/manage/getRole"] = manage.GetRole

	/*company API*/
	noAuthFuns(Route[http.MethodGet], "/manage/getCompany", manage.GetCompany)
	Route[http.MethodPost]["/manage/saveCompany"] = manage.SaveCompany
	Route[http.MethodPost]["/manage/saveTopNavigate"] = manage.SaveTopNavigate
	Route[http.MethodPost]["/manage/saveAliOcr"] = manage.SaveAliOcr
	Route[http.MethodPost][`/manage/checkAliOcr`] = manage.CheckAliOcr
	Route[http.MethodPost]["/manage/saveCookieTip"] = manage.SaveCookieTip
	noAuthFuns(Route[http.MethodGet], `/manage/getCookieTip`, manage.GetCookieTip)

	/*robot API*/
	noAuthFuns(Route[http.MethodPost], `/manage/upload`, manage.Upload)
	Route[http.MethodGet][`/manage/getRobotList`] = manage.GetRobotList
	Route[http.MethodPost][`/manage/saveRobot`] = manage.SaveRobot
	Route[http.MethodPost][`/manage/saveRobotLangConfig`] = manage.SaveRobotLangConfig
	Route[http.MethodPost][`/manage/saveRobotLangConfigs`] = manage.SaveRobotLangConfigs
	Route[http.MethodPost][`/manage/publishRobot`] = manage.PublishRobot
	Route[http.MethodGet][`/manage/robotReleases`] = manage.RobotReleases
	Route[http.MethodGet][`/manage/robotReleaseDetail`] = manage.RobotReleaseDetail
	Route[http.MethodPost][`/manage/restoreRobotRelease`] = manage.RestoreRobotRelease
	Route[http.MethodPost][`/manage/saveRobotPreviewDraft`] = manage.SaveRobotPreviewDraft
	Route[http.MethodPost][`/manage/undoRobotDraft`] = manage.UndoRobotDraft
	Route[http.MethodPost][`/manage/robotAutoAdd`] = manage.RobotAutoAdd
	Route[http.MethodPost][`/manage/addFlowRobot`] = manage.AddFlowRobot
	Route[http.MethodPost][`/manage/moveRobotSort`] = manage.MoveRobotSort
	Route[http.MethodGet][`/manage/getRobotMetaSchemaList`] = manage.GetRobotMetaSchemaList
	Route[http.MethodPost][`/manage/editExternalConfig`] = manage.EditExternalConfig
	Route[http.MethodGet][`/manage/getDefaultRrfWeight`] = manage.GetDefaultRrfWeight
	Route[http.MethodGet][`/manage/getRobotInfo`] = manage.GetRobotInfo
	Route[http.MethodPost][`/manage/deleteRobot`] = manage.DeleteRobot
	Route[http.MethodGet][`/manage/createPromptByAi`] = manage.CreatePromptByAi
	Route[http.MethodGet][`/manage/getPromptOptimizeContext`] = manage.GetPromptOptimizeContext
	Route[http.MethodGet][`/manage/getPromptOptimizeRecords`] = manage.GetPromptOptimizeRecords
	Route[http.MethodGet][`/manage/getPromptOptimizeVersions`] = manage.GetPromptOptimizeVersions
	Route[http.MethodGet][`/manage/getPromptOptimizeVersion`] = manage.GetPromptOptimizeVersion
	Route[http.MethodPost][`/manage/optimizePrompt`] = manage.OptimizePrompt
	Route[http.MethodGet][`/manage/robotImportDataInfo`] = manage.GetRobotDataImportInfo
	Route[http.MethodGet][`/manage/robotExport`] = manage.RobotExport
	Route[http.MethodPost][`/manage/robotImport`] = manage.RobotImport
	Route[http.MethodPost][`/manage/robotCopy`] = manage.RobotCopy
	Route[http.MethodPost][`/manage/editBaseInfo`] = manage.EditBaseInfo
	Route[http.MethodPost][`/manage/relationWorkFlow`] = manage.RelationWorkFlow
	Route[http.MethodPost][`/manage/setUnknownIssueSummary`] = manage.SetUnknownIssueSummary
	Route[http.MethodPost][`/manage/relationLibrary`] = manage.RelationLibrary
	Route[http.MethodPost][`/manage/ensureRobotNormalLibrary`] = manage.EnsureRobotNormalLibrary
	Route[http.MethodPost][`/manage/cleanRobotChatCache`] = manage.CleanRobotChatCache

	/*robot API*/
	Route[http.MethodPost][`/manage/saveClawbotConf`] = manage.SaveClawbotConf
	Route[http.MethodPost][`/manage/uploadClawbotLocalDoc`] = manage.UploadClawbotLocalDoc
	Route[http.MethodGet][`/manage/getClawbotLocalDocList`] = manage.GetClawbotLocalDocList
	Route[http.MethodPost][`/manage/convertClawbotLocalDoc`] = manage.ConvertClawbotLocalDoc
	Route[http.MethodPost][`/manage/deleteClawbotLocalDoc`] = manage.DeleteClawbotLocalDoc
	Route[http.MethodGet][`/manage/getClawbotSkillList`] = manage.GetClawbotSkillList
	Route[http.MethodGet][`/manage/getClawbotSkillInfo`] = manage.GetClawbotSkillInfo
	Route[http.MethodPost][`/manage/uploadClawbotSkillZip`] = manage.UploadClawbotSkillZip
	Route[http.MethodPost][`/manage/saveClawbotSkill`] = manage.SaveClawbotSkill
	Route[http.MethodPost][`/manage/deleteClawbotSkill`] = manage.DeleteClawbotSkill
	Route[http.MethodPost][`/manage/saveClawbotRobotSkills`] = manage.SaveClawbotRobotSkills
	noAuthFuns(Route[http.MethodGet], `/clawbot/skills_robot/*asset_path`, manage.GetClawbotSkillAsset)

	/* E2B Conf */
	Route[http.MethodGet][`/manage/getE2bConf`] = manage.GetE2bConf
	Route[http.MethodPost][`/manage/saveE2bConf`] = manage.SaveE2bConf

	/* Robot Rate Limit Conf */
	Route[http.MethodGet][`/manage/getRobotRateLimitConf`] = manage.GetRobotRateLimitConf
	Route[http.MethodPost][`/manage/saveRobotRateLimitConf`] = manage.SaveRobotRateLimitConf

	/* Web-to-Skill Task */
	Route[http.MethodGet][`/manage/getWebToSkillTaskList`] = manage.GetWebToSkillTaskList
	Route[http.MethodPost][`/manage/createWebToSkillTask`] = manage.CreateWebToSkillTask
	Route[http.MethodPost][`/manage/stopWebToSkillTask`] = manage.StopWebToSkillTask
	Route[http.MethodPost][`/manage/regenerateWebToSkillTask`] = manage.RegenerateWebToSkillTask
	Route[http.MethodPost][`/manage/updateWebToSkillTask`] = manage.UpdateWebToSkillTask
	Route[http.MethodPost][`/manage/deleteWebToSkillTask`] = manage.DeleteWebToSkillTask
	Route[http.MethodGet][`/manage/getWebToSkillTaskInfo`] = manage.GetWebToSkillTaskInfo
	Route[http.MethodGet][`/manage/downloadWebToSkillFile`] = manage.DownloadWebToSkillFile
	Route[http.MethodPost][`/manage/installWebToSkill`] = manage.InstallWebToSkill
	Route[http.MethodPost][`/manage/setWebToSkillAutoUpdate`] = manage.SetWebToSkillAutoUpdate

	/* Doc-to-Skill Task */
	Route[http.MethodGet][`/manage/getDocToSkillTaskList`] = manage.GetDocToSkillTaskList
	Route[http.MethodPost][`/manage/createDocToSkillTask`] = manage.CreateDocToSkillTask
	Route[http.MethodPost][`/manage/updateDocToSkillTask`] = manage.UpdateDocToSkillTask
	Route[http.MethodPost][`/manage/stopDocToSkillTask`] = manage.StopDocToSkillTask
	Route[http.MethodPost][`/manage/regenerateDocToSkillTask`] = manage.RegenerateDocToSkillTask
	Route[http.MethodPost][`/manage/deleteDocToSkillTask`] = manage.DeleteDocToSkillTask
	Route[http.MethodGet][`/manage/getDocToSkillTaskInfo`] = manage.GetDocToSkillTaskInfo
	Route[http.MethodGet][`/manage/downloadDocToSkillFile`] = manage.DownloadDocToSkillFile
	Route[http.MethodPost][`/manage/installDocToSkill`] = manage.InstallDocToSkill

	/*apiKey API*/
	Route[http.MethodPost][`/manage/addRobotApikey`] = manage.AddRobotApikey
	Route[http.MethodPost][`/manage/deleteRobotApikey`] = manage.DeleteRobotApikey
	Route[http.MethodPost][`/manage/updateRobotApikey`] = manage.UpdateRobotApikey
	Route[http.MethodPost][`/manage/listRobotApikey`] = manage.ListRobotApikey

	/*robot Group API*/
	Route[http.MethodPost][`/manage/saveRobotGroup`] = manage.SaveRobotGroup
	Route[http.MethodPost][`/manage/deleteRobotGroup`] = manage.DeleteRobotGroup
	Route[http.MethodGet][`/manage/getRobotGroupList`] = manage.GetRobotGroupList
	Route[http.MethodPost][`/manage/relationRobotGroup`] = manage.RelationRobotGroup

	/*library API*/
	Route[http.MethodGet][`/manage/getLibraryList`] = manage.GetLibraryList
	Route[http.MethodGet][`/manage/getLibraryInfo`] = manage.GetLibraryInfo
	Route[http.MethodPost][`/manage/createLibrary`] = manage.CreateLibrary
	Route[http.MethodPost][`/manage/createOfficialLibrary`] = manage.CreateOfficialLibrary
	Route[http.MethodPost][`/manage/deleteLibrary`] = manage.DeleteLibrary
	Route[http.MethodPost][`/manage/editLibrary`] = manage.EditLibrary
	Route[http.MethodGet][`/manage/getLibraryRobotInfo`] = manage.GetLibraryRobotInfo
	Route[http.MethodPost][`/manage/relationRobot`] = manage.RelationRobot
	Route[http.MethodGet][`/manage/getLibraryMetaSchemaList`] = manage.GetLibraryMetaSchemaList
	Route[http.MethodGet][`/manage/getMultiLibraryMetaSchemaList`] = manage.GetLibraryMultiMetaSchemaList
	Route[http.MethodPost][`/manage/saveLibraryMetaSchema`] = manage.SaveLibraryMetaSchema
	Route[http.MethodPost][`/manage/deleteLibraryMetaSchema`] = manage.DeleteLibraryMetaSchema

	/** library search API*/
	Route[http.MethodPost][`/manage/libraryAiSummary`] = manage.LibraryAiSummary
	Route[http.MethodGet][`/manage/getLibrarySearch`] = manage.GetLibrarySearch
	Route[http.MethodPost][`/manage/saveLibrarySearch`] = manage.SaveLibrarySearch

	/*open library API*/
	noAuthFuns(Route[http.MethodGet], `/manage/getCatalog`, manage.GetCatalog)
	noAuthFuns(Route[http.MethodGet], `/manage/getLibDocInfo`, manage.GetLibDocInfo)
	noAuthFuns(Route[http.MethodGet], `/manage/libDocSearch`, manage.LibDocSearch)
	noAuthFuns(Route[http.MethodGet], `/manage/questionGuideList`, manage.QuestionGuideList)
	Route[http.MethodPost][`/manage/saveLibDoc`] = manage.SaveLibDoc
	Route[http.MethodPost][`/manage/changeLibDoc`] = manage.ChangeLibDoc
	Route[http.MethodPost][`/manage/draftLibDoc`] = manage.DraftLibDoc
	Route[http.MethodPost][`/manage/uploadLibDoc`] = manage.UploadLibDoc
	Route[http.MethodGet][`/manage/exportLibDoc`] = manage.ExportLibDoc
	Route[http.MethodPost][`/manage/deleteLibDoc`] = manage.DeleteLibDoc
	Route[http.MethodPost][`/manage/previewLibDoc`] = manage.PreviewLibDoc
	Route[http.MethodPost][`/manage/saveQuestionGuide`] = manage.SaveQuestionGuide
	Route[http.MethodPost][`/manage/deleteQuestionGuide`] = manage.DeleteQuestionGuide
	Route[http.MethodPost][`/manage/saveLibDocSeo`] = manage.SaveLibDocSeo
	Route[http.MethodPost][`/manage/saveLibDocIndexQuickDoc`] = manage.SaveLibDocIndexQuickDoc
	Route[http.MethodPost][`/manage/saveLibDocBannerImg`] = manage.SaveLibDocBannerImg
	Route[http.MethodPost][`/manage/saveLibDocPartner`] = manage.SaveLibDocPartner
	Route[http.MethodGet][`/manage/getLibDocPartner`] = manage.GetLibDocPartner
	Route[http.MethodGet][`/manage/libDocPartnerList`] = manage.LibDocPartnerList
	Route[http.MethodPost][`/manage/deleteLibDocPartner`] = manage.DeleteLibDocPartner
	noAuthFuns(Route[http.MethodGet], `/manage/libDocHome/:key`, business.OpenHome)
	noAuthFuns(Route[http.MethodGet], `/open/doc/:key`, business.OpenDoc)
	noAuthFuns(Route[http.MethodGet], `/open/home/:key`, business.OpenHome)
	noAuthFuns(Route[http.MethodGet], `/open/search/:type/:lib_key`, business.OpenSearch)
	noAuthFuns(Route[http.MethodGet], `/open/summary/:lib_key`, business.OpenAiSummary)
	/*** v2 API**/
	noAuthFuns(Route[http.MethodGet], `/open/doc/api/:key`, business.OpenDocApi)
	noAuthFuns(Route[http.MethodGet], `/open/home/api/:key`, business.OpenHomeApi)
	noAuthFuns(Route[http.MethodGet], `/open/search/api/:lib_key`, business.OpenSearchApi)
	noAuthFuns(Route[http.MethodGet], `/open/doc/bindLibList/api`, business.OpenBindLibList)
	/*libFile API*/
	Route[http.MethodGet][`/manage/getLibFileList`] = manage.GetLibFileList
	Route[http.MethodPost][`/manage/addLibraryFile`] = manage.AddLibraryFile
	Route[http.MethodPost][`/manage/delLibraryFile`] = manage.DelLibraryFile
	Route[http.MethodPost][`/manage/hardDelLibraryFile`] = manage.HardDelLibraryFile
	Route[http.MethodGet][`/manage/getLibFileInfo`] = manage.GetLibFileInfo
	Route[http.MethodGet][`/manage/getLibRawFile`] = manage.GetLibRawFile
	Route[http.MethodGet][`/manage/getLibRawFileOnePage`] = manage.GetLibRawFileOnePage
	// Visitor previews authenticate a short-lived, resource-scoped ticket in the handler.
	noAuthFuns(Route[http.MethodGet], `/chat/getLibRawFileOnePage`, manage.GetChatLibRawFileOnePage)
	Route[http.MethodGet][`/manage/getLibFileExcelTitle`] = manage.GetLibFileExcelTitle
	Route[http.MethodPost][`/manage/readLibFileExcelTitle`] = manage.ReadLibFileExcelTitle
	Route[http.MethodPost][`/manage/restudyLibraryFile`] = manage.RestudyLibraryFile
	Route[http.MethodPost][`/manage/renewLibraryFile`] = manage.RenewLibraryFile
	Route[http.MethodPost][`/manage/editLibFile`] = manage.EditLibFile
	Route[http.MethodPost][`/manage/manualCrawl`] = manage.ManualCrawl
	Route[http.MethodPost][`/manage/reconstructVector`] = manage.ReconstructVector
	Route[http.MethodPost][`/manage/reconstructCategoryVector`] = manage.ReconstructCategoryVector
	Route[http.MethodPost][`/manage/cancelOcrPdf`] = manage.CancelOcrPdf
	Route[http.MethodGet][`/manage/createExportLibFileTask`] = manage.CreateExportLibFileTask
	Route[http.MethodGet][`/manage/downloadLibraryFile`] = manage.DownloadLibraryFile
	Route[http.MethodPost][`/manage/saveMetadata`] = manage.SaveMetadata
	Route[http.MethodPost][`/manage/saveParagraphMetadata`] = manage.SaveParagraphMetadata

	/*Feishu*/
	Route[http.MethodGet][`/manage/feishuUserAuthLogin/redirect`] = manage.FeishuUserAuthLoginRedirect
	noAuthFuns(Route[http.MethodGet], `/manage/feishuUserAuthLogin/callback`, manage.FeishuUserAuthLoginCallback)
	Route[http.MethodPost][`/manage/getFeishuDocFileList`] = manage.GetFeishuDocFileList

	/*paragraph API*/
	Route[http.MethodGet][`/manage/getSeparatorsList`] = manage.GetSeparatorsList
	Route[http.MethodGet][`/manage/getLibFileSplit`] = manage.GetLibFileSplit
	Route[http.MethodGet][`/manage/getLibFileSplitPreview`] = manage.GetLibFileSplitPreview
	Route[http.MethodGet][`/manage/getLibFileSplitAiChunks`] = manage.GetLibFileSplitAiChunks
	Route[http.MethodPost][`/manage/saveLibFileSplit`] = manage.SaveLibFileSplit
	Route[http.MethodGet][`/manage/getParagraphList`] = manage.GetParagraphList
	Route[http.MethodGet][`/manage/getParagraphCount`] = manage.GetParagraphCount
	Route[http.MethodGet][`/manage/getCategoryParagraphList`] = manage.GetCategoryParagraphList
	Route[http.MethodPost][`/manage/saveCategoryParagraph`] = manage.SaveCategoryParagraph
	Route[http.MethodPost][`/manage/addParagraph`] = manage.SaveParagraph
	Route[http.MethodPost][`/manage/editParagraph`] = manage.SaveParagraph
	Route[http.MethodPost][`/manage/setParagraphGroup`] = manage.SetParagraphGroup
	Route[http.MethodGet][`/manage/getSplitParagraph`] = manage.GetSplitParagraph
	Route[http.MethodPost][`/manage/saveSplitParagraph`] = manage.SaveSplitParagraph
	Route[http.MethodPost][`/manage/deleteParagraph`] = manage.DeleteParagraph
	Route[http.MethodPost][`/manage/updateParagraphCategory`] = manage.UpdateParagraphCategory
	Route[http.MethodPost][`/manage/generateSimilarQuestions`] = manage.GenerateSimilarQuestions
	Route[http.MethodPost][`/manage/generateAiPrompt`] = manage.GenerateAiPrompt
	/*category API*/
	Route[http.MethodGet][`/manage/getCategoryList`] = manage.GetCategoryList
	Route[http.MethodGet][`/manage/getSimilarQuestions`] = manage.GetSimilarQuestions
	Route[http.MethodPost][`/manage/mergeQAParagraph`] = manage.MergeQAParagraph
	Route[http.MethodPost][`/manage/saveCategory`] = manage.SaveCategory
	Route[http.MethodPost][`/manage/mergeParagraph`] = manage.MergeParagraph

	/*form API*/
	Route[http.MethodGet][`/manage/getFormList`] = manage.GetFormList
	Route[http.MethodGet][`/manage/getFormInfo`] = manage.GetFormInfo
	Route[http.MethodPost][`/manage/addForm`] = manage.SaveForm
	Route[http.MethodPost][`/manage/editForm`] = manage.SaveForm
	Route[http.MethodPost][`/manage/delForm`] = manage.DelForm
	/*form field API*/
	Route[http.MethodGet][`/manage/getFormFieldList`] = manage.GetFormFieldList
	Route[http.MethodPost][`/manage/addFormField`] = manage.SaveFormField
	Route[http.MethodPost][`/manage/editFormField`] = manage.SaveFormField
	Route[http.MethodPost][`/manage/updateFormRequired`] = manage.UpdateFormRequired
	Route[http.MethodPost][`/manage/delFormField`] = manage.DelFormField
	Route[http.MethodPost][`/manage/uploadFormFile`] = manage.UploadFormFile
	Route[http.MethodPost][`/manage/getUploadFormFileProc`] = manage.GetUploadFormFileProc
	/*form entry API*/
	Route[http.MethodGet][`/manage/getFormEntryList`] = manage.GetFormEntryList
	Route[http.MethodPost][`/manage/addFormEntry`] = manage.SaveFormEntry
	Route[http.MethodPost][`/manage/editFormEntry`] = manage.SaveFormEntry
	Route[http.MethodPost][`/manage/delFormEntry`] = manage.DelFormEntry
	Route[http.MethodPost][`/manage/emptyFormEntry`] = manage.EmptyFormEntry
	Route[http.MethodGet][`/manage/exportFormEntry`] = manage.ExportFormEntry
	/*form filter API*/
	Route[http.MethodGet][`/manage/getFormFilterList`] = manage.GetFormFilterList
	Route[http.MethodGet][`/manage/getFormFilterInfo`] = manage.GetFormFilterInfo
	Route[http.MethodPost][`/manage/addFormFilter`] = manage.SaveFormFilter
	Route[http.MethodPost][`/manage/editFormFilter`] = manage.SaveFormFilter
	Route[http.MethodPost][`/manage/updateFormFilterEnabled`] = manage.UpdateFormFilterEnabled
	Route[http.MethodPost][`/manage/updateFormFilterSort`] = manage.UpdateFormFilterSort
	Route[http.MethodPost][`/manage/delFormFilter`] = manage.DelFormFilter
	/*stats*/
	Route[http.MethodGet][`/manage/stats/getActiveModels`] = manage.GetActiveModels
	Route[http.MethodGet][`/manage/stats/token`] = manage.StatToken
	Route[http.MethodGet][`/manage/stats/token/app`] = manage.StatTokenApp
	Route[http.MethodGet][`/manage/stats/token/appChart`] = manage.StatTokenAppChart
	Route[http.MethodGet][`/manage/stats/analyse`] = manage.StatAnalyse
	Route[http.MethodGet][`/manage/stats/statAiTipAnalyse`] = manage.StatAiTipAnalyse
	/* token limit */
	Route[http.MethodPost][`/manage/token/limit/create`] = manage.TokenLimitCreate
	Route[http.MethodPost][`/manage/token/limit/list`] = manage.TokenLimitList
	Route[http.MethodPost][`/manage/token/limit/switch`] = manage.TokenLimitSwitch

	Route[http.MethodGet][`/manage/stats/workflowLogs`] = manage.WorkflowLogs
	Route[http.MethodPost][`/manage/workflow/stop`] = manage.StopWorkFlow
	/*debug API*/
	Route[http.MethodPost][`/manage/getDialogueList`] = manage.GetDialogueList
	Route[http.MethodPost][`/manage/libraryRecallTest`] = manage.LibraryRecallTest
	noAuthFuns(Route[http.MethodGet], `/manage/getAnswerSource`, manage.GetAnswerSource)
	/*chat API*/
	noAuthFuns(Route[http.MethodGet], `/chat/getWsUrl`, business.GetWsUrl)
	noAuthFuns(Route[http.MethodGet], `/chat/client_ip`, business.GetClientIP)
	noAuthFuns(Route[http.MethodGet], `/chat/isOnLine`, business.IsOnLine)
	noAuthFuns(Route[http.MethodPost], `/chat/message`, business.ChatMessage)
	noAuthFuns(Route[http.MethodPost], `/chat/message/addFeedback`, business.AddChatMessageFeedback)
	noAuthFuns(Route[http.MethodPost], `/chat/message/delFeedback`, business.DelChatMessageFeedback)
	noAuthFuns(Route[http.MethodPost], `/chat/welcome`, business.ChatWelcome)
	noAuthFuns(Route[http.MethodPost], `/chat/request`, business.ChatRequest)
	noAuthFuns(Route[http.MethodPost], `/chat/requestNotStream`, business.ChatRequestNotStream)
	noAuthFuns(Route[http.MethodPost], `/chat/callWorkFlow`, business.CallWorkFlow)
	noAuthFuns(Route[http.MethodPost], `/chat/callWorkFlowDialog`, business.CallWorkFlowDialog)
	noAuthFuns(Route[http.MethodPost], `/chat/callLoopWorkFlow`, business.CallLoopWorkFlow)
	noAuthFuns(Route[http.MethodPost], `/chat/callBatchWorkFlow`, business.CallBatchWorkFlow)
	noAuthFuns(Route[http.MethodPost], `/chat/callLoopWorkFlowParams`, business.CallLoopWorkFlowParams)
	noAuthFuns(Route[http.MethodPost], `/chat/callBatchWorkFlowParams`, business.CallBatchWorkFlowParams)
	noAuthFuns(Route[http.MethodPost], `/chat/callWorkFlowHttpTest`, business.CallWorkFlowHttpTest)
	noAuthFuns(Route[http.MethodPost], `/chat/checkChatRequestPermission`, business.CheckChatRequestPermission)
	noAuthFuns(Route[http.MethodPost], `/chat/questionGuide`, business.ChatQuestionGuide)
	noAuthFuns(Route[http.MethodPost], `/chat/dialogueList`, business.OpenGetDialogueList)
	noAuthFuns(Route[http.MethodPost], `/chat/deleteDialogue`, business.OpenDeleteDialogue)
	noAuthFuns(Route[http.MethodPost], `/chat/editDialogue`, business.OpenEditDialogue)
	noAuthFuns(Route[http.MethodPost], `/chat/editVariables`, business.ChatEditVariables)
	/*model API*/
	Route[http.MethodGet][`/manage/getModelConfigList`] = manage.GetModelConfigList
	Route[http.MethodPost][`/manage/setModelConfigWeight`] = manage.SetModelConfigWeight
	noAuthFuns(Route[http.MethodGet], `/manage/showModelConfigList`, manage.ShowModelConfigList)
	Route[http.MethodPost][`/manage/addModelConfig`] = manage.AddModelConfig
	Route[http.MethodPost][`/manage/delModelConfig`] = manage.DelModelConfig
	Route[http.MethodPost][`/manage/editModelConfig`] = manage.EditModelConfig
	Route[http.MethodGet][`/manage/getModelConfigOption`] = manage.GetModelConfigOption
	Route[http.MethodPost][`/manage/saveUseModelConfig`] = manage.SaveUseModelConfig
	Route[http.MethodPost][`/manage/delUseModelConfig`] = manage.DelUseModelConfig
	Route[http.MethodGet][`/manage/getBackupModelStatus`] = manage.GetBackupModelStatus
	Route[http.MethodGet][`/manage/getBackupModelConfig`] = manage.GetBackupModelConfig
	Route[http.MethodPost][`/manage/setBackupModelConfig`] = manage.SetBackupModelConfig
	Route[http.MethodGet][`/manage/getModelErrorLogs`] = manage.GetModelErrorLogs
	Route[http.MethodGet][`/manage/getChatReplyError`] = manage.GetChatReplyError
	Route[http.MethodGet][`/manage/getMiniMaxVoiceList`] = manage.GetMiniMaxVoiceList
	/*Admin Mini Card API*/
	Route[http.MethodGet][`/manage/AdminMiniCard/getList`] = manage.GetAdminMiniCardList
	Route[http.MethodPost][`/manage/AdminMiniCard/addOne`] = manage.AddAdminMiniCard
	Route[http.MethodPost][`/manage/AdminMiniCard/deleteOne`] = manage.DeleteAdminMiniCard
	Route[http.MethodPost][`/manage/AdminMiniCard/updateOne`] = manage.UpdateAdminMiniCard
	Route[http.MethodGet][`/manage/AdminMiniCard/getOne`] = manage.GetAdminMiniCard
	/*WeChat API*/
	Route[http.MethodGet][`/manage/getWechatAppList`] = manage.GetWechatAppList
	Route[http.MethodPost][`/manage/saveWechatApp`] = manage.SaveWechatApp
	Route[http.MethodPost][`/manage/sortWechatApp`] = manage.SortWechatApp
	Route[http.MethodPost][`/manage/robotRelateOfficialAccount`] = manage.RobotRelateOfficialAccount
	Route[http.MethodGet][`/manage/getWechatAppInfo`] = manage.GetWechatAppInfo
	Route[http.MethodPost][`/manage/deleteWechatApp`] = manage.DeleteWechatApp
	Route[http.MethodPost][`/manage/refreshAccountVerify`] = manage.RefreshAccountVerify
	Route[http.MethodPost][`/manage/setWechatNotVerifyConfig`] = manage.SetWechatNotVerifyConfig
	Route[http.MethodPost][`/manage/setWechatConfigSwitch`] = manage.SetWechatConfigSwitch
	/*Fast Command API*/
	Route[http.MethodGet][`/manage/getFastCommandList`] = manage.GetFastCommandList
	Route[http.MethodPost][`/manage/saveFastCommand`] = manage.SaveFastCommand
	Route[http.MethodPost][`/manage/sortFastCommand`] = manage.SortFastCommand
	Route[http.MethodGet][`/manage/GetFastCommandInfo`] = manage.GetFastCommandInfo
	Route[http.MethodPost][`/manage/deleteFastCommand`] = manage.DeleteFastCommand
	Route[http.MethodPost][`/manage/updateFastCommandSwitch`] = manage.UpdateFastCommandSwitch
	noAuthFuns(Route[http.MethodGet], `/chat/getFastCommandList`, business.GetFastCommandList)
	/* Open API*/
	noAuthFuns(Route[http.MethodPost], `/open/chatMessage`, business.ChatMessages)
	noAuthFuns(Route[http.MethodPost], `/v1/chat/completions`, business.Completions)
	noAuthFuns(Route[http.MethodGet], `/open/getRobotInfo`, business.GetRobotInfo)
	noAuthFuns(Route[http.MethodGet], `/open/library/getLibraryList`, business.OpenGetLibraryList)
	noAuthFuns(Route[http.MethodGet], `/open/getModelConfigOption`, business.OpenGetModelConfigOption)
	noAuthFuns(Route[http.MethodPost], `/open/library/createLibraryGeneral`, business.OpenCreateLibraryGeneral)
	noAuthFuns(Route[http.MethodPost], `/open/library/createLibraryQA`, business.OpenCreateLibraryQA)
	noAuthFuns(Route[http.MethodPost], `/open/library/editLibrary`, business.OpenEditLibrary)
	noAuthFuns(Route[http.MethodPost], `/open/library/editLibraryQA`, business.OpenEditLibraryQA)
	noAuthFuns(Route[http.MethodPost], `/open/library/deleteLibrary`, business.OpenDeleteLibrary)
	noAuthFuns(Route[http.MethodPost], `/open/library/getLibFileList`, business.OpenGetLibFileList)
	noAuthFuns(Route[http.MethodPost], `/open/library/getParagraphList`, business.OpenGetParagraphList)
	noAuthFuns(Route[http.MethodPost], `/open/library/getLibraryGeneralParagraphList`, business.OpenGetLibraryGeneralParagraphList)
	noAuthFuns(Route[http.MethodPost], `/open/library/addLibraryFileQA`, business.OpenAddLibraryFileQA)
	noAuthFuns(Route[http.MethodPost], `/open/library/addLibraryFileGeneralLocal`, business.OpenAddLibraryFileGeneralLocal)
	noAuthFuns(Route[http.MethodPost], `/open/library/batchAddLibraryQa`, business.OpenBatchAddLibraryQa)
	noAuthFuns(Route[http.MethodPost], `/open/library/delLibraryGeneralParagraph`, business.OpenDelLibraryGeneralParagraph)
	noAuthFuns(Route[http.MethodPost], `/open/library/editGeneralParagraph`, business.OpenEditGeneralParagraph)
	noAuthFuns(Route[http.MethodPost], `/open/library/editQAParagraph`, business.OpenEditQAParagraph)
	noAuthFuns(Route[http.MethodPost], `/open/library/deleteQAParagraph`, business.OpenDeleteQAParagraph)
	noAuthFuns(Route[http.MethodGet], `/open/getSeparatorsList`, business.OpenGetSeparatorsList)
	noAuthFuns(Route[http.MethodPost], `/open/workflow/webhook/:robot_key/:find_key`, business.OpenWorkFlowWebHook)
	noAuthFuns(Route[http.MethodGet], `/open/workflow/webhook/:robot_key/:find_key`, business.OpenWorkFlowWebHook)
	noAuthFuns(Route[http.MethodPost], `/open/library/openLibraryRecall`, business.OpenLibraryRecall)
	//register client side route
	RegClientSideRoute()
	/*session API*/
	Route[http.MethodGet][`/manage/getSessionChannelList`] = manage.GetSessionChannelList
	Route[http.MethodGet][`/manage/getSessionRecordList`] = manage.GetSessionRecordList
	Route[http.MethodGet][`/manage/createSessionExport`] = manage.CreateSessionExport
	/*feedback API*/
	Route[http.MethodGet][`/manage/feedback/stats`] = manage.StatMessageFeedback
	Route[http.MethodGet][`/manage/feedback/list`] = manage.GetMessageFeedbackList
	Route[http.MethodGet][`/manage/feedback/detail`] = manage.GetMessageFeedbackDetail
	Route[http.MethodGet][`/manage/feedback/messages`] = manage.GetMessageFeedbackMessages
	/*export API*/
	Route[http.MethodGet][`/manage/getExportTaskList`] = manage.GetExportTaskList
	Route[http.MethodGet][`/manage/downloadExportFile`] = manage.DownloadExportFile
	/* diy domain API*/
	Route[http.MethodPost][`/manage/saveDiyDomain`] = manage.SaveDiyDomain
	Route[http.MethodGet][`/manage/diyDomainList`] = manage.DiyDomainList
	Route[http.MethodPost][`/manage/deleteDiyDomain`] = manage.DeleteDiyDomain
	Route[http.MethodPost][`/manage/uploadCertificate`] = manage.UploadCertificate
	Route[http.MethodPost][`/manage/uploadCheckFile`] = manage.UploadCheckFile
	/*work_flow API*/
	Route[http.MethodGet][`/manage/getNodeList`] = manage.GetNodeList
	Route[http.MethodGet][`/manage/getStartNode`] = manage.GetStartNode
	Route[http.MethodPost][`/manage/saveNodes`] = manage.SaveNodes
	Route[http.MethodGet][`/manage/getDraftKey`] = manage.GetDraftKey
	Route[http.MethodPost][`/manage/heartbeatDraftKey`] = manage.HeartbeatDraftKey
	Route[http.MethodPost][`/manage/releaseDraftKey`] = manage.ReleaseDraftKey
	Route[http.MethodGet][`/manage/getAdminConfig`] = manage.GetAdminConfig
	Route[http.MethodPost][`/manage/saveDraftExTime`] = manage.SaveDraftExTime
	Route[http.MethodPost][`/manage/saveSessionExpireTime`] = manage.SaveSessionExpireTime
	Route[http.MethodPost][`/manage/testCodeRun`] = manage.TestCodeRun
	Route[http.MethodPost][`/manage/workFlowPublishVersion`] = manage.WorkFlowPublishVersion
	Route[http.MethodPost][`/manage/workFlowNextVersion`] = manage.WorkFlowNextVersion
	Route[http.MethodPost][`/manage/workFlowVersions`] = manage.WorkFlowVersions
	Route[http.MethodPost][`/manage/workFlowVersionDetail`] = manage.WorkFlowVersionDetail
	Route[http.MethodGet][`/manage/getHttpAuthConfig`] = manage.GetHttpAuthConfig
	Route[http.MethodPost][`/manage/saveHttpAuthConfig`] = manage.SaveHttpAuthConfig

	/* sensitive words API*/
	Route[http.MethodGet][`/manage/getSensitiveWordsList`] = manage.GetSensitiveWordsList
	Route[http.MethodPost][`/manage/saveSensitiveWords`] = manage.SaveSensitiveWords
	Route[http.MethodPost][`/manage/switchSensitiveWords`] = manage.SwitchSensitiveWords
	Route[http.MethodPost][`/manage/deleteSensitiveWords`] = manage.DeleteSensitiveWords
	/*receiver API*/
	Route[http.MethodGet][`/manage/getReceiverList`] = manage.GetReceiverList
	Route[http.MethodPost][`/manage/setReceiverRead`] = manage.SetReceiverRead
	/*permission manage API*/
	Route[http.MethodGet][`/manage/getDepartmentList`] = manage.GetDepartmentList
	Route[http.MethodGet][`/manage/getAllDepartment`] = manage.GetAllDepartment
	Route[http.MethodPost][`/manage/saveDepartment`] = manage.SaveDepartment
	Route[http.MethodPost][`/manage/deleteDepartment`] = manage.DeleteDepartment
	Route[http.MethodPost][`/manage/batchUpdateUserDepartment`] = manage.BatchUpdateUserDepartment
	Route[http.MethodGet][`/manage/getPermissionManageList`] = manage.GetPermissionManageList
	Route[http.MethodGet][`/manage/getPartnerManageList`] = manage.GetPartnerManageList
	Route[http.MethodPost][`/manage/batchSavePermissionManage`] = manage.BatchSavePermissionManage
	Route[http.MethodPost][`/manage/savePermissionManage`] = manage.SavePermissionManage
	Route[http.MethodPost][`/manage/deletePermissionManage`] = manage.DeletePermissionMange
	/*prompt_library API*/
	Route[http.MethodGet][`/manage/getPromptLibraryGroup`] = manage.GetPromptLibraryGroup
	Route[http.MethodPost][`/manage/savePromptLibraryGroup`] = manage.SavePromptLibraryGroup
	Route[http.MethodPost][`/manage/deletePromptLibraryGroup`] = manage.DeletePromptLibraryGroup
	Route[http.MethodGet][`/manage/getPromptLibraryItems`] = manage.GetPromptLibraryItems
	Route[http.MethodPost][`/manage/savePromptLibraryItems`] = manage.SavePromptLibraryItems
	Route[http.MethodPost][`/manage/deletePromptLibraryItems`] = manage.DeletePromptLibraryItems
	Route[http.MethodGet][`/manage/createPromptByLlm`] = manage.CreatePromptByLlm
	Route[http.MethodPost][`/manage/movePromptLibraryItems`] = manage.MovePromptLibraryItems
	/*library_group API*/
	Route[http.MethodGet][`/manage/getLibraryGroup`] = manage.GetLibraryGroup
	Route[http.MethodPost][`/manage/saveLibraryGroup`] = manage.SaveLibraryGroup
	Route[http.MethodPost][`/manage/deleteLibraryGroup`] = manage.DeleteLibraryGroup
	Route[http.MethodPost][`/manage/moveLibraryGroup`] = manage.MoveLibraryGroup
	Route[http.MethodGet][`/manage/getLibraryListGroup`] = manage.GetLibraryListGroup
	Route[http.MethodPost][`/manage/saveLibraryListGroup`] = manage.SaveLibraryListGroup
	Route[http.MethodPost][`/manage/deleteLibraryListGroup`] = manage.DeleteLibraryListGroup
	Route[http.MethodPost][`/manage/sortLibararyListGroup`] = manage.SortLibararyListGroup
	Route[http.MethodPost][`/manage/relationLibraryGroup`] = manage.RelationLibraryGroup
	/* goods_lib API */
	Route[http.MethodGet][`/manage/getGoodsGroupList`] = manage.GetGoodsGroupList
	Route[http.MethodPost][`/manage/saveGoodsGroup`] = manage.SaveGoodsGroup
	Route[http.MethodPost][`/manage/deleteGoodsGroup`] = manage.DeleteGoodsGroup
	Route[http.MethodPost][`/manage/sortGoodsGroup`] = manage.SortGoodsGroup
	Route[http.MethodGet][`/manage/getGoodsLibraryList`] = manage.GetGoodsLibraryList
	Route[http.MethodGet][`/manage/getGoodsLibraryInfo`] = manage.GetGoodsLibraryInfo
	Route[http.MethodPost][`/manage/saveGoodsLibrary`] = manage.SaveGoodsLibrary
	Route[http.MethodPost][`/manage/deleteGoodsLibrary`] = manage.DeleteGoodsLibrary
	Route[http.MethodPost][`/manage/updateGoodsLibrarySwitch`] = manage.UpdateGoodsLibrarySwitch
	Route[http.MethodPost][`/manage/uploadGoodsLibraryImage`] = manage.UploadGoodsLibraryImage
	Route[http.MethodPost][`/manage/importGoodsLibrary`] = manage.ImportGoodsLibrary
	Route[http.MethodGet][`/manage/exportGoodsLibrary`] = manage.ExportGoodsLibrary
	Route[http.MethodGet][`/manage/downloadGoodsLibraryImportTemplate`] = manage.DownloadGoodsLibraryImportTemplate
	/*unknown_issue API*/
	Route[http.MethodGet][`/manage/unknownIssueStats`] = manage.UnknownIssueStats
	Route[http.MethodGet][`/manage/getUnknownIssueSummary`] = manage.GetUnknownIssueSummary
	Route[http.MethodGet][`/manage/getUnknownIssueChatContext`] = manage.GetUnknownIssueChatContext
	Route[http.MethodPost][`/manage/unknownIssueSummaryAnswer`] = manage.UnknownIssueSummaryAnswer
	Route[http.MethodPost][`/manage/unknownIssueSummaryImport`] = manage.UnknownIssueSummaryImport
	/* Lib File FAQ API*/
	Route[http.MethodGet][`/manage/getFAQConfig`] = manage.GetFAQConfig
	Route[http.MethodPost][`/manage/addFAQFile`] = manage.AddFAQFile
	Route[http.MethodPost][`/manage/renewFAQFileData`] = manage.RenewFAQFileData
	Route[http.MethodPost][`/manage/deleteFAQFile`] = manage.DeleteFAQFile
	Route[http.MethodGet][`/manage/getFAQFileList`] = manage.GetFAQFileList
	Route[http.MethodGet][`/manage/getFAQFileChunks`] = manage.GetFAQFileChunks
	Route[http.MethodGet][`/manage/getFAQFileInfo`] = manage.GetFAQFileInfo
	Route[http.MethodGet][`/manage/getFAQFileQAList`] = manage.GetFAQFileQAList
	Route[http.MethodPost][`/manage/saveFAQFileQA`] = manage.SaveFAQFileQA
	Route[http.MethodPost][`/manage/deleteFAQFileQA`] = manage.DeleteFAQFileQA
	Route[http.MethodPost][`/manage/importParagraph`] = manage.ImportParagraph
	Route[http.MethodGet][`/manage/exportFAQFileAllQA`] = manage.ExportFAQFileAllQA
	/* stat library tip */
	Route[http.MethodPost][`/manage/statLibraryTotal`] = manage.StatLibraryTotal
	Route[http.MethodPost][`/manage/statLibraryDataSort`] = manage.StatLibraryDataSort
	Route[http.MethodPost][`/manage/statLibrarySort`] = manage.StatLibrarySort
	Route[http.MethodPost][`/manage/statLibraryDataRobotDetail`] = manage.StatLibraryDataRobotDetail
	Route[http.MethodPost][`/manage/statLibraryRobotDetail`] = manage.StatLibraryRobotDetail
	Route[http.MethodGet][`/manage/statLibraryGroupSort`] = manage.StatLibraryGroupSort
	Route[http.MethodPost][`/manage/statUnknowQuestionTotal`] = manage.StatUnknowQuestionTotal
	Route[http.MethodPost][`/manage/statUnknowQuestionRank`] = manage.StatUnknowQuestionRank
	/* MCP Server */
	Route[http.MethodGet][`/manage/getMcpServerList`] = manage.GetMcpServerList
	Route[http.MethodPost][`/manage/saveMcpServer`] = manage.SaveMcpServer
	Route[http.MethodPost][`/manage/updateMcpServerPublishStatus`] = manage.UpdateMcpServerPublishStatus
	Route[http.MethodPost][`/manage/deleteMcpServer`] = manage.DeleteMcpServer
	Route[http.MethodPost][`/manage/saveMcpTool`] = manage.SaveMcpTool
	Route[http.MethodPost][`/manage/editMcpTool`] = manage.EditMcpTool
	Route[http.MethodPost][`/manage/deleteMcpTool`] = manage.DeleteMcpTool
	/* stat library tip */
	Route[http.MethodPost][`/manage/statLibraryTotal`] = manage.StatLibraryTotal
	Route[http.MethodPost][`/manage/statLibraryDataSort`] = manage.StatLibraryDataSort
	Route[http.MethodPost][`/manage/statLibrarySort`] = manage.StatLibrarySort
	Route[http.MethodPost][`/manage/statLibraryDataRobotDetail`] = manage.StatLibraryDataRobotDetail
	Route[http.MethodPost][`/manage/statLibraryRobotDetail`] = manage.StatLibraryRobotDetail
	Route[http.MethodPost][`/manage/statLibraryGroupSort`] = manage.StatLibraryGroupSort

	//register ability route
	RegAbilityRoute()
	/* MCP Provider */
	Route[http.MethodGet][`/manage/getMcpProviderList`] = manage.GetMcpProviderList
	Route[http.MethodGet][`/manage/getMcpProviderDetail`] = manage.GetMcpProviderDetail
	Route[http.MethodPost][`/manage/saveMcpProvider`] = manage.SaveMcpProvider
	Route[http.MethodPost][`/manage/authMcpProvider`] = manage.AuthMcpProvider
	Route[http.MethodPost][`/manage/deleteMcpProvider`] = manage.DeleteMcpProvider

	/* trigger */
	RegTriggerRoute()

	/* ChatClaw */
	RegChatClawRoute()

	/** mcp square */
	Route[http.MethodGet][`/manage/getMcpSquareTypeList`] = manage.GetMcpSquareTypeList
	Route[http.MethodGet][`/manage/getMcpSquareList`] = manage.GetMcpSquareList

	/*http tools API*/
	Route[http.MethodPost][`/manage/httpTool/saveHttpTool`] = manage.SaveHttpTool
	Route[http.MethodPost][`/manage/httpTool/deleteHttpTool`] = manage.DeleteHttpTool
	Route[http.MethodGet][`/manage/httpTool/getHttpTool`] = manage.GetHttpTool
	Route[http.MethodGet][`/manage/httpTool/getHttpToolList`] = manage.GetHttpToolList
	Route[http.MethodPost][`/manage/httpTool/saveHttpToolNode`] = manage.SaveHttpToolNode
	Route[http.MethodPost][`/manage/httpTool/deleteHttpToolNode`] = manage.DeleteHttpToolNode
	Route[http.MethodGet][`/manage/httpTool/getHttpToolNode`] = manage.GetHttpToolNode
	Route[http.MethodGet][`/manage/httpTool/getHttpToolNodeList`] = manage.GetHttpToolNodeList

	/* Template */
	Route[http.MethodGet][`/manage/getRobotTemplateCategoryList`] = manage.GetRobotTemplateCategoryList
	Route[http.MethodGet][`/manage/getRobotTemplateList`] = manage.GetRobotTemplateList
	Route[http.MethodPost][`/manage/useRobotTemplate`] = manage.UseRobotTemplate
	Route[http.MethodGet][`/manage/commonGetRobotTemplateDetail`] = manage.CommonGetRobotTemplateDetail

	/* Chat Variable */
	Route[http.MethodPost][`/manage/getChatVariables`] = manage.GetChatVariables
	Route[http.MethodPost][`/manage/createChatVariable`] = manage.CreateChatVariable
	Route[http.MethodPost][`/manage/deleteChatVariable`] = manage.DeleteChatVariable

	/*workbench API*/
	Route[http.MethodGet][`/manage/workbench/robotHistoryVisit`] = manage.GetRobotHistoryVisit
	Route[http.MethodGet][`/manage/workbench/getConfig`] = manage.GetWorkbenchConfig
	Route[http.MethodPost][`/manage/workbench/saveConfig`] = manage.SaveWorkbenchConfig
	Route[http.MethodPost][`/manage/workbench/topRobot`] = manage.TopRobot
	Route[http.MethodGet][`/manage/workbench/teamRobotList`] = manage.WorkbenchTeamRobotList
	Route[http.MethodPost][`/manage/workbench/recordRobotVisit`] = manage.RecordRobotVisit
}

func noAuthFuns(route map[string]lib_web.Action, path string, handlerFunc lib_web.Action) map[string]lib_web.Action {
	lib_web.NoAuthRouteMap[path] = true
	route[path] = handlerFunc
	return route
}

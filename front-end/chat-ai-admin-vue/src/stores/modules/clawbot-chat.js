import { safeParseJson, ensureProcessStepState, normalizeSseEvent, applyNormalizedChatEvent, normalizeHistoricalProcessSteps } from '@/utils/agent-process'
import { reactive, ref, computed } from 'vue'
import { defineStore } from 'pinia'
import {
  sendAiMessage,
  chatWelcome,
  getDialogueList,
  getChatMessage,
  getSessionRecordList,
  getSessionChannelList,
  editVariables,
} from '@/api/chat'
import { editPrompt } from '@/api/robot/index'
import { useClawbotStore } from './clawbot'
import { useUserStore } from './user'
import { getUuid, getOpenid, devLog, extractVoiceInfo, removeVoiceFormat } from '@/utils/index'
import { cacheChatVariables, chatVariableCacheKey, restoreChatVariables } from '@/utils/chat-variable-cache'
import { useEventBus } from '@/hooks/event/useEventBus'
import { DEFAULT_USER_AVATAR } from '@/constants/index'

const defaultWelcomes = () => ({ content: '', question: [] })

const normalizeWelcomes = (welcomes) => {
  if (!welcomes) return defaultWelcomes()

  if (typeof welcomes === 'string') {
    try {
      return JSON.parse(welcomes) || defaultWelcomes()
    } catch {
      return defaultWelcomes()
    }
  }

  return {
    ...defaultWelcomes(),
    ...welcomes,
    question: Array.isArray(welcomes.question) ? welcomes.question : []
  }
}

const PROCESS_EVENT_KEYS = ['FileOperation', 'ExecuteCommand']

/**
 * Clawbot 聊天 Store（页面级）
 *
 * 职责：管理当前对话的消息列表、SSE 连接、对话记录等
 * 生命周期：进入 chat 页时初始化，离开时通过 $reset() 清理
 * 依赖：需要从 useClawbotStore 获取 currentAssistant 的 robot_key
 */
export const useClawbotChatStore = defineStore('clawbotChat', () => {
  const emitter = useEventBus()
  const clawbotStore = useClawbotStore()
  const userStore = useUserStore()
  const messageList = ref([])
  const lastPushedUserMessageUid = ref('')

  let mySSE = null
  let sseRequestSeq = 0
  let chatCreateSeq = 0

  const abortCurrentSSE = () => {
    sseRequestSeq += 1
    if (mySSE) {
      mySSE.abort()
      mySSE = null
    }
  }

  // 对话id
  const dialogue_id = ref(0)
  const rel_user_id = ref()

  const openid = ref('')
  // 用户信息
  const user = reactive({
    admin_user_id: '',
    avatar: '',
    id: '',
    name: '',
    nickname: '',
    openid: ''
  })
  // 机器人信息：从 clawbotStore.robotInfo 派生，附加 chat 专属的 openid
  const robot = computed(() => {
    const info = clawbotStore.robotInfo || {}
    return {
      ...info,
      openid: openid.value,
      enable_common_question: info.enable_common_question == 'true' || info.enable_common_question === true,
      common_question_list: info.common_question_list || [],
      question_multiple_switch: Number(info.question_multiple_switch) || 0,
      welcomes: normalizeWelcomes(info.welcomes),
    }
  })

  const getDefaultChatVariables = () => ({
    need_fill_variable: false,
    fill_variables: [],
    wait_variables: [],
    session_id: 0,
    dialogue_id: 0,
  })
  const chat_variables = ref(getDefaultChatVariables())
  const variableCacheKey = (robotKey = robot.value.robot_key) => chatVariableCacheKey(userStore.user_id, robotKey)
  const setVariableDefinitions = (fields) => {
    chat_variables.value = restoreChatVariables({ ...chat_variables.value, wait_variables: fields }, variableCacheKey())
  }

  // 创建对话
  const isNewChat = ref(false)
  const sendLock = ref(false)

  // 获取对话记录
  const myChatListSize = 25
  const myChatList = ref([])
  const myChatListLoading = ref(false)
  const myChatListLoadCompleted = ref(false)
  const chatListRobotKey = ref('')

  const resetMyChatList = (robotKey = '') => {
    chatListRobotKey.value = robotKey
    myChatList.value = []
    myChatListLoading.value = false
    myChatListLoadCompleted.value = false
  }

  const createChat = async (data) => {
    abortCurrentSSE()
    const requestCreateSeq = ++chatCreateSeq

    const nextRobotKey = data.robot_key || ''
    if (chatListRobotKey.value !== nextRobotKey) {
      resetMyChatList(nextRobotKey)
    } else if (!chatListRobotKey.value) {
      chatListRobotKey.value = nextRobotKey
    }

    messageList.value = []
    lastPushedUserMessageUid.value = ''
    chatMessageLoadCompleted.value = false
    sendLock.value = false
    chat_variables.value = getDefaultChatVariables()

    if (!data.dialogue_id) {
      isNewChat.value = true
      dialogue_id.value = 0
    } else {
      isNewChat.value = false
      dialogue_id.value = data.dialogue_id
    }

    openid.value = data.openid || getOpenid(data.robot_key)

    user.openid = openid.value
    user.avatar = data.avatar || DEFAULT_USER_AVATAR
    user.name = data.name || ''
    user.nickname = data.nickname || ''

    const preview = data.preview || { is_draft: 1 }
    const robotSnapshot = clawbotStore.robotInfo
    const res = await chatWelcome({
      robot_key: data.robot_key,
      openid: openid.value,
      nickname: user.nickname,
      name: user.name,
      is_background: data.is_background || undefined,
      ...preview,
      dialogue_id: dialogue_id.value,
      ...(isNewChat.value ? { use_new_dialogue: 1 } : {})
    })

    if (requestCreateSeq !== chatCreateSeq) {
      return null
    }

    const resData = res?.data || {}
    const userInfo = resData.customer || {}
    const robotData = resData.robot || {}
    const nextRobotData = { ...robotData }
    user.admin_user_id = userInfo.admin_user_id
    user.avatar = userInfo.avatar
    user.id = userInfo.id
    user.name = userInfo.name
    user.nickname = userInfo.nickname
    const normalizedWelcomes = normalizeWelcomes(nextRobotData.welcomes)
    // /chat/welcome 可能返回空 welcomes，保留 manage/getRobotInfo 已拉取到的欢迎语配置
    if (!normalizedWelcomes.content && !normalizedWelcomes.question.length) {
      delete nextRobotData.welcomes
    }
    // 仅合并到请求时的配置快照，避免旧欢迎响应覆盖保存或刷新后的草稿。
    if (!Object.keys(preview).some(key => key.startsWith('preview_')) && clawbotStore.robotInfo === robotSnapshot && robotSnapshot?.robot_key === data.robot_key) {
      clawbotStore.updateRobotInfo(nextRobotData)
    }

    setTimeout(() => {
      if (requestCreateSeq !== chatCreateSeq) {
        return
      }
      const chatVariable = resData.chat_variable || {}
      chat_variables.value = restoreChatVariables({
        ...getDefaultChatVariables(),
        ...chatVariable,
        session_id: Number(chatVariable.session_id || resData.session_id || 0),
        dialogue_id: Number(chatVariable.dialogue_id || resData.dialog_id || dialogue_id.value || 0),
        fill_variables: chatVariable.fill_variables || [],
        wait_variables: chatVariable.wait_variables || [],
      }, variableCacheKey(nextRobotKey))
    })

    // clawbot 对话页需要保持空态 Hero，不在初始化时注入欢迎语消息
    return res
  }

  // 推送用户的消息到列表
  const pushUserMessage = (msg) => {
    msg.uid = getUuid(32)
    msg.loading = false
    msg.avatar = user.avatar
    msg.openid = user.openid
    msg.msg_type = msg.msg_type || 1
    msg.is_customer = 1
    messageList.value.push(msg)
    lastPushedUserMessageUid.value = msg.uid
  }

  const pushAiMessage = (msg) => {
    messageList.value.push(msg)
    emitter.emit('updateAiMessage', msg)
  }

  // 更新AI的消息到列表
  const updateAiMessage = (type, content, uid) => {
    let msgIndex = messageList.value.findIndex((item) => item.uid == uid)
    if (msgIndex === -1) {
      return
    }

    const currentMessage = messageList.value[msgIndex]
    ensureProcessStepState(currentMessage)

    const normalizedEvents = normalizeSseEvent(type, content)
    if (normalizedEvents.length > 0) {
      normalizedEvents.forEach((event) => applyNormalizedChatEvent(currentMessage, event))
      emitter.emit('updateAiMessage', currentMessage)
      return
    }

    if (type == 'reply_content_list') {
      if (content !== undefined && typeof content === 'string') {
        currentMessage.reply_content_list = safeParseJson(content, [])
      }
    }

    if (type == 'start_quote_file') {
      currentMessage.quote_loading = true
    }

    if (type == 'quote_file') {
      currentMessage.quote_file = content?.length > 0 ? content : []
      currentMessage.show_quote_file = true
      currentMessage.quote_loading = false
    }

    if (type == 'debug') {
      currentMessage.debug = content?.length > 0 ? content : []
    }

    if (type == 'error') {
      currentMessage.error = content?.length > 0 ? content : []
      applyNormalizedChatEvent(currentMessage, { type: 'process_finalize', reason: 'error' })
    }
    if (type == 'recall_time') {
      currentMessage.recall_time = content || 0
    }
    if (type == 'request_time') {
      currentMessage.request_time = content || 0
    }

    emitter.emit('updateAiMessage', messageList.value[msgIndex])
  }

  // 关闭AI的消息加载状态
  const closeAiMessageLoading = () => {
    let msgIndex = -1
    for (let i = messageList.value.length - 1; i >= 0; i -= 1) {
      if (messageList.value[i]?.loading) {
        msgIndex = i
        break
      }
    }
    if (msgIndex === -1) {
      return
    }
    messageList.value[msgIndex].loading = false
  }

  // 查找当前正在生成中的 AI 消息索引
  const getRunningAiMessageIndex = () => {
    for (let i = messageList.value.length - 1; i >= 0; i--) {
      const item = messageList.value[i]
      const hasRunningProcess = Array.isArray(item.process_steps) && item.process_steps.some((step) => {
        return step?.status === 'running'
      })
      if (
        item.is_customer != 1 &&
        !item.is_stopped &&
        (item.loading || item.startLoading || item.quote_loading || hasRunningProcess)
      ) {
        return i
      }
    }
    return -1
  }

  // 手动终止当前会话
  const stopMessage = () => {
    const msgIndex = getRunningAiMessageIndex()
    if (msgIndex > -1) {
      const msg = messageList.value[msgIndex]
      msg.is_stopped = true
      msg.loading = false
      msg.startLoading = false
      msg.quote_loading = false
      updateAiMessage('finalize_process_steps', { reason: 'stop' }, msg.uid)
    }

    abortCurrentSSE()
    sendLock.value = false
    closeAiMessageLoading()
  }

  // 发送消息
  const sendMessage = (data) => {
    if (sendLock.value || chat_variables.value.need_fill_variable) {
      return
    }

    let aiMsg = {
      startLoading: true,
      loading: true,
      id: '',
      content: '',
      reasoning_content: '',
      uid: getUuid(32),
      robot_avatar: robot.value.robot_avatar,
      msg_type: 1,
      quote_file: [],
      debug: [],
      error: '',
      recall_time: '',
      request_time: '',
      process_expanded: true,
      process_steps: [],
      current_round_index: 0,
      active_thinking_step_id: '',
      quote_loading: false,
      show_quote_file: true,
      is_stopped: false,
      voice_content: [],
    }
    let params = {
      robot_key: robot.value.robot_key,
      openid: robot.value.openid,
      question: data.message,
      dialogue_id: dialogue_id.value,
      global: data.global,
      ...(data.preview || { is_draft: 1 })
    }

    if (chat_variables.value.variablesPending) {
      params.chat_prompt_variables = JSON.stringify(chat_variables.value.fill_variables)
    }

    if (import.meta.env.DEV) {
      params.debug = 0
    }

    sendLock.value = true
    const requestSeq = ++sseRequestSeq
    mySSE = sendAiMessage(params)

    mySSE.onMessage = (res) => {
      if (requestSeq !== sseRequestSeq) {
        return
      }
      if (res.event !== 'sending') {
        devLog(res)
      }
      if (res.event == 'dialogue_id') {
        dialogue_id.value = res.data
      }
      if (res.event == 'c_message') {
        let data = safeParseJson(res.data, {})
        pushUserMessage(data)
      }
      if (res.event == 'robot') {
        pushAiMessage(aiMsg)
        if (isNewChat.value) {
          insertNewSession()
          isNewChat.value = false
        }
      }
      if (res.event == 'reply_content_list') {
        updateAiMessage('reply_content_list', res.data, aiMsg.uid)
      }
      if (res.event == 'reasoning_content') {
        updateAiMessage('reasoning_content', res.data, aiMsg.uid)
      }
      if (res.event == 'llm_rounds') {
        updateAiMessage('llm_rounds', res.data, aiMsg.uid)
      }
      if (res.event == 'stream_message') {
        updateAiMessage('stream_message', res.data, aiMsg.uid)
      }
      if (res.event == 'sending') {
        updateAiMessage('sending', res.data, aiMsg.uid)
      }
      if (res.event == 'tool_call_full') {
        const data = safeParseJson(res.data, {})
        updateAiMessage('tool_call_full', data, aiMsg.uid)
      }
      if (res.event == 'tool_result') {
        updateAiMessage('tool_result', res.data, aiMsg.uid)
      }
      if (PROCESS_EVENT_KEYS.includes(res.event)) {
        updateAiMessage('process_event', {
          eventName: res.event,
          rawData: typeof res.data === 'string' ? res.data : JSON.stringify(res.data || {})
        }, aiMsg.uid)
      }
      if (res.event == 'ai_message') {
        let data = safeParseJson(res.data, {})
        updateAiMessage('ai_message', data, aiMsg.uid)
      }
      if (res.event == 'finish') {
        updateAiMessage('finalize_process_steps', { reason: 'finish' }, aiMsg.uid)
      }
      if (res.event == 'start_quote_file') {
        updateAiMessage('start_quote_file', res.data, aiMsg.uid)
      }
      if (res.event == 'quote_file') {
        let data = safeParseJson(res.data, [])
        updateAiMessage('quote_file', data, aiMsg.uid)
      }
      if (res.event == 'debug') {
        let data = safeParseJson(res.data, [])
        updateAiMessage('debug', data, aiMsg.uid)
      }
      if (res.event == 'error') {
        let data = res.data
        updateAiMessage('error', data, aiMsg.uid)
      }
      if (res.event == 'recall_time') {
        let data = res.data
        updateAiMessage('recall_time', data, aiMsg.uid)
      }
      if (res.event == 'request_time') {
        let data = res.data
        updateAiMessage('request_time', data, aiMsg.uid)
      }
      if (res.event == 'chat_prompt_variables') {
        let data = res.data
        if (data) {
          data = safeParseJson(data, {})
          chat_variables.value.need_fill_variable = data.need_fill_variable
          chat_variables.value.fill_variables = data.fill_variables || []
          chat_variables.value.session_id = data.session_id
          chat_variables.value.dialogue_id = data.dialogue_id || dialogue_id.value
          chat_variables.value.variablesPending = false
        }
      }
    }

    mySSE.onClose = () => {
      if (requestSeq !== sseRequestSeq) {
        return
      }
      updateAiMessage('finalize_process_steps', { reason: 'close' }, aiMsg.uid)
      closeAiMessageLoading()
      sendLock.value = false
      mySSE = null
    }
  }

  const handleEditVariables = async ({ chat_prompt_variables: values }) => {
    if (sendLock.value) return null
    const request = chatCreateSeq
    const requestRobotKey = robot.value.robot_key
    const requestDialogueId = dialogue_id.value
    const requestSessionId = chat_variables.value.session_id
    const fields = chat_variables.value.wait_variables
    const key = variableCacheKey(requestRobotKey)
    const hasSession = Number(requestDialogueId) > 0 && Number(requestSessionId) > 0
    if (hasSession) {
      await editVariables({
        robot_key: requestRobotKey,
        openid: robot.value.openid,
        dialogue_id: requestDialogueId,
        chat_prompt_variables: JSON.stringify(values),
        session_id: requestSessionId,
        is_draft: 1
      })
    }
    if (request !== chatCreateSeq || robot.value.robot_key !== requestRobotKey ||
      chat_variables.value.session_id !== requestSessionId || chat_variables.value.wait_variables !== fields) return null
    cacheChatVariables(key, fields, values)
    chat_variables.value = {
      ...chat_variables.value, fill_variables: values, need_fill_variable: false, variablesPending: !hasSession
    }
    return true
  }

  const getMyChatList = async () => {
    if (myChatListLoadCompleted.value || myChatListLoading.value) {
      return false
    }

    const requestRobotKey = robot.value.robot_key || ''
    if (!requestRobotKey) {
      return false
    }

    let min_id = 0
    if (myChatList.value.length > 0) {
      min_id = myChatList.value[myChatList.value.length - 1].id
    }

    myChatListLoading.value = true

    try {
      const res = await getDialogueList({
        min_id: min_id,
        size: myChatListSize,
        robot_key: requestRobotKey
      })

      if ((robot.value.robot_key || '') !== requestRobotKey || chatListRobotKey.value !== requestRobotKey) {
        return false
      }

      const list = res.data || []
      if (list.length === 0) {
        myChatListLoadCompleted.value = true
        return false
      }

      myChatList.value = [...myChatList.value, ...list]
      return res
    } finally {
      if ((robot.value.robot_key || '') === requestRobotKey && chatListRobotKey.value === requestRobotKey) {
        myChatListLoading.value = false
      }
    }
  }

  // 插入最新一条对话记录
  const insertNewSession = () => {
    const requestRobotKey = robot.value.robot_key || ''
    if (!requestRobotKey) {
      return
    }

    getDialogueList({
      min_id: 0,
      size: 1,
      robot_key: requestRobotKey
    }).then((res) => {
      if ((robot.value.robot_key || '') !== requestRobotKey || chatListRobotKey.value !== requestRobotKey) {
        return
      }
      const list = res.data || []
      if (list[0]) {
        myChatList.value.unshift(list[0])
      }
    })
  }

  // 打开对话
  const openChat = async (data) => {
    abortCurrentSSE()
    let res = await createChat(data)
    return res
  }

  // 获取聊天记录
  const chatMessagePageSize = 20
  const chatMessageLoadCompleted = ref(false)

  const onGetChatMessage = async () => {
    if (chatMessageLoadCompleted.value) {
      return
    }

    let min_id = 0
    const currentMessages = messageList.value.filter((item) => !item.isWelcome)

    if (currentMessages.length > 0) {
      min_id = currentMessages[0].id
    }

    const request_dialogue_id = dialogue_id.value
    const request_robot_key = robot.value.robot_key || ''
    let params = {
      robot_key: request_robot_key,
      openid: user.openid,
      min_id: min_id,
      size: chatMessagePageSize,
      dialogue_id: request_dialogue_id,
      rel_user_id: rel_user_id.value
    }

    const res = await getChatMessage(params)
    if (dialogue_id.value !== request_dialogue_id || (robot.value.robot_key || '') !== request_robot_key) {
      return null
    }
    const historyList = res?.data?.list || []
    const _customer = res?.data?.customer || {}
    const newRobot = res?.data?.robot || {}
    if (historyList.length === 0) {
      chatMessageLoadCompleted.value = true
      return
    }
    historyList.sort((a, b) => a.id - b.id)
    historyList.forEach((item) => {
      item.loading = false
      item.uid = getUuid(32)
      item.name = item.name || item.nickname
      if (item.is_customer == 1) {
        item.name = item.name || user.name || _customer.name
        item.avatar = item.avatar || user.avatar || _customer.avatar
      } else {
        item.name = item.name || robot.value.robot_name || newRobot.robot_name
        item.robot_avatar = item.avatar || robot.value.robot_avatar || newRobot.robot_avatar
        item.avatar = item.robot_avatar
      }
      if (item.menu_json) {
        item.menu_json = safeParseJson(item.menu_json, {})
      }
      item.process_steps = normalizeHistoricalProcessSteps(item)
      item.process_expanded = false
      item.current_round_index = Number(item.current_round_index || 0)
      item.active_thinking_step_id = item.active_thinking_step_id || ''
      if (item.quote_file) {
        item.quote_file = safeParseJson(item.quote_file, [])
      }
      if (item.reply_content_list && typeof item.reply_content_list === 'string') {
        item.reply_content_list = safeParseJson(item.reply_content_list, [])
      }
      item.voice_content = extractVoiceInfo(item.content)
      item.content = removeVoiceFormat(item.content)
    })

    messageList.value = [...historyList, ...messageList.value]
    return res
  }

  const getRecordList = async (params) => {
    const res = await getSessionRecordList(params)
    if (!res) {
      throw new Error('Failed to get session record list')
    }
    return res
  }

  const getChannelList = async (params) => {
    const res = await getSessionChannelList(params)
    if (!res) {
      throw new Error('Failed to get session channel list')
    }
    return res
  }

  // 提示词
  const changeRobotPrompt = (text) => {
    const data = { prompt: text }
    if (robot.value.id) {
      data.id = robot.value.id
    }
    clawbotStore.updateRobotInfo(data)
  }

  const saveRobotPrompt = () => {
    return editPrompt({
      id: robot.value.id,
      prompt: robot.value.prompt
    }).then(() => {
      // 保存后刷新权威源确保一致
      clawbotStore.fetchRobotInfo()
    })
  }

  function $reset() {
    abortCurrentSSE()
    chatCreateSeq += 1
    dialogue_id.value = 0
    messageList.value = []
    lastPushedUserMessageUid.value = ''
    openid.value = ''
    user.admin_user_id = ''
    user.avatar = ''
    user.id = ''
    user.name = ''
    user.nickname = ''
    user.openid = ''
    // robot 配置由 clawbotStore 管理，此处不清除
    isNewChat.value = false
    chatMessageLoadCompleted.value = false
    sendLock.value = false
    resetMyChatList()
    chat_variables.value = getDefaultChatVariables()
  }

  return {
    $reset,
    user,
    robot,
    dialogue_id,
    openid,
    sendLock,
    messageList,
    lastPushedUserMessageUid,
    createChat,
    sendMessage,
    stopMessage,
    getMyChatList,
    myChatList,
    openChat,
    onGetChatMessage,
    changeRobotPrompt,
    saveRobotPrompt,
    getRecordList,
    getChannelList,
    chat_variables,
    setVariableDefinitions,
    handleEditVariables
  }
})

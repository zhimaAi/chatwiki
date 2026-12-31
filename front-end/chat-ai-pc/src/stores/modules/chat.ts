import { reactive, ref } from 'vue'
import { defineStore } from 'pinia'
import { sendAiMessage, chatWelcome, getDialogueList, getChatMessage, getFastCommandList, addFeedback, delFeedback, deleteDialogue, editDialogue, editVariables } from '@/api/chat'
import { editPrompt } from '@/api/robot/index'
import { getUuid, getOpenid, extractVoiceInfo, removeVoiceFormat } from '@/utils/index'
import { useEventBus } from '@/hooks/event/useEventBus'
import { useIM } from '@/hooks/event/useIM'
import { postDot, postNewMessage } from '@/event/postMessage'
import { DEFAULT_SDK_FLOAT_AVATAR, DEFAULT_SDK_FLOAT_AVATAR2 } from '@/constants/index'
import { resolveSdkAvatarUrl } from '@/utils/sdk-avatar-url'
import { getCurrentConfig } from '@/utils/getLangConfig'
import type { ChatInitParams } from '@/types/chat'

const PROCESS_EVENT_KEYS = ['FileOperation', 'ExecuteCommand']

const getTipsBeforeAnswerSettings = (currentConfig: any, fallbackConfig: any) => {
  const localizedContent = currentConfig?.tips_before_answer_content
  const content = typeof localizedContent === 'string' && localizedContent.trim()
    ? localizedContent
    : fallbackConfig?.tips_before_answer_content || ''
  const switchValue = currentConfig?.tips_before_answer_switch ?? fallbackConfig?.tips_before_answer_switch

  return {
    content,
    enabled: switchValue === true || switchValue === 'true',
  }
}

export interface Message {
  robot_name: any
  dialogue_id: number
  openid: string
  received_message_type?: string
  media_id_to_oss_url?: string
  msg_type: number | string
  is_customer: number
  loading: boolean
  isWelcome: boolean
  menu_json: any
  quote_file: any
  reply_content_list?: any
  id: number
  message_id: string
  uid: string
  avatar: string
  name: string
  nickname: string
  content: string
  debug: 0 | 1
  feedback_type?: string
  reasoning_content: string
  process_steps?: ProcessStep[]
  process_expanded?: boolean
  current_round_index?: number
  active_thinking_step_id?: string
  quote_loading: boolean
  show_quote_file: boolean
  voice_content: any
  startLoading: boolean
  is_stopped?: boolean
  is_socket_message?: boolean
  event?: string
  prevent_auto_scroll?: boolean
}

export interface ProcessStep {
  id: string
  type: 'thinking' | 'skill' | 'tool' | 'operation'
  title: string
  status: 'running' | 'done' | ''
  expanded: boolean
  hidden: boolean
  roundIndex: number
  contentText: string
  resultText: string
  eventName: string
  paramsText?: string
  tool_call_id?: string
}

type ProcessFinalizeReason = 'finish' | 'stop' | 'close'

const HIDDEN_PROCESS_TOOL_NAMES = new Set(['grep', 'read_file', 'bash', 'glob', 'execute', 'ls'])

const isHiddenProcessToolName = (name: unknown) => {
  return HIDDEN_PROCESS_TOOL_NAMES.has(String(name || '').trim().toLowerCase())
}

type NormalizedChatEvent =
  | { type: 'thinking_delta'; content: string; source: 'reasoning_content' | 'stream_message' }
  | { type: 'answer_delta'; content: string; source: 'sending' | 'stream_message'; preventAutoScroll: boolean }
  | { type: 'round_begin' }
  | { type: 'round_finish' }
  | {
      type: 'tool_start'
      stepType: 'tool' | 'skill'
      title: string
      paramsText: string
      toolCallId: string
      hidden: boolean
    }
  | { type: 'tool_finish'; toolCallId: string; toolName: string; result: string }
  | { type: 'operation'; eventName: string; rawData: string }
  | { type: 'process_finalize'; reason: ProcessFinalizeReason }
  | { type: 'final_snapshot'; message: any }

export interface Welcome {
  content: string
  question: any[]
}

export interface Robot {
  robot_key: string
  openid: string
  library_ids: string | string[]
  prompt: string
  robot_avatar: string
  robot_intro: string
  robot_name: string
  yunpc_fast_command_switch: string
  id: number | null
  welcomes: Welcome
  comand_list: any | string[]
  app_id: number,
  is_sending: boolean,
  feedback_switch: boolean,
  feedback_tags: string[]
  question_multiple_switch: number,
  chat_type: any
  answer_source_switch: boolean
  application_type: string
  tips_before_answer_content: string
  tips_before_answer_switch: boolean
  multi_lang_configs: string
}

export interface PageStyle {
  headBackgroundColor: string
}
export interface FloatBtn {
  displayType: number
  buttonText: string
  buttonIcon: string
  bottomMargin: number
  rightMargin: number
  showUnreadCount: number
  showNewMessageTip: number
}

export interface ExternalConfigPc {
  headTitle: string
  headSubTitle: string
  headImage: string
  lang: string
  pageStyle: PageStyle
  floatBtn: FloatBtn
  open_type: number
  window_width: number
  window_height: number
  iframe_width: number
  iframe_height: number
  iframe_right: number
  iframe_bottom: number
  iframe_resize_enabled: boolean
  iframe_drag_enabled: boolean
  new_session_btn_show: number
  avatarShow: number
}

const iframeConfigDefault = {
  iframe_width: 418,
  iframe_height: 680,
  iframe_right: 50,
  iframe_bottom: 50,
  iframe_resize_enabled: false,
  iframe_drag_enabled: false,
}

const SDK_STATIC_HOST = window.location.origin

export const useChatStore = defineStore('chat', () => {
  const emitter = useEventBus()

  const isOpen = ref(false)

  const openChatWindow = () => {
    isOpen.value = true
    unreadNumber.value = 0;
    newMessageList.value = []
    postDot(unreadNumber.value)
    postNewMessage(newMessageList.value)
  }

  const closeChatWindow = () => {
    isOpen.value = false
  }

  const unreadNumber = ref(0)

  const im = useIM()

  const newMessageList = ref<Message[]>([])
  const messageList = ref<Message[]>([])
  let mySSE: any = null

  // 对话id
  const dialogue_id = ref(0)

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

  // 机器人的信息
  const robot = reactive<Robot>({
    id: null,
    library_ids: '',
    prompt: '',
    robot_avatar: '',
    robot_intro: '',
    robot_key: '',
    robot_name: '',
    yunpc_fast_command_switch: '',
    openid: '',
    welcomes: { content: '', question: [] },
    comand_list: [],
    app_id: -2, // webapp:-1,嵌入网站:-2
    is_sending: false, // 是否在发送中
    feedback_switch: false,
    feedback_tags: [],
    question_multiple_switch: 0,
    chat_type: '',
    answer_source_switch: false,
    application_type: '0',
    tips_before_answer_content: '思考中、请稍侯...',
    tips_before_answer_switch: true,
    multi_lang_configs: '',
  })
  // 样式配置
  const externalConfigPC = reactive<ExternalConfigPc>({
    headTitle: '',
    headSubTitle: 'Based on LLM, free and open-source.',
    headImage: '',
    lang: 'zh-CN',
    pageStyle: {
      headBackgroundColor: 'linear-gradient,to right,#2435E7,#01A0FB',
    },
    floatBtn: {
      displayType: 1,
      buttonText: '快来聊聊吧~',
      buttonIcon: DEFAULT_SDK_FLOAT_AVATAR,
      bottomMargin: 32,
      rightMargin: 32,
      showUnreadCount: 1,
      showNewMessageTip: 1
    },
    open_type: 1,
    window_width: 1200,
    window_height: 650,
    ...iframeConfigDefault,
    new_session_btn_show: 2,
    avatarShow: 1,
  })

  const getDefaultAvatarShow = (applicationType: any) => {
    return Number(applicationType) === 2 ? 2 : 1
  }

  const ensureAvatarShow = (config: ExternalConfigPc, applicationType: any, sourceConfig?: Partial<ExternalConfigPc>) => {
    const sourceAvatarShow = Number(sourceConfig?.avatarShow)
    if (sourceAvatarShow === 1 || sourceAvatarShow === 2) {
      config.avatarShow = sourceAvatarShow
    } else {
      config.avatarShow = getDefaultAvatarShow(applicationType)
    }
  }

  const getDefaultChatVariables = () => ({
    need_fill_variable: false,
    fill_variables: [],
    wait_variables: [],
    session_id: 0,
    dialogue_id: 0,
  })
  const chat_variables = ref<any>(getDefaultChatVariables())

  // 创建对话
  const isNewChat = ref(false)

  const setH5Config = async (data: ChatInitParams) => {

    openid.value = data.openid || getOpenid()

    robot.robot_key = data.robot_key
    robot.openid = openid.value

    user.openid = openid.value
    user.avatar = data.avatar || ''
    user.name = data.name || ''
    user.nickname = data.nickname || ''

    const res = await chatWelcome({
      robot_key: robot.robot_key,
      openid: openid.value,
      nickname: user.nickname,
      name: user.name,
      avatar: user.avatar,
      dialogue_id: 0,
    })

    try {
      const robotInfo = res.data.robot
      // 设置网页标题
      if (robotInfo.external_config_pc) {
        const pcConfig = JSON.parse(robotInfo.external_config_pc)
        Object.assign(externalConfigPC, iframeConfigDefault, pcConfig)
        ensureAvatarShow(externalConfigPC, robotInfo.application_type, pcConfig)

        if(externalConfigPC.floatBtn.displayType == 1) {
          externalConfigPC.floatBtn.buttonIcon = DEFAULT_SDK_FLOAT_AVATAR
        }else if(externalConfigPC.floatBtn.displayType == 2) {
          externalConfigPC.floatBtn.buttonIcon = DEFAULT_SDK_FLOAT_AVATAR2
        }else if(externalConfigPC.floatBtn.displayType == 3) {
          externalConfigPC.floatBtn.buttonIcon = resolveSdkAvatarUrl(externalConfigPC.floatBtn.buttonIcon, SDK_STATIC_HOST, DEFAULT_SDK_FLOAT_AVATAR)
        }
      }else{
        Object.assign(externalConfigPC, iframeConfigDefault)
        externalConfigPC.headTitle = robotInfo.robot_name
        externalConfigPC.headImage = robotInfo.robot_avatar
        ensureAvatarShow(externalConfigPC, robotInfo.application_type)
      }
      return res
    } catch (e) {
      Promise.reject(e)
    }
  }
  const createChat = async (data: ChatInitParams) => {
    if (mySSE) {
      mySSE.abort()
      mySSE = null
    }
    newMessageList.value = []
    messageList.value = []
    // 重置聊天记录是否加载完成的状态
    chatMessageLoadCompleted.value = false
    chatMessageLoading.value = false
    sendLock.value = false
    chat_variables.value = getDefaultChatVariables()

    if (!data.dialogue_id) {
      isNewChat.value = true
      dialogue_id.value = 0
    } else {
      isNewChat.value = false
      dialogue_id.value = data.dialogue_id
    }

    openid.value = data.openid || getOpenid()

    robot.robot_key = data.robot_key
    robot.openid = openid.value

    user.openid = openid.value
    user.avatar = data.avatar || ''
    user.name = data.name || ''
    user.nickname = data.nickname || ''

    const res = await chatWelcome({
      robot_key: robot.robot_key,
      openid: openid.value,
      nickname: user.nickname,
      name: user.name,
      avatar: user.avatar,
      dialogue_id: dialogue_id.value,
      use_new_dialogue: dialogue_id.value ? 0 : 1,
    })

    try {
      const userInfo = res.data.customer
      const robotInfo = res.data.robot

      user.admin_user_id = userInfo.admin_user_id
      user.avatar = userInfo.avatar
      user.id = userInfo.id
      user.name = userInfo.name
      user.nickname = userInfo.nickname
      robot.prompt = robotInfo.prompt
      robot.robot_avatar = robotInfo.robot_avatar
      robot.robot_intro = robotInfo.robot_intro
      robot.robot_key = robotInfo.robot_key
      robot.robot_name = robotInfo.robot_name
      robot.library_ids = robotInfo.library_ids
      robot.yunpc_fast_command_switch = robotInfo.yunpc_fast_command_switch
      robot.feedback_switch = robotInfo.feedback_switch == '1';
      robot.feedback_tags = JSON.parse(robotInfo.feedback_tags || '[]');
      robot.question_multiple_switch = robotInfo.question_multiple_switch;

      robot.chat_type = robotInfo.chat_type;
      robot.answer_source_switch = robotInfo.answer_source_switch == 'true';
      robot.application_type = robotInfo.application_type
      robot.multi_lang_configs = robotInfo.multi_lang_configs

      robot.id = robotInfo.id

      if (robotInfo.welcomes) {
        robot.welcomes = JSON.parse(robotInfo.welcomes)
      }

      if (robotInfo.external_config_pc) {
        const pcConfig = JSON.parse(robotInfo.external_config_pc)
        Object.assign(externalConfigPC, iframeConfigDefault, pcConfig)
        ensureAvatarShow(externalConfigPC, robotInfo.application_type, pcConfig)

        if(externalConfigPC.floatBtn.displayType == 1) {
          externalConfigPC.floatBtn.buttonIcon = DEFAULT_SDK_FLOAT_AVATAR
        }else if(externalConfigPC.floatBtn.displayType == 2) {
          externalConfigPC.floatBtn.buttonIcon = DEFAULT_SDK_FLOAT_AVATAR2
        }else if(externalConfigPC.floatBtn.displayType == 3) {
          externalConfigPC.floatBtn.buttonIcon = resolveSdkAvatarUrl(externalConfigPC.floatBtn.buttonIcon, SDK_STATIC_HOST, DEFAULT_SDK_FLOAT_AVATAR)
        }
      }else{
        Object.assign(externalConfigPC, iframeConfigDefault)
        externalConfigPC.headTitle = robotInfo.robot_name
        externalConfigPC.headImage = robotInfo.robot_avatar
        ensureAvatarShow(externalConfigPC, robotInfo.application_type)
      }

      const currentConfig = getCurrentConfig(robotInfo.multi_lang_configs)
      const tipsBeforeAnswer = getTipsBeforeAnswerSettings(currentConfig, robotInfo)
      robot.tips_before_answer_content = tipsBeforeAnswer.content
      robot.tips_before_answer_switch = tipsBeforeAnswer.enabled

      setTimeout(() => {
        const chatVariable = res.data.chat_variable || {}
        chat_variables.value = {
          ...getDefaultChatVariables(),
          ...chatVariable,
          session_id: Number(chatVariable.session_id || res.data.session_id || 0),
          dialogue_id: Number(chatVariable.dialogue_id || res.data.dialog_id || dialogue_id.value || 0),
          fill_variables: chatVariable.fill_variables || [],
          wait_variables: chatVariable.wait_variables || [],
        }
      })

      // 插入欢迎语
      insertWelcomeMsg(res.data.message)

      // 连接im
      im.connect(openid.value)
      im.on('message', onImMessage)

      return res
    } catch (e) {
      Promise.reject(e)
    }
  }

  // 插入来自im的聊天记录
  const onImMessage = (msg: Message) => {
    if (import.meta.env.DEV) {
      msg.dialogue_id = dialogue_id.value
    }

    if (msg.msg_type == 'receiver_notify') {
      return
    }

    if (msg && msg.dialogue_id == dialogue_id.value) {
      msg.uid = getUuid(32)
      msg.loading = false
      msg.isWelcome = false
      msg.is_socket_message = true
      msg.name = msg.name || msg.nickname
      if (msg.is_customer == 1) {
        msg.name = msg.name || user.name
        msg.avatar = msg.avatar || user.avatar
      } else {
        msg.name = msg.name || robot.robot_name
        msg.avatar = msg.avatar || robot.robot_avatar
      }

      if (msg.menu_json && typeof msg.menu_json === 'string') {
        msg.menu_json = JSON.parse(msg.menu_json)
      }

      if (msg.quote_file && typeof msg.quote_file === 'string') {
        msg.quote_file = JSON.parse(msg.quote_file)
      }
      if (msg.reply_content_list && typeof msg.reply_content_list === 'string') {
        try { msg.reply_content_list = JSON.parse(msg.reply_content_list) } catch (_) { msg.reply_content_list = [] }
      }
      messageList.value.push(msg)

      if(!isOpen.value){
        const { showUnreadCount, showNewMessageTip } = externalConfigPC.floatBtn;

        if(!msg.robot_name){
          if (msg.avatar.indexOf('http') < 0) {
            msg.avatar = SDK_STATIC_HOST + msg.avatar
          }
          msg.robot_name = robot.robot_name
        }

        if(showUnreadCount == 1){
          unreadNumber.value ++;
         postDot(unreadNumber.value)
        }

        if(showNewMessageTip == 1){
          newMessageList.value.push(msg)
          postNewMessage(newMessageList.value)
        }
      }
    }
  }
  function checkIsPushWeclome(msg: Message){
    let menu_json = msg.menu_json
    let quote_file = msg.quote_file
    if(menu_json){
      menu_json = JSON.parse(menu_json)
    }
    if(quote_file){
      quote_file = JSON.parse(quote_file)
    }
    if(menu_json === '' && quote_file.length == 0){
      return true
    }
    if(quote_file.length == 0 && !menu_json.content && !menu_json?.question?.length){
      return true
    }
    return false
  }
  //  插入欢迎语
  const insertWelcomeMsg = (msg: Message) => {
    if (msg) {
      msg.uid = getUuid(32)
      msg.loading = false
      msg.isWelcome = true
      msg.avatar = robot.robot_avatar

      if(checkIsPushWeclome(msg)){
        return
      }
      if (msg.menu_json) {
        msg.menu_json = JSON.parse(msg.menu_json)
      }

      if (msg.quote_file) {
        msg.quote_file = JSON.parse(msg.quote_file)
      }

      messageList.value.push(msg)
    }
  }
  // 推送用户的消息到列表
  const pushUserMessage = (msg: Message) => {
    msg.uid = getUuid(32)
    msg.loading = false
    msg.avatar = user.avatar
    msg.openid = user.openid
    msg.msg_type = msg.msg_type || 1
    msg.is_customer = 1
    messageList.value.push(msg)
  }

  const pushAiMessage = (msg: any) => {
    messageList.value.push(msg)

    emitter.emit('updateAiMessage', msg)
  }

  const safeParseJson = (value: any, fallback: any) => {
    if (typeof value !== 'string') {
      return value ?? fallback
    }

    try {
      return JSON.parse(value)
    } catch {
      return fallback
    }
  }

  const markAutoScroll = (msg: Message, prevent: boolean) => {
    msg.prevent_auto_scroll = prevent
  }

  const ensureProcessStepState = (msg: Message) => {
    if (!Array.isArray(msg.process_steps)) {
      msg.process_steps = []
    }
    if (typeof msg.current_round_index !== 'number') {
      msg.current_round_index = 0
    }
    if (typeof msg.active_thinking_step_id !== 'string') {
      msg.active_thinking_step_id = ''
    }
  }

  const createProcessStep = (step: Partial<ProcessStep> = {}): ProcessStep => ({
    id: step.id || getUuid(32),
    type: step.type || 'thinking',
    title: step.title || '',
    status: step.status || '',
    expanded: step.expanded === true,
    hidden: step.hidden === true,
    roundIndex: step.roundIndex || 0,
    contentText: step.contentText || '',
    resultText: step.resultText || '',
    eventName: step.eventName || '',
    paramsText: step.paramsText || '',
    tool_call_id: step.tool_call_id || '',
  })

  const appendProcessStep = (msg: Message, step: Partial<ProcessStep> = {}) => {
    ensureProcessStepState(msg)
    const nextStep = createProcessStep(step)
    msg.process_steps!.push(nextStep)
    return nextStep
  }

  const getProcessStepById = (msg: Message, stepId?: string) => {
    ensureProcessStepState(msg)
    return msg.process_steps!.find((item) => item.id === stepId)
  }

  const finishActiveThinkingStep = (msg: Message) => {
    const activeStep = getProcessStepById(msg, msg.active_thinking_step_id)
    if (activeStep) {
      if (!activeStep.contentText) {
        msg.process_steps = msg.process_steps!.filter((item) => item.id !== activeStep.id)
      } else {
        activeStep.status = 'done'
        activeStep.resultText = ''
      }
    }
    msg.active_thinking_step_id = ''
  }

  const finalizeRunningProcessSteps = (msg: Message, _reason: ProcessFinalizeReason) => {
    ensureProcessStepState(msg)
    msg.process_steps = msg.process_steps!
      .filter((step) => !(step.type === 'thinking' && step.status === 'running' && !step.contentText))
      .map((step) => {
        if (step.status !== 'running') {
          return step
        }
        return {
          ...step,
          status: 'done' as const,
          resultText: step.type === 'thinking' && !step.contentText ? '' : step.resultText,
        }
      })
    msg.active_thinking_step_id = ''
    msg.loading = false
    msg.startLoading = false
    msg.quote_loading = false
  }

  /**
   * 将后端原始 SSE 事件转换为页面无关的过程事件。
   *
   * 后端会依据 application_type 选择旧链路或新链路，正常情况下两套正文事件互斥：
   * - reasoning_content -> thinking_delta
   * - stream_message.reasoning_content -> thinking_delta
   * - sending -> answer_delta（沿用旧链路自动滚动）
   * - stream_message.content -> answer_delta（沿用 Agent 链路不自动滚动）
   *
   * stream_message 可能同时携带思考和正文，因此这里返回数组并保证先处理思考、再处理正文。
   * ai_message 则转换为 final_snapshot，继续作为服务端持久化后的最终权威快照。
   */
  const normalizeSseEvent = (type: string, content: any): NormalizedChatEvent[] => {
    if (type === 'reasoning_content') {
      return [{ type: 'thinking_delta', content: String(content || ''), source: 'reasoning_content' }]
    }

    if (type === 'sending') {
      return [{ type: 'answer_delta', content: String(content || ''), source: 'sending', preventAutoScroll: false }]
    }

    if (type === 'stream_message') {
      const data = safeParseJson(content, {})
      const events: NormalizedChatEvent[] = []
      if (data?.reasoning_content) {
        events.push({
          type: 'thinking_delta',
          content: String(data.reasoning_content),
          source: 'stream_message',
        })
      }
      if (data?.content) {
        events.push({
          type: 'answer_delta',
          content: String(data.content),
          source: 'stream_message',
          preventAutoScroll: true,
        })
      }
      return events
    }

    if (type === 'llm_rounds') {
      if (content === 'begin') {
        return [{ type: 'round_begin' }]
      }
      if (content === 'finish') {
        return [{ type: 'round_finish' }]
      }
      return []
    }

    if (type === 'tool_call_full') {
      const functionInfo = content?.function || {}
      const functionArgs = safeParseJson(functionInfo.arguments, {})
      const isSkill = functionInfo.name === 'skill'
      const title = isSkill ? functionArgs?.skill || 'skill' : functionInfo.name || 'tool'
      return [{
        type: 'tool_start',
        stepType: isSkill ? 'skill' : 'tool',
        title,
        paramsText: isSkill ? '' : functionInfo.arguments || '',
        toolCallId: content?.id || '',
        hidden: !isSkill && isHiddenProcessToolName(title),
      }]
    }

    if (type === 'tool_result') {
      const data = safeParseJson(content, {})
      return [{
        type: 'tool_finish',
        toolCallId: data?.tool_call_id || '',
        toolName: data?.tool_name || '',
        result: data?.content || '',
      }]
    }

    if (type === 'process_event') {
      return [{
        type: 'operation',
        eventName: content?.eventName || '',
        rawData: content?.rawData || '',
      }]
    }

    if (type === 'finalize_process_steps') {
      return [{ type: 'process_finalize', reason: content?.reason || 'finish' }]
    }

    if (type === 'ai_message') {
      return [{ type: 'final_snapshot', message: content }]
    }

    return []
  }

  const applyNormalizedChatEvent = (msg: Message, event: NormalizedChatEvent) => {
    if (event.type === 'thinking_delta') {
      if (!event.content) {
        return
      }
      ensureProcessStepState(msg)
      let activeStep = getProcessStepById(msg, msg.active_thinking_step_id)
      if (!activeStep) {
        // 旧链路没有 llm_rounds:begin，首个思考增量至少归入第 1 轮。
        msg.current_round_index = Math.max(1, msg.current_round_index || 0)
        activeStep = appendProcessStep(msg, {
          type: 'thinking',
          status: 'running',
          expanded: false,
          roundIndex: msg.current_round_index,
          eventName: event.source,
        })
        msg.active_thinking_step_id = activeStep.id
      }
      activeStep.contentText = `${activeStep.contentText || ''}${event.content}`
      activeStep.resultText = ''
      // 原字段仅用于接口和历史数据兼容，所有页面统一从 process_steps 渲染。
      msg.reasoning_content = `${msg.reasoning_content || ''}${event.content}`
      markAutoScroll(msg, true)
      return
    }

    if (event.type === 'answer_delta') {
      // 空正文及元数据帧不能结束思考；首个非空正文才代表当前思考阶段完成。
      if (!event.content) {
        return
      }
      msg.startLoading = false
      finishActiveThinkingStep(msg)
      msg.content = `${msg.content || ''}${event.content}`
      msg.voice_content = extractVoiceInfo(msg.content)
      msg.content = removeVoiceFormat(msg.content)
      markAutoScroll(msg, event.preventAutoScroll)
      return
    }

    if (event.type === 'round_begin') {
      ensureProcessStepState(msg)
      msg.current_round_index! += 1
      markAutoScroll(msg, true)
      return
    }

    if (event.type === 'round_finish') {
      finishActiveThinkingStep(msg)
      markAutoScroll(msg, true)
      return
    }

    if (event.type === 'tool_start') {
      appendProcessStep(msg, {
        type: event.stepType,
        title: event.title,
        status: 'running',
        expanded: false,
        hidden: event.hidden,
        roundIndex: msg.current_round_index || 0,
        paramsText: event.paramsText,
        tool_call_id: event.toolCallId,
        eventName: 'tool_call_full',
      })
      markAutoScroll(msg, true)
      return
    }

    if (event.type === 'tool_finish') {
      ensureProcessStepState(msg)
      const matchedStep = event.toolCallId
        ? msg.process_steps!.find((step) => {
            return ['tool', 'skill'].includes(step.type) && step.status === 'running' && step.tool_call_id === event.toolCallId
          })
        : [...msg.process_steps!].reverse().find((step) => {
            return ['tool', 'skill'].includes(step.type) && step.status === 'running' && (!event.toolName || step.title === event.toolName)
          })

      // 结果无法关联时不补造步骤，避免错误完成其他并行工具。
      if (matchedStep) {
        matchedStep.status = 'done'
        matchedStep.resultText = event.result
      }
      markAutoScroll(msg, true)
      return
    }

    if (event.type === 'operation') {
      // 文件和命令事件只保留审计数据，前端不展示也不会执行其中内容。
      appendProcessStep(msg, {
        type: 'operation',
        title: event.eventName,
        status: '',
        hidden: true,
        expanded: false,
        roundIndex: msg.current_round_index || 0,
        paramsText: event.rawData,
        eventName: event.eventName,
      })
      markAutoScroll(msg, true)
      return
    }

    if (event.type === 'process_finalize') {
      // finish、用户停止和断流都必须清理 running，避免页面残留 spinner。
      finalizeRunningProcessSteps(msg, event.reason)
      markAutoScroll(msg, true)
      return
    }

    if (event.type === 'final_snapshot') {
      const snapshot = event.message || {}
      const hadContent = Boolean(msg.content)
      const hasProcessSteps = Array.isArray(msg.process_steps) && msg.process_steps.length > 0
      finalizeRunningProcessSteps(msg, 'finish')
      if (snapshot.menu_json && snapshot.msg_type == 2) {
        msg.menu_json = safeParseJson(snapshot.menu_json, {})
      }
      msg.id = snapshot.id
      msg.message_id = snapshot.message_id || snapshot.id || msg.message_id
      msg.msg_type = snapshot.msg_type
      msg.content = snapshot.content || ''
      msg.voice_content = extractVoiceInfo(msg.content)
      msg.content = removeVoiceFormat(msg.content)
      if (snapshot.reply_content_list !== undefined) {
        msg.reply_content_list = snapshot.reply_content_list
      }
      if (snapshot.quote_file && typeof snapshot.quote_file === 'string') {
        msg.quote_file = safeParseJson(snapshot.quote_file, [])
      }
      markAutoScroll(msg, hadContent || hasProcessSteps)
    }
  }

  /**
   * 旧历史消息没有 process_steps 时，将 reasoning_content 转成一个确定性的完成步骤。
   * 已存在步骤、用户消息、菜单、图片或空思考均不转换，避免分页和重新进入时重复生成。
   */
  const normalizeHistoricalProcessSteps = (msg: Message) => {
    const parsedSteps = Array.isArray(msg.process_steps)
      ? msg.process_steps
      : safeParseJson(msg.process_steps, [])
    if (Array.isArray(parsedSteps) && parsedSteps.length > 0) {
      return parsedSteps.map((step) => {
        if (step?.hidden === true || step?.type !== 'tool' || !isHiddenProcessToolName(step?.title)) {
          return step
        }
        return { ...step, hidden: true }
      })
    }

    const reasoningContent = typeof msg.reasoning_content === 'string' ? msg.reasoning_content : ''
    if (msg.is_customer == 1 || msg.msg_type != 1 || !reasoningContent.trim()) {
      return []
    }

    return [createProcessStep({
      id: `legacy-thinking-${msg.message_id || msg.id || msg.uid}`,
      type: 'thinking',
      status: 'done',
      expanded: false,
      hidden: false,
      roundIndex: 1,
      contentText: reasoningContent,
      resultText: '',
      eventName: 'reasoning_content',
    })]
  }

  // 更新AI的消息到列表
  const updateAiMessage = (type: string, content: any, uid: string) => {
    const msgIndex = messageList.value.findIndex((item) => item.uid == uid)
    if (msgIndex === -1) {
      return
    }
    const currentMessage = messageList.value[msgIndex]
    markAutoScroll(currentMessage, false)

    const normalizedEvents = normalizeSseEvent(type, content)
    if (normalizedEvents.length > 0) {
      normalizedEvents.forEach((event) => applyNormalizedChatEvent(currentMessage, event))
      emitter.emit('updateAiMessage', currentMessage)
      return
    }

    if (type == 'reply_content_list') {
      if (content !== undefined && typeof content === 'string') {
        currentMessage.reply_content_list = JSON.parse(content)
      }
    }

    if(type == 'start_quote_file'){
      currentMessage.quote_loading = true
    }
    if (type == 'quote_file') {
      currentMessage.quote_file = content.length > 0 ? content : []
      currentMessage.show_quote_file = false
      currentMessage.quote_loading = false
    }

    if (type == 'debug') {
      currentMessage.debug = content.length > 0 ? content : []
      markAutoScroll(currentMessage, true)
    }


    emitter.emit('updateAiMessage', messageList.value[msgIndex])
  }

  // 关闭AI的消息加载状态
  const closeAiMessageLoading = () => {
    const msgIndex = messageList.value.length - 1

    if (!messageList.value[msgIndex]) {
      return
    }

    messageList.value[msgIndex].loading = false
  }

  // 发送消息
  const sendLock = ref(false)

  const getRunningAiMessageIndex = () => {
    for (let i = messageList.value.length - 1; i >= 0; i--) {
      const item = messageList.value[i]
      const hasRunningProcess = Array.isArray(item.process_steps) && item.process_steps.some((step) => step.status === 'running')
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

  const stopMessage = () => {
    const msgIndex = getRunningAiMessageIndex()
    if (msgIndex > -1) {
      messageList.value[msgIndex].is_stopped = true
      messageList.value[msgIndex].loading = false
      messageList.value[msgIndex].startLoading = false
      messageList.value[msgIndex].quote_loading = false
      updateAiMessage('finalize_process_steps', { reason: 'stop' }, messageList.value[msgIndex].uid)
    }

    if (mySSE) {
      mySSE.abort()
      mySSE = null
    }

    robot.is_sending = false
    sendLock.value = false
    closeAiMessageLoading()
  }

  const sendMessage = (data) => {
    if (sendLock.value) {
      return
    }

    const aiMsg = {
      startLoading: true, // // 对话开始状态
      loading: true,
      id: '',
      content: '',
      reasoning_content: '',
      reply_content_list: [],
      uid: getUuid(32),
      avatar: robot.robot_avatar,
      msg_type: 1,
      quote_file: [],
      is_customer: 0,
      debug: [],
      process_expanded: false,
      process_steps: [],
      current_round_index: 0,
      active_thinking_step_id: '',
      quote_loading: false,
      show_quote_file: false,
      voice_content: [],
      is_stopped: false,
      event: 'robot',
      prevent_auto_scroll: false,
    }

    const params: any = {
      robot_key: robot.robot_key,
      openid: robot.openid,
      question: data.message,
      // prompt: robot.prompt,
      // library_ids: robot.library_ids,
      dialogue_id: dialogue_id.value,
      use_new_dialogue: dialogue_id.value ? 0 : 1,
    }

    let variables_key = `chat_prompt_variables_${robot.robot_key}`

    const localVariables = localStorage.getItem(variables_key)
    const isNewDialogue = Number(dialogue_id.value || 0) === 0

    if (isNewDialogue && localVariables) {
      params.chat_prompt_variables = localVariables
      localStorage.removeItem(variables_key)
    }

    sendLock.value = true

    mySSE = sendAiMessage(params)

    mySSE.onMessage = (res) => {
      if (import.meta.env.MODE !== 'production') {
        console.log(res)
      }
      robot.is_sending = true;
      // 更新对话id
      if (res.event == 'dialogue_id') {
        dialogue_id.value = res.data
      }

      // 插入用户的问题到聊天记录
      if (res.event == 'c_message') {
        const data = JSON.parse(res.data)
        // 插入用户的问题到聊天记录

        pushUserMessage(data)
      }

      // 插入AI的回答到聊天记录
      if (res.event == 'robot') {
        // 插入AI的回答到聊天记录
        pushAiMessage(aiMsg)

        if (isNewChat.value) {
          insertNewSession()
          isNewChat.value = false
        }
      }

      // 更新功能中心回复
      if (res.event == 'reply_content_list') {
        updateAiMessage('reply_content_list', res.data, aiMsg.uid)
      }

      // 更新机器人深度思考的内容
      if (res.event == 'reasoning_content') {
        updateAiMessage('reasoning_content', res.data, aiMsg.uid)
      }

      if (res.event == 'llm_rounds') {
        updateAiMessage('llm_rounds', res.data, aiMsg.uid)
      }

      if (res.event == 'stream_message') {
        updateAiMessage('stream_message', res.data, aiMsg.uid)
      }

      // 更新机器人的消息
      if (res.event == 'sending') {
        updateAiMessage('sending', res.data, aiMsg.uid)
      }

      // tool_call 已废弃，使用 tool_call_full 替代
      // if (res.event == 'tool_call') {
      //   updateAiMessage('tool_call', res.data, aiMsg.uid)
      // }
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

      // 更新机器人消息的消息id时间等
      if (res.event == 'ai_message') {
        const data = JSON.parse(res.data)

        updateAiMessage('ai_message', data, aiMsg.uid)
      }

      if(res.event == 'start_quote_file'){
        updateAiMessage('start_quote_file', res.data, aiMsg.uid)
      }
      // 更新引用文件
      if (res.event == 'quote_file') {
        const data = JSON.parse(res.data)

        updateAiMessage('quote_file', data, aiMsg.uid)
      }

      // 更新prompt日志
      if (res.event == 'debug') {
        const data = JSON.parse(res.data)

        updateAiMessage('debug', data, aiMsg.uid)
      }

      if (res.event == 'chat_prompt_variables') {
        let data = res.data
        if(data){
          data = JSON.parse(data)
          chat_variables.value.need_fill_variable = data.need_fill_variable
          chat_variables.value.fill_variables = data.fill_variables || []
          chat_variables.value.session_id = data.session_id
          chat_variables.value.dialogue_id = data.dialogue_id
        }
      }
      if (res.event == 'finish') {
        robot.is_sending = false;
        updateAiMessage('finalize_process_steps', { reason: 'finish' }, aiMsg.uid)
      }
    }

    mySSE.onClose = () => {
      updateAiMessage('finalize_process_steps', { reason: 'close' }, aiMsg.uid)
      closeAiMessageLoading()
      sendLock.value = false

      mySSE = null
    }
  }

  const handleEditVariables = (data : any) => {
    return editVariables({
      robot_key: robot.robot_key,
      openid: robot.openid,
      dialogue_id: dialogue_id.value,
      chat_prompt_variables: JSON.stringify(data.chat_prompt_variables),
      session_id: chat_variables.value.session_id
    }).then((res)=>{
      chat_variables.value.fill_variables = data.chat_prompt_variables
      let variables_key = `chat_prompt_variables_${robot.robot_key}`
      localStorage.removeItem(variables_key)
      return res
    })
  }

  // 获取对话记录
  const myChatListSize = 35
  const myChatList = ref<any[]>([])
  const myChatListLoading = ref(false)
  const myChatListLoadCompleted = ref(false)

  const getMyChatList = async (robot_key?: string, user_openid?: string) => {
    if (myChatListLoadCompleted.value || myChatListLoading.value) {
      return false
    }

    let min_id = 0

    if (myChatList.value.length > 0) {
      min_id = myChatList.value[myChatList.value.length - 1].id
    }

    myChatListLoading.value = true

    const res = await getDialogueList({
      min_id: min_id,
      size: myChatListSize,
      robot_key: robot.robot_key || robot_key,
      openid: robot.openid || user_openid,
    })

    myChatListLoading.value = false

    const list = res.data || []

    if (list.length === 0) {
      myChatListLoadCompleted.value = true
      return false
    }

    myChatList.value = [...myChatList.value, ...list]
    // 根据 id 去重
    myChatList.value = myChatList.value.filter(
      (item, index, self) =>
        index === self.findIndex((t) => t.id === item.id)
    )

    return res
  }

  const delDialogue = async (data: any) => {
    const res = await deleteDialogue({
      robot_key: robot.robot_key,
      openid: robot.openid,
      ids: data.id,
    })
    if(data.id == -1){
      // 删除的是全部
      myChatList.value = []
    }else{
      myChatList.value = myChatList.value.filter(item => item.id != data.id)
    }
    if(data.id == -1 || data.id == dialogue_id.value){
      dialogue_id.value = 0;
      createChat({
        openid: '',
        robot_key: robot.robot_key,
        avatar: '',
        name: '',
        nickname: '',
        dialogue_id: 0
      })
    }
    return res
  }

  const editDialogueChat = async (data: any)=>{
    const res = await editDialogue({
      robot_key: robot.robot_key,
      openid: robot.openid,
      id: data.id,
      subject: data.subject
    })
    if(res.res == 0){
      // 将myChatList.value 中id为data.id的项的subject改为data.subject
      myChatList.value = myChatList.value.map(item => {
        if(item.id == data.id){
          item.subject = data.subject
        }
        return item
      })
    }
    return res
  }

  // 插入最新一条对话记录
  const insertNewSession = () => {
    getDialogueList({
      min_id: 0,
      size: 1,
      robot_key: robot.robot_key,
      openid: robot.openid,
    }).then((res) => {
      const list = res.data || []

      if (list[0]) {
        if(myChatList.value.filter(item => item.id === list[0].id).length === 0){
          myChatList.value.unshift(list[0])
        }
      }
    })
  }

  // 打开对话
  const openChat = async (data: any) => {
    const res = await createChat(data)

    return res
  }

  // 获取聊天记录
  const chatMessagePageSize = 20
  const chatMessageLoadCompleted = ref(false)
  const chatMessageLoading = ref(false)

  const onGetChatMessage = async () => {
    if (chatMessageLoadCompleted.value || chatMessageLoading.value) {
      return
    }

    let min_id = 0
    const list = messageList.value.filter((item) => !item.isWelcome)

    if (list.length > 0) {
      min_id = list[0].id
    }

    const params = {
      robot_key: robot.robot_key,
      openid: user.openid,
      min_id: min_id,
      size: chatMessagePageSize,
      dialogue_id: dialogue_id.value
    }

    chatMessageLoading.value = true

    try {
      const res = await getChatMessage(params)
      const list = res.data.list || []
      const _customer = res?.data?.customer || {}
      const _robot = res?.data?.robot || {}
      // 消息加载完了
      if (list.length === 0) {
        chatMessageLoadCompleted.value = true
        return
      }
      // 把消息倒过来
      list.sort((a, b) => {
        return a.id - b.id
      })
      list.forEach((item) => {
        item.loading = false
        item.uid = getUuid(32)
        item.process_steps = normalizeHistoricalProcessSteps(item)
        item.process_expanded = typeof item.process_expanded === 'boolean' ? item.process_expanded : false
        item.current_round_index = Number(item.current_round_index || 0)
        item.active_thinking_step_id = item.active_thinking_step_id || ''

        item.name = item.name || item.nickname
        if (item.is_customer == 1) {
          item.name = item.name || _customer.name
          item.avatar = item.avatar || user.avatar || _customer.avatar
        } else {
          item.name = item.name || robot.robot_name || _robot.robot_name
          item.avatar = item.avatar || robot.robot_avatar || _robot.robot_avatar
        }

        if (item.menu_json) {
          item.menu_json = JSON.parse(item.menu_json)
        }

        if (item.quote_file) {
          item.quote_file = JSON.parse(item.quote_file) || []
        }
        if (item.reply_content_list) {
          try { item.reply_content_list = JSON.parse(item.reply_content_list) } catch (_) { item.reply_content_list = [] }
        }
        item.voice_content = extractVoiceInfo(item.content)
        item.content = removeVoiceFormat(item.content)
      })

      messageList.value = [...list, ...messageList.value]
      return res
    } catch (err) {
      Promise.reject(err)
    } finally {
      chatMessageLoading.value = false
    }
  }

  // 点赞/点踩
  const onAddFeedback = async (data) => {

    const params = {
      robot_key: robot.robot_key,
      openid: user.openid,
      ai_message_id: data.ai_message_id,
      customer_message_id: data.customer_message_id,
      type: data.type,
      content: data.content,
      tags: JSON.stringify(data.tags || [])
    }

    const res = await addFeedback(params)

    return res
  }

  // 取消点赞/点踩
  const onDelFeedback = async (data) => {

    const params = {
      robot_key: robot.robot_key,
      openid: user.openid,
      ai_message_id  : data.ai_message_id,
      customer_message_id: data.customer_message_id
    }

    const res = await delFeedback(params)

    return res
  }

  // 提示词
  const changeRobotPrompt = (text) => {
    robot.prompt = text
  }

  const saveRobotPrompt = () => {
    return editPrompt({
      id: robot.id,
      prompt: robot.prompt
    })
  }

  const getFastCommand = () => {
    getFastCommandList({
      robot_key: robot.robot_key,
      openid: robot.openid,
      app_id: robot.app_id
    }).then(res => {
      robot.comand_list = res.data;
    })
  }

  // 更新预览 ui
  const upDataUiStyle = (data) => {
    Object.assign(externalConfigPC, data)
    ensureAvatarShow(externalConfigPC, robot.application_type, data)
    let currentConfig = getCurrentConfig(robot.multi_lang_configs)
    const tipsBeforeAnswer = getTipsBeforeAnswerSettings(currentConfig, robot)
    robot.tips_before_answer_content = tipsBeforeAnswer.content
    robot.tips_before_answer_switch = tipsBeforeAnswer.enabled
    
  }

  const updataQuickComand = (data) => {
    // 更新快捷指令
     robot.comand_list = data.comand_list || [];
     robot.yunpc_fast_command_switch = data.fast_command_switch
   }

  function $reset() {
    dialogue_id.value = 0
    messageList.value = []
    openid.value = ''
    // 用户信息
    user.admin_user_id = ''
    user.avatar = ''
    user.id = ''
    user.name = ''
    user.nickname = ''
    user.openid = ''

    // 机器人的信息
    robot.id = null
    robot.library_ids = ''
    robot.prompt = ''
    robot.robot_avatar = ''
    robot.robot_intro = ''
    robot.robot_key = ''
    robot.robot_key = ''
    robot.robot_name = ''
    robot.yunpc_fast_command_switch = ''
    robot.openid = ''
    robot.welcomes = { content: '', question: [] }
    // 是否是新的对话
    isNewChat.value = false
    // 消息加载完了
    chatMessageLoadCompleted.value = false
    // 是否正在发送消息
    sendLock.value = false
    // 对话记录
    myChatListLoading.value = false
    myChatListLoadCompleted.value = false
    myChatList.value = []
    chat_variables.value = getDefaultChatVariables()
  }

  return {
    $reset,
    isOpen,
    openChatWindow,
    closeChatWindow,
    user,
    robot,
    dialogue_id,
    openid,
    sendLock,
    messageList,
    createChat,
    sendMessage,
    stopMessage,
    getMyChatList,
    myChatList,
    openChat,
    onGetChatMessage,
    changeRobotPrompt,
    onAddFeedback,
    onDelFeedback,
    saveRobotPrompt,
    externalConfigPC,
    upDataUiStyle,
    getFastCommand,
    updataQuickComand,
    delDialogue,
    editDialogueChat,
    chat_variables,
    handleEditVariables,
    setH5Config,
  }
})

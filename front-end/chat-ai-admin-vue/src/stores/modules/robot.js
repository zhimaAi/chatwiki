import { toReasoningEffort } from '@/utils/reasoning-effort'
import {reactive, ref} from 'vue'
import {defineStore} from 'pinia'
import {getChatVariables, getRobotGroupList, getRobotInfo, getRobotList} from '@/api/robot/index'
import { useLocaleStoreWithOut } from '@/stores/modules/locale'
import { resolveRobotDraft } from '@/utils/robot-draft'

// WebApp配置
const external_config_h5_default = {
  accessRestrictionsType: 1, // 访问限制
  logo: '',
  pageTitle: '',
  avatarShow: 1,
  navbarShow: 2,
  ai_generated_tip_show: 1,
  ai_generated_tip: '内容由AI生成，仅供参考',
  lang: 'zh-CN',
  pageStyle: {
    navbarBackgroundColor: '#2475FC'
  },
  open_type: 1, // 1新标签页
  window_width: 1200,
  window_height: 650,
  new_session_btn_show: 2,
}
// 嵌入网站配置
const external_config_pc_default = {
  headTitle: '',
  headSubTitle: 'Based on LLM, free and open-source.',
  headImage: '',
  avatarShow: 1,
  lang: 'zh-CN',
  pageStyle: {
    headBackgroundColor: 'linear-gradient,to right,#2435E7,#01A0FB'
  },
  floatBtn: {
    displayType: 1,
    buttonText: '快来聊聊吧~',
    buttonIcon: '',
    bottomMargin: 32,
    rightMargin: 32,
    showUnreadCount: 1,
    showNewMessageTip: 1
  },
  open_type: 1, // 1新标签页
  window_width: 1200,
  window_height: 650,
  iframe_width: 418,
  iframe_height: 680,
  iframe_right: 50,
  iframe_bottom: 50,
  iframe_resize_enabled: false,
  iframe_drag_enabled: false,
  new_session_btn_show: 2,
}

const getDefaultAvatarShow = (applicationType) => {
  return Number(applicationType) === 2 ? 2 : 1
}

const ensureAvatarShow = (config, applicationType, sourceConfig) => {
  const sourceAvatarShow = Number(sourceConfig?.avatarShow)
  if (sourceAvatarShow === 1 || sourceAvatarShow === 2) {
    config.avatarShow = sourceAvatarShow
  } else {
    config.avatarShow = getDefaultAvatarShow(applicationType)
  }
}

export const useRobotStore = defineStore('robot', () => {
  let robotRequestVersion = 0
  const robotInfo = reactive({
    id: undefined,
    robot_key: '',
    fast_command_switch: '', // webapp存储的开关
    yunpc_fast_command_switch: '', // 嵌入网站存储的开关
    app_id: -1, // webapp:-1
    app_id_embed: -2, // 嵌入网站:-2
    robot_name: '',
    en_name: '',
    robot_intro: '',
    robot_avatar: undefined,
    robot_avatar_url: '',
    use_model: undefined,
    model_config_id: '',
    optimize_question_dialogue_background: '',
    optimize_question_model_config_id: '',
    optimize_question_use_model: '',
    optimize_question_enable_thinking: 0,
    optimize_question_reasoning_effort: 'none',
    rerank_status: 0,
    rerank_use_model: undefined,
    rerank_model_config_id: undefined,
    temperature: 0,
    max_token: 0,
    context_pair: 0,
    top_k: 1,
    similarity: 0,
    search_type: 1,
    prompt: '',
    prompt_struct: {},
    prompt_struct_default: {},
    prompt_type: 1,
    library_ids: '',
    work_flow_ids: '',
    welcomes: {
      content: '',
      question: []
    },
    h5_domain: '',
    h5_website: '',
    pc_domain: '',
    chat_type: '',
    library_qa_direct_reply_score: '',
    library_qa_direct_reply_switch: '',
    library_multimodal_direct_reply_switch: 1,
    mixture_qa_direct_reply_score: '',
    mixture_qa_direct_reply_switch: '',
    unknown_question_prompt: {
      content: '',
      question: []
    },
    wechat_ip: '',
    push_aeskey: '',
    push_token: '',
    push_wechat_kefu: '',
    push_wecom_robot: '',
    show_type: 1,
    enable_question_optimize: 'false',
    enable_question_guide: 'false',
    enable_common_question: 'false',
    common_question_list: [],
    answer_source_switch: 'false',
    feedback_switch: 1,
    feedback_tags: '[]',
    application_type: 0,
    sensitive_words_switch: 0,
    question_multiple_switch: 0,
    question_guide_num: '',
    question_guide_mode: 0,
    question_guide_prompt: '',
    question_guide_workflow_key: '',
    start_node_key: '',
    draft_save_type: 'handle',
    draft_save_time: '',
    isLockedByOther: false,
    loop_save_canvas_status: 0,
    unknown_summary_status: 1,
    unknown_summary_similarity: '',
    unknown_summary_use_model: '',
    unknown_summary_model_config_id: '',
    default_library_id: '',
    normal_library_id: '',
    cache_config: {
      cache_switch: 0,
      valid_time: 86400,
    },
    prompt_role_type: '0',
    enable_thinking: 0,
    reasoning_effort: 'none',
    wechat_not_verify_hand_get_reply: '正在思考中，请稍后点击下方蓝字\r\n获取回复👇👇👇',
    wechat_not_verify_hand_get_word: '👉👉点我获取回复👈👈',
    wechat_not_verify_hand_get_next: '内容较多，点此查看下文',
    rrf_weight:{
      vector: 0,
      search: 0,
    },
    tips_before_answer_content: '思考中、请稍候...',
    tips_before_answer_switch: 'true',
    show_ai_msg_gzh: 0,
    show_typing_gzh: 0,
    show_ai_msg_mini: 0,
    show_typing_mini: 0,
    meta_search_switch: 0,
    meta_search_type: 1,
    meta_search_condition_list: "",
    recall_neighbor_switch: false,
    recall_group_info_switch: false,
    recall_neighbor_top_k: 5,
    recall_neighbor_before_num: 1,
    recall_neighbor_after_num: 1,
    library_search_type: 'fullTextSearch',
    multi_lang_configs: [],
    published_time: 0,
    has_draft: false,
    draft_update_time: 0,
  })

  // WebApp配置
  const external_config_h5 = reactive(JSON.parse(JSON.stringify(external_config_h5_default)))
  // 嵌入网站配置
  const external_config_pc = reactive(JSON.parse(JSON.stringify(external_config_pc_default)))

  const setRobotInfo = (data) => {
    robotRequestVersion++
    let welcomes = JSON.parse(data.welcomes)

    welcomes.question = welcomes.question.map((content) => {
      return {
        content: content
      }
    })

    let unknown_question_prompt = {
      content: '',
      question: []
    }
    if (data.unknown_question_prompt) {
      unknown_question_prompt = JSON.parse(data.unknown_question_prompt)
    }

    unknown_question_prompt.question = unknown_question_prompt.question.map((content) => {
      return {
        content: content
      }
    })

    let prompt_struct = {}
    if (data.prompt_struct) {
      prompt_struct = JSON.parse(data.prompt_struct)
    }

    let prompt_struct_default = {}
    if (data.prompt_struct_default) {
      prompt_struct_default = JSON.parse(data.prompt_struct_default)
    }

    robotInfo.id = data.id
    robotInfo.robot_key = data.robot_key
    robotInfo.fast_command_switch = data.fast_command_switch
    robotInfo.yunpc_fast_command_switch = data.yunpc_fast_command_switch
    robotInfo.robot_name = data.robot_name
    robotInfo.en_name = data.en_name
    robotInfo.robot_intro = data.robot_intro
    robotInfo.robot_avatar_url = data.robot_avatar
    robotInfo.robot_avatar = undefined
    robotInfo.use_model = data.use_model
    robotInfo.model_config_id = data.model_config_id
    robotInfo.optimize_question_dialogue_background = data.optimize_question_dialogue_background
    robotInfo.optimize_question_model_config_id = data.optimize_question_model_config_id
    robotInfo.optimize_question_use_model = data.optimize_question_use_model
    robotInfo.optimize_question_enable_thinking = +data.optimize_question_enable_thinking || 0
    robotInfo.optimize_question_reasoning_effort = toReasoningEffort(data.optimize_question_enable_thinking, data.optimize_question_reasoning_effort)
    robotInfo.rerank_status = Number(data.rerank_status)
    robotInfo.rerank_use_model = data.rerank_use_model
    robotInfo.rerank_model_config_id = data.rerank_model_config_id
    robotInfo.prompt = data.prompt
    robotInfo.prompt_struct = prompt_struct
    robotInfo.prompt_struct_default = prompt_struct_default
    robotInfo.prompt_type = +data.prompt_type
    robotInfo.library_ids = data.library_ids || ''
    robotInfo.work_flow_ids = data.work_flow_ids || ''
    robotInfo.welcomes = welcomes
    robotInfo.unknown_question_prompt = unknown_question_prompt

    robotInfo.show_type = Number(data.show_type)
    robotInfo.temperature = Number(data.temperature)
    robotInfo.max_token = Number(data.max_token)
    robotInfo.context_pair = Number(data.context_pair)
    robotInfo.top_k = Number(data.top_k)
    robotInfo.similarity = Number(data.similarity)
    robotInfo.search_type = Number(data.search_type)
    robotInfo.think_switch = Number(data.think_switch)
    robotInfo.wechat_ip = data.wechat_ip
    robotInfo.push_token = data.push_token
    robotInfo.push_aeskey = data.push_aeskey
    robotInfo.push_wechat_kefu = data.push_wechat_kefu
    robotInfo.push_wecom_robot = data.push_wecom_robot
    robotInfo.pc_domain = data.pc_domain
    robotInfo.chat_type = data.chat_type
    robotInfo.library_qa_direct_reply_score = data.library_qa_direct_reply_score
    robotInfo.library_qa_direct_reply_switch = data.library_qa_direct_reply_switch
    // 后端仅 2 表示关闭；缺失或未知值按默认开启回填。
    robotInfo.library_multimodal_direct_reply_switch = Number(data.library_multimodal_direct_reply_switch) === 2 ? 2 : 1
    robotInfo.mixture_qa_direct_reply_score = data.mixture_qa_direct_reply_score
    robotInfo.mixture_qa_direct_reply_switch = data.mixture_qa_direct_reply_switch
    robotInfo.h5_domain = data.h5_domain
    robotInfo.h5_website = data.h5_domain + '/#/chat?robot_key=' + data.robot_key
    robotInfo.enable_question_optimize = data.enable_question_optimize
    robotInfo.enable_question_guide = data.enable_question_guide
    robotInfo.enable_common_question = data.enable_common_question
    robotInfo.common_question_list = data.common_question_list
    robotInfo.answer_source_switch = data.answer_source_switch
    robotInfo.feedback_switch = +data.feedback_switch
    robotInfo.feedback_tags = data.feedback_tags || '[]'
    robotInfo.application_type = data.application_type
    robotInfo.sensitive_words_switch = +data.sensitive_words_switch
    robotInfo.question_guide_num = +data.question_guide_num
    robotInfo.question_guide_mode = +data.question_guide_mode || 0
    robotInfo.question_guide_prompt = data.question_guide_prompt || ''
    robotInfo.question_guide_workflow_key = data.question_guide_workflow_key || ''
    robotInfo.question_multiple_switch = +data.question_multiple_switch
    robotInfo.enable_thinking = +data.enable_thinking || 0
    robotInfo.reasoning_effort = toReasoningEffort(data.enable_thinking, data.reasoning_effort)

    robotInfo.start_node_key = data.start_node_key

    robotInfo.draft_save_type = data.draft_save_type
    robotInfo.draft_save_time = data.draft_save_time

    robotInfo.default_library_id = data.default_library_id
    robotInfo.normal_library_id = data.normal_library_id || 0

    robotInfo.unknown_summary_status = data.unknown_summary_status
    robotInfo.unknown_summary_similarity = data.unknown_summary_similarity
    robotInfo.unknown_summary_use_model = data.unknown_summary_use_model
    robotInfo.unknown_summary_model_config_id = data.unknown_summary_model_config_id

    robotInfo.wechat_not_verify_hand_get_reply = data.wechat_not_verify_hand_get_reply
    robotInfo.wechat_not_verify_hand_get_word = data.wechat_not_verify_hand_get_word
    robotInfo.wechat_not_verify_hand_get_next = data.wechat_not_verify_hand_get_next
    robotInfo.rrf_weight = data.rrf_weight
    robotInfo.show_ai_msg_gzh = data.show_ai_msg_gzh
    robotInfo.show_typing_gzh = data.show_typing_gzh
    robotInfo.show_ai_msg_mini = data.show_ai_msg_mini
    robotInfo.show_typing_mini = data.show_typing_mini

    robotInfo.tips_before_answer_content = data.tips_before_answer_content
    robotInfo.tips_before_answer_switch = data.tips_before_answer_switch
    robotInfo.meta_search_switch = data.meta_search_switch
    robotInfo.meta_search_type = data.meta_search_type
    robotInfo.meta_search_condition_list = data.meta_search_condition_list

    robotInfo.recall_neighbor_switch = data.recall_neighbor_switch == 'true' ? true : false
    robotInfo.recall_group_info_switch = data.recall_group_info_switch === true || data.recall_group_info_switch === 'true'
    robotInfo.recall_neighbor_top_k = +data.recall_neighbor_top_k
    robotInfo.recall_neighbor_before_num = +data.recall_neighbor_before_num || 0
    robotInfo.recall_neighbor_after_num = +data.recall_neighbor_after_num || 0
    robotInfo.library_search_type = data.library_search_type || 'fullTextSearch'

    robotInfo.multi_lang_configs = typeof data.multi_lang_configs === 'string'
      ? JSON.parse(data.multi_lang_configs || '[]')
      : data.multi_lang_configs || []
    robotInfo.published_time = Number(data.published_time) || 0
    robotInfo.has_draft = data.has_draft
    robotInfo.draft_update_time = Number(data.draft_update_time) || 0

    if (data.cache_config) {
      let parsedCacheConfig = {};
      try {
        parsedCacheConfig = typeof data.cache_config === 'string'
          ? JSON.parse(data.cache_config)
          : data.cache_config;
      } catch (e) {
        parsedCacheConfig = {};
      }
      robotInfo.cache_config = {
        ...parsedCacheConfig
      };
    }
    robotInfo.prompt_role_type = data.prompt_role_type || '0'
    // h5配置
    if (data.external_config_h5 !== '') {
      const h5Config = JSON.parse(data.external_config_h5)
      Object.assign(external_config_h5, h5Config)
      ensureAvatarShow(external_config_h5, robotInfo.application_type, h5Config)
    } else {
      Object.assign(external_config_h5, JSON.parse(JSON.stringify(external_config_h5_default)))
      external_config_h5.pageTitle = robotInfo.robot_name
      external_config_h5.logo = robotInfo.robot_avatar_url
      ensureAvatarShow(external_config_h5, robotInfo.application_type)
    }

    // 嵌入网站配置
    if (data.external_config_pc !== '') {
      const pcConfig = JSON.parse(data.external_config_pc)
      Object.assign(
        external_config_pc,
        JSON.parse(JSON.stringify(external_config_pc_default)),
        pcConfig
      )
      ensureAvatarShow(external_config_pc, robotInfo.application_type, pcConfig)
    } else {
      Object.assign(external_config_pc, JSON.parse(JSON.stringify(external_config_pc_default)))
      external_config_pc.headTitle = robotInfo.robot_name
      external_config_pc.headImage = robotInfo.robot_avatar_url
      ensureAvatarShow(external_config_pc, robotInfo.application_type)
    }

  }

  const getRobot = async (id, { useDraft = true } = {}) => {
    const version = ++robotRequestVersion
    const res = await getRobotInfo({ id, with_draft: 1 })

    if (version !== robotRequestVersion || res.code !== 0) {
      return false
    }

    const lang = useLocaleStoreWithOut().getCurrentLocale.lang
    const data = resolveRobotDraft(res.data, useDraft, lang)

    // 历史接口可能返回以逗号开头的 library_ids，草稿也需要同样处理。
    if (data.library_ids) {
      data.library_ids = data.library_ids.split(',').filter(Boolean).join(',')
    }

    setRobotInfo(data)

    return { ...res, data }
  }
  const quickCommandLists = ref([])
  const setQuickCommand = async (data) => {
    quickCommandLists.value = data || []
  }

  const setDrafSaveTime = (data) => {
    robotInfo.draft_save_type = data.draft_save_type
    robotInfo.draft_save_time = data.draft_save_time
  }

  const setIsLockedByOther = (val) => {
    robotInfo.isLockedByOther = val
  }

  const modelList = ref([])

  const setModelList = (data) => {
    modelList.value = data
  }

  const robotList = ref([])
  const getRobotLists = () => {
    getRobotList().then(res => {
      robotList.value = res.data || []
    })
  }

  const robotGroupList = ref([])
  const getGroupList = () => {
    getRobotGroupList().then((res) => {
      robotGroupList.value = res.data || []
    })
  }

  // 关键词回复开关（能力开关）
  const keywordReplySwitchStatus = ref('0')
  const setKeywordReplySwitchStatus = (val) => {
    keywordReplySwitchStatus.value = String(val ?? '0')
  }

  // 关键词回复AI回复开关（能力开关）
  const keywordReplyAiReplyStatus = ref('0')
  const setKeywordReplyAiReplyStatus = (val) => {
    keywordReplyAiReplyStatus.value = String(val ?? '0')
  }

  const subscribeReplySwitchStatus = ref('0')
  const setSubscribeReplySwitchStatus = (val) => {
    subscribeReplySwitchStatus.value = String(val ?? '0')
  }

  const subscribeReplyAiReplyStatus = ref('0')
  const setSubscribeReplyAiReplyStatus = (val) => {
    subscribeReplyAiReplyStatus.value = String(val ?? '0')
  }

  const smartMenuSwitchStatus = ref('0')
  const setSmartMenuSwitchStatus = (val) => {
    smartMenuSwitchStatus.value = String(val ?? '0')
  }

  const smartMenuAiReplyStatus = ref('0')
  const setSmartMenuAiReplyStatus = (val) => {
    smartMenuAiReplyStatus.value = String(val ?? '0')
  }

  const paymentSwitchStatus = ref('0')
  const setPaymentSwitchStatus = (val) => {
    paymentSwitchStatus.value = String(val ?? '0')
  }

  const paymentAiReplyStatus = ref('0')
  const setPaymentAiReplyStatus = (val) => {
    paymentAiReplyStatus.value = String(val ?? '0')
  }

  const chatVariables = ref([])
  const fetchChatVariables = ()=>{
    const robotKey = robotInfo.robot_key
    return getChatVariables({
      robot_key: robotKey,
      with_draft: 1
    }).then(res=>{
      if (robotKey !== robotInfo.robot_key) return
      chatVariables.value = (res.data || []).map(item=>{
        let options = item.options ? JSON.parse(item.options) : []
        return {
          ...item,
          options,
        }
      })
    })
  }

  return {
    robotInfo,
    setRobotInfo,
    getRobot,
    external_config_h5,
    external_config_pc,
    quickCommandLists,
    setQuickCommand,
    setDrafSaveTime,
    modelList,
    setModelList,
    robotList,
    getRobotLists,
    robotGroupList,
    getGroupList,
    keywordReplySwitchStatus,
    setKeywordReplySwitchStatus,
    keywordReplyAiReplyStatus,
    setKeywordReplyAiReplyStatus,
    setIsLockedByOther,
    subscribeReplySwitchStatus,
    setSubscribeReplySwitchStatus,
    subscribeReplyAiReplyStatus,
    setSubscribeReplyAiReplyStatus,
    smartMenuSwitchStatus,
    setSmartMenuSwitchStatus,
    smartMenuAiReplyStatus,
    setSmartMenuAiReplyStatus,
    paymentSwitchStatus,
    setPaymentSwitchStatus,
    paymentAiReplyStatus,
    setPaymentAiReplyStatus,
    fetchChatVariables,
    chatVariables,
  }
})

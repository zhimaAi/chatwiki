import { getPromptOptions, tokenizePrompt } from '../../../customer-service/basic-settings/prompt-tokens.js'
import { toReasoningEffort } from '../../../../utils/reasoning-effort.js'

// Keep these sections in the same order as the basic configuration page.
const settings = [
  ['basic', 'jibenpeizhi', 'robot_name robot_avatar group_id robot_intro'],
  ['libraries', 'guanlianzhishiku', ''],
  ['retrieval', 'guanlianzhishiku', 'search_type library_search_type top_k similarity rrf_weight rerank_status rerank_use_model rerank_model_config_id recall_group_info_switch recall_neighbor_switch recall_neighbor_before_num recall_neighbor_after_num recall_neighbor_top_k meta_search_switch meta_search_type meta_search_condition_list'],
  ['model', 'moxingshezhi', 'use_model model_config_id temperature max_token context_pair prompt_role_type question_multiple_switch enable_thinking reasoning_effort think_switch'],
  ['chat_mode', 'chat-mode', 'chat_type library_multimodal_direct_reply_switch library_qa_direct_reply_switch library_qa_direct_reply_score mixture_qa_direct_reply_switch mixture_qa_direct_reply_score'],
  ['cache', 'chat-cache', 'cache_switch cache_valid_time'],
  ['prompt_settings', 'sys-promt', 'prompt_type prompt prompt_struct'],
  ['skills', 'skii', ''],
  ['language', 'sys-promt', 'welcomes unknown_question_prompt tips_before_answer_switch tips_before_answer_content enable_common_question common_question_list'],
  ['variables', 'variable-icon', ''],
  ['sensitive', 'sensitive-icon', 'sensitive_words_switch'],
  ['optimization', 'problem-optimization', 'enable_question_optimize optimize_question_model_mode optimize_question_use_model optimize_question_model_config_id optimize_question_dialogue_background optimize_question_enable_thinking optimize_question_reasoning_effort'],
  ['guide', 'suggested-issues', 'enable_question_guide question_guide_num question_guide_mode question_guide_prompt question_guide_workflow_key'],
  ['citations', 'jibenpeizhi', 'answer_source_switch'],
  ['feedback', 'like-icon', 'feedback_switch feedback_tags']
]
const settingsByKey = new Map(settings.map(item => [item[0], item]))
const applicationSettingKeys = {
  1: ['basic', 'language', 'sensitive', 'feedback'],
  2: ['basic', 'model', 'prompt_settings', 'language', 'citations', 'feedback', 'variables']
}
const applicationLanguageFields = {
  1: 'welcomes tips_before_answer_switch tips_before_answer_content enable_common_question common_question_list',
  2: 'welcomes unknown_question_prompt tips_before_answer_switch tips_before_answer_content'
}
const languageFields = settingsByKey.get('language')[2]
const builtinMetaFields = new Set(['source', 'update_time', 'create_time', 'group'])
const addedSwitches = ['recall_group_info_switch', 'library_multimodal_direct_reply_switch']
const addedFields = [...addedSwitches, 'feedback_tags']
const booleanFields = new Set('cache_switch rerank_status enable_thinking question_multiple_switch recall_neighbor_switch meta_search_switch library_qa_direct_reply_switch mixture_qa_direct_reply_switch answer_source_switch think_switch feedback_switch sensitive_words_switch enable_question_optimize optimize_question_enable_thinking enable_question_guide tips_before_answer_switch enable_common_question'.split(' ').concat(addedSwitches))
const enums = {
  search_type: { 1: 'hybrid', 2: 'vector', 3: 'fulltext' },
  library_search_type: { fullTextSearch: 'token_search', keywordSearch: 'keyword_search' },
  chat_type: { 1: 'knowledge_chat', 2: 'direct_chat', 3: 'mixed_chat' },
  prompt_type: { 0: 'custom_prompt', 1: 'structured_prompt' },
  prompt_role_type: { 0: 'system_role', 1: 'user_role' },
  meta_search_type: { 1: 'and', 2: 'or' },
  optimize_question_model_mode: { follow_robot: 'follow_robot', specify_model: 'specify_model' },
  question_guide_mode: { 0: 'default', 1: 'prompt', 2: 'workflow' },
  reasoning_effort: { none: 'none', low: 'low', medium: 'medium', high: 'high', minimal: 'minimal' }
}

function decode(value) {
  if (typeof value !== 'string') return value
  try { return JSON.parse(value) } catch { return value }
}

function promptText(value, variables, t) {
  return tokenizePrompt(value, variables).map(({ text, token }) => {
    if (!token) return text
    if (token.type === 'card') return t('card_ref', { id: token.value.slice('【mini_card:'.length, -1) })
    if (!token.name) return token.value
    return token.variable_key ? `${token.name}（${token.variable_key}）` : token.label
  }).join('')
}

function settingValue(field, value, t, snapshot, namesRecorded) {
  if (value === undefined || value === null || value === '') return ''
  if (booleanFields.has(field)) return t([true, 1, 'true', '1'].includes(value) ? 'enabled' : 'disabled')
  const values = enums[field]
  if (values?.[value]) return t(`values.${values[value]}`)
  if (field.endsWith('model_config_id')) {
    const ref = namesRecorded && snapshot.references?.model_configs?.find(item => String(item.id) === String(value))
    const name = ref && (ref.config_name || ref.show_model_name || ref.model_name || ref.model_define)
    return Number(value) ? (name || t('model_ref', { id: value })) : ''
  }
  if (field === 'question_guide_workflow_key') return (namesRecorded && snapshot.references?.guide_workflow_name) || String(value)
  if (field === 'cache_valid_time') {
    const seconds = Number(value)
    if (Number.isFinite(seconds) && seconds > 0) {
      if (seconds % 3600 === 0) return t('hours', { value: seconds / 3600 })
      if (seconds % 60 === 0) return t('minutes', { value: seconds / 60 })
    }
    return t('seconds', { value })
  }
  if (field === 'prompt' || field === 'prompt_struct') {
    const { variables } = getPromptOptions(snapshot.references?.variables)
    if (field === 'prompt') return promptText(value, variables, t)
    const prompt = decode(value)
    if (!prompt || typeof prompt !== 'object') return String(value)
    return ['role', 'task', 'constraints', 'skill', 'output', 'tone'].map(key => prompt[key])
      .concat(prompt.custom || []).filter(Boolean)
      .map(item => [item.subject, item.describe].filter(Boolean).map(text => promptText(text, variables, t)).join('\n'))
      .filter(Boolean).join('\n\n')
  }
  if (field === 'rrf_weight') {
    const weight = decode(value)
    if (!weight || typeof weight !== 'object') return String(value)
    return ['vector', 'search'].filter(key => weight[key] !== undefined)
      .map(key => `${t(`values.${key === 'vector' ? 'vector' : 'fulltext'}`)}：${weight[key]}%`).join(' / ')
  }
  if (field === 'meta_search_condition_list') {
    const conditions = decode(value)
    if (!Array.isArray(conditions)) return String(value)
    const formatMetaValue = (item) => {
      if ([5, 6].includes(Number(item.op))) return ''
      let valText = String(item.value ?? '')
      if (valText && Array.isArray(item.tags)) {
        for (const tag of item.tags) {
          if (!tag?.value) continue
          const label = [tag.node_name, tag.text || tag.label || tag.key].filter(Boolean).join('.').replace(/\./g, '/')
          if (label) valText = valText.split(tag.value).join(` ${label} `)
        }
        valText = valText.replace(/[ \t]+/g, ' ').trim()
      }
      return valText
    }
    return conditions.map((item) => {
      const fieldName = item.name ||
        (builtinMetaFields.has(item.key) ? t(`meta_fields.${item.key}`) : '') ||
        (namesRecorded && snapshot.references?.meta_schemas?.find(schema => schema.key === item.key)?.name) ||
        item.key || ''
      const opLabel = t(`operators.${item.op}`)
      const valText = formatMetaValue(item)
      return [fieldName, opLabel, valText].filter(Boolean).join(' ')
    }).join('\n')
  }
  if (['welcomes', 'unknown_question_prompt', 'common_question_list', 'feedback_tags'].includes(field)) {
    const parsed = decode(value)
    if (Array.isArray(parsed)) return parsed.map(item => item?.content ?? item).join('\n')
    if (parsed && typeof parsed === 'object') return [parsed.content, ...(parsed.question || []).map(item => item?.content ?? item)].filter(Boolean).join('\n')
  }
  return String(value)
}

function diffRow(key, label, online, historical, kind = 'text', unrecorded = false) {
  const changed = !unrecorded && online !== historical
  if (!changed || kind === 'image') return { key, label, online, historical, changed, kind, unrecorded }
  const left = Array.from(online)
  const right = Array.from(historical)
  let start = 0
  let end = 0
  while (start < Math.min(left.length, right.length) && left[start] === right[start]) start++
  while (end < Math.min(left.length, right.length) - start && left.at(-end - 1) === right.at(-end - 1)) end++
  // shortcut: one changed span per value; use a full text diff if disjoint edits need separate highlights.
  const parts = value => [value.slice(0, start), value.slice(start, value.length - end), value.slice(value.length - end)].map(part => part.join(''))
  return { key, label, online, historical, changed, kind, onlineParts: parts(left), historicalParts: parts(right) }
}

export function compareRobotReleases(online, historical, t, options = {}) {
  // Old releases did not record names. Compare their saved IDs without inventing historical names.
  const namesRecorded = !!(online.references && historical.references)
  const appType = Number(options.applicationType ?? 0)
  const activeKeys = options.questionsOnly ? ['language'] : applicationSettingKeys[appType]
  const activeLanguageFields = options.questionsOnly
    ? 'enable_common_question common_question_list'
    : applicationLanguageFields[appType] || languageFields
  const activeSettings = activeKeys ? activeKeys.map(key => settingsByKey.get(key)) : settings
  function configRows(fields, current, old) {
    // Older snapshots may not record these fields.
    const visible = fields.split(' ').filter(field => field && (!addedFields.includes(field) || field in current || field in old))
    return visible.map(field => {
      const left = settingValue(field, current[field], t, online, namesRecorded)
      const right = online === historical ? left : settingValue(field, old[field], t, historical, namesRecorded)
      if (addedFields.includes(field) && !(field in old)) {
        return diffRow(field, t(`fields.${field}`), left, t('unrecorded'), 'text', true)
      }
      const kind = field === 'robot_avatar' ? 'image' : booleanFields.has(field) ? 'switch' : 'text'
      const row = diffRow(field, t(`fields.${field}`), left, right, kind)
      if (field.endsWith('model_config_id') && Number(current[field] || 0) !== Number(old[field] || 0)) row.changed = true
      return row
    })
  }
  const onlineLangs = new Map((online.lang_configs || []).map(item => [item.lang_key, item]))
  const historicalLangs = new Map((historical.lang_configs || []).map(item => [item.lang_key, item]))
  function robotSettings(snapshot, langs) {
    const cache = decode(snapshot.robot.cache_config)
    const zh = langs.get('zh-CN')
    const base = {
      ...snapshot.robot,
      group_id: snapshot.group_name || (Number(snapshot.robot.group_id) ? snapshot.robot.group_id : ''),
      cache_switch: cache?.cache_switch,
      cache_valid_time: cache?.valid_time,
      optimize_question_reasoning_effort: snapshot.robot.optimize_question_enable_thinking == null
        ? snapshot.robot.optimize_question_reasoning_effort
        : toReasoningEffort(snapshot.robot.optimize_question_enable_thinking, snapshot.robot.optimize_question_reasoning_effort),
      optimize_question_model_mode: Number(snapshot.robot.optimize_question_model_config_id) > 0 ? 'specify_model' : 'follow_robot'
    }
    if (zh) {
      for (const field of languageFields.split(' ')) {
        if (zh[field] !== undefined) base[field] = zh[field]
      }
    }
    return base
  }
  const current = robotSettings(online, onlineLangs)
  const old = robotSettings(historical, historicalLangs)
  const groups = activeSettings.map(([key, icon, fields]) => ({
    key, icon, label: t(appType === 2 && key === 'prompt_settings' ? 'persona' : key),
    rows: configRows(key === 'language' ? activeLanguageFields : fields, current, old)
  }))
  function referenceRows(key, currentItems, oldItems, format, idKey = 'id') {
    if (currentItems == null || oldItems == null) {
      return [diffRow(key, t(key), currentItems == null ? t('unrecorded') : currentItems.map(format).join('\n\n'),
        oldItems == null ? t('unrecorded') : oldItems.map(format).join('\n\n'), 'text', true)]
    }
    const left = new Map(currentItems.map(item => [String(item[idKey]), item]))
    const right = new Map(oldItems.map(item => [String(item[idKey]), item]))
    const ids = [...new Set([...left.keys(), ...right.keys()])].sort()
    return ids.map(id => diffRow(id, '', left.has(id) ? format(left.get(id)) : '', right.has(id) ? format(right.get(id)) : '', 'reference'))
  }
  const librariesGroup = groups.find(group => group.key === 'libraries')
  if (librariesGroup) {
    librariesGroup.rows = referenceRows('libraries', online.libraries || [], historical.libraries || [], item => item.library_name)
  }
  for (const [key, property, format, idKey] of [
    ['skills', 'workflows', item => [item.robot_name, item.robot_intro].filter(Boolean).join('\n')],
    ['variables', 'variables', item => {
      const options = decode(item.options)
      const type = t(`variable_types.${item.variable_type}`)
      const defaultValue = item.variable_type === 'select_one' && Array.isArray(options)
        ? options.find(option => option.key === item.default_value)?.label || item.default_value
        : item.variable_type === 'checkbox_switch' ? t(Number(item.default_value) === 1 ? 'enabled' : 'disabled') : item.default_value
      const rows = [`${item.variable_key}（${item.variable_name}） · ${type}`,
        `${t('required')}：${t(Number(item.must_input) === 1 ? 'yes' : 'no')}`,
        `${t('default_value')}：${defaultValue || '—'}`]
      if (['input_string', 'input_number'].includes(item.variable_type)) rows.push(`${t('max_length')}：${item.max_input_length}`)
      if (Array.isArray(options) && options.length) rows.push(`${t('options')}：${options.map(option => option.label).join(' / ')}`)
      return rows.join('\n')
    }, 'variable_key']
  ]) {
    const targetGroup = groups.find(group => group.key === key)
    if (targetGroup) {
      targetGroup.rows = referenceRows(key, online.references?.[property], historical.references?.[property], format, idKey)
    }
  }
  const languageIndex = groups.findIndex(group => group.key === 'language') + 1
  if (languageIndex > 0) {
    const languages = new Intl.DisplayNames([t('language_locale')], { type: 'language' })
    const languageGroups = [...new Set([...onlineLangs.keys(), ...historicalLangs.keys()])]
      .filter(lang => lang !== 'zh-CN')
      .map(lang => ({
        key: `language-${lang}`, icon: 'sys-promt', label: t('language_name', { name: languages.of(lang) }),
        rows: configRows(activeLanguageFields, onlineLangs.get(lang) ?? {}, historicalLangs.get(lang) ?? {})
      }))
    groups.splice(languageIndex, 0, ...languageGroups)
  }
  return groups
}

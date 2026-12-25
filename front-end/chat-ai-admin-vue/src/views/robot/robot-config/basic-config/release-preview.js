import { computed, reactive, shallowRef, watch, watchEffect } from 'vue'
import { resolveRobotDraft } from '@/utils/robot-draft'
import { useLocaleStore } from '@/stores/modules/locale'

const editFields = ['model_config_id', 'use_model', 'prompt', 'prompt_type', 'prompt_struct']
const comparisonOnly = ['group_id']
const asFormValue = value => value && typeof value === 'object' ? JSON.stringify(value) : String(value ?? '')

export function useRobotReleasePreview(getDraftRobot) {
  const selection = shallowRef(null)
  const edits = shallowRef({})
  const base = computed(() => {
    const draft = getDraftRobot() || {}
    if (!selection.value) return draft
    const { robot, lang_configs, references } = selection.value.historical
    const snapshot = Object.fromEntries(Object.entries(robot).filter(([key]) => !comparisonOnly.includes(key)))
    return resolveRobotDraft({ ...draft, previewVariables: references?.variables ?? [], has_draft: true, draft_data: {
      robot: snapshot, lang_configs, replace_lang_configs: true
    } }, true, useLocaleStore().getCurrentLocale.lang)
  })
  const previewRobot = computed(() => ({ ...base.value, ...edits.value }))
  const editParams = computed(() => Object.fromEntries(Object.entries(edits.value)
    .map(([key, value]) => [`preview_${key}`, asFormValue(value)])))
  const previewParams = computed(() => ({
    ...(selection.value ? { preview_version_id: selection.value.version.version_id } : { is_draft: 1 }),
    ...editParams.value
  }))

  function edit(patch) {
    const next = { ...edits.value }
    for (const key of editFields) {
      if (!(key in patch)) continue
      if (asFormValue(patch[key]) === asFormValue(base.value[key])) delete next[key]
      else next[key] = patch[key]
    }
    // The server validates a model id/name as one pair; do not send only the differing half.
    if ('model_config_id' in next || 'use_model' in next) {
      next.model_config_id = patch.model_config_id ?? next.model_config_id ?? base.value.model_config_id
      next.use_model = patch.use_model ?? next.use_model ?? base.value.use_model
    }
    edits.value = next
  }

  watch(() => [getDraftRobot()?.id, getDraftRobot()?.robot_key].join(':'), () => { selection.value = null; edits.value = {} }, { flush: 'sync' })
  watch(selection, () => { edits.value = {} }, { flush: 'sync' })
  return { selection, previewRobot, previewParams, editParams, edit, clearEdits: () => { edits.value = {} } }
}

export function useRobotReleaseSettings(getRobot, { selection, previewRobot }, actions, canEdit) {
  const robotInfo = reactive({})
  watchEffect(() => {
    const draft = getRobot()
    if (!selection.value) {
      Object.assign(robotInfo, draft)
      delete robotInfo.previewVariables
      return
    }
    const preview = previewRobot.value
    const fields = {}
    for (const key of Object.keys(selection.value.historical.robot)) {
      const value = comparisonOnly.includes(key) ? selection.value.historical.robot[key] : preview[key]
      if (key === 'prompt_struct' || key === 'cache_config') {
        fields[key] = typeof value === 'string' ? JSON.parse(value || '{}') : value
      } else if (key === 'welcomes' || key === 'unknown_question_prompt') {
        const config = typeof value === 'string' ? JSON.parse(value || '{}') : value
        fields[key] = { ...config, question: (config?.question || []).map(content => typeof content === 'string' ? { content } : content) }
      } else if (typeof draft[key] === 'number') {
        fields[key] = Number(value)
      } else if (typeof draft[key] === 'boolean') {
        fields[key] = String(value) === 'true'
      } else {
        fields[key] = value
      }
    }
    Object.assign(robotInfo, draft, fields, {
      robot_avatar_url: fields.robot_avatar ?? draft.robot_avatar_url,
      multi_lang_configs: preview.multi_lang_configs,
      previewVariables: preview.previewVariables
    })
  })
  return {
    robotInfo,
    selection,
    canEdit,
    requestEdit: resume => selection.value ? actions.value?.requestEdit(resume) : resume()
  }
}

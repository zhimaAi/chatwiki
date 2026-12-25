<template>
  <div class="draft-actions" v-bind="$attrs">
    <div class="version-status" aria-live="polite">
      <span class="version-badge" :class="versionTone">{{ versionLabel }}</span>
      <span class="version-note">{{ statusText }}</span>
    </div>
    <div class="version-actions">
      <a-button v-if="applied" :loading="!!action" :disabled="saving" @click="refreshApplied">{{ t('refresh') }}</a-button>
      <template v-else-if="canEdit">
        <a-button :disabled="locked" :loading="action === 'save'" @click="startSave(false)">{{ t('save_draft') }}</a-button>
        <a-button type="primary" :disabled="locked || !canPublishSelection" @click="startPublish">{{ basicT('btn_publish') }}</a-button>
      </template>
      <a-tooltip :title="t('history')">
        <a-button ref="historyButton" class="history-btn" :aria-label="t('history')" aria-haspopup="dialog" :aria-expanded="historyOpen" :disabled="!robotInfo.id || !!applied || locked" @click="openHistory">
          <template #icon><HistoryOutlined /></template>
        </a-button>
      </a-tooltip>
    </div>
  </div>

  <RobotReleaseHistory
    :key="identity" v-model:open="historyOpen" :robot-id="robotInfo.id" :settings-route="settingsRoute || route.name"
    :has-draft="hasDraft" :draft-time="robotInfo.draft_update_time" :selected-id="selectedId"
    :first-page="releasePage" :first-loading="loadingPage" :first-failed="pageFailed" :busy="locked"
    @reload="loadReleases" @select="selectVersion" @restore="item => ask('restore', item)" @after-open-change="restoreHistoryFocus"
  />

  <a-modal
    v-model:open="publishOpen" :title="basicT('btn_publish')" :ok-text="t('publish_now')" :cancel-text="basicT('btn_cancel')"
    :confirm-loading="action === 'publish'" :ok-button-props="{ disabled: locked || !canPublishVersion }"
    :mask-closable="false" :closable="!action" :keyboard="!action" :cancel-button-props="{ disabled: !!action }"
    centered @ok="publishNew"
  >
    <a-spin :spinning="loadingPage">
      <a-form layout="vertical">
        <a-form-item :label="t('version')" required>
          <div class="version-inputs">
            <span aria-hidden="true">v</span>
            <template v-for="(_, index) in versionParts" :key="index">
              <span v-if="index" aria-hidden="true">.</span>
              <a-input-number v-model:value="versionParts[index]" :min="0" :max="1000" :precision="0"
                :aria-label="t('version_part', { number: index + 1 })" :disabled="loadingPage || !!action" />
            </template>
          </div>
        </a-form-item>
        <a-form-item :label="t('description')" required>
          <a-textarea v-model:value="description" :auto-size="{ minRows: 4, maxRows: 7 }" :maxlength="500" show-count
            :aria-label="t('description')" :placeholder="t('description_placeholder')" :disabled="!!action" />
        </a-form-item>
      </a-form>
      <a-alert v-if="publishError" type="warning" show-icon :message="publishError" />
      <a-button v-if="pageFailed && !loadingPage" type="link" @click="loadReleases">{{ t('refresh') }}</a-button>
    </a-spin>
  </a-modal>

  <a-modal
    :open="!!confirmation" :title="confirmText.title" :ok-text="confirmText.label" :cancel-text="basicT('btn_cancel')"
    :confirm-loading="!!action" :ok-button-props="{ disabled: locked }"
    :mask-closable="false" :closable="!action" :keyboard="!action" :cancel-button-props="{ disabled: !!action }"
    destroy-on-close centered @ok="confirmAction" @cancel="confirmation = null"
  >
    <p class="confirm-description">{{ confirmText.description }}</p>
  </a-modal>
</template>

<script setup>
import { computed, nextTick, onBeforeUnmount, ref, shallowRef, watch } from 'vue'
import { message } from 'ant-design-vue'
import { HistoryOutlined } from '@ant-design/icons-vue'
import { useRoute } from 'vue-router'
import { useI18n } from '@/hooks/web/useI18n'
import { getRobotReleaseDetail, getRobotReleases, publishRobot, restoreRobotRelease, saveRobotPreviewDraft } from '@/api/robot'
import RobotReleaseHistory from './robot-release-history.vue'

defineOptions({ inheritAttrs: false })
const props = defineProps({
  robotInfo: { type: Object, required: true },
  selection: { type: Object, default: null },
  edits: { type: Object, default: () => ({}) },
  saving: Boolean,
  busy: Boolean,
  settingsRoute: String,
  refresh: { type: Function, required: true }
})
const emit = defineEmits(['update:busy', 'update:selection', 'saved', 'permissions'])
const { t } = useI18n('views.robot.robot-config.basic-config.release')
const { t: basicT } = useI18n('views.robot.robot-config.basic-config.index')
const route = useRoute()
const historyButton = ref(null)
const historyOpen = ref(false)
const publishOpen = ref(false)
const action = ref('')
const confirmation = shallowRef(null)
const applied = shallowRef(null)
const releasePage = shallowRef(null)
const loadingPage = ref(false)
const pageFailed = ref(false)
const versionParts = ref([null, null, null])
const description = ref('')
const identity = computed(() => `${props.robotInfo.id || ''}:${props.robotInfo.robot_key || ''}`)
const hasDraft = computed(() => String(props.robotInfo.has_draft) === 'true')
const dirty = computed(() => Object.keys(props.edits).length > 0)
const selectedId = computed(() => String(props.selection?.version.version_id || ''))
const isOnline = computed(() => !!selectedId.value && selectedId.value === String(releasePage.value?.online_version_id || ''))
const canEdit = computed(() => !!releasePage.value?.can_edit)
const locked = computed(() => props.saving || props.busy || !!action.value)
const canPublishSelection = computed(() => dirty.value || (selectedId.value ? !isOnline.value : hasDraft.value))
const versionTone = computed(() => props.selection ? isOnline.value ? 'is-online' : 'is-history' : 'is-draft')
const versionLabel = computed(() => props.selection
  ? t(isOnline.value ? 'online_label' : 'history_label', { version: props.selection.version.version })
  : t('draft'))
const statusText = computed(() => {
  if (applied.value) return t('refresh_after_write')
  if (dirty.value) return t('unsaved')
  if (props.selection) return t(isOnline.value ? 'live_settings' : 'preview_only')
  if (hasDraft.value) return t('unpublished')
  return releasePage.value?.online_version ? t('matches_online', { version: releasePage.value.online_version }) : t('unversioned')
})
const publishError = computed(() => {
  if (pageFailed.value) return t('load_failed')
  if (loadingPage.value) return ''
  if (!canEdit.value) return t('no_edit')
  const version = versionParts.value.join('.')
  return releasePage.value.versions.some(item => item.version === version) ? t('duplicate_version') : ''
})
const canPublishVersion = computed(() => !loadingPage.value && !publishError.value && description.value.trim() &&
  versionParts.value.every(value => Number.isInteger(value) && value >= 0 && value <= 1000))
const confirmText = computed(() => {
  if (!confirmation.value) return {}
  const { kind, target } = confirmation.value
  if (kind === 'edit') return {
    title: t('save_draft'), label: t('save_and_edit'),
    description: t(target.replace ? 'edit_overwrite_warning' : 'edit_warning')
  }
  return {
    title: t(`${kind}_title`, { version: target?.version }),
    label: t(kind === 'save' ? 'save_draft' : kind),
    description: t(`${kind}_warning`)
  }
})

let request = 0
let pageRead = 0
watch(identity, () => {
  request++
  pageRead++
  action.value = ''
  applied.value = null
  confirmation.value = null
  publishOpen.value = false
  historyOpen.value = false
  releasePage.value = null
  pageFailed.value = false
  loadingPage.value = false
  emit('update:busy', false)
  emit('permissions', false)
  if (props.robotInfo.id) void loadReleases()
}, { immediate: true })

async function loadReleases() {
  if (!props.robotInfo.id) return false
  const current = ++pageRead
  const source = identity.value
  loadingPage.value = true
  pageFailed.value = false
  try {
    const { data } = await getRobotReleases({ id: props.robotInfo.id })
    if (current !== pageRead || source !== identity.value) return false
    releasePage.value = data
    emit('permissions', data.can_edit)
    if (publishOpen.value) versionParts.value = data.next_version ? data.next_version.split('.').map(Number) : [null, null, null]
    return true
  } catch {
    if (current === pageRead) pageFailed.value = true
    return false
  } finally {
    if (current === pageRead) loadingPage.value = false
  }
}
function openHistory() {
  historyOpen.value = true
  if (!loadingPage.value) void loadReleases()
}
function restoreHistoryFocus(open) {
  if (!open && !confirmation.value && !publishOpen.value) historyButton.value?.focus()
}
function ask(kind, target = null, publishAfter = false) {
  if (!locked.value && !applied.value) confirmation.value = { kind, target, publishAfter }
}
async function selectVersion(item, confirmed = false) {
  if (locked.value || String(item?.version_id || '') === selectedId.value) return
  if (dirty.value && !confirmed) return ask('discard', item)
  if (!item) {
    emit('update:selection', null)
    historyOpen.value = false
    return
  }
  const current = ++request
  const source = identity.value
  action.value = 'select'
  emit('update:busy', true)
  try {
    const { data } = await getRobotReleaseDetail({ id: props.robotInfo.id, version_id: item.version_id })
    if (current !== request || source !== identity.value) return
    emit('update:selection', data)
    historyOpen.value = false
  } catch {
    // The API reports the error. Keep the previous preview and edits.
  } finally {
    if (current === request) {
      action.value = ''
      emit('update:busy', false)
    }
  }
}
function confirmAction() {
  const { kind, target, publishAfter } = confirmation.value || {}
  if (!kind || locked.value) return
  const id = props.robotInfo.id
  if (kind === 'discard') {
    confirmation.value = null
    return selectVersion(target, true)
  }
  if (kind === 'edit' && target.versionId === selectedId.value) return save(false, target.replace, target.resume)
  if (kind === 'save') return save(publishAfter, true)
  if (kind === 'rollback') return runWrite(kind, () => publishRobot({ id, version_id: target.version_id }))
  if (kind === 'restore') return runWrite(kind, () => restoreRobotRelease({ id, version_id: target.version_id }))
}
// Chat emits one patch per confirmed model/persona edit. History edits stay local until explicit save.
watch(() => props.edits, () => {
  if (!props.selection && dirty.value) void startSave(false)
}, { flush: 'post' })
function startSave(publishAfter) {
  if (locked.value || !canEdit.value) return
  if (selectedId.value && hasDraft.value) return ask('save', null, publishAfter)
  return save(publishAfter)
}
function requestEdit(resume) {
  if (!canEdit.value || !selectedId.value || confirmation.value || props.busy || action.value || applied.value) return
  confirmation.value = { kind: 'edit', target: { versionId: selectedId.value, replace: hasDraft.value, resume } }
}
defineExpose({ requestEdit })
function save(publishAfter, replace = false, resumeEdit) {
  return runWrite('save', () => saveRobotPreviewDraft({
    id: props.robotInfo.id, version_id: selectedId.value || undefined, replace_draft: replace ? 1 : undefined, ...props.edits
  }), publishAfter, resumeEdit)
}
function startPublish() {
  if (locked.value || !canEdit.value || !canPublishSelection.value) return
  if (dirty.value) return startSave(true)
  if (selectedId.value) return ask('rollback', props.selection.version)
  openPublish()
}
function openPublish() {
  description.value = ''
  versionParts.value = [null, null, null]
  publishOpen.value = true
  void loadReleases()
}
function publishNew() {
  if (!canPublishVersion.value) return
  return runWrite('publish', () => publishRobot({ id: props.robotInfo.id, version: versionParts.value.join('.'), version_desc: description.value.trim() }))
}

async function runWrite(kind, write, publishAfter = false, resumeEdit) {
  if (applied.value ? props.saving || action.value : locked.value || !canEdit.value) return
  const current = ++request
  const source = identity.value
  const isCurrent = () => current === request && source === identity.value
  action.value = kind
  emit('update:busy', true)
  let openAfter = false
  let editAfter
  try {
    if (!applied.value) {
      await write()
      if (!isCurrent()) return
      if (kind !== 'rollback' && !resumeEdit) emit('update:selection', null)
      emit('saved')
      confirmation.value = null
      historyOpen.value = false
      publishOpen.value = false
      applied.value = { kind, publishAfter, resumeEdit }
    }
    const refreshed = await props.refresh(props.robotInfo.id, props.robotInfo.robot_key, !!applied.value.resumeEdit)
    if (!isCurrent()) return
    const hasPage = refreshed !== false && await loadReleases()
    if (!isCurrent()) return
    if (!hasPage) {
      message.warning(t('refresh_after_write'))
      return
    }
    openAfter = applied.value.publishAfter
    editAfter = applied.value.resumeEdit
    if (editAfter) emit('update:selection', null)
    const success = { save: t('draft_saved'), rollback: t('rollback_success'), restore: t('restored'),
      publish: basicT('msg_publish_success') }
    message.success(success[kind])
    applied.value = null
  } catch {
    if (isCurrent() && applied.value) message.warning(t('refresh_after_write'))
  } finally {
    if (isCurrent()) {
      action.value = ''
      // A committed write must be read back before editing or publishing again.
      emit('update:busy', !!applied.value)
      if (openAfter) openPublish()
    }
  }
  if (editAfter) {
    // Wait for the draft props and the unlocked controls before resuming the original click.
    await nextTick()
    if (isCurrent() && canEdit.value) editAfter()
  }
}
function refreshApplied() {
  if (applied.value) return runWrite(applied.value.kind)
}
onBeforeUnmount(() => { request++; pageRead++; emit('update:busy', false) })
</script>

<style lang="less" scoped>
.draft-actions, .version-status, .version-actions { display: flex; align-items: center; flex-wrap: wrap; min-width: 0; gap: 6px 8px; }
.draft-actions { justify-content: flex-end; font-size: 13px; }
.version-status { gap: 4px 8px; }
.version-badge { padding: 2px 8px; border-radius: 6px; font-weight: 600; line-height: 20px; overflow-wrap: anywhere; }
.is-online { color: #11613a; background: #e5f6eb; }
.is-history { color: #174c9a; background: #eaf2ff; }
.is-draft { color: #70420d; background: #fff3dc; }
.version-note { color: var(--app-text-secondary, #595959); overflow-wrap: anywhere; }
.version-actions :deep(.ant-btn) { min-height: 32px; border-radius: 6px; }
.history-btn { width: 36px; padding-inline: 0; }
.version-inputs { display: flex; align-items: center; gap: 6px; }
.version-inputs :deep(.ant-input-number) { min-width: 0; flex: 0 1 84px; }
.confirm-description { margin: 0; color: var(--app-text-secondary, #595959); line-height: 1.6; overflow-wrap: anywhere; }
</style>

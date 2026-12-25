<template>
  <section class="release-compare">
    <header class="compare-title">
      <h1>{{ t('compare') }}</h1>
      <a-space>
        <a-tag color="red">{{ t('removed') }}</a-tag>
        <a-tag color="green">{{ t('added') }}</a-tag>
      </a-space>
    </header>
    <div class="compare-row compare-toolbar">
      <a-space>
        {{ t('current') }}
        <a-tag v-if="detail?.online_version" color="blue">v{{ detail.online_version }}</a-tag>
        <span v-else-if="detail" class="version-date">{{ t('missing_online') }}</span>
      </a-space>
      <a-space wrap>
        <a-select :value="selectedId" :aria-label="t('history')" :loading="listLoading" :options="options"
          :disabled="restoring" class="version-select" @change="selectVersion" />
        <a-button v-if="cursor || listFailed" type="link" :disabled="listLoading" @click="loadVersions">{{ t(listFailed ? 'refresh' : 'more') }}</a-button>
        <a-button v-if="detail?.can_edit" :disabled="loading || restoring" @click="restoreTarget = detail.version">{{ t('restore') }}</a-button>
      </a-space>
    </div>
    <a-spin :spinning="loading">
      <a-result v-if="failed" status="error" :title="t('load_failed')">
        <template #extra><a-button type="primary" @click="loadDetail">{{ t('refresh') }}</a-button></template>
      </a-result>
      <template v-else-if="detail">
        <div class="compare-row version-summary">
          <div class="version-info"><strong>{{ t('comparison_live') }}</strong><p>{{ t('live_settings') }}</p></div>
          <div class="version-info">
            <strong>{{ t('comparison_history') }} · v{{ detail.version.version }}</strong>
            <p class="compare-value">{{ detail.version.version_desc }}</p>
            <div class="version-date">{{ detail.version.publisher_name }} · {{ dayjs.unix(detail.version.create_time).format('YYYY-MM-DD HH:mm:ss') }}</div>
          </div>
        </div>
        <div v-for="group in groups" :key="group.key" class="compare-row section-pair">
          <EditBox v-for="(side, index) in ['online', 'historical']" :key="side" :title="group.label" :icon-name="group.icon" class="setting-card">
            <template #extra><span class="side-tag">
              <a-tag v-if="group.rows.some(row => row.changed)" :color="index ? 'red' : 'green'">{{ t('changed') }}</a-tag>
              <span>{{ t(index ? 'comparison_history' : 'comparison_live') }}</span>
            </span></template>
            <div v-if="!group.rows.length" class="empty-value">{{ t('not_configured') }}</div>
            <div v-for="row in group.rows" :key="row.key" class="setting-row" :class="{ 'reference-row': row.kind === 'reference' }">
              <div v-if="row.label" class="setting-label">{{ row.label }}</div>
              <div class="compare-value" :class="{ 'reference-value': row.kind === 'reference' }">
                <a-avatar v-if="row.kind === 'image' && row[side]" :src="row[side]" shape="square" :size="40" :class="row.changed ? ['image-diff', index ? 'removed' : 'added'] : ''" />
                <template v-else>
                  <a-switch v-if="row.kind === 'switch' && row[side]" :checked="row[side] === t('enabled')" disabled size="small" :aria-label="row.label" />
                  <template v-if="row[side + 'Parts'] && row[side]">
                    {{ row[side + 'Parts'][0] }}<mark v-if="row[side + 'Parts'][1]" :class="index ? 'removed' : 'added'">{{ row[side + 'Parts'][1] }}</mark>{{ row[side + 'Parts'][2] }}
                  </template>
                  <template v-else>{{ row[side] || (row.kind === 'reference' ? '—' : t('not_configured')) }}</template>
                </template>
              </div>
            </div>
          </EditBox>
        </div>
      </template>
    </a-spin>
    <a-modal :open="!!restoreTarget" :title="t('restore_title', { version: restoreTarget?.version })"
      :ok-text="t(restoreApplied ? 'refresh' : 'restore')" :confirm-loading="restoring"
      :cancel-button-props="{ disabled: restoreLocked }" :closable="!restoreLocked" :keyboard="!restoreLocked"
      :mask-closable="false" destroy-on-close centered @ok="restore" @cancel="restoreTarget = null">
      <a-alert :message="t(restoreApplied ? 'restore_refresh_failed' : 'restore_warning')" type="warning" show-icon />
    </a-modal>
  </section>
</template>

<script setup>
import { computed, onBeforeUnmount, ref, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { message } from 'ant-design-vue'
import dayjs from 'dayjs'
import { getRobotReleaseDetail, getRobotReleases, restoreRobotRelease } from '@/api/robot'
import { useI18n } from '@/hooks/web/useI18n'
import { getCustomerServiceLocation } from '@/views/customer-service/navigation'
import EditBox from './components/edit-box.vue'
import { compareRobotReleases } from './release-comparison'

const { t } = useI18n('views.robot.robot-config.basic-config.release')
const route = useRoute()
const router = useRouter()
const robotId = computed(() => String(route.query.id || ''))
const selectedId = computed(() => String(route.query.version_id || ''))
const detail = ref(null)
const versions = ref([])
const cursor = ref('')
const loading = ref(false)
const failed = ref(false)
const listLoading = ref(false)
const listFailed = ref(false)
const restoreTarget = ref(null)
const restoring = ref(false)
const restoreApplied = ref(false)
const restoreLocked = computed(() => restoring.value || restoreApplied.value)
let listRead = 0
let detailRead = 0

const groups = computed(() => detail.value ? compareRobotReleases(detail.value.online, detail.value.historical, t, { applicationType: detail.value.application_type }) : [])
const options = computed(() => {
  const items = versions.value
  const current = detail.value?.version
  return (current && !items.some(item => item.version_id === current.version_id) ? [current, ...items] : items)
    .map(item => ({ value: item.version_id, label: `v${item.version}${String(item.version_id) === String(detail.value?.online_version_id) ? ` · ${t('online')}` : ''}` }))
})

watch(robotId, () => {
  listRead++
  versions.value = []
  cursor.value = ''
  listLoading.value = false
  loadVersions()
}, { immediate: true })
watch([robotId, selectedId], () => {
  restoreTarget.value = null
  restoreApplied.value = false
  restoring.value = false
  loadDetail()
}, { immediate: true })
onBeforeUnmount(() => { listRead++; detailRead++ })

async function loadVersions() {
  if (listLoading.value) return
  const current = ++listRead
  listLoading.value = true
  listFailed.value = false
  try {
    const { data } = await getRobotReleases({ id: robotId.value, before_id: cursor.value || undefined })
    if (current !== listRead) return
    versions.value.push(...data.versions)
    cursor.value = data.next_before_id
  } catch {
    if (current === listRead) listFailed.value = true
  } finally {
    if (current === listRead) listLoading.value = false
  }
}

async function loadDetail() {
  const current = ++detailRead
  detail.value = null
  failed.value = false
  loading.value = true
  try {
    const { data } = await getRobotReleaseDetail({ id: robotId.value, version_id: selectedId.value })
    if (current === detailRead) detail.value = data
  } catch {
    if (current === detailRead) failed.value = true
  } finally {
    if (current === detailRead) loading.value = false
  }
}

function selectVersion(id) {
  router.replace({ query: { ...route.query, version_id: id } })
}

async function restore() {
  if (!detail.value?.can_edit || !restoreTarget.value || restoring.value) return
  const read = detailRead
  const id = robotId.value
  const snapshot = detail.value
  const source = route.query.settings
  restoring.value = true
  try {
    if (!restoreApplied.value) {
      await restoreRobotRelease({ id, version_id: restoreTarget.value.version_id })
      if (read !== detailRead) return
      restoreApplied.value = true
      message.success(t('restored'))
    }
    const agent = Number(snapshot.application_type) === 2
    const workspace = getCustomerServiceLocation({ id, robot_key: snapshot.robot_key, application_type: snapshot.application_type }, 'basic-settings')
    if (source === workspace.name) {
      await router.replace(workspace)
    } else if (agent && source !== 'basicConfig') {
      await router.replace({ name: 'clawbotSettings', query: { id, robot_key: snapshot.robot_key, menu: 'basic' } })
    } else {
      await router.replace({ name: 'basicConfig', query: { id, robot_key: snapshot.robot_key } })
    }
  } catch {
    // The request layer reports write errors; a successful write can retry navigation without restoring twice.
  } finally {
    if (read === detailRead) restoring.value = false
  }
}
</script>

<style lang="less" scoped>
.release-compare { flex: 1; min-height: 0; overflow-y: auto; box-sizing: border-box; padding: clamp(12px, 2.5vw, 24px); background: var(--app-bg-container, #fff); }
.compare-title { display: flex; align-items: center; justify-content: space-between; flex-wrap: wrap; gap: 8px 16px; margin-bottom: 12px; h1 { margin: 0; font-size: 20px; } }
.compare-row { display: grid; grid-template-columns: repeat(2, minmax(0, 1fr)); gap: 24px; }
.compare-toolbar { position: sticky; top: 0; z-index: 2; align-items: center; padding: 8px 0; background: var(--app-bg-container, #fff); border-bottom: 1px solid #f0f0f0; font-weight: 600; }
.version-select { min-width: 128px; }
.version-summary { margin: 16px 0 24px; }
.version-info { min-width: 0; padding: 10px 12px; border: 1px solid #e5e9ef; border-radius: 8px; color: #595959; line-height: 22px; }
.version-info p { margin: 4px 0 0; }
.version-date { margin-top: 4px; color: #595959; overflow-wrap: anywhere; }
.side-tag { display: flex; gap: 4px; align-items: center; flex-wrap: wrap; color: #595959; font-size: 12px; }
.section-pair { margin-bottom: 16px; align-items: stretch; }
.setting-card { min-width: 0; }
.setting-row { display: flex; flex-wrap: wrap; align-items: flex-start; gap: 4px 12px; padding: 6px 0; line-height: 22px; }
.setting-label { flex: 0 0 140px; color: #595959; }
.compare-value { flex: 1; min-width: 0; color: #262626; white-space: pre-wrap; overflow-wrap: anywhere; }
.compare-value :deep(.ant-switch) { margin-right: 8px; }
.reference-row { display: block; }
.reference-value { padding: 8px 12px; border: 1px solid #d9d9d9; border-radius: 6px; background: #fff; }
.empty-value { color: #8c8c8c; line-height: 22px; }
.added { background: #f6ffed; color: #237804; }
.removed { background: #fff1f0; color: #a8071a; }
.image-diff { outline: 2px solid currentColor; }
@media (max-width: 900px) {
  .release-compare { padding: 16px; }
  .compare-row { gap: 12px; }
  .setting-label { flex-basis: 100%; }
}
@media (max-width: 640px) {
  .compare-row { grid-template-columns: minmax(0, 1fr); }
  .compare-toolbar { position: static; }
  .section-pair { margin-bottom: 24px; }
}
</style>

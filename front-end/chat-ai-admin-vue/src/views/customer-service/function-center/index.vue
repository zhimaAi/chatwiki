<template>
  <section class="function-page" :class="{ 'robot-function-page': !isAgent }">
    <CustomerPageHeader
      ref="pageHeader" :title="pageTitle" :back="pane !== 'home'" :back-label="t('back')" @back="backToCenter"
      :tabs="!isAgent && pane === 'home' ? tabs : []" :active-key="activeTab" :tab-label="t('function_center')"
      segmented @change="selectTab"
    />
    <div ref="content" class="content" :class="{ 'home-content': pane === 'home', 'feature-detail': activeFeature && activeFeature !== 'rate' }">
      <div v-show="pane === 'rate' && (isAgent || canEditRobot)" class="rate-pane"><RateLimit :robot-key="robotKey" embedded @status-change="rateError = $event.error" /></div>
      <div v-if="isAgent" v-show="pane === 'e2b'" class="rate-pane"><E2bSetting ref="e2b" @status-change="e2bStatus = $event" /></div>
      <InvokeLogs v-if="!isAgent && pane === 'logs' && selected" :key="selected.id" :robot-id="selected.id" :robot-key="selected.robot_key" />
      <a-result v-else-if="activeFeature && !canEditRobot" status="403" :title="t('feature_no_permission')" />
      <template v-else-if="activeFeature && activeFeature !== 'rate'">
        <a-alert v-if="activeCard.robot && featureStatus(activeCard).error" type="error" :message="t('load_failed')" show-icon>
          <template #action><a-button type="link" @click="loadAbility(activeCard)">{{ t('retry') }}</a-button></template>
        </a-alert>
        <a-spin v-else-if="activeCard.robot && !featureStatus(activeCard).ready" />
        <router-view v-else />
      </template>
      <div v-else-if="!isAgent && pane === 'home' && activeTab === 'features'" class="function-home" role="tabpanel" aria-labelledby="robot-features-tab">
        <a-alert v-if="rateError" type="error" :message="rateError" show-icon />
        <a-alert v-if="abilityLoadFailed" type="error" :message="t('load_failed')" show-icon>
          <template #action><a-button type="link" @click="loadAbilities">{{ t('retry') }}</a-button></template>
        </a-alert>
        <div class="cards feature-cards">
          <article v-for="feature in features" :key="feature.key" class="robot-feature-card">
            <span class="robot-feature-icon" :style="{ background: feature.color }" aria-hidden="true">
              <component :is="feature.icon" />
            </span>
            <h2><router-link class="feature-link" :data-feature="feature.key" :to="featureLocation(feature.key)">{{ t(feature.title) }}</router-link></h2>
            <p>{{ t(`${feature.title}_desc`) }}</p>
            <ul v-if="feature.channels" class="feature-channels" role="list">
              <li v-for="channel in feature.channels" :key="channel"><CheckOutlined aria-hidden="true" />{{ t(channel) }}</li>
            </ul>
            <a-switch v-if="feature.key !== 'rate'" class="robot-feature-switch"
              :checked="featureStatus(feature).enabled" :loading="featureStatus(feature).loading"
              :disabled="!canEditRobot || !featureStatus(feature).ready || featureStatus(feature).loading"
              :aria-label="t(feature.title)" :checked-children="t('feature_on')" :un-checked-children="t('feature_off')"
              @change="checked => changeFeature(feature, checked)"
            />
          </article>
        </div>
      </div>
      <div v-else-if="pane === 'home'" class="function-home" :role="isAgent ? undefined : 'tabpanel'" :aria-labelledby="isAgent ? undefined : 'robot-workflows-tab'">
        <div v-if="!isAgent" class="workflow-tip">
          <img :src="icons.info" alt="" /><p>{{ t('workflow_tip') }}</p>
          <a-dropdown :trigger="['click']"><a-button type="primary" class="add-workflow"><img :src="icons.add" alt="" />{{ t('add_workflow') }}</a-button>
            <template #overlay><a-menu><a-menu-item key="create" @click="creator?.open(1)">{{ t('create_workflow') }}</a-menu-item><a-menu-item key="import" @click="importer?.open()">{{ t('import_csl') }}</a-menu-item></a-menu></template>
          </a-dropdown>
        </div>
        <a-alert v-if="error" type="error" :message="error" show-icon><template #action><a @click="load">{{ t('retry') }}</a></template></a-alert>
        <a-alert v-if="isAgent && rateError" class="rate-error" type="error" :message="rateError" show-icon><template #action><a @click="localPane = 'rate'">{{ t('view') }}</a></template></a-alert>
        <a-alert v-if="isAgent && e2bStatus.error" type="error" :message="e2bStatus.error" show-icon><template #action><a @click="e2b?.reload()">{{ t('retry') }}</a></template></a-alert>
        <a-spin :spinning="loading">
          <div class="cards">
            <template v-for="feature in isAgent ? ['rate', 'e2b'] : []" :key="feature">
            <article v-if="feature === 'rate'" class="function-card rate-card" role="button" tabindex="0" @click="localPane = 'rate'" @keydown.enter.self="localPane = 'rate'" @keydown.space.self.prevent="localPane = 'rate'">
              <span class="feature-icon rate-icon"><img :src="icons.rate" alt="" /></span>
              <h3>{{ t('rate_limit') }}</h3><p :title="t('rate_limit_desc')">{{ t('rate_limit_desc') }}</p>
            </article>
            <article v-else class="function-card e2b-card" role="button" tabindex="0" @click="localPane = 'e2b'" @keydown.enter.self="localPane = 'e2b'" @keydown.space.self.prevent="localPane = 'e2b'">
              <div class="card-controls" @click.stop @keydown.stop>
                <a-button type="text" :aria-label="t('e2b_settings')" @click="localPane = 'e2b'">···</a-button>
                <a-switch :checked="e2bStatus.enabled" :loading="e2bStatus.loading" :disabled="!e2bStatus.ready || e2bStatus.loading" :aria-label="t('e2b_settings')" @change="e2b?.toggle()" />
              </div>
              <span class="feature-icon e2b-icon"><svg-icon name="e2b-settings" /></span>
              <h3>{{ t('e2b_settings') }}</h3><p :title="t('e2b_description')">{{ t('e2b_description') }}</p>
            </article>
            </template>
            <article v-for="item in workflows" :key="item.id" class="workflow-card" :class="[isAgent ? 'function-card' : 'robot-feature-card', { active: isAssociated(item.id) }]" role="button" tabindex="0" @click="openWorkflow(item)" @keydown.enter.self="openWorkflow(item)" @keydown.space.self.prevent="openWorkflow(item)">
              <div class="card-controls" @click.stop @keydown.stop>
                <a-dropdown :trigger="['click']" placement="bottomRight" :open="openWorkflowMenuId === String(item.id)" @open-change="open => updateWorkflowMenu(item.id, open)"><a-button type="text" class="more-button" :class="{ 'is-open': openWorkflowMenuId === String(item.id) }" :loading="editingId === String(item.id)" :aria-label="t('workflow_more')"><img :src="openWorkflowMenuId === String(item.id) ? icons.moreActive : icons.more" alt="" /></a-button><template #overlay><a-menu class="workflow-actions" @click="({ key }) => action(key, item)">
                <a-menu-item v-for="entry in workflowActions" :key="entry.key"><span class="workflow-menu-item"><span class="menu-icon"><img :src="entry.icon" alt="" /></span><span>{{ t(entry.label) }}</span></span></a-menu-item>
                </a-menu></template></a-dropdown>
                <a-switch
                  :checked="isAssociated(item.id)" :loading="linkingId === String(item.id)" :disabled="!!linkingId || loading"
                  :checked-children="isAgent ? undefined : t('feature_on')" :un-checked-children="isAgent ? undefined : t('feature_off')"
                  :aria-label="t('workflow_association', { name: item.robot_name })" @change="checked => toggleWorkflow(item, checked)"
                />
              </div>
              <a-avatar class="workflow-icon" :class="isAgent ? 'feature-icon' : 'robot-feature-icon'" :size="isAgent ? 40 : 42" shape="square" :src="item.robot_avatar || item.robot_avatar_url"><template #icon><img :src="icons.workflow" alt="" /></template></a-avatar>
              <h3><span class="workflow-title" :title="item.robot_name">{{ item.robot_name }}</span><span class="workflow-badge">{{ t('custom_workflow') }}</span></h3>
              <p :title="item.robot_intro || '—'">{{ item.robot_intro || '—' }}</p>
            </article>
          </div>
          <a-empty v-if="!isAgent && !loading && !error && !workflows.length" :description="t('empty_workflows')" />
        </a-spin>
      </div>
    </div>
    <AddRobotAlert v-if="!isAgent" ref="creator" create-redirect="none" @ok="created" @edit-robot="load" />
    <ImportCsl v-if="!isAgent" ref="importer" :application-type="1" @ok="imported" />
    <ExportModal v-if="!isAgent" ref="exporter" @ok="exportWorkflow" />
  </section>
</template>

<script setup>
import { computed, inject, nextTick, onBeforeUnmount, ref, watch } from 'vue'
import CustomerPageHeader from '../components/page-header.vue'
import { useRoute, useRouter } from 'vue-router'
import { Modal, message } from 'ant-design-vue'
import { AppstoreAddOutlined, CheckOutlined, CommentOutlined, FundOutlined, MenuOutlined, MessageOutlined, SendOutlined, StarOutlined, TransactionOutlined } from '@ant-design/icons-vue'
import { useI18n } from '@/hooks/web/useI18n'
import { getRobotList, getRobotInfo, robotCopy, deleteRobot, relationWorkFlow } from '@/api/robot'
import { getRobotSpecifyAbilityConfig, getSpecifyAbilityConfig, saveRobotAbilitySwitchStatus, saveUserAbility } from '@/api/explore'
import { useRobotStore } from '@/stores/modules/robot'
import { getRobotPermission } from '@/utils/permission'
import { useOpenUrlWithToken } from '@/hooks/web/useOpenUrlWithToken'
import AddRobotAlert from '@/views/robot/robot-list/components/add-robot-alert.vue'
import ImportCsl from '@/views/robot/robot-list/components/import-csl-alert.vue'
import ExportModal from '@/views/robot/robot-list/components/workflow-export-modal.vue'
import E2bSetting from '@/views/clawbot/settings/components/e2b-setting.vue'
import RateLimit from '@/views/robot/robot-config/rate-limit/index.vue'
import InvokeLogs from '@/views/robot/robot-config/invoke-logs/index.vue'
import { pickCustomerServiceRobotQuery } from '../navigation'
import infoIcon from '@/assets/img/customer-service/function-center/info.svg'
import addIcon from '@/assets/img/customer-service/function-center/add.svg'
import rateIcon from '@/assets/img/customer-service/function-center/rate.svg'
import workflowIcon from '@/assets/img/customer-service/function-center/workflow.svg'
import moreIcon from '@/assets/img/customer-service/knowledge-base/more.svg'
import moreActiveIcon from '@/assets/img/customer-service/function-center/more-active.svg'
import editIcon from '@/assets/img/customer-service/function-center/edit.svg'
import logsIcon from '@/assets/img/customer-service/function-center/logs.svg'
import copyIcon from '@/assets/img/customer-service/function-center/copy.svg'
import exportIcon from '@/assets/img/customer-service/function-center/export.svg'
import deleteIcon from '@/assets/img/customer-service/function-center/delete.svg'
const icons = { info: infoIcon, add: addIcon, rate: rateIcon, workflow: workflowIcon, more: moreIcon, moreActive: moreActiveIcon }
const workflowActions = [
  { key: 'edit', label: 'edit', icon: editIcon },
  { key: 'logs', label: 'invoke_logs', icon: logsIcon },
  { key: 'copy', label: 'copy', icon: copyIcon },
  { key: 'export', label: 'export_csl', icon: exportIcon },
  { key: 'delete', label: 'delete', icon: deleteIcon }
]
const { t } = useI18n('views.customer-service.index')
const router = useRouter()
const { openUrlWithToken } = useOpenUrlWithToken()
const context = inject('customerRobotContext')
const robotId = context.robotInfo.id
const robotKey = String(context.robotInfo.robot_key)
const route = useRoute()
const isAgent = Number(context.robotInfo.application_type) === 2
const localPane = ref(isAgent && ['rate', 'e2b'].includes(route.query.pane) ? route.query.pane : 'home')
const activeTab = ref('features')
const content = ref(null)
const pageHeader = ref(null)
const tabs = computed(() => [
  { key: 'features', label: t('function_center'), id: 'robot-features-tab' },
  { key: 'workflows', label: t('custom_workflow'), id: 'robot-workflows-tab' }
])
const activeFeature = computed(() => isAgent ? '' : route.meta.robotFunction)
const pane = computed(() => activeFeature.value || localPane.value)
const channels = ['feature_official_account', 'feature_wechat_service', 'feature_webapp', 'feature_feishu', 'feature_dingtalk']
const verified = ['feature_verified_accounts']
const features = [
  { key: 'rate', title: 'rate_limit', icon: FundOutlined, color: '#444647' },
  { key: 'auto-reply', title: 'feature_auto_reply', icon: MessageOutlined, color: '#ec0b73', ability: 'robot_auto_reply', robot: true, channels },
  { key: 'payment', title: 'feature_payment', icon: TransactionOutlined, color: '#e67d00', ability: 'robot_payment', robot: true, channels: [channels[0]] },
  { key: 'smart-menu', title: 'feature_smart_menu', icon: AppstoreAddOutlined, color: '#0069f5', ability: 'robot_smart_menu', robot: true, channels },
  { key: 'subscribe-reply', title: 'feature_subscribe_reply', icon: CommentOutlined, color: '#00a95e', ability: 'robot_subscribe_reply', channels: verified },
  { key: 'custom-menu', title: 'feature_custom_menu', icon: MenuOutlined, color: '#00a95e', ability: 'official_custom_menu', channels: verified },
  { key: 'article-group-send', title: 'feature_article_group_send', icon: SendOutlined, color: '#00a95e', ability: 'official_account_batch_send', channels: verified },
  { key: 'ai-comment', title: 'feature_ai_comment', icon: StarOutlined, color: '#00a95e', ability: 'official_account_ai_comment', channels: verified }
]
const activeCard = computed(() => features.find(feature => feature.key === pane.value))
const pageTitle = computed(() => t(activeCard.value?.title || ({
  logs: 'invoke_logs',
  e2b: 'e2b_settings',
  home: 'function_center'
})[pane.value]))
const canEditRobot = computed(() => Number(getRobotPermission(robotId)) >= 2)
const robotStore = useRobotStore()
const abilityStatuses = ref({})
const abilityLoadFailed = computed(() => Object.values(abilityStatuses.value).some(status => status.error))
const e2b = ref(null)
const e2bStatus = ref({ ready: false, enabled: false, loading: true, error: '' })
const selected = ref(null)
const workflows = ref([])
const loading = ref(false)
const error = ref('')
const creator = ref(null)
const importer = ref(null)
const exporter = ref(null)
const rateError = ref('')
const linkingId = ref('')
const editingId = ref('')
const openWorkflowMenuId = ref('')
const associatedIds = computed(() => String(context.robotInfo.work_flow_ids || '').split(',').filter(Boolean))
const isAssociated = id => associatedIds.value.includes(String(id))
let sequence = 0
let editSequence = 0
let alive = true

const centerPath = '/customer-service/function-center'
const robotQuery = pickCustomerServiceRobotQuery({ id: robotId, robot_key: robotKey })
const featureLocation = key => ({ path: `${centerPath}/${key}`, query: robotQuery })

function backToCenter() {
  if (!activeFeature.value) {
    localPane.value = 'home'
    return
  }
  const legacyName = route.meta.legacyFunctionName
  const { state } = router.options.history
  const isPaymentGuide = legacyName === 'appChargingGuide'
  const fromPaymentSettings = isPaymentGuide && state.paymentGuideFromSettings
  const query = {
    ...(fromPaymentSettings ? route.query : {}),
    ...robotQuery,
    ...(legacyName === 'addReply' ? { active_key: 'received', rule_type: route.query.rule_type } : {}),
    ...(legacyName === 'exploreSubscribeReplyAddRule' ? { subscribe_rule_type: route.query.subscribe_rule_type } : {})
  }
  const path = isPaymentGuide && !fromPaymentSettings ? centerPath : route.meta.functionBack
  const destination = { path, query }
  if (state.back === router.resolve(destination).fullPath) return router.back()
  return router.replace(destination)
}

function selectTab(key) {
  activeTab.value = key
  openWorkflowMenuId.value = ''
  content.value.scrollTop = 0
}

function featureStatus(feature) {
  return abilityStatuses.value[feature.key] || { ready: false, enabled: false, loading: false }
}

async function loadAbility(feature) {
  if (featureStatus(feature).loading) return
  const state = { ...featureStatus(feature), loading: true, error: false }
  abilityStatuses.value[feature.key] = state
  try {
    const ability_type = feature.ability
    const response = feature.robot
      ? await getRobotSpecifyAbilityConfig({ robot_id: robotId, ability_type })
      : await getSpecifyAbilityConfig({ ability_type })
    if (!alive) return
    const config = feature.robot ? response.data.robot_config : response.data.user_config
    const enabled = String(config?.switch_status) === '1'
    switch (feature.key) {
      case 'auto-reply':
        robotStore.setKeywordReplySwitchStatus(config?.switch_status)
        robotStore.setKeywordReplyAiReplyStatus(config?.ai_reply_status)
        break
      case 'payment':
        robotStore.setPaymentSwitchStatus(config?.switch_status)
        break
      case 'smart-menu':
        robotStore.setSmartMenuSwitchStatus(config?.switch_status)
        break
    }
    abilityStatuses.value[feature.key] = { enabled, ready: true, loading: false }
  } catch {
    if (alive) abilityStatuses.value[feature.key] = { ...state, ready: false, loading: false, error: true }
  }
}

function loadAbilities() {
  for (const feature of features) {
    if (feature.ability && !featureStatus(feature).ready) void loadAbility(feature)
  }
}

async function changeFeature(feature, checked) {
  if (!canEditRobot.value || featureStatus(feature).loading || !featureStatus(feature).ready) return

  const previous = featureStatus(feature)
  abilityStatuses.value[feature.key] = { ...previous, loading: true }
  const restore = () => { if (alive) abilityStatuses.value[feature.key] = previous }
  async function save() {
    if (!alive || !canEditRobot.value) { restore(); return }
    const params = { ability_type: feature.ability, switch_status: checked ? 1 : 0 }
    try {
      if (feature.robot) await saveRobotAbilitySwitchStatus({ ...params, robot_id: robotId })
      else await saveUserAbility(params)
      if (!alive) return
      restore()
      await loadAbility(feature)
      if (alive) message.success(t('operation_success'))
    } catch { restore() }
  }
  if (checked) return save()
  Modal.confirm({
    title: t('feature_confirm_disable', { name: t(feature.title) }),
    content: feature.robot ? undefined : t('feature_account_scope'),
    onOk: save,
    onCancel: restore
  })
}

async function load() {
  const version = ++sequence
  loading.value = true
  error.value = ''
  try {
    const response = await getRobotList({ application_type: 1 })
    if (alive && version === sequence) workflows.value = (response.data || []).filter(item => Number(item.application_type) === 1)
  } catch (err) { if (alive && version === sequence) error.value = err.message || t('load_failed') }
  finally { if (alive && version === sequence) loading.value = false }
}
function openWorkflow(item, showTips = false) {
  if (!item?.id || !item.robot_key) { message.error(t('invalid_robot')); return }
  const query = { id: item.id, robot_key: item.robot_key, source: 'customer-service', ...(showTips ? { show_tips: 1 } : {}) }
  window.open(router.resolve({ path: '/robot/config/workflow', query }).href, '_blank', 'noopener,noreferrer')
}
function created(item) { if (!alive) return; void load(); openWorkflow(item, true) }
function imported(item) { if (!alive) return; void load(); openWorkflow(item) }
async function toggleWorkflow(item, checked) {
  if (!alive || linkingId.value || loading.value) return
  linkingId.value = String(item.id)
  try {
    await context.waitForSave()
    if (!alive) return
    await context.refreshRobot()
    if (!alive || isAssociated(item.id) === checked) return
    const ids = checked ? [...associatedIds.value, String(item.id)] : associatedIds.value.filter(id => id !== String(item.id))
    const params = { id: robotId, work_flow_ids: [...new Set(ids)].join(',') }
    // 使用配置保存队列及详情刷新，避免后续全量配置保存覆盖工作流关联。
    const success = await context.saveAction(() => relationWorkFlow(params))
    if (alive && success) message.success(t('operation_success'))
  } catch (err) { if (alive) message.error(err.message || t('save_failed')) }
  finally { if (alive) linkingId.value = '' }
}
function exportWorkflow(item, options = {}) {
  const query = new URLSearchParams({ ...options, id: item.id })
  openUrlWithToken(`${import.meta.env.VITE_BASE_API_URL || ''}/manage/robotExport?${query}`)
}
async function editWorkflow(item) {
  const version = ++editSequence
  editingId.value = String(item.id)
  try {
    // 列表不返回 en_name，编辑时单独读工作流详情，不能借用当前客服 Store。
    const response = await getRobotInfo({ id: item.id })
    if (!alive || version !== editSequence) return
    const info = response.data
    if (String(info?.id) !== String(item.id) || info.robot_key !== item.robot_key || Number(info.application_type) !== 1) throw new Error(t('invalid_robot'))
    await creator.value.open(1, true, info)
  } catch (err) { if (alive && version === editSequence) message.error(err.message || t('load_failed')) }
  finally { if (alive && version === editSequence) editingId.value = '' }
}
function updateWorkflowMenu(id, open) {
  if (open) openWorkflowMenuId.value = String(id)
  else if (openWorkflowMenuId.value === String(id)) openWorkflowMenuId.value = ''
}
function action(key, item) {
  openWorkflowMenuId.value = ''
  if (key === 'edit') return editWorkflow(item)
  if (key === 'logs') { selected.value = item; localPane.value = 'logs'; return }
  if (key === 'export') return exporter.value.handle(item)
  if (!['delete', 'copy'].includes(key)) return
  Modal.confirm({ title: t(key === 'delete' ? 'confirm_delete_workflow' : 'confirm_copy_workflow', { name: item.robot_name }), okType: key === 'delete' ? 'danger' : 'primary',
    onOk: async () => {
      if (!alive) return
      await (key === 'delete' ? deleteRobot({ id: item.id }) : robotCopy({ id: item.id }))
      if (alive) { message.success(t('operation_success')); await load() }
    }
  })
}
if (!isAgent) {
  watch(canEditRobot, allowed => { if (allowed) loadAbilities() }, { immediate: true })
  watch(activeFeature, async (key, previous) => {
    const exited = features.find(feature => feature.key === previous)
    if (canEditRobot.value && exited?.ability) void loadAbility(exited)
    await nextTick()
    if (!alive) return
    content.value.scrollTop = 0
    if (key) {
      activeTab.value = 'features'
      pageHeader.value?.focusBack()
    } else if (previous) {
      content.value.querySelector(`[data-feature="${previous}"]`)?.focus()
    }
  })
  void load()
}
onBeforeUnmount(() => { alive = false; sequence++ })
</script>
<style lang="less" scoped>
.function-page { flex: 1; min-height: 0; display: flex; flex-direction: column; margin: 8px 8px 8px 0; overflow: hidden; border-radius: 12px; background: #fff; }
.content { flex: 1; min-height: 0; overflow: auto; padding: 20px 24px; }
.home-content { padding: 32px; }
.function-home { display: flex; flex-direction: column; gap: 24px; min-width: 0; container-type: inline-size; }
.e2b-icon { background: #00bf8f; color: #fff; font-size: 24px; }
.rate-pane { height: 100%; }
.workflow-tip {
  display: flex; flex-wrap: wrap; align-items: center; gap: 12px; padding: 12px 16px; border-radius: 8px; background: #edf3ff;
  img { flex-shrink: 0; }
  p { margin: 0; color: #363636; font-size: 14px; line-height: 24px; }
  .add-workflow { margin-inline-start: auto; }
}
.robot-function-page :deep(.customer-page-header) { height: 60px; background: #fafafa; }
.robot-function-page :deep(.customer-page-header h1) { font-size: 20px; font-weight: 600; }
.robot-function-page .home-content { padding-block: 20px; }
.feature-detail { padding: 12px 0 0; }
.feature-detail :deep(.breadcrumb-wrap > .svg-action),
.feature-detail :deep(.breadcrumb-wrap > .breadcrumb-title),
.feature-detail :deep(.subManage-edit > .subManage-breadcrumb) { display: none; }
.feature-detail :deep(.breadcrumb-wrap) { border-bottom: 0; }
.feature-detail :deep(.breadcrumb-wrap:has(> .breadcrumb-title):not(:has(> .ant-switch))) { display: none; }
.feature-cards { gap: 16px; }
.robot-feature-card {
  position: relative; display: flex; flex-direction: column; align-items: flex-start; gap: 10px;
  min-inline-size: 0; min-block-size: 199px; padding: 18px; border: 1px solid #e3e4e6;
  border-radius: 14px; background: #fff;
  &:hover { border-color: #1677ff; }
  &:has(.feature-link:focus-visible) { outline: 2px solid #146ef5; outline-offset: 2px; }
  h2, h3 { margin: 3px 0 0; font-size: 16px; line-height: 24px; font-weight: 600; }
  p { margin: 0 0 2px; color: #686c75; font-size: 14px; line-height: 21px; overflow-wrap: anywhere; }
}
.feature-link {
  color: #22252a;
  &::after { content: ''; position: absolute; inset: 0; border-radius: 14px; }
}
.robot-feature-icon {
  display: grid; place-items: center; inline-size: 42px; block-size: 42px;
  border-radius: 11px; color: #fff; font-size: 22px;
}
.robot-feature-card.workflow-card {
  cursor: pointer;
  .workflow-icon { border: 0; }
  .card-controls { height: 22px; }
  &:focus-visible { outline: 2px solid #146ef5; outline-offset: 2px; }
  h3 { display: flex; align-items: center; gap: 8px; max-inline-size: 100%; color: #22252a; }
  p { display: -webkit-box; -webkit-box-orient: vertical; -webkit-line-clamp: 2; overflow: hidden; }
}
.robot-feature-switch, .robot-feature-card .card-controls { position: absolute; z-index: 1; inset-block-start: 18px; inset-inline-end: 18px; }
.feature-channels {
  display: flex; flex-wrap: wrap; gap: 4px 12px; margin: auto 0 0; padding: 0; list-style: none;
  color: #686c75; font-size: 12px; line-height: 18px;
  li { display: flex; align-items: center; gap: 4px; }
  :deep(.anticon) { color: #0056de; }
}
.add-workflow { display: inline-flex; align-items: center; justify-content: center; gap: 6px; height: 32px; padding: 0 12px; border-radius: 6px; border-color: #146ef5; background: #146ef5; box-shadow: none; font-size: 14px; line-height: 22px; font-weight: 400; img { flex-shrink: 0; } }
.cards { display: grid; grid-template-columns: minmax(0, 1fr); gap: 16px; }
.function-card {
  display: grid; grid-template-columns: 40px minmax(0, 1fr) auto; grid-template-rows: 32px 22px; column-gap: 12px; row-gap: 8px;
  align-items: center; min-width: 0; min-height: 128px; padding: 32px 24px; border: 1px solid #e8e8e8; border-radius: 12px; cursor: pointer;
  background: #fff; transition: border-color .2s;
  &:hover { border-color: #d8d8d8; }
  &:focus-visible { outline: 2px solid #146ef5; outline-offset: 2px; }
  h3 { grid-column: 2; grid-row: 1; display: flex; align-items: center; gap: 8px; min-width: 0; margin: 0; font-size: 16px; line-height: 24px; font-weight: 500; color: #080808; }
  p { grid-column: 2 / -1; grid-row: 2; min-width: 0; margin: 0; overflow: hidden; white-space: nowrap; text-overflow: ellipsis; color: #5a5a5a; font-size: 14px; line-height: 22px; }
}
.card-controls {
  grid-column: 3; grid-row: 1; display: flex; align-items: center; justify-content: flex-end; gap: 8px; height: 32px;
}
.function-card .card-controls {
  :deep(.ant-switch) { min-width: 36px; height: 20px; background: #d8d8d8; }
  :deep(.ant-switch-checked) { background: #146ef5; }
  :deep(.ant-switch-handle) { width: 16px; height: 16px; top: 2px; inset-inline-start: 2px; }
  :deep(.ant-switch-checked .ant-switch-handle) { inset-inline-start: calc(100% - 18px); }
  :deep(.ant-switch-handle::before) { border-radius: 8px; box-shadow: 0 2px 8px rgba(8, 8, 8, .04); }
}
.more-button {
  display: inline-flex; align-items: center; justify-content: center; width: 32px; height: 32px; padding: 0; border: 0; border-radius: 6px; background: transparent; box-shadow: none;
  &.is-open, &:hover { background: #e8f0fe; }
}
.feature-icon { grid-column: 1; grid-row: 1 / 3; display: flex; align-items: center; justify-content: center; flex-shrink: 0; width: 40px; height: 40px; border-radius: 12px; }
.workflow-icon { background: transparent; :deep(img) { display: block; } }
.workflow-title { min-width: 0; overflow: hidden; white-space: nowrap; text-overflow: ellipsis; }
.workflow-badge { flex-shrink: 0; padding: 2px 8px; border-radius: 4px; background: #f5f5f5; color: #5a5a5a; font-size: 12px; font-weight: 400; line-height: 20px; }
.workflow-actions {
  width: 144px; padding: 4px; border: 1px solid #e8e8e8; border-radius: 8px;
  box-shadow: 0 8px 24px 8px rgba(8, 8, 8, .04), 0 6px 12px rgba(8, 8, 8, .04), 0 4px 8px -8px rgba(8, 8, 8, .06);
  :deep(.ant-dropdown-menu-item) { min-height: 32px; margin: 0; padding: 4px 8px; border-radius: 4px; color: #222; font-size: 14px; line-height: 22px; }
}
.workflow-menu-item { display: flex; align-items: center; gap: 8px; }
.menu-icon { display: inline-flex; align-items: center; justify-content: center; flex-shrink: 0; width: 16px; height: 16px; }
@container (min-width: 736px) {
  .cards { grid-template-columns: repeat(2, minmax(0, 1fr)); }
}
@container (min-width: 1112px) {
  .cards { grid-template-columns: repeat(3, minmax(0, 1fr)); }
}
@media (max-width: 500px) {
  .home-content { padding: 24px 16px; }
  .function-card { column-gap: 8px; padding-right: 16px; padding-left: 16px; }
}
</style>

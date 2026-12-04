<template>
  <div class="error-query-page">
    <div class="page-header">
      <h3>{{ t('title') }}</h3>
      <p>{{ t('description') }}</p>
    </div>

    <div class="search-panel">
      <a-input
        v-model:value="ridInput"
        :placeholder="t('placeholder')"
        :aria-label="t('rid')"
        :disabled="loading"
        allow-clear
        @pressEnter="queryError"
      >
        <template #prefix><SearchOutlined class="search-icon" /></template>
      </a-input>
      <a-button type="primary" :loading="loading" @click="queryError">{{ t('query') }}</a-button>
    </div>

    <a-spin :spinning="loading">
      <section v-if="record" class="result-panel" aria-live="polite">
        <div class="result-header">
          <a-tag color="error"><WarningOutlined /> {{ t('error') }}</a-tag>
          <span class="result-title">{{ record.error_description }}</span>
        </div>
        <div class="detail-grid">
          <div v-for="field in detailFields" :key="field.key" class="detail-item" :class="{ wide: field.wide }">
            <div class="detail-label">{{ t(field.label) }}</div>
            <div class="detail-value" :class="{ mono: field.mono }">{{ field.value }}</div>
          </div>
        </div>
      </section>
      <div v-else class="empty-panel" role="status" aria-live="polite">
        <template v-if="status === 'not-found'">
          <ExclamationCircleOutlined class="empty-icon warning" />
          <div class="empty-title">{{ t('not_found', { rid: queriedRID }) }}</div>
          <div class="empty-description">{{ t('not_found_hint') }}</div>
        </template>
        <template v-else-if="status === 'failed'">
          <ExclamationCircleOutlined class="empty-icon warning" />
          <div class="empty-title">{{ t('query_failed') }}</div>
          <div class="empty-description">{{ failureMessage }}</div>
        </template>
        <template v-else>
          <SearchOutlined class="empty-icon" />
          <div class="empty-title">{{ t('empty_title') }}</div>
          <div class="empty-description">{{ t('empty_hint') }}</div>
        </template>
      </div>
    </a-spin>
  </div>
</template>

<script setup>
import { computed, ref } from 'vue'
import { SearchOutlined, WarningOutlined, ExclamationCircleOutlined } from '@ant-design/icons-vue'
import { message } from 'ant-design-vue'
import dayjs from 'dayjs'
import { useI18n } from '@/hooks/web/useI18n'
import { getChatReplyError } from '@/api/chat-reply-error'

const { t } = useI18n('views.user.error-query.index')
const ridInput = ref('')
const queriedRID = ref('')
const record = ref(null)
const loading = ref(false)
const status = ref('initial')
const failureMessage = ref('')
const displayValue = (value) => value === null || value === undefined || value === '' ? '--' : value

const detailFields = computed(() => {
  if (!record.value) return []
  const data = record.value
  const typeKeys = { 0: 'robot', 1: 'workflow', 2: 'agent' }
  return [
    { key: 'rid', label: 'rid', value: data.rid, mono: true },
    { key: 'error_code', label: 'error_code', value: displayValue(data.error_code), mono: true },
    { key: 'create_time', label: 'occurred_at', value: data.create_time ? dayjs.unix(Number(data.create_time)).format('YYYY-MM-DD HH:mm:ss') : '--' },
    { key: 'application_type', label: 'application_type', value: typeKeys[data.application_type] ? t(typeKeys[data.application_type]) : displayValue(data.application_type) },
    { key: 'robot_id', label: 'robot_id', value: displayValue(data.robot_id) },
    { key: 'application_name', label: 'application_name', value: displayValue(data.current_robot_name ?? data.robot_name) },
    { key: 'openid', label: 'openid', value: displayValue(data.openid), mono: true },
    { key: 'dialogue_id', label: 'dialogue_id', value: displayValue(data.dialogue_id) },
    { key: 'session_id', label: 'session_id', value: displayValue(data.session_id) },
    { key: 'customer_message', label: 'customer_message', value: displayValue(data.customer_message), wide: true },
    { key: 'error_msg', label: 'error_message', value: displayValue(data.error_msg), wide: true, mono: true }
  ]
})

async function queryError() {
  if (loading.value) return
  const rid = ridInput.value.trim().toLowerCase()
  if (!/^[a-f0-9]{32}$/.test(rid)) {
    message.warning(t('invalid_rid'))
    return
  }
  ridInput.value = rid
  queriedRID.value = rid
  loading.value = true
  record.value = null
  status.value = 'initial'
  failureMessage.value = ''
  try {
    const response = await getChatReplyError(rid)
    record.value = response.data
  } catch (error) {
    if (error?.data?.found === false) {
      status.value = 'not-found'
    } else {
      status.value = 'failed'
      failureMessage.value = error?.msg || error?.response?.data?.msg || t('query_failed_hint')
    }
  } finally {
    loading.value = false
  }
}

</script>

<style lang="less" scoped>
.error-query-page {
  min-height: 100%;
  padding: 24px;
  background: var(--app-bg-layout, #f2f4f7);
  color: var(--app-text-primary, #262626);
  .page-header {
    margin-bottom: 20px;
    h3 { margin: 0 0 8px; font-size: 16px; font-weight: 600; line-height: 24px; }
    p { margin: 0; color: var(--app-text-secondary, #595959); line-height: 22px; }
  }
  .search-panel {
    display: flex;
    gap: 12px;
    padding: 20px;
    margin-bottom: 20px;
    border: 1px solid var(--app-border-secondary, #ebeef5);
    border-radius: 8px;
    background: var(--app-bg-container, #fff);
    .ant-input-affix-wrapper { flex: 1; min-width: 0; }
    .search-icon { color: var(--app-text-tertiary, #8c8c8c); margin-right: 4px; }
  }
  .result-panel, .empty-panel {
    background: var(--app-bg-container, #fff);
    border: 1px solid var(--app-border-secondary, #ebeef5);
    border-radius: 8px;
  }
  .result-header {
    display: flex;
    align-items: center;
    flex-wrap: wrap;
    gap: 8px;
    padding: 20px;
    border-bottom: 1px solid var(--app-border-secondary, #ebeef5);
    .result-title { flex: 1; font-weight: 600; }
  }
  .detail-grid { display: grid; grid-template-columns: repeat(3, minmax(0, 1fr)); gap: 24px; padding: 24px; }
  .detail-item { min-width: 0; &.wide { grid-column: 1 / -1; } }
  .detail-label { color: var(--app-text-tertiary, #8c8c8c); margin-bottom: 8px; }
  .detail-value { white-space: pre-wrap; overflow-wrap: anywhere; line-height: 22px; &.mono { font-family: ui-monospace, Consolas, monospace; } }
  .empty-panel {
    min-height: 240px;
    border-style: dashed;
    display: flex;
    flex-direction: column;
    justify-content: center;
    align-items: center;
    gap: 12px;
    padding: 32px 24px;
    text-align: center;
    .empty-icon { color: var(--app-text-tertiary, #bfbfbf); font-size: 32px; &.warning { color: #faad14; } }
    .empty-title { font-weight: 500; overflow-wrap: anywhere; }
    .empty-description { color: var(--app-text-tertiary, #8c8c8c); line-height: 22px; }
  }
  @media (max-width: 960px) { .detail-grid { grid-template-columns: repeat(2, minmax(0, 1fr)); } }
  @media (max-width: 640px) { padding: 16px; .detail-grid { grid-template-columns: minmax(0, 1fr); padding: 20px; } }
}
</style>

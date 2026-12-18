<template>
  <div class="rate-limit-page">
    <div v-if="!embedded" class="page-title">{{ t('title') }}</div>
    <a-tabs :active-key="activeTab" class="rate-limit-tabs" @change="switchTab">
      <a-tab-pane key="user" :tab="t('config_title')">
        <RateLimitForm
          ref="userForm"
          :robot-key="robotKey"
          :active="activeTab === 'user'"
          @status-change="emit('status-change', $event)"
        />
      </a-tab-pane>
      <a-tab-pane key="ip" :tab="t('ip_config_title')">
        <RateLimitForm ref="ipForm" :robot-key="robotKey" :active="activeTab === 'ip'" limit-type="ip" />
      </a-tab-pane>
    </a-tabs>
  </div>
</template>

<script setup>
import { computed, onBeforeUnmount, ref } from 'vue'
import { useRoute } from 'vue-router'
import { Modal } from 'ant-design-vue'
import { useI18n } from '@/hooks/web/useI18n'
import { useClawbotStore } from '@/stores/modules/clawbot'
import { useRobotStore } from '@/stores/modules/robot'
import RateLimitForm from './RateLimitForm.vue'

const props = defineProps({
  robotKey: { type: String, default: '' },
  embedded: { type: Boolean, default: false }
})
const emit = defineEmits(['status-change'])
const { t } = useI18n('views.robot.robot-config.rate-limit.index')
const route = useRoute()
const clawbotStore = useClawbotStore()
const robotStore = useRobotStore()
const activeTab = ref('user')
const userForm = ref(null)
const ipForm = ref(null)
let switchConfirmation = null

const robotKey = computed(() => String(
  props.robotKey ||
  route.query.robot_key ||
  clawbotStore.currentAssistant?.robot_key ||
  robotStore.robotInfo?.robot_key ||
  ''
))

const switchTab = (nextTab) => {
  if (nextTab === activeTab.value || switchConfirmation) return

  const currentForm = activeTab.value === 'user' ? userForm.value : ipForm.value
  if (!currentForm?.hasUnsavedChanges()) {
    activeTab.value = nextTab
    return
  }

  const currentRobotKey = robotKey.value
  switchConfirmation = Modal.confirm({
    title: t('unsaved_changes_title'),
    content: t('unsaved_changes_message'),
    okText: t('discard_and_switch'),
    cancelText: t('stay_on_tab'),
    onOk: () => {
      switchConfirmation = null
      if (robotKey.value !== currentRobotKey) return
      currentForm.discardChanges()
      activeTab.value = nextTab
    },
    onCancel: () => { switchConfirmation = null }
  })
}

onBeforeUnmount(() => switchConfirmation?.destroy())
</script>

<style lang="less" scoped>
.rate-limit-page {
  width: 100%;
  height: 100%;
  display: flex;
  flex-direction: column;
  overflow: hidden;
  background: #fff;
}

.page-title {
  height: 56px;
  padding: 0 24px;
  display: flex;
  align-items: center;
  flex-shrink: 0;
  border-bottom: 1px solid #edf1f6;
  color: #101828;
  font-size: 16px;
  font-weight: 600;
}

.rate-limit-tabs {
  flex: 1;
  min-height: 0;

  :deep(.ant-tabs-nav) {
    margin-bottom: 0;
    padding: 0 24px;
  }

  :deep(.ant-tabs-content),
  :deep(.ant-tabs-tabpane) {
    height: 100%;
  }
}
</style>

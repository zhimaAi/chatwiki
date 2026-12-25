<template>
  <div class="setting-info-block" :class="{ 'inline-summary workspace-summary': inlineSummary }">
    <div class="set-item" :class="{ 'w-100': !inlineSummary }">
      <span class="summary-label">{{ t('label_llm_model') }}{{ inlineSummary ? '' : '：' }}</span>
      <span class="summary-value">{{ modelName }}</span>
    </div>
    <div class="set-item">
      <span class="summary-label">{{ t('label_temperature') }}{{ inlineSummary ? '' : '：' }}</span>
      <span class="summary-value">{{ model.temperature }}</span>
    </div>
    <div class="set-item">
      <span class="summary-label">{{ t('label_max_token') }}{{ inlineSummary ? '' : '：' }}</span>
      <span class="summary-value">{{ model.max_token }}</span>
    </div>
    <div class="set-item">
      <span class="summary-label">{{ t('label_context_pair') }}{{ inlineSummary ? '' : '：' }}</span>
      <span class="summary-value">{{ model.context_pair }}</span>
    </div>
    <div class="set-item">
      <span class="summary-label">{{ t('label_show_reasoning_process') }}{{ inlineSummary ? '' : '：' }}</span>
      <span class="summary-value" :class="{ 'summary-status': inlineSummary, 'is-enabled': inlineSummary && model.think_switch == 1 }">{{ inlineSummary ? workspaceT(model.think_switch == 1 ? 'setting_on' : 'setting_off') : t(model.think_switch == 1 ? 'state_on' : 'state_off') }}</span>
    </div>
  </div>
</template>

<script setup>
import { computed } from 'vue'
import { getModelNameText } from '@/components/model-select/index.js'
import { useI18n } from '@/hooks/web/useI18n'

const props = defineProps({ model: { type: Object, required: true }, inlineSummary: Boolean })
const { t } = useI18n('views.robot.robot-config.basic-config.components.model-settings')
const { t: workspaceT } = useI18n('views.customer-service.index')
const modelName = computed(() => getModelNameText(props.model.model_config_id, props.model.use_model) || props.model.use_model)
</script>

<style lang="less" scoped>
.setting-info-block {
  padding: 16px;
  padding-top: 0;
  display: flex;
  flex-wrap: wrap;
  gap: 12px 16px;
  color: #595959;
  line-height: 22px;
  .set-item {
    display: flex;
    align-items: center;
  }
  .w-100 {
    width: 100%;
  }
  &.inline-summary .set-item {
    max-width: 100%;
    flex-wrap: wrap;

    > span {
      min-width: 0;
      overflow-wrap: anywhere;
    }
  }
}
</style>

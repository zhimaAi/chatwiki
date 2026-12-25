<style lang="less" scoped></style>

<template>
  <SwitchBox
    :compact="compact"
    :title="t('title_show_citations')"
    icon-name="jibenpeizhi"
    :value="value"
    :disabled="readOnly"
    @change="onSave"
  >
    <template #extra>
      <span></span>
    </template>

    <span v-if="compact" :title="t('desc_show_citations')">{{ t('desc_show_citations') }}</span>
    <div v-else>{{ t('desc_show_citations') }}</div>
  </SwitchBox>
</template>

<script setup>
import { computed, inject } from 'vue'
import SwitchBox from './switch-box.vue'
import { useI18n } from '@/hooks/web/useI18n'
import { useSettingsEdit } from '../settings-edit'

const { t } = useI18n('views.robot.robot-config.basic-config.components.display-aitations')
defineProps({ compact: { type: Boolean, default: false } })

const { robotInfo, updateRobotInfo } = inject('robotInfo')
const { readOnly, edit } = useSettingsEdit()

const value = computed(() => robotInfo.answer_source_switch === 'true')

const onSave = (checked) => {
  edit(() => updateRobotInfo({ answer_source_switch: String(checked) }))
}
</script>

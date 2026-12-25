<style lang="less" scoped>
.setting-box {
  position: relative;
  .robot-info-box {
    .robot-prompt {
      line-height: 22px;
      font-size: 14px;
      white-space: pre-wrap;
      word-break: break-all;
      color: #595959;
    }
  }
  .switch-item {
    position: absolute;
    right: 16px;
    top: calc(50% - 8px);
  }
}
</style>

<template>
  <edit-box class="setting-box" :compact="compact" :title="t('title_show_like_dislike')" icon-name="like-icon">
    <template #extra>
      <span></span>
    </template>
    <div class="robot-info-box">
      <div class="robot-prompt" :title="t('msg_show_like_dislike_desc')">{{ t('msg_show_like_dislike_desc') }}</div>
    </div>

    <template #switch><a-switch
      @change="handleEdit"
      :class="{ 'switch-item': !compact }"
      :checkedValue="1"
      :unCheckedValue="0"
      :checked="robotInfo.feedback_switch"
      :disabled="readOnly"
      :checked-children="t('btn_on')"
      :un-checked-children="t('btn_off')"
    /></template>
  </edit-box>
</template>
<script setup>
import { inject } from 'vue'
import { useI18n } from '@/hooks/web/useI18n'
import EditBox from './edit-box.vue'
import { useSettingsEdit } from '../settings-edit'

const { t } = useI18n('views.robot.robot-config.basic-config.components.show-like')
defineProps({ compact: { type: Boolean, default: false } })

const { robotInfo, updateRobotInfo } = inject('robotInfo')
const { readOnly, edit } = useSettingsEdit()

const handleEdit = (checked) => {
  edit(() => {
    robotInfo.feedback_switch = checked
    return updateRobotInfo({ feedback_switch: checked })
  })
}
</script>

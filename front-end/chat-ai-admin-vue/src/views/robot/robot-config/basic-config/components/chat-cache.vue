<style lang="less" scoped>
.setting-box {
  position: relative;
  .robot-info-box {
    display: flex;
    align-items: center;
    flex-wrap: wrap;
    gap: 8px;
    .set-block {
    }
  }
  .switch-item {
    position: absolute;
    right: 16px;
    top: 16px;
    display: flex;
    align-items: center;
    gap: 8px;
  }
}
</style>

<template>
  <edit-box class="setting-box" :class="{ 'workspace-cache': compact }" :title="t('title_chat_cache')" icon-name="chat-cache">
    <template #extra>
      <span></span>
    </template>
    <div class="robot-info-box">
      {{ t('msg_cache_description') }}
      <div class="set-block">
        <span v-if="compact">{{ workspaceT('cache_expiry') }}</span>
        <a-input-group compact>
          <a-input-number
            v-if="state.unix == 'h'"
            @blur="onSave"
            :precision="0"
            v-model:value="state.hValue"
            :disabled="readOnly"
            :min="1"
            :max="72"
            style="width: 55px"
            size="small"
          />
          <a-input-number
            v-else
            @blur="onSave"
            :precision="0"
            v-model:value="state.mValue"
            :disabled="readOnly"
            :min="1"
            :max="4320"
            style="width: 55px"
            size="small"
          />
          <a-select :disabled="readOnly" v-model:value="state.unix" size="small" style="width: 65px" @change="handleChangeUnix">
            <a-select-option value="h">{{ t('unit_hour') }}</a-select-option>
            <a-select-option value="m">{{ t('unit_minute') }}</a-select-option>
          </a-select>
        </a-input-group>
      </div>
    </div>
    <div class="switch-item">
      <a-button :disabled="isPreview" @click="handleCleanCache" size="small">{{ t('btn_clean_cache') }}</a-button>
      <a-switch
        @change="handleEdit"
        :checked="Number(cacheConfig.cache_switch) === 1"
        :disabled="readOnly"
        :checked-children="t('switch_on')"
        :un-checked-children="t('switch_off')"
      />
    </div>
  </edit-box>
</template>
<script setup>
import { computed, reactive, inject, watch, createVNode } from 'vue'
import EditBox from './edit-box.vue'
import { cleanRobotChatCache } from '@/api/robot/index'
import { ExclamationCircleOutlined } from '@ant-design/icons-vue'
import { message, Modal } from 'ant-design-vue'
import { useI18n } from '@/hooks/web/useI18n'
import { useSettingsEdit } from '../settings-edit'

const { t } = useI18n('views.robot.robot-config.basic-config.components.chat-cache')
const { t: workspaceT } = useI18n('views.customer-service.index')
defineProps({ compact: { type: Boolean, default: false } })
const { robotInfo, updateRobotInfo } = inject('robotInfo')
const { isPreview, readOnly, edit } = useSettingsEdit()

const cacheConfig = computed(() => robotInfo.cache_config || {})

const state = reactive({
  unix: 'h',
  // 小时数
  hValue: 24,
  mValue: 1440
})

const onSave = () => {
  const value = state.unix === 'h' ? state.hValue * 3600 : state.mValue * 60
  if (isPreview.value) syncDuration()
  if (value <= 0 || value === Number(cacheConfig.value.valid_time)) return
  edit(() => updateRobotInfo({ cache_config: { ...cacheConfig.value, valid_time: value } }))
}

const handleEdit = (checked) => {
  edit(() => updateRobotInfo({ cache_config: { ...cacheConfig.value, cache_switch: Number(checked) } }))
}

const handleChangeUnix = () => {
  if (state.unix == 'h') {
    state.hValue = parseInt(state.mValue / 60)
  } else {
    state.mValue = parseInt(state.hValue * 60)
  }
  // onSave()
}

const handleCleanCache = () => {
  Modal.confirm({
    title: t('msg_confirm_clear_cache'),
    icon: createVNode(ExclamationCircleOutlined),
    content: t('msg_confirm_clear_cache_content'),
    onOk() {
      cleanRobotChatCache({
        id: robotInfo.id,
        robot_key: robotInfo.robot_key
      }).then((res) => {
        message.success(t('msg_clear_success'))
      })
    }
  })
}
watch(cacheConfig, syncDuration, { immediate: true, deep: true })

function syncDuration() {
  const seconds = Number(cacheConfig.value.valid_time)
  if (seconds % 3600 === 0) {
    state.unix = 'h'
    state.hValue = seconds / 3600
  } else {
    state.unix = 'm'
    state.mValue = Math.floor(seconds / 60) || 1440
  }
}
</script>

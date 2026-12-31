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
    top: 21px;
  }
}
.feedback-tags-button {
  margin-right: 52px;
}
.feedback-tags-editor {
  margin-top: 12px;
  padding: 12px;
  border-radius: 6px;
  background: #f2f4f7;
  max-height: 50vh;
  overflow-y: auto;
}
.feedback-tag-row {
  display: flex;
  align-items: center;
  gap: 8px;
  margin-bottom: 8px;
}
.feedback-tag-drag {
  color: #8c8c8c;
  cursor: grab;
}
.feedback-tag-delete {
  color: #8c8c8c;
  padding: 0;
}
.feedback-tags-add {
  width: calc(100% - 44px);
  margin-left: 22px;
  text-align: left;
}
</style>

<template>
  <edit-box class="setting-box" :compact="compact" :title="t('title_show_like_dislike')" icon-name="like-icon">
    <template #extra>
      <a-button :class="{ 'feedback-tags-button': !compact }" :type="compact ? 'default' : 'link'" :disabled="readOnly" @click="edit(openTags)">{{ t('feedback_tags') }} ({{ tags.length }})</a-button>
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
    <a-modal
      v-model:open="tagsVisible"
      :title="t('feedback_tags_title')"
      :ok-text="t('btn_confirm')"
      :cancel-text="t('btn_cancel')"
      :confirm-loading="saving"
      :closable="!saving"
      :mask-closable="!saving"
      :keyboard="!saving"
      :cancel-button-props="{ disabled: saving }"
      width="520px"
      @ok="saveTags"
    >
      <a-alert type="warning" show-icon :message="t('feedback_tags_notice')" />
      <div ref="editor" class="feedback-tags-editor">
        <draggable v-model="editingTags" item-key="key" handle=".feedback-tag-drag" :animation="150" :disabled="saving">
          <template #item="{ element, index }">
            <div class="feedback-tag-row">
              <HolderOutlined class="feedback-tag-drag" />
              <a-input v-model:value="element.value" :disabled="saving" :placeholder="t('feedback_tag_placeholder')" />
              <a-button type="text" class="feedback-tag-delete" :disabled="saving" :aria-label="t('feedback_tag_delete')" @click="editingTags.splice(index, 1)">
                <CloseCircleOutlined />
              </a-button>
            </div>
          </template>
        </draggable>
        <a-button class="feedback-tags-add" :disabled="saving || editingTags.length >= 20" @click="addTag">+ {{ t('feedback_tag_add') }}</a-button>
      </div>
    </a-modal>
  </edit-box>
</template>
<script setup>
import { computed, inject, nextTick, ref, watch } from 'vue'
import { useI18n } from '@/hooks/web/useI18n'
import { message } from 'ant-design-vue'
import draggable from 'vuedraggable'
import { CloseCircleOutlined, HolderOutlined } from '@ant-design/icons-vue'
import EditBox from './edit-box.vue'
import { saveRobot } from '@/api/robot'
import { serializeRobotConfig } from '@/views/customer-service/config-session'
import { useSettingsEdit } from '../settings-edit'

const { t } = useI18n('views.robot.robot-config.basic-config.components.show-like')
defineProps({ compact: { type: Boolean, default: false } })

const { robotInfo, updateRobotInfo } = inject('robotInfo')
const draftContext = inject('robotDraftContext', null)
const { isPreview, readOnly, edit } = useSettingsEdit()
const tagsVisible = ref(false)
const editingTags = ref([])
let tagKey = 0

const editor = ref(null)
const saving = ref(false)
const tags = computed(() => JSON.parse(robotInfo.feedback_tags || '[]'))

watch([() => robotInfo.id, isPreview], () => { tagsVisible.value = false })

const openTags = () => {
  editingTags.value = tags.value.map((value) => ({ key: ++tagKey, value }))
  tagsVisible.value = true
}

const addTag = async () => {
  if (editingTags.value.length >= 20) return
  editingTags.value.push({ key: ++tagKey, value: '' })
  await nextTick()
  editor.value?.querySelector('.feedback-tag-row:last-child input')?.focus()
}

const saveTags = async () => {
  if (saving.value || isPreview.value) return
  const values = editingTags.value.map(({ value }) => value.trim())
  if (values.some(value => !value || [...value].length > 20) || new Set(values).size !== values.length) {
    message.warning(t('feedback_tags_invalid'))
    return
  }
  const data = serializeRobotConfig({ ...robotInfo, feedback_tags: JSON.stringify(values) })
  // Existing workflows use saveRobot. Type 1 would route to the creation endpoint.
  const type = Number(robotInfo.application_type) === 2 ? 2 : 0
  saving.value = true
  try {
    const saved = await draftContext.saveAction(() => saveRobot(data, type))
    if (saved && data.id === robotInfo.id) tagsVisible.value = false
  } finally {
    saving.value = false
  }
}

const handleEdit = (checked) => {
  edit(() => {
    robotInfo.feedback_switch = checked
    return updateRobotInfo({ feedback_switch: checked })
  })
}
</script>

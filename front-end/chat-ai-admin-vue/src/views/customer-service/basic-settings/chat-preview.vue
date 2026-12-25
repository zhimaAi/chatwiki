<template>
  <section class="chat-preview">
    <div class="preview-content" :inert="variableOpen || undefined">
      <div v-if="!session.chat_variables.need_fill_variable && session.chat_variables.fill_variables.length" class="form-banner">
        <span>{{ chatTestT('title_form_info') }}</span>
        <a-button type="link" size="small" :disabled="disabled || busy || session.sendLock || initializing" @click="openVariables">
          <EditOutlined />{{ chatTestT('btn_edit') }}
        </a-button>
      </div>
      <header><span>{{ t('chat_test') }}</span><a-button size="small" :disabled="disabled || initializing" @click="loadPreview(false)">{{ t('new_chat') }}</a-button></header>
      <div v-if="error" class="error"><a-alert type="error" :message="error" show-icon /><a-button :disabled="disabled || initializing" @click="loadPreview(!!activePreview)">{{ t('retry') }}</a-button></div>
      <div class="messages" ref="scrollBox">
        <a-spin v-if="initializing && !session.messageList.length" />
        <MessageList v-else show-sender-name :messages="session.messageList" :robot-info="robotInfo" @click-msg-meun="value = $event" @open-prompt-log="item => promptLog?.open(item)" @open-library="openLibrary" />
      </div>
      <div class="composer">
        <a-button v-if="session.chat_variables.need_fill_variable" type="link" :disabled="disabled" @click="openVariables">{{ t('fill_variables') }}</a-button>
        <MessageInput v-model:value="value" v-model:file-list="files" :loading="busy || session.sendLock || initializing || disabled" :show-stop="!initializing" :show-upload="Number(robotInfo.question_multiple_switch) === 1" @send="send" @stop="stop" />
      </div>
    </div>
    <div v-if="variableOpen" class="preview-mask" aria-hidden="true" />
    <VariableModal
      inline
      :open="variableOpen"
      :variables="session.chat_variables"
      :loading="savingVariables"
      @submit="saveVariables"
      @close="variableOpen = false"
    />
    <PromptLogAlert ref="promptLog" />
    <LibraryInfoAlert ref="libraryInfo" />
  </section>
</template>
<script setup>
import { inject, nextTick, onBeforeUnmount, provide, reactive, ref, watch } from 'vue'
import { message } from 'ant-design-vue'
import { EditOutlined } from '@ant-design/icons-vue'
import { useI18n } from '@/hooks/web/useI18n'
import { useUserStore } from '@/stores/modules/user'
import { createRobotChatSession } from '@/stores/modules/chat'
import { checkChatRequestPermission } from '@/api/robot'
import MessageList from '@/views/robot/robot-test/components/message-list.vue'
import MessageInput from '@/views/robot/robot-test/components/message-input.vue'
import VariableModal from '../chat/components/variable-modal.vue'
import PromptLogAlert from '@/views/robot/robot-test/components/prompt-log-alert.vue'
import LibraryInfoAlert from '@/views/robot/robot-test/components/library-info-alert.vue'
import { generateRandomId } from '@/utils'
import { chatVariableCacheKey } from '@/utils/chat-variable-cache'
import { serializeRobotConfig } from '../config-session'
const props = defineProps({
  revision: { type: Number, default: 0 }, versionKey: String, preview: { type: Object, default: () => ({ is_draft: 1 }) },
  robotInfo: { type: Object, required: true }, disabled: Boolean
})
const emit = defineEmits(['busy-change'])
const { t } = useI18n('views.customer-service.index')
const { t: chatTestT } = useI18n('views.robot.robot-test.index')
const { t: chatT } = useI18n('views.customer-service.chat')
const user = useUserStore()
const context = inject('customerRobotContext')
const session = reactive(createRobotChatSession({
  isolatedIM: true,
  variableCacheKey: chatVariableCacheKey(user.user_id, context.robotInfo.robot_key, 'preview')
}))
provide('robotChatSession', session)
const value = ref('')
const files = ref([])
const error = ref('')
const busy = ref(false)
const initializing = ref(false)
const scrollBox = ref(null)
const variableOpen = ref(false)
const savingVariables = ref(false)
const promptLog = ref(null)
const libraryInfo = ref(null)
let version = 0
let alive = true
let configurationRevision = 0
let activePreview
const welcomeParams = () => ({ robot_key: context.robotInfo.robot_key, openid: user.user_id, name: user.user_name, nickname: user.user_name, avatar: user.avatar, is_background: 1, preview: props.preview })

function stop() { version++; busy.value = false; session.stopMessage() }
async function loadPreview(refreshOnly) {
  const current = ++version
  if (!refreshOnly) {
    session.$reset()
    activePreview = null
    variableOpen.value = false
    savingVariables.value = false
    value.value = ''
    files.value = []
    busy.value = false
  }
  error.value = ''
  initializing.value = true
  try {
    await context.waitForSave()
    if (!alive || current !== version) return
    const params = welcomeParams()
    const response = await session.createChat({ ...params, dialogue_id: refreshOnly ? session.dialogue_id : 0, refreshOnly })
    if (!alive || current !== version || !response) return
    activePreview = params.preview
    const welcomeMessage = session.messageList.find(item => item.isWelcome)
    if (!refreshOnly && welcomeMessage && !props.versionKey && !response?.data?.robot?.welcomes) {
      const language = response?.data?.robot?.lang_key || 'zh-CN'
      const languageConfig = props.robotInfo.multi_lang_configs?.find(item => item.lang_key === language)
      const welcomes = languageConfig ? languageConfig.welcomes : props.robotInfo.welcomes
      if (welcomes) {
        const menu = JSON.parse(serializeRobotConfig({ welcomes }).welcomes)
        welcomeMessage.menu_json = menu
        session.robot.welcomes = menu
      }
    }
    configurationRevision = context.savedRevision?.value || 0
  } catch (err) { if (alive && current === version) error.value = err.message || t('preview_failed') }
  finally { if (alive && current === version) initializing.value = false }
}
async function syncConfiguration(current) {
  await context.waitForSave()
  if (!alive || current !== version) return false
  const latestRevision = context.savedRevision?.value || 0
  const params = welcomeParams()
  if (latestRevision !== configurationRevision || activePreview !== params.preview) {
    const response = await session.createChat({ ...params, dialogue_id: session.dialogue_id, refreshOnly: true })
    if (!alive || current !== version || !response) return false
    activePreview = params.preview
    configurationRevision = latestRevision
  }
  return true
}
async function openVariables() {
  if (props.disabled || busy.value || initializing.value || session.sendLock) return
  const current = version
  busy.value = true
  try {
    if (await syncConfiguration(current)) variableOpen.value = session.chat_variables.wait_variables.length > 0
  } catch (err) { if (alive && current === version) message.error(err.message || t('preview_failed')) }
  finally { if (alive && current === version) busy.value = false }
}
async function saveVariables(values) {
  if (props.disabled || savingVariables.value || session.sendLock || initializing.value) return
  const current = version
  const variables = session.chat_variables
  savingVariables.value = true
  try {
    if (!await syncConfiguration(current) || session.chat_variables !== variables) return
    const response = await session.handleEditVariables({ chat_prompt_variables: values })
    if (alive && current === version && response !== null) variableOpen.value = false
  } catch (err) { if (alive && current === version) message.error(err.message || chatT('error_variables')) }
  finally { if (alive && current === version) savingVariables.value = false }
}
async function send() {
  if (props.disabled || error.value || busy.value || initializing.value || variableOpen.value || session.sendLock || (!value.value.trim() && !files.value.length)) return
  if (files.value.some(file => file.status !== 'done')) { message.error(t('wait_for_attachments')); return }
  const current = version
  busy.value = true
  try {
    if (!await syncConfiguration(current)) return
    if (session.chat_variables.need_fill_variable) {
      variableOpen.value = true
      return
    }
    session.robot.robot_name = context.robotInfo.robot_name || session.robot.robot_name
    session.robot.robot_avatar = context.robotInfo.robot_avatar_url || session.robot.robot_avatar
    session.robot.enable_question_guide = String(props.robotInfo.enable_question_guide) === 'true'
    session.robot.enable_common_question = String(props.robotInfo.enable_common_question) === 'true'
    const checked = await checkChatRequestPermission({ robot_key: session.robot.robot_key, openid: session.robot.openid, question: value.value, dialogue_id: session.dialogue_id, ...welcomeParams().preview })
    if (!alive || current !== version) return
    if (checked.data?.words?.length) { message.error(chatTestT('msg_sensitive_words', { words: checked.data.words.join(';') })); return }
    let content = value.value.trim()
    if (Number(props.robotInfo.question_multiple_switch) === 1) {
      content = JSON.stringify([
        ...(content ? [{ type: 'text', uid: generateRandomId(16), text: content }] : []),
        ...files.value.map(file => ({ type: 'image_url', uid: file.uid, image_url: { url: file.url } }))
      ])
    }
    session.sendMessage({ message: content, global: JSON.stringify({ id: context.robotInfo.id, robot_key: context.robotInfo.robot_key }), msg_type: Number(props.robotInfo.question_multiple_switch) === 1 ? 99 : 1 })
    value.value = ''
    files.value = []
  } catch (err) { if (alive && current === version) message.error(err.message || t('preview_failed')) }
  finally { if (alive && current === version) busy.value = false }
}
function openLibrary(files, file) { libraryInfo.value?.open(files, file) }
watch([() => props.revision, () => props.versionKey], () => { void loadPreview(!!activePreview) }, { immediate: true })
watch(() => busy.value || session.sendLock || initializing.value, value => emit('busy-change', value), { immediate: true })
watch(() => session.chat_variables, (variables) => {
  if (!variables.wait_variables.length) variableOpen.value = false
  else if (variables.need_fill_variable) variableOpen.value = true
})
watch(() => session.messageList, async () => { await nextTick(); if (scrollBox.value) scrollBox.value.scrollTop = scrollBox.value.scrollHeight }, { deep: true })
onBeforeUnmount(() => { alive = false; version++; session.$reset() })
</script>
<style lang="less" scoped>
.chat-preview { position: relative; height: 100%; background: #fff; overflow: hidden; }
.preview-content { height: 100%; display: flex; flex-direction: column; }
.preview-mask { position: absolute; inset: 0; background: rgb(0 0 0 / 60%); z-index: 1; }
.form-banner {
  display: flex;
  align-items: center;
  justify-content: space-between;
  margin: 12px 12px 0;
  padding: 12px 16px;
  border-radius: 10px;
  background: linear-gradient(180deg, #eef5ff, #fff 60%);
  box-shadow: 0 4px 16px rgb(0 0 0 / 8%);
  font-weight: 500;
}
header { display: flex; align-items: center; justify-content: space-between; gap: 12px; padding: 24px; font-size: 16px; line-height: 24px; font-weight: 500; color: #222; }
header :deep(.ant-btn) { height: 32px; padding: 0 12px; border-color: #d8d8d8; border-radius: 6px; font-size: 14px; font-weight: 400; box-shadow: none; }
.messages { flex: 1; min-height: 0; overflow: auto; padding: 0 24px; }
.composer { padding: 16px 24px 24px; }
.composer :deep(.message-input-wrapper) { border-radius: 12px; border-color: #d8d8d8; }
.error { padding: 0 24px 16px; }
.messages :deep(.robot-message) {
  display: block;
  &:first-child { margin-top: 0; }
  > .itme-left { display: flex; align-items: center; gap: 8px; margin: 0 0 12px; }
  .robot-avatar { width: 28px; height: 28px; border-radius: 8px; object-fit: cover; }
  .sender-name { min-width: 0; overflow: hidden; white-space: nowrap; text-overflow: ellipsis; font-size: 12px; line-height: 20px; color: #7a7a7a; }
  .item-body { padding: 0; border-radius: 0; background: transparent; --robot-bubble-color: #5a5a5a; }
  .item-body > .message-content, .item-body > .markdown-content { padding: 16px; border-radius: 12px; background: #f5f5f5; }
  .message-menus .menu-item { padding: 12px; margin-top: 8px; border: 1px solid #d8d8d8; border-radius: 6px; background: #fff; color: #2475fc; overflow-wrap: anywhere; }
}
</style>

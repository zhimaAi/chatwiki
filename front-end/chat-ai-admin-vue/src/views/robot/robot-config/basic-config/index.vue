<template>
  <div v-if="!isWorkspace">
    <a-tabs class="tab-wrapper" @change="handleTabChange" v-model:activeKey="activeKey">
      <a-tab-pane :key="1" :tab="t('tab_basic_config')"></a-tab-pane>
      <a-tab-pane v-if="false" :key="3" :tab="t('tab_permission_management')"></a-tab-pane>
      <a-tab-pane :key="2" :tab="t('tab_common_questions')"></a-tab-pane>
      <template #rightExtra>
        <DraftActions ref="draftActions" class="legacy-draft-actions" :robot-info="robotInfo" :saving="saveLoading" v-model:busy="draftBusy" :refresh="refreshAfterDraftAction"
          v-model:selection="selection" :edits="editParams" @saved="clearEdits" @permissions="canEditVersion = $event" />
      </template>
    </a-tabs>
  </div>
  <div class="robot-config-page" :inert="draftBusy ? '' : null" :class="{ 'workspace-config': isWorkspace }" v-if="isWorkspace || activeKey == 1" :key="`basic-${configRevision}`">
    <div class="scroll-box" :class="{ 'is-scrolling': isWorkspace && isConfigScrolling }" ref="scrollBox" @scroll="handleConfigScroll">
      <div class="setting-box">
        <BasicConfig :inline-summary="isWorkspace" />
      </div>
      <template v-if="isWorkspace">
        <div class="setting-box" v-if="!isWorkflowRobot && !isWorkspaceAgent"><ChatModeCard /></div>
        <div class="setting-box" v-if="!isWorkflowRobot"><ModelSettings inline-summary /></div>
        <div class="setting-box" v-if="!isWorkflowRobot && !isWorkspaceAgent"><PromptCard :robot-list="workFlowRobotList" /></div>
        <div class="setting-box" v-if="!isWorkflowRobot && !isWorkspaceAgent"><RecallSettingsCard /></div>
        <div class="setting-box"><LanguageSetting variant="workspace" /></div>
        <div class="setting-box" v-if="!isWorkflowRobot"><VariableSetting compact @changed="emit('variablesChanged')" /></div>
        <div class="setting-box" v-if="!isWorkflowRobot && !isWorkspaceAgent"><ChatCache compact /></div>
      </template>
      <template v-else>
        <div class="setting-box" v-if="!isWorkflowRobot">
          <AssociatedKnowledgeBase />
        </div>
        <div class="setting-box" v-if="!isWorkflowRobot">
          <ModelSettings />
        </div>
        <div class="setting-box" v-if="!isWorkflowRobot">
          <ChatMode />
        </div>
        <div class="setting-box" v-if="!isWorkflowRobot">
          <ChatCache />
        </div>
        <div class="setting-box" v-if="!isWorkflowRobot">
          <SystemPromptWords :robotList="workFlowRobotList" />
        </div>
        <div class="setting-box" v-if="!isWorkflowRobot">
          <Skill :robotList="workFlowRobotList" />
        </div>
        <div class="setting-box">
          <LanguageSetting />
        </div>
        <!-- <div class="setting-box">
          <WelcomeWords />
        </div> -->

        <div class="setting-box" v-if="!isWorkflowRobot">
          <VariableSetting />
        </div>
      </template>

      <!-- <div class="setting-box">
        <UnknownProblemPrompt />
      </div> -->
      <div class="setting-box" v-if="!isWorkspaceAgent">
        <SensitiveWords :compact="isWorkspace" />
      </div>
      <!--
      <div class="setting-box">
        <MarkdownSetting />
      </div>
      -->
      <div class="setting-box" v-if="!isWorkflowRobot && !isWorkspaceAgent">
        <ProblemOptimization :compact="isWorkspace" />
      </div>
      <div class="setting-box" v-if="!isWorkflowRobot && !isWorkspaceAgent">
        <SuggestedIssues :robotList="workFlowRobotList" :compact="isWorkspace" />
      </div>
      <div class="setting-box" v-if="!isWorkflowRobot">
        <DisplayAitations :compact="isWorkspace" />
      </div>
      <!-- <div class="setting-box">
        <AnswerPrompt />
      </div> -->
      <div class="setting-box">
        <ShowLike :compact="isWorkspace" />
      </div>
    </div>
  </div>
  <div class="robot-config-page" :inert="draftBusy ? '' : null" v-if="!isWorkspace && activeKey == 2" :key="`questions-${configRevision}`">
    <CommonProblem />
  </div>
  <div class="robot-config-page" :inert="draftBusy ? '' : null" v-if="!isWorkspace && activeKey == 3">
    <rolePermission />
  </div>

</template>

<script setup>
import { reactive, ref, toRaw, provide, onMounted, onBeforeUnmount, computed, inject, watch } from 'vue'
import { storeToRefs } from 'pinia'
import { message } from 'ant-design-vue'
import { useI18n } from '@/hooks/web/useI18n'
import BasicConfig from './components/basic-config.vue'
import DraftActions from './components/draft-actions.vue'
import { useRobotReleasePreview, useRobotReleaseSettings } from '@/views/robot/robot-config/basic-config/release-preview'
import { createSaveQueue } from '@/views/customer-service/config-session'
import SystemPromptWords from './components/system-prompt-words.vue'
import ModelSettings from './components/model-settings.vue'
import AssociatedKnowledgeBase from './components/associated-knowledge-base/index.vue'
import ProblemOptimization from './components/problem-optimization.vue'
import SuggestedIssues from './components/suggested-issues.vue'
import SensitiveWords from './components/sensitive-words.vue'
import ChatMode from './components/chat-mode/index.vue'
import CommonProblem from './components/language-setting/common-problem.vue'
import DisplayAitations from './components/display-aitations.vue'
import { saveRobot, getRobotList } from '@/api/robot/index'
import { useRobotStore } from '@/stores/modules/robot'
import { useModelStore } from '@/stores/modules/model'
import ShowLike from './components/show-like.vue'
import rolePermission from './role-permission.vue'
import Skill from './components/skill/index.vue'
import ChatCache from './components/chat-cache.vue'
import VariableSetting from './components/variable-setting/index.vue'
import LanguageSetting from './components/language-setting/index.vue'
import RecallSettingsCard from '@/views/customer-service/basic-settings/components/recall-settings-card.vue'
import PromptCard from '@/views/customer-service/basic-settings/components/prompt-card.vue'
import ChatModeCard from '@/views/customer-service/basic-settings/components/chat-mode-card.vue'

const { t } = useI18n('views.robot.robot-config.basic-config.index')
const props = defineProps({ variant: { type: String, default: 'legacy' }, releaseSettings: Object })
const isWorkspace = computed(() => props.variant === 'workspace')

const emit = defineEmits(['tabChange', 'variablesChanged'])
const customerContext = inject('customerRobotContext', null)
const robotStore = useRobotStore()
const activeLocalKey = '/robot/config/basic-config/activeKey'

const scrollBox = ref(null)
const isConfigScrolling = ref(false)
let scrollIdleTimer
const handleConfigScroll = () => {
  if (!isWorkspace.value) return
  isConfigScrolling.value = true
  clearTimeout(scrollIdleTimer)
  scrollIdleTimer = setTimeout(() => { isConfigScrolling.value = false }, 800)
}
onBeforeUnmount(() => { clearTimeout(scrollIdleTimer) })

const { robotInfo } = storeToRefs(robotStore)
const preview = useRobotReleasePreview(() => robotInfo.value)
const { selection, editParams, clearEdits } = preview
const canEditVersion = ref(false)
const draftActions = ref(null)
const releaseSettings = props.releaseSettings || useRobotReleaseSettings(() => robotInfo.value, preview, draftActions, canEditVersion)
provide('robotReleaseSettings', releaseSettings)
if (customerContext) provide('customerRobotContext', {
  ...customerContext,
  robotInfo: releaseSettings.robotInfo,
  savedRevision: computed(() => [customerContext.savedRevision.value, releaseSettings.selection.value])
})
const { getRobot, fetchChatVariables } = robotStore

const modelStore = useModelStore()
const isWorkspaceAgent = computed(() => isWorkspace.value && Number(robotInfo.value.application_type) === 2)
const isWorkflowRobot = computed(() => Number(robotInfo.value.application_type || 0) === 1)

const scrollBoxToBottom = () => {
  scrollBox.value.scrollTop = scrollBox.value.scrollHeight
}
const activeKey = ref(isWorkspace.value ? 1 : +localStorage.getItem(activeLocalKey) || 1)
const pendingSaves = ref(0)
const saveLoading = computed(() => pendingSaves.value > 0)
const draftBusy = customerContext?.draftBusy || ref(false)
const saveQueue = createSaveQueue()
const configRevision = ref(0)
watch(selection, version => {
  if (version) configRevision.value++
})
let alive = true
onBeforeUnmount(() => { alive = false })
const isCurrent = (id, key) => alive && String(robotInfo.value.id) === String(id) && robotInfo.value.robot_key === key
const refreshAfterDraftAction = async (id, key, keepEditor) => {
  if (!isCurrent(id, key)) return false
  const response = await getRobot(id)
  if (!response || !isCurrent(id, key)) return false
  if (!keepEditor) configRevision.value++
  robotStore.getRobotLists()
  await fetchChatVariables()
  return true
}
const saveAction = (task) => {
  if (draftBusy.value) return Promise.resolve(false)
  const { id, robot_key: key } = robotInfo.value
  pendingSaves.value++
  return saveQueue.enqueue(async () => {
    if (!isCurrent(id, key)) return false
    await task()
    if (!isCurrent(id, key)) return false
    const response = await getRobot(id)
    if (!response || !isCurrent(id, key)) return false
    robotStore.getRobotLists()
    message.success(t('msg_save_success'))
    return true
  }).catch(() => false).finally(() => { pendingSaves.value-- })
}
provide('robotDraftContext', { busy: draftBusy, saveAction: customerContext ? customerContext.saveAction : saveAction })

// 基本配置
const formState = reactive(robotInfo.value)

const updateRobotInfo = (val) => {
  if (draftBusy.value) return Promise.resolve(false)
  if (customerContext) return customerContext.updateRobotInfo(val)
  let newState = JSON.parse(JSON.stringify(val))
  // 对机器人头像特殊处理
  if (val.robot_avatar && val.robot_avatar instanceof File) {
    newState.robot_avatar = new File([val.robot_avatar], val.robot_avatar.name)
  }
  if(!newState.op_type_relation_library && formState.op_type_relation_library){
    delete formState.op_type_relation_library
  }
  Object.assign(formState, newState)

  return saveForm()
}
const workFlowRobotList = ref([])
const getWorkFlowRobotList = ()=>{
  getRobotList({ application_type: 1 }).then(res=>{
    workFlowRobotList.value = res.data || []
  })
}

provide('robotInfo', {
  robotInfo: releaseSettings.robotInfo,
  updateRobotInfo,
  scrollBoxToBottom,
  getRobot: customerContext ? customerContext.refreshRobot : getRobot,
  getWorkFlowRobotList,
})

const saveForm = () => {
  let formData = JSON.parse(JSON.stringify(toRaw(formState)))
  // 有机器人头像就赋值
  if (formState.robot_avatar) {
    if (formState.robot_avatar instanceof File) {
      formData.robot_avatar = new File([formState.robot_avatar], formState.robot_avatar.name)
      delete formData.robot_avatar_url
    } else {
      formData.robot_avatar_url = formState.robot_avatar
    }
  }
  let welcomes = formData.welcomes

  welcomes.question = welcomes.question.map((item) => {
    return item.content
  })

  formData.welcomes = JSON.stringify(welcomes)
  formData.prompt_struct = JSON.stringify(formData.prompt_struct)

  let unknown_question_prompt = formData.unknown_question_prompt

  unknown_question_prompt.question = unknown_question_prompt.question.map((item) => {
    return item.content
  })

  formData.unknown_question_prompt = JSON.stringify(unknown_question_prompt)

  formData.cache_config = JSON.stringify(formData.cache_config)

  return saveAction(() => saveRobot(formData))
}

const handleTabChange = () => {
  if (isWorkspace.value) return
  emit('tabChange', activeKey.value)
  localStorage.setItem(activeLocalKey, activeKey.value)
}


onMounted(()=>{
  if (!isWorkspaceAgent.value) getWorkFlowRobotList()
  modelStore.getAllmodelList()
  fetchChatVariables()
})

</script>

<style lang="less" scoped>
:deep(.legacy-draft-actions) {
  padding-right: 24px;
}

.robot-config-page {
  height: calc(100% - 50px);
  width: 100%;
  padding: 8px 24px 24px;
  padding-bottom: 0;
  overflow: hidden;
  background-color: #fff;

  .scroll-box {
    height: 100%;
    overflow-y: auto;
  }

  .setting-box {
    margin-bottom: 16px;
  }
}
@import './workspace-config.less';
::v-deep(.ant-tabs-nav-wrap) {
  padding-left: 24px;
}
.tab-wrapper ::v-deep(.ant-tabs-nav){
  min-height: 50px;
  margin-bottom: 0;
}
</style>

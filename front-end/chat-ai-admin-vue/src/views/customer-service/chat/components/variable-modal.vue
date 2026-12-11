<template>
  <component
    :is="props.inline ? 'dialog' : Modal"
    ref="container"
    v-bind="containerProps"
    :aria-labelledby="titleId"
    @cancel="handleClose"
  >
    <div class="modal-header">
      <div class="banner-bg" aria-hidden="true"></div>
      <h2 :id="titleId" class="title">{{ t('title_fill_info') }}</h2>
    </div>
    <a-form
      ref="formRef"
      class="variable-form"
      :name="titleId"
      :aria-labelledby="titleId"
      :model="formState"
      layout="vertical"
      method="post"
      @submit="captureSubmit"
      @finish="handleSubmit"
      @finishFailed="focusInvalidField"
    >
      <div class="form-body">
        <a-form-item
          v-for="item in fields"
          :key="item.variable_key"
          :label="item.variable_type === 'checkbox_switch' ? null : item.variable_name"
          :name="item.variable_key"
          :rules="[{ required: item.must_input == 1, message: t('msg_input_required', { name: item.variable_name }) }]"
        >
          <a-input
            v-if="item.variable_type === 'input_string'"
            v-model:value="formState[item.variable_key]"
            :disabled="props.loading"
            :maxLength="getLength(item)"
            :placeholder="t('ph_input')"
          />
          <a-input-number
            v-else-if="item.variable_type === 'input_number'"
            v-model:value="formState[item.variable_key]"
            :disabled="props.loading"
            style="width: 100%"
            stringMode
            :maxLength="50"
            :placeholder="t('ph_input')"
          />
          <a-select
            v-else-if="item.variable_type === 'select_one'"
            v-model:value="formState[item.variable_key]"
            :disabled="props.loading"
            style="width: 100%"
          >
            <a-select-option v-for="option in item.options" :key="option.label" :value="option.label">
              {{ option.label }}
            </a-select-option>
          </a-select>
          <a-checkbox
            v-else-if="item.variable_type === 'checkbox_switch'"
            v-model:checked="formState[item.variable_key]"
            :disabled="props.loading"
          >{{ item.variable_name }}</a-checkbox>
        </a-form-item>
      </div>
      <div class="form-footer">
        <a-button block type="primary" html-type="submit" :loading="props.loading">
          {{ t('btn_submit') }}
        </a-button>
        <a-button v-if="props.inline" :disabled="props.loading" @click="handleClose">
          {{ customerT('cancel') }}
        </a-button>
      </div>
    </a-form>
  </component>
</template>

<script setup>
import { computed, nextTick, onScopeDispose, reactive, ref, useId, watch } from 'vue'
import { Modal } from 'ant-design-vue'
import { safeParseJson } from '@/utils/agent-process'
import { useI18n } from '@/hooks/web/useI18n'

const { t } = useI18n('views.robot.robot-test.components.variable-modal.index')
const { t: customerT } = useI18n('views.customer-service.index')
const props = defineProps({
  open: { type: Boolean, default: false },
  variables: { type: Object, default: () => ({}) },
  loading: { type: Boolean, default: false },
  inline: { type: Boolean, default: false }
})
const emit = defineEmits(['submit', 'close'])
const titleId = useId()
const container = ref(null)
const formRef = ref(null)
const formState = reactive({})
let formVersion = 0
let submittedVersion = -1

const containerProps = computed(() => props.inline ? { class: 'preview-dialog' } : {
  wrapClassName: 'customer-service-variable-modal',
  open: props.open,
  title: null,
  footer: null,
  closable: !props.loading,
  keyboard: !props.loading,
  maskClosable: false,
  width: 560,
  bodyStyle: { padding: 0 }
})

const fields = computed(() => {
  const waiting = props.variables.wait_variables || []
  const definitions = waiting.length ? waiting : props.variables.fill_variables || []
  return definitions.map((item) => {
    const options = safeParseJson(item.options, [])
    return { ...item, options: Array.isArray(options) ? options.map((option) => ({ ...option })) : [] }
  })
})

const resetForm = () => {
  for (const key of Object.keys(formState)) delete formState[key]
  const filled = new Map((props.variables.fill_variables || []).map((item) => [item.variable_key, item]))
  for (const item of fields.value) {
    const value = filled.get(item.variable_key)?.value ?? item.default_value ?? ''
    formState[item.variable_key] = item.variable_type === 'checkbox_switch' ? value == 1 : value
  }
  nextTick(() => formRef.value?.clearValidate())
}

watch([() => props.open, () => props.variables], () => {
  // 重新打开或父页切换会话/机器人时换一份表单，旧异步校验不得提交到新会话。
  formVersion++
  resetForm()
}, { immediate: true, flush: 'sync' })

watch([() => props.open, container], ([open, dialog]) => {
  if (!props.inline || !dialog) return
  if (open && !dialog.open) dialog.show()
  if (!open && dialog.open) dialog.close()
}, { flush: 'post' })

onScopeDispose(() => { formVersion++ })

const getLength = (item) => item.max_input_length > 0 ? Number(item.max_input_length) : 50

const handleClose = () => {
  if (props.loading) return
  formVersion++
  resetForm()
  emit('close')
}

const captureSubmit = () => {
  submittedVersion = props.open && !props.loading ? formVersion : -1
}

const handleSubmit = () => {
  if (submittedVersion !== formVersion || !props.open || props.loading) return
  submittedVersion = -1
  const values = fields.value.map((item) => ({
    ...item,
    options: item.options.map((option) => ({ ...option })),
    value: item.variable_type === 'checkbox_switch'
      ? (formState[item.variable_key] ? 1 : 0)
      : formState[item.variable_key]
  }))
  emit('submit', values)
}

const focusInvalidField = async ({ outOfDate }) => {
  if (outOfDate || submittedVersion !== formVersion) return
  const version = formVersion
  await nextTick()
  if (version === formVersion) {
    formRef.value?.$el?.querySelector('.ant-form-item-has-error :is(input, [role="combobox"])')?.focus()
  }
}
</script>

<style lang="less">
// 弹层teleport到body，限定本组件专用类，沿原弹窗去除内容区外边距。
.customer-service-variable-modal .ant-modal .ant-modal-content {
  padding: 0;
}
</style>

<style lang="less" scoped>
.modal-header {
  height: 76px;
  display: flex;
  align-items: center;
  position: relative;
  .title {
    position: relative;
    z-index: 9;
    padding-left: 24px;
    margin: 0;
    color: var(--app-text-primary);
    font-size: 24px;
    font-weight: 500;
  }
  .banner-bg {
    height: 96px;
    position: absolute;
    left: 0;
    right: 0;
    top: -20px;
    overflow: hidden;
    background: linear-gradient(180deg, var(--app-selected), var(--app-bg-elevated));
  }
}
.form-body {
  padding: 16px 24px 0;
  max-height: 500px;
  overflow-y: auto;
  :deep(.ant-form-item) {
    margin-bottom: 16px;
  }
}
.form-footer {
  padding: 8px 24px 24px;
}
.preview-dialog {
  position: absolute;
  inset: auto 0 0;
  width: 100%;
  max-width: none;
  max-height: 100%;
  margin: 0;
  padding: 0;
  border: 0;
  background: var(--app-bg-elevated, #fff);
  color: var(--app-text-primary, #222);
  z-index: 2;

  &[open], .variable-form {
    display: flex;
    flex-direction: column;
    min-height: 0;
  }
  .form-body { overscroll-behavior: contain; }
  .form-footer { display: flex; gap: 8px; }
}
</style>

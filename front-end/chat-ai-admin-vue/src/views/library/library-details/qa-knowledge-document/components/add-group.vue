<template>
  <a-modal
    v-model:open="open"
    :title="modalTitle"
    :confirm-loading="saving"
    :closable="!saving"
    :cancel-button-props="{ disabled: saving }"
    :mask-closable="false"
    :keyboard="!saving"
    @ok="save"
  >
    <form class="library-group-form" @submit.prevent="save">
      <div class="form-item">
        <label :for="`${formId}-name`">{{ t('label_group_name') }} <span class="required" aria-hidden="true">*</span></label>
        <a-input
          :id="`${formId}-name`"
          ref="nameInput"
          v-model:value="formState.group_name"
          name="group_name"
          required
          :maxlength="50"
          :aria-invalid="!!nameError"
          :aria-describedby="nameError ? `${formId}-error` : undefined"
          :status="nameError ? 'error' : undefined"
          :placeholder="t('ph_input_group_name')"
          @update:value="nameError = ''"
          @keydown.enter="submitOnEnter"
        />
        <small v-if="nameError" :id="`${formId}-error`" class="required" role="alert">{{ nameError }}</small>
      </div>
      <template v-if="mode !== 'rename'">
        <div class="form-item">
          <label :for="`${formId}-parent`">{{ t('label_parent_group') }}</label>
          <a-select
            :id="`${formId}-parent`"
            v-model:value="formState.parent_id"
            :options="parentOptions"
            @update:value="nameError = ''"
          />
        </div>
        <div class="form-item">
          <label :for="`${formId}-description`">{{ t('label_group_description') }}</label>
          <a-textarea
            :id="`${formId}-description`"
            v-model:value="formState.description"
            name="description"
            :maxlength="255"
            :rows="2"
          />
        </div>
      </template>
    </form>
  </a-modal>
</template>

<script setup>
import { computed, nextTick, reactive, ref, useId } from 'vue'
import { message } from 'ant-design-vue'
import { saveLibraryGroup } from '@/api/library'
import { useI18n } from '@/hooks/web/useI18n'

const { t } = useI18n('views.library.library-details.qa-knowledge-document.components.add-group')
const props = defineProps({
  groups: { type: Array, default: () => [] },
  group_type: { type: [Number, String], default: 0 }
})
const emit = defineEmits(['ok'])
const formId = useId()
const open = ref(false)
const saving = ref(false)
const nameInput = ref(null)
const nameError = ref('')
const mode = ref('add')
const modalTitle = computed(() => t({
  add: 'title_create_group',
  'add-child': 'title_create_subgroup',
  rename: 'title_rename_group',
  edit: 'title_edit_group'
}[mode.value]))
const formState = reactive({ id: 0, library_id: 0, group_name: '', parent_id: 0, description: '' })
const isRoot = group => !Number(group.parent_id)
const parentOptions = computed(() => {
  const options = [{ value: 0, label: t('no_parent_group') }]
  if (formState.id && props.groups.some(group => Number(group.parent_id) === formState.id)) return options
  return options.concat(props.groups
    .filter(group => Number(group.id) > 0 && Number(group.id) !== formState.id && isRoot(group))
    .map(group => ({ value: Number(group.id), label: group.group_name })))
})

function show(data, action = data.id ? 'rename' : 'add') {
  mode.value = action
  nameError.value = ''
  Object.assign(formState, {
    id: action === 'add-child' ? 0 : Number(data.id || 0),
    library_id: data.library_id,
    group_name: action === 'add-child' ? '' : data.group_name || '',
    parent_id: Number((action === 'add-child' ? data.id : data.parent_id) || 0),
    description: action === 'add-child' ? '' : data.description || ''
  })
  open.value = true
  nextTick(() => nameInput.value?.focus({ cursor: 'all' }))
}
function submitOnEnter(event) {
  if (!event.isComposing) {
    event.preventDefault()
    save()
  }
}
async function save() {
  if (saving.value) return
  const groupName = formState.group_name.trim()
  const otherGroup = props.groups.some(group =>
    Number(group.id) > 0 && Number(group.id) !== formState.id &&
    Number(group.parent_id || 0) === formState.parent_id && group.group_name === groupName
  )
  const previous = props.groups.find(group => Number(group.id) === formState.id)
  if (!groupName || (otherGroup && (previous?.group_name !== groupName || Number(previous.parent_id || 0) !== formState.parent_id))) {
    nameError.value = t(groupName ? 'msg_duplicate_group' : 'msg_group_name_required')
    nameInput.value?.focus()
    return
  }
  saving.value = true
  try {
    const payload = {
      id: formState.id,
      library_id: formState.library_id,
      group_type: props.group_type,
      group_name: groupName
    }
    if (mode.value !== 'rename') {
      payload.parent_id = formState.parent_id
      payload.description = formState.description.trim()
    }
    await saveLibraryGroup(payload)
    message.success(t(formState.id ? 'msg_edit_group_success' : 'msg_create_group_success'))
    open.value = false
    emit('ok')
  } finally {
    saving.value = false
  }
}

defineExpose({ show })
</script>

<style lang="less" scoped>
.library-group-form { display: grid; gap: 16px; padding-block: 8px 12px; }
.form-item { display: grid; gap: 6px; }
.required { color: #d32029; }
</style>

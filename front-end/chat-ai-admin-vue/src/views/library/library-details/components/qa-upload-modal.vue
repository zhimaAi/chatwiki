<template>
  <div>
    <a-modal
      :width="680"
      v-model:open="open"
      :confirm-loading="confirmLoading"
      :title="t('title_upload_document')"
      @ok="handleSaveFiles"
      :mask-closable="!confirmLoading"
      :closable="!confirmLoading"
      :keyboard="!confirmLoading"
      :cancel-button-props="{ disabled: confirmLoading }"
      @cancel="handleCloseFileUploadModal"
    >
      <div class="alert-box">
        <a-alert show-icon>
          <template #message>
            <div>
              {{ t('msg_import_via_word_excel') }}<a
                href="/public/templates/faq-import-template-v2.docx"
                download
                >{{ t('label_word_template') }}</a
              >&nbsp;
              <a href="/public/templates/faq-import-template-v2.xlsx" download
                >{{ t('label_excel_template') }}</a
              >{{ t('msg_create_import_document') }}
            </div>
            <div>{{ t('msg_specify_extraction_rules') }}</div>
            <div>{{ t('msg_duplicate_question_override') }}</div>
          </template>
        </a-alert>
      </div>
      <div class="upload-file-box">
        <UploadFilesInput :type="2" v-model:value="fileList" @change="onFilesChange" />
      </div>
      <details v-if="fileList.length" class="advanced-settings" :open="advancedOpen" @toggle="advancedOpen = $event.currentTarget.open">
        <summary>{{ t('label_advanced_settings') }}</summary>
          <div class="set-box">
            <div class="group-field">
              <label :for="`${groupFieldId}-mode`">{{ t('label_belong_group') }}</label>
              <a-select :id="`${groupFieldId}-mode`" v-model:value="formState.group_mode" @change="groupError = null">
                <a-select-option :value="QA_GROUP_MODE_FIXED">{{ t('label_fixed_group') }}</a-select-option>
                <a-select-option :value="QA_GROUP_MODE_TEMPLATE">{{ t('label_group_from_template') }}</a-select-option>
              </a-select>
            </div>
            <div v-if="formState.group_mode === QA_GROUP_MODE_FIXED" class="group-field">
              <span aria-hidden="true">{{ t('label_fixed_group') }}</span>
              <div class="fixed-group-control">
                <LibraryGroupSelect
                  :id="groupFieldId"
                  v-model:value="formState.group_id"
                  :groups="groupLists"
                  :placeholder="t('ph_select_group')"
                  :label="t('label_fixed_group')"
                  style="inline-size: 100%"
                />
              </div>
            </div>
            <template v-else>
              <div v-for="level in groupLevels" :key="level" class="group-field">
                <label :for="`${groupFieldId}-${level}`">
                  {{ t(`label_${level}_group_${fileType === 'table' ? 'column' : 'marker'}`) }}
                  <span v-if="level === 'primary'" aria-hidden="true">*</span>
                </label>
                <select
                  v-if="fileType === 'table'"
                  :id="`${groupFieldId}-${level}`"
                  v-model="formState[`group_${level}_column`]"
                  class="group-column-select"
                  :disabled="columnsLoading"
                  :required="level === 'primary'"
                  :aria-invalid="groupError?.level === level"
                  :aria-describedby="groupDescription(level)"
                  @change="groupError = null"
                >
                  <option value="" :disabled="level === 'primary'">
                    {{ t(columnsLoading ? 'label_loading_columns' : 'ph_select_group_column') }}
                  </option>
                  <option v-for="item in excellQaLists" :key="item.value" :value="item.value">
                    {{ item.value }} · {{ item.lable }}
                  </option>
                </select>
                <a-input
                  v-else
                  :id="`${groupFieldId}-${level}`"
                  v-model:value="formState[`group_${level}_marker`]"
                  :placeholder="t('ph_input_marker')"
                  :aria-describedby="groupDescription(level)"
                  :aria-invalid="groupError?.level === level"
                  :maxlength="100"
                  :required="level === 'primary'"
                  autocapitalize="none"
                  autocorrect="off"
                  :spellcheck="false"
                  @change="groupError = null"
                />
              </div>
              <div :id="`${groupFieldId}-hint`" class="group-hint">
                {{ t('hint_group_template') }}
                <template v-if="fileType === 'word'">{{ t('hint_group_marker') }}</template>
              </div>
              <div v-if="groupError" :id="`${groupFieldId}-error`" class="group-error">
                {{ t(groupError.key) }}
              </div>
            </template>
          </div>
          <div class="set-box" v-if="fileType === 'table'">
            <div class="form-item">
              <div class="form-item-label required">{{ t('label_question_column') }}</div>
              <div class="form-item-body">
                <a-select
                  v-model:value="formState.question_column"
                  @change="groupError = null"
                  :placeholder="t('ph_select_column')"
                  style="width: 100%"
                >
                  <a-select-option
                    v-for="item in excellQaLists"
                    :value="item.value"
                    :key="item.value"
                    >{{ item.lable }}</a-select-option
                  >
                </a-select>
              </div>
            </div>
            <div class="form-item">
              <div class="form-item-label">{{ t('label_similar_question_column') }}</div>
              <div class="form-item-body">
                <a-select
                  v-model:value="formState.similar_column"
                  @change="groupError = null"
                  :placeholder="t('ph_select_similar_question_column')"
                  style="width: 100%"
                >
                  <a-select-option
                    v-for="item in excellQaLists"
                    :value="item.value"
                    :key="item.value"
                    >{{ item.lable }}</a-select-option
                  >
                </a-select>
              </div>
            </div>

            <div class="form-item">
              <div class="form-item-label required">{{ t('label_answer_column') }}</div>
              <div class="form-item-body">
                <a-select
                  v-model:value="formState.answer_column"
                  @change="groupError = null"
                  :placeholder="t('ph_select_answer_column')"
                  style="width: 100%"
                >
                  <a-select-option
                    v-for="item in excellQaLists"
                    :value="item.value"
                    :key="item.value"
                    >{{ item.lable }}</a-select-option
                  >
                </a-select>
              </div>
            </div>
          </div>
          <div class="set-box" v-else>
            <div class="form-item">
              <div class="form-item-label">{{ t('label_question_start_marker') }}</div>
              <div class="form-item-body">
                <a-input :placeholder="t('ph_input_marker')" v-model:value="formState.question_lable" @change="groupError = null" />
              </div>
            </div>
            <div class="form-item">
              <div class="form-item-label">{{ t('label_similar_question_start_marker') }}</div>
              <div class="form-item-body">
                <a-input :placeholder="t('ph_input_marker')" v-model:value="formState.similar_label" @change="groupError = null" />
              </div>
            </div>
            <div class="form-item">
              <div class="form-item-label">{{ t('label_answer_start_marker') }}</div>
              <div class="form-item-body">
                <a-input :placeholder="t('ph_input_marker')" v-model:value="formState.answer_lable" @change="groupError = null" />
              </div>
            </div>
          </div>
      </details>
    </a-modal>
  </div>
</template>

<script setup>
import LibraryGroupSelect from '@/views/library/library-details/components/library-group-select.vue'
import { ref, reactive, computed, nextTick, useId } from 'vue'
import UploadFilesInput from '../../add-library/components/upload-input.vue'
import { readLibFileExcelTitle, addLibraryFile } from '@/api/library/index'
import { message } from 'ant-design-vue'
import { useRoute } from 'vue-router'
import { useLibraryStore } from '@/stores/modules/library'
import { useI18n } from '@/hooks/web/useI18n'

const QA_GROUP_MODE_FIXED = 'fixed'
const QA_GROUP_MODE_TEMPLATE = 'template'

const { t } = useI18n('views.library.library-details.components.qa-upload-modal')
const libraryStore = useLibraryStore()

const route = useRoute()
const open = ref(false)
const confirmLoading = ref(false)
const fileList = ref([])
const fileType = computed(() => {
  const ext = fileList.value[0]?.name.split('.').pop().toLowerCase()
  return ext === 'docx' ? 'word' : 'table'
})
const groupFieldId = useId()
const groupLevels = ['primary', 'secondary']
const groupError = ref(null)
const columnsLoading = ref(false)
const advancedOpen = ref(true)

const emit = defineEmits(['ok'])
const excellQaLists = ref([])

const props = defineProps({
  library_id: {
    type: [Number, String],
    default: () => ''
  },
  groupLists: {
    type: Array,
    default: () => []
  },
})

const libraryId = computed(() => {
  return props.library_id || route.query.id
})

const getDefaultQaMarkers = () => ({
  question_lable: t('label_question'),
  answer_lable: t('label_answer'),
  similar_label: t('label_similar_question')
})

const groupExtractionDefaults = {
  group_primary_column: '',
  group_secondary_column: '',
  group_primary_marker: '',
  group_secondary_marker: ''
}

const formState = reactive({
  question_column: void 0,
  answer_column: void 0,
  similar_column: void 0,
  ...getDefaultQaMarkers(),
  group_id: void 0,
  group_mode: QA_GROUP_MODE_FIXED,
  ...groupExtractionDefaults
})

const show = (groupId) => {
  onFilesChange([])
  formState.group_id = groupId >= 0 ? groupId : void 0
  formState.group_mode = QA_GROUP_MODE_FIXED
  advancedOpen.value = true
  open.value = true
}

const getExcelQaTitle = async (file) => {
  const formData = new FormData()
  formData.append('library_files', file)
  columnsLoading.value = true
  try {
    const res = await readLibFileExcelTitle(formData)
    if (fileList.value[0] !== file) return
    excellQaLists.value = Object.entries(res.data).map(([value, lable]) => ({ value, lable }))
      .sort((a, b) => a.value.length - b.value.length || a.value.localeCompare(b.value))
    for (const [level, names] of [
      ['primary', ['一级分组', 'primary group']],
      ['secondary', ['二级分组', 'secondary group']]
    ]) {
      const headers = excellQaLists.value.filter((item) => names.includes(item.lable?.trim().toLowerCase()))
      const field = `group_${level}_column`
      if (headers.length === 1 && !formState[field]) formState[field] = headers[0].value
    }
  } catch {
    // Request errors use the API client's existing feedback.
  } finally {
    if (fileList.value[0] === file) columnsLoading.value = false
  }
}

const groupDescription = (level) => {
  const hint = `${groupFieldId}-hint`
  return groupError.value?.level === level ? `${hint} ${groupFieldId}-error` : hint
}

const showGroupError = (key, level = 'primary') => {
  groupError.value = { key, level }
  advancedOpen.value = true
  nextTick(() => document.getElementById(`${groupFieldId}-${level}`)?.focus())
}

const handleSaveFiles = async () => {
  if (confirmLoading.value) return
  if (fileList.value.length == 0) {
    message.error(t('msg_select_file'))
    return
  }

  const formData = new FormData()

  formData.append('library_id', libraryId.value)
  formData.append('library_files', fileList.value[0])
  const isTableType = fileType.value === 'table'
  if (isTableType) {
    if(!formState.question_column){
      advancedOpen.value = true
      return message.error(t('msg_select_question_column'))
    }
    if(!formState.answer_column){
      advancedOpen.value = true
      return message.error(t('msg_select_answer_column'))
    }
    formData.append('question_column', formState.question_column)
    formData.append('answer_column', formState.answer_column)
    formState.similar_column && formData.append('similar_column', formState.similar_column)
  } else {
    formData.append('question_lable', formState.question_lable)
    formData.append('answer_lable', formState.answer_lable)
    formData.append('similar_label', formState.similar_label)
  }
  formData.append('qa_group_mode', formState.group_mode)
  if (formState.group_mode === QA_GROUP_MODE_FIXED) {
    formData.append('group_id', formState.group_id >= 0 ? formState.group_id : 0)
  } else if (isTableType) {
    const columns = [formState.question_column, formState.answer_column, formState.similar_column]
    if (!formState.group_primary_column) return showGroupError('msg_select_primary_group_column')
    for (const level of groupLevels) {
      const column = formState[`group_${level}_column`]
      if (!column) continue
      if (columns.includes(column)) return showGroupError('msg_group_column_conflict', level)
      columns.push(column)
      formData.append(`qa_group_${level}_column`, column)
    }
  } else {
    const markers = [formState.question_lable, formState.answer_lable, formState.similar_label]
      .map((value) => value.trim()).filter(Boolean)
    if (!formState.group_primary_marker.trim()) return showGroupError('msg_enter_primary_group_marker')
    for (const level of groupLevels) {
      const marker = formState[`group_${level}_marker`].trim()
      if (!marker) continue
      if (markers.some((other) => marker.startsWith(other) || other.startsWith(marker))) {
        return showGroupError('msg_group_marker_conflict', level)
      }
      markers.push(marker)
      formData.append(`qa_group_${level}_marker`, marker)
    }
  }
  formData.append('is_qa_doc', 1)
  formData.append('qa_index_type', libraryStore.qa_index_type)
  confirmLoading.value = true
  try {
    const res = await addLibraryFile(formData)
    if (res.data?.type === 'vip_limits') {
      message.error(t('msg_upload_quota'))
      return
    }
    if (!res.data?.file_ids?.length) {
      message.error(t('msg_import_failed'))
      return
    }
    message.success(t('msg_import_accepted'))
    emit('ok')
    open.value = false
    handleCloseFileUploadModal()
  } catch {
    // Request errors use the API client's existing feedback.
  } finally {
    confirmLoading.value = false
  }
}

const handleCloseFileUploadModal = () => {
  onFilesChange([])
}

const onFilesChange = (files) => {
  formState.question_column = void 0
  formState.answer_column = void 0
  formState.similar_column = void 0
  Object.assign(formState, getDefaultQaMarkers(), groupExtractionDefaults)
  groupError.value = null
  excellQaLists.value = []
  columnsLoading.value = false
  fileList.value = files || []
  if (fileList.value.length && fileType.value === 'table') {
    getExcelQaTitle(fileList.value[0])
  }
}
defineExpose({
  show
})
</script>

<style lang="less" scoped>
.alert-box {
  margin: 16px 0;
  ::v-deep(.ant-alert) {
    align-items: baseline;
  }
  ::v-deep(.anticon.anticon-info-circle) {
    position: relative;
    top: 2px;
  }
}

.advanced-settings {
  margin-top: 16px;
  > summary {
    color: #2475fc;
    cursor: pointer;
  }
}
.group-field {
  display: flex;
  flex: 1 1 210px;
  min-inline-size: 0;
  align-items: center;
  gap: 8px;
  :is(.ant-select, .ant-input, .group-column-select, .fixed-group-control) {
    flex: 1;
    min-inline-size: 0;
  }
}
.group-column-select {
  min-height: 32px;
  padding-inline: 8px;
  border: 1px solid #767676;
  border-radius: 6px;
  background-color: #fff;
  color: inherit;
  font: inherit;
  &[aria-invalid='true'] {
    border-color: #a8071a;
  }
}
.group-hint {
  width: 100%;
  color: #595959;
}
.group-error {
  width: 100%;
  color: #a8071a;
}
.set-box {
  padding: 12px 16px;
  background: #f2f2f2;
  border-radius: 6px;
  margin-top: 6px;
  display: flex;
  align-items: center;
  gap: 12px;
  flex-wrap: wrap;
  .form-item {
    width: calc(50% - 6px);
    display: flex;
    align-items: center;
    .form-item-body {
      flex: 1;
    }
  }
  .form-item-label.required{

    &::before{
      content: '*';
      margin-right: 2px;
      color: red;
      font-weight: 600;
      font-size: 14px;
    }
  }
}
</style>

<style lang="less" scoped>
.breadcrumb-block {
  height: 48px;
  display: flex;
  align-items: center;
}
.page-title {
  height: 38px;
  border-radius: 2px;
  display: flex;
  gap: 8px;
  align-items: center;
  color: #262626;
  margin-bottom: 16px;
  font-weight: 600;
  font-size: 14px;
  line-height: 22px;
  .title {
    font-weight: 600;
    font-size: 14px;
    line-height: 22px;
  }
}
.document-segmentation {
  position: relative;
  height: 100%;
  overflow: hidden;
  display: flex;
  flex-flow: column nowrap;
  .page-container {
    display: flex;
    flex: 1;
    overflow: hidden;

    .page-left {
      width: 430px;
      height: 100%;
      overflow-y: auto;
      &::-webkit-scrollbar {
        display: none;
      }
    }
    .page-right {
      flex: 1;
      height: 100%;
      padding-left: 24px;
      overflow: hidden;
    }
  }
}
.document-fragment-preview {
  display: flex;
  flex-flow: column nowrap;
  height: 100%;
  overflow: hidden;

  padding: 14px 16px;
  background-color: #f2f4f7;

  .preview-header {
    display: flex;
    height: 22px;
    line-height: 22px;
    font-size: 14px;

    .label-text {
      font-weight: 600;
      color: #242933;
    }
    .fragment-number {
      padding-left: 8px;
      color: #7a8699;
    }
  }

  .preview-box {
    flex: 1;
    overflow-y: auto;
    .fragment-item {
      margin-top: 8px;
      &.fragment-father-son-item{
        margin: 0;
      }
    }
  }
}
.footer-btn-box {
  height: 56px;
  position: fixed;
  left: 16px;
  right: 16px;
  bottom: 16px;
  background: #fff;
  border-top: 1px solid #f0f0f0;
  box-shadow: 0 -8px 4px 0 #00000014;
  border-radius: 0 0 8px 8px;
  display: flex;
  align-items: center;
  justify-content: center;
  gap: 8px;
}

.loading-wrap {
  position: absolute;
  z-index: 99;
  top: 100px;
  left: 0;
  right: 0;
  bottom: 0;
  width: 100%;
  display: flex;
  align-items: center;
  justify-content: center;
  background-color: rgba(255, 255, 255, 0.3);
}

.loading-box {
  display: flex;
  flex-direction: column;
  justify-content: center;
  align-items: center;
  color: #595959;
  margin-top: 200px;
}
</style>

<template>
  <!-- loading -->
  <div class="loading-wrap" v-if="spinning">
    <a-spin></a-spin>
  </div>

  <div class="document-segmentation">
    <div class="breadcrumb-block">
      <a-breadcrumb>
        <a-breadcrumb-item>
          <router-link to="/library/list"> {{ t('breadcrumb_knowledge_base') }} </router-link></a-breadcrumb-item
        >
        <a-breadcrumb-item>
          <router-link
            :to="{
              path: '/library/details/knowledge-document',
              query: {
                id: libFileInfo.library_id
              }
            }"
          >
            {{ libFileInfo.library_name }}{{ t('breadcrumb_knowledge_base_suffix') }}</router-link
          >
        </a-breadcrumb-item>
        <a-breadcrumb-item>{{ t('breadcrumb_segmentation_setting') }}</a-breadcrumb-item>
      </a-breadcrumb>
    </div>
    <div class="page-title">
      <LeftOutlined @click="goBack" />
      <span class="title">{{ t('page_title') }}</span>
      <!-- <div class="page-title-right" v-if="library_type == 0" style="margin-left: auto">
        <a-button type="primary" :loading="saveLoading" @click="handleSaveLibFileSplit"
          >保存</a-button
        >
      </div> -->
    </div>
    <div class="page-container">
      <div class="page-left">
        <SegmentationSetting
          :excellQaLists="excellQaLists"
          :libFileInfo="libFileInfo"
          :library_type="library_type"
          :mode="settingMode"
          ref="segmentationSettingRef"
          @change="onChangeSetting"
          @changeChunkType="onChangeChunkType"
          @save="handleSaveLibFileSplit"
          @validate="onValidate"
        />
      </div>
      <div class="page-right">
        <div class="document-fragment-preview">
          <div class="preview-header">
            <span class="label-text">{{ t('segmentation_preview') }}</span>
            <span class="fragment-number">{{ t('fragment_total', { total: documentFragmentTotal }) }}</span>
          </div>
          <Empty v-if="isEmpty && !aiLoading"></Empty>
          <div v-if="aiLoading" class="loading-box"><a-spin />{{ t('data_processing') }}</div>
          <div class="preview-box" ref="previewBoxRef">
            <div
              class="fragment-item"
              :class="{'fragment-father-son-item': formData.chunk_type == 4}"
              v-for="(item, index) in documentFragmentList"
              :key="index"
            >
              <DocumentFragment
                :chunk_type="formData.chunk_type"
                :father_chunk_paragraph_number="item.father_chunk_paragraph_number"
                :number="item.number"
                :title="item.title"
                :content="item.content"
                :total="item.word_total"
                :question="item.question"
                :answer="item.answer"
                :images="item.images"
                :indexNum="index"
                :isNeedDashedLine="getIsNeedDashedLine(item, index)"
                :similar_question_list="item.similar_question_list"
                @delete="handleDeleteFragment(index)"
                @edit="handleEditFragment(item, index)"
                @upwardMerge="handleUpwardMerge(index)"
              />
            </div>
          </div>
        </div>
      </div>
    </div>
    <!-- <div class="footer-btn-box" v-if="library_type == 2">
      <a-button type="primary" :loading="saveLoading" @click="handleSaveLibFileSplit"
        >保存</a-button
      >
    </div> -->
    <!-- 设置 -->
    <EditFragmentAlert ref="editFragmentAlertRef" @ok="saveFragment" />
  </div>
</template>

<script setup>
import { toReasoningEffort } from '@/utils/reasoning-effort'
import { ref, createVNode, computed, onUnmounted, onMounted } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { Modal, message } from 'ant-design-vue'
import { ExclamationCircleOutlined, LeftOutlined } from '@ant-design/icons-vue'
import Empty from './components/empty.vue'
import SegmentationSetting from './components/segmentation-setting.vue'
import DocumentFragment from './components/document-fragment.vue'
import EditFragmentAlert from './components/edit-fragment-alert.vue'
import { useI18n } from '@/hooks/web/useI18n'

import {
  getLibFileSplit,
  getLibFileSplitPreview,
  getLibFileSplitAiChunks,
  getLibFileInfo,
  saveLibFileSplit,
  getLibraryInfo,
  getLibFileExcelTitle
} from '@/api/library/index'
import { useLibraryStore } from '@/stores/modules/library'
import {useMathJax} from "@/composables/useMathJax.js";

const { t } = useI18n('views.library.document-segmentation.document-segmentation')

const libraryStore = useLibraryStore()
const route = useRoute()
const router = useRouter()
const { renderMath } = useMathJax()

const { setInitDocumentFragmentList } = libraryStore
const { document_id } = route.query
const spinning = ref(true)
const settingMode = ref(1) // 1 表格，0 非表格
const current_chunk_type = ref(1)
let itWasEdited = false
const defaultAiChunkPrumpt = t('default_ai_chunk_prompt')
let formData = {
  id: document_id,
  separators_no: '', // 自定义分段-分隔符序号集
  chunk_size: 512, // 自定义分段-分段最大长度 默认512，最大值不得超过2000
  not_merged_text: false,
  chunk_overlap: 50, // 自定义分段-分段重叠长度 默认为50，最小不得低于10，最大不得超过最大分段长度的50%
  is_qa_doc: 0, // 0 普通文档 1 QA文档
  question_lable: '', // QA文档-问题开始标识符
  similar_label: '', // QA文档-相似度标识符
  answer_lable: '', // QA文档-答案开始标识符
  enable_extract_image: true,
  ai_chunk_size: 5000, // ai大模型分段最大字符数
  ai_chunk_model:'', // ai大模型分段模型名称
  ai_chunk_model_config_id: '', // ai大模型分段模型配置id
  ai_chunk_enable_thinking: 0, // AI大模型分段深度思考开关
  ai_chunk_reasoning_effort: 'none',
  ai_chunk_prumpt: defaultAiChunkPrumpt,
  ai_chunk_task_id: ''  //  ai分段数据id，如果有ai分段数据就有值
}
let isEdit = false

const segmentationSettingRef = ref(null)

const onChangeSetting = (data) => {
  if (typeof data.separators_no == 'object') {
    data.separators_no = JSON.stringify(data.separators_no)
  }
  if (typeof data.father_chunk_separators_no == 'object') {
    data.father_chunk_separators_no = JSON.stringify(data.father_chunk_separators_no)
  }
  if (typeof data.son_chunk_separators_no == 'object') {
    data.son_chunk_separators_no = JSON.stringify(data.son_chunk_separators_no)
  }
  isEdit = true
  formData = {
    ...formData,
    ...data
  }
  if (itWasEdited) {
    Modal.confirm({
      title: t('alert_reminder'),
      icon: createVNode(ExclamationCircleOutlined),
      content: t('alert_content_changed'),
      okText: t('alert_confirm'),
      okType: 'danger',
      cancelText: t('alert_cancel'),
      onOk() {
        itWasEdited = false
        getDocumentFragment('create')
      },
      onCancel() {}
    })
  } else {
    itWasEdited = false
    getDocumentFragment('create')
  }
}

// 获取文档状态（是否已经转换为PDF）
let maxLoopNumber = 60 * 10
let loopNumber = 0
let library_id = null
const libFileInfo = ref({})

const library_type = ref(0)
const getDocumentStatus = () => {
  if (!spinning.value) {
    spinning.value = true
  }

  getLibFileInfo({ id: document_id }).then(async (res) => {
    const { status } = res.data
    library_type.value = res.data.library_type
    libFileInfo.value = res.data
    formData = {
      ...formData,
      separators_no: res.data.separators_no || '[12,11]',
      chunk_size: +res.data.chunk_size || 512,
      not_merged_text: res.data.not_merged_text  == 'true',
      ai_chunk_size: +res.data.ai_chunk_size || 5000, // ai模型的默认值是5000
      chunk_overlap: +res.data.chunk_overlap || 50,
      is_qa_doc: library_type.value == 2 ? 1 : 0,
      question_lable: res.data.question_lable,
      similar_label: res.data.similar_label,
      answer_lable: res.data.answer_lable,
      question_column: res.data.question_column,
      similar_column: res.data.similar_column,
      answer_column: res.data.answer_column,
      enable_extract_image: res.data.enable_extract_image == 'true',
      qa_index_type: +res.data.qa_index_type,

      chunk_type: +res.data.chunk_type,
      semantic_chunk_size: +res.data.semantic_chunk_size || 512,
      semantic_chunk_overlap: +res.data.semantic_chunk_overlap || 50,
      semantic_chunk_threshold: +res.data.semantic_chunk_threshold || 90,
      semantic_chunk_use_model: res.data.semantic_chunk_use_model || '',
      ai_chunk_prumpt: res.data.ai_chunk_prumpt || '',
      ai_chunk_model: res.data.ai_chunk_model || '',
      ai_chunk_enable_thinking: +res.data.ai_chunk_enable_thinking || 0,
      ai_chunk_reasoning_effort: toReasoningEffort(res.data.ai_chunk_enable_thinking, res.data.ai_chunk_reasoning_effort),
      semantic_chunk_model_config_id:
        res.data.semantic_chunk_model_config_id > 0 ? res.data.semantic_chunk_model_config_id : '',
      ai_chunk_model_config_id:
        res.data.ai_chunk_model_config_id > 0 ? res.data.ai_chunk_model_config_id : '',
      ai_chunk_task_id: res.data.ai_chunk_task_id || '',
      father_chunk_paragraph_type: +res.data.father_chunk_paragraph_type || 2,
      father_chunk_separators_no: res.data.father_chunk_separators_no || '[12,11]',
      father_chunk_chunk_size: +res.data.father_chunk_chunk_size || 1024,
      son_chunk_separators_no: res.data.son_chunk_separators_no || '[8,10]',
      son_chunk_chunk_size: +res.data.son_chunk_chunk_size || 512,
    }

    if (res.data.chunk_type == 0) {
      formData = {
        ...formData,
        separators_no: res.data.normal_chunk_default_separators_no,
        chunk_size: res.data.normal_chunk_default_chunk_size,
        not_merged_text: res.data.normal_chunk_default_not_merged_text == 'true',
        chunk_overlap: res.data.normal_chunk_default_chunk_overlap,
        chunk_type: +res.data.default_chunk_type,
        semantic_chunk_size: +res.data.semantic_chunk_default_chunk_size,
        semantic_chunk_overlap: +res.data.semantic_chunk_default_chunk_overlap,
        semantic_chunk_threshold: +res.data.semantic_chunk_default_threshold,
        semantic_chunk_use_model: res.data.default_use_model || '',
        semantic_chunk_model_config_id: res.data.default_model_config_id > 0 ? res.data.default_model_config_id : ''
      }
    }

    let canRetryQAGroupImport = false
    if (status == 3 && library_type.value == 2 && res.data.async_split_params) {
      try {
        const group = JSON.parse(res.data.async_split_params)
        canRetryQAGroupImport = Boolean(
          group?.qa_group_primary_column || group?.qa_group_primary_marker || group?.qa_group_column || group?.qa_group_marker
        )
      } catch {
        canRetryQAGroupImport = false
      }
    }

    // await getInfo(res.data.library_id)
    if (status == 0) {
      loopNumber++
      if (loopNumber > maxLoopNumber) {
        Modal.error({
          title: t('alert_reminder'),
          content: t('alert_parse_slow')
        })
        return
      }
      setTimeout(() => {
        getDocumentStatus()
      }, 1000)
    } else if (status == 4 || status == 2 || canRetryQAGroupImport) {
      spinning.value = false
      settingMode.value = parseInt(res.data.is_table_file)
      library_id = res.data.library_id

      if (library_type.value == 2) {
        if (formData.question_lable || formData.question_column) {
          getDocumentFragment()
        }
      } else {
        getDocumentFragment()
      }
      // library_type.value  != 2 && getDocumentFragment()
    } else {
      router.replace('/library/details?id=' + res.data.library_id)
    }

    if (res.data.is_table_file == 1) {
      getExcelQaTitle()
    }
  })
}

onMounted(async() => {
  await getDocumentStatus()
})

const excellQaLists = ref([])
const getExcelQaTitle = () => {
  // 获取excel的QA  问题所在列 下拉列表
  getLibFileExcelTitle({ id: document_id }).then((res) => {
    let datas = []
    for (let key in res.data) {
      datas.push({
        lable: res.data[key],
        value: key
      })
    }
    excellQaLists.value = datas
  })
}

// 获取文档切片
const isAiSave = ref(false)
const aiLoading = ref(false)
const task_id = ref('');
const error = ref(null);
let timer = null // 轮询定时器
const documentFragmentList = ref([])
const initDocumentFragmentList = ref([])
const documentFragmentTotal = ref(0)
const isEmpty = computed(() => documentFragmentTotal.value <= 0)

const getDocumentFragment = (type) => {

  let params = {
    ...formData,
    semantic_chunk_model_config_id: formData.semantic_chunk_model_config_id
      ? +formData.semantic_chunk_model_config_id
      : 0,
    ai_chunk_model_config_id: formData.ai_chunk_model_config_id
      ? +formData.ai_chunk_model_config_id
      : 0,
  }

  if (formData.chunk_type == 3) {
    // 之前有分段数据可以传taskid过去直接获取
    if (formData.ai_chunk_task_id && !type) {
      params.ai_chunk_task_id = formData.ai_chunk_task_id
    }

    if (type && type === 'create') {
      // 如果是主动点击的生成分段预览则不传taskid
      params.ai_chunk_preview = true
      delete params.ai_chunk_task_id
    }
  }
  let fun = getLibFileSplit
  if(type ==  'create'){
    fun = getLibFileSplitPreview
  }

  return fun(params)
    .then((res) => {
      initDocumentFragmentList.value = res.data.list || []
      setInitDocumentFragmentList(initDocumentFragmentList.value)
      documentFragmentList.value = res.data.list || []
      documentFragmentTotal.value = res.data.list.length || 0
      renderMath(previewBoxRef.value)

      if (formData.chunk_type == 3) {
        // ai分段
        task_id.value = res.data.split_params?.ai_chunk_task_id || ''
        aiLoading.value = true
        segmentationSettingRef.value.reLoading = true
        error.value = null
        // 之前没有ai分段数据，重新异步请求ai分段数据
        // 之前不管有没有ai分段数据，只要是点击生成分段预览则重新异步请求ai分段数据
        if (!formData.ai_chunk_task_id && settingMode.value != 1 || (type && type === 'create')) {
          // 清空之前的页面分段数据，重新请求
          documentFragmentList.value = []
          documentFragmentTotal.value = 0
          startPolling()
        } else {
          aiLoading.value = false
          segmentationSettingRef.value.reLoading = false
        }
      }
    })
    .finally(() => {
      if (formData.chunk_type != 3) {
        segmentationSettingRef.value.reLoading = false
        segmentationSettingRef.value.saveLoading = false
      }
    })
}

const onChangeChunkType = (chunk_type) => {
  current_chunk_type.value = chunk_type
}

// 轮询查询结果
const pollData = async () => {
  try {
    const res = await getAiDocumentFragment()

    // 条件1: 接口返回错误信息
    if (res.data.err_msg) {
      error.value = res.data.err_msg;
      return true; // 停止轮询
    }

    // 条件2: 接口返回有效数据
    if (res.data.list?.length > 0) {
      initDocumentFragmentList.value = res.data.list || []
      setInitDocumentFragmentList(initDocumentFragmentList.value)
      documentFragmentList.value = res.data.list || []
      documentFragmentTotal.value = res.data.list.length || 0
      return true; // 停止轮询
    }

    return false; // 继续轮询
  } catch (err) {
    error.value = t('message_request_exception');
    return true; // 停止轮询
  }
};

function formatError (errorStr) {
  return errorStr.split("message:")[1]
}

// 启动轮询控制
const startPolling = () => {
  const executePoll = async () => {
    const shouldStop = await pollData();
    if (!shouldStop) {
      timer = setTimeout(executePoll, 3000); // 3秒后再次执行
    } else {
      aiLoading.value = false
      segmentationSettingRef.value.reLoading = false
      segmentationSettingRef.value.saveLoading = false
      if (timer !== null) {
        clearTimeout(timer);
        timer = null;
      }
      if (isAiSave.value) {
        // 保存
        handleSaveLibFileSplit()
      }

      if (error.value) {
        let errorText = formatError(error.value)
        Modal.error({
          title: t('alert_segmentation_failed'),
          content: errorText ? t('alert_model_failed_reason', { reason: errorText }) : t('alert_model_failed')
        })
      }
    }
  };
  executePoll(); // 立即执行首次查询
};

const getAiDocumentFragment = () => {
  return getLibFileSplitAiChunks({
    id: formData.id,
    task_id: task_id.value
  })
}

// 编辑文档片段
const editFragmentAlertRef = ref(null)
let editFragmentIndex = null

const handleEditFragment = (item, index) => {
  let { title, content, question, answer, images, mini_card, similar_question_list } = item
  editFragmentIndex = index
  editFragmentAlertRef.value.open({ title, content, question, answer, images, mini_card, similar_question_list })
}

const saveFragment = ({ title, content, question, answer, images, mini_cards, similar_question_list }) => {
  if (
    documentFragmentList.value[editFragmentIndex].title != title ||
    documentFragmentList.value[editFragmentIndex].content != content ||
    documentFragmentList.value[editFragmentIndex].question != question ||
    documentFragmentList.value[editFragmentIndex].answer != answer
  ) {
    itWasEdited = true
  }
  documentFragmentList.value[editFragmentIndex].title = title
  documentFragmentList.value[editFragmentIndex].content = content
  documentFragmentList.value[editFragmentIndex].question = question
  documentFragmentList.value[editFragmentIndex].answer = answer
  documentFragmentList.value[editFragmentIndex].images = images
  documentFragmentList.value[editFragmentIndex].mini_card = mini_cards || []
  documentFragmentList.value[editFragmentIndex].similar_question_list = similar_question_list ? similar_question_list.split('\n') : []

  documentFragmentList.value[editFragmentIndex].word_total =
    answer.length + question.length + content.length
}

// 删除文档片段
const handleDeleteFragment = (index) => {
  Modal.confirm({
    title: t('alert_reminder'),
    icon: createVNode(ExclamationCircleOutlined),
    content: t('alert_delete_fragment'),
    okText: t('alert_confirm'),
    okType: 'danger',
    cancelText: t('alert_cancel'),
    onOk() {
      itWasEdited = true
      documentFragmentList.value.splice(index, 1)
    },
    onCancel() {}
  })
}

// 向上合并分段
const handleUpwardMerge = (index) => {
  console.log(index , documentFragmentList.value, '==')
  // 将index位置的分段数据与index-1位置的分段数据合并 只合并content字段 word_total字段为合并后content的长度 index-1位置的分段数据删除
  if (index > 0) {
    documentFragmentList.value[index - 1].content += documentFragmentList.value[index].content
    documentFragmentList.value[index - 1].word_total = documentFragmentList.value[index - 1].content.length
    documentFragmentList.value.splice(index, 1)
  }
}


const validateMessage = ref('')
const onValidate = (data) => {
  // 获取错误信息
  validateMessage.value = data
}

const saveLoading = ref(false)

const updataFormData = () => {
  let data = segmentationSettingRef.value.formState
  data = JSON.parse(JSON.stringify(data))
  if (typeof data.separators_no == 'object') {
    data.separators_no = JSON.stringify(data.separators_no)
  }
  if (typeof data.father_chunk_separators_no == 'object') {
    data.father_chunk_separators_no = JSON.stringify(data.father_chunk_separators_no)
  }
  if (typeof data.son_chunk_separators_no == 'object') {
    data.son_chunk_separators_no = JSON.stringify(data.son_chunk_separators_no)
  }
  formData = {
    ...formData,
    ...data
  }
}
const handleSaveLibFileSplit = async () => {
  // 如果右侧的数据不是当前保存选中的分段类型则清空内容重新分段
  // 如果之前已经分段成功了，保存的时候不再另外分段了
  // if (documentFragmentTotal.value <= 0 || formData.chunk_type != current_chunk_type.value) {
  //   updataFormData()
  //   await getDocumentFragment()
  // }

  updataFormData()
  if (validateMessage.value) {
    return message.error(validateMessage.value)
  }

  if (formData.chunk_type == 3 && !documentFragmentList.value.length) {
    // ai分段的保存
    isAiSave.value = true
    return false
  }

  // 如果点击了生成预览，则不传ai_chunk_task_id, 没点击生成预览，则传ai_chunk_task_id
  if (task_id.value !== formData.ai_chunk_task_id) {
    delete formData.ai_chunk_task_id
  }

  let split_params = {
    ...formData,
    chunk_async: true,
    semantic_chunk_model_config_id: formData.semantic_chunk_model_config_id
      ? +formData.semantic_chunk_model_config_id
      : 0,
    ai_chunk_model_config_id: formData.ai_chunk_model_config_id
      ? +formData.ai_chunk_model_config_id
      : 0,
    ai_chunk_enable_thinking: formData.ai_chunk_enable_thinking || 0,
    ai_chunk_reasoning_effort: toReasoningEffort(formData.ai_chunk_enable_thinking, formData.ai_chunk_reasoning_effort),
    is_table_file: settingMode.value
  }

  delete split_params.id
  if (library_type.value == 2) {
    delete split_params.qa_index_type
  }

  let parmas = {
    id: document_id,
    chunk_async: true,
    word_total: documentFragmentTotal.value,
    split_params: JSON.stringify(split_params),
    list: JSON.stringify(documentFragmentList.value.map(item => {
      const cards = item.mini_card || item.mini_cards || []
      const rest = { ...item }
      delete rest.mini_card
      delete rest.mini_cards
      return {
        ...rest,
        mini_card: cards.map(card => card.id).join(',')
      }
    }))
  }

  if (split_params.is_qa_doc == 1 && library_type.value != 2) {
    parmas.qa_index_type = split_params.qa_index_type
  }

  saveLoading.value = true

  saveLibFileSplit(parmas)
    .then(() => {
      message.success(t('message_save_success'))
      let page = 1
      if (route.query.page) {
        page = route.query.page
      }
      router.replace('/library/details?id=' + library_id + '&page=' + page)
    })
    .finally(() => {
      saveLoading.value = false
    })
    .catch((err) => {
      console.log(err, '==')
      err.data && err.data.index && handleScrollToErrorDom(err.data.index)
    })
}

// 取消和上一步
const handleCancel = () => {
  Modal.confirm({
    title: t('alert_exit_confirm'),
    icon: createVNode(ExclamationCircleOutlined),
    content: '',
    okText: t('alert_confirm'),
    okType: 'danger',
    cancelText: t('alert_cancel'),
    onOk() {
      router.replace('/library/details?id=' + library_id)
    },
    onCancel() {}
  })
}

const previewBoxRef = ref(null)
const handleScrollToErrorDom = (index) => {
  index = index - 1
  let fragmentElements = previewBoxRef.value.querySelectorAll('.fragment-item')
  if (fragmentElements.length >= index) {
    let scorllElement = fragmentElements[index]
    scorllElement.scrollIntoView({ behavior: 'smooth', block: 'start', inline: 'nearest' })
  }
}
const goBack = () => {
  router.back()
}

function getIsNeedDashedLine(item, index) {
  if(formData.chunk_type != 4){
    return false
  }
  if(index == 0){
    return false
  }
  let preItem = documentFragmentList.value[index - 1]
  if(item.father_chunk_paragraph_number == preItem.father_chunk_paragraph_number){
    return true
  }

  return false

}

// 组件卸载时清理
onUnmounted(() => {
  if (timer) {
    clearTimeout(timer);
    timer = null;
  }
});
</script>

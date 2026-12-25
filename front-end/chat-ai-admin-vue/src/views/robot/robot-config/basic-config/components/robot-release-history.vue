<template>
  <a-drawer :open="open" :title="t('history')" role="dialog" :aria-label="t('history')" :aria-hidden="!open"
    :width="'min(100vw, 448px)'" :body-style="{ padding: '20px' }" @close="$emit('update:open', false)" @after-open-change="$emit('afterOpenChange', $event)">
    <p class="drawer-intro">{{ t('history_intro') }}</p>
    <button type="button" class="draft-row" :class="{ selected: !selectedId }" :aria-pressed="!selectedId" :disabled="busy" @click="$emit('select', null)">
      <strong>{{ t('draft') }}</strong>
      <span>{{ hasDraft && draftTime ? t('last_saved', { time: formatTime(draftTime) }) : t('no_draft_changes') }}</span>
    </button>
    <h3 class="history-heading">{{ t('published_versions') }}</h3>
    <a-spin :spinning="firstLoading || loading">
      <ul v-if="versions.length" class="version-list">
        <li v-for="item in versions" :key="item.version_id" class="version-item" :class="{ selected: isSelected(item) }">
          <div class="version-heading">
            <button type="button" class="version-select" :aria-pressed="isSelected(item)" :disabled="busy" @click="$emit('select', item)">
              <strong>v{{ item.version }}</strong>
              <span v-if="isOnline(item)" class="online-tag">{{ t('online') }}</span>
            </button>
            <a-popover placement="left" trigger="click">
              <template #content>
                <div class="version-meta">
                  <div>{{ t('publisher') }}: {{ item.publisher_name }}</div>
                  <div>IP: {{ item.client_ip || '—' }}</div>
                  <div>User Agent: {{ item.user_agent || '—' }}</div>
                </div>
              </template>
              <a-button type="text" :aria-label="t('version_metadata', { version: item.version })"><FileTextOutlined /></a-button>
            </a-popover>
          </div>
          <div class="version-date">{{ formatTime(item.create_time) }} · {{ item.publisher_name || '—' }}</div>
          <p v-if="item.version_desc" class="version-desc">{{ item.version_desc }}</p>
          <div class="version-links">
            <a :href="compareHref(item)" :aria-label="t('compare_version', { version: item.version })" target="_blank" rel="noopener noreferrer">{{ t('compare') }}</a>
            <a-button v-if="firstPage?.can_edit" type="link" :disabled="busy"
              :aria-label="t('restore_version', { version: item.version })" @click="$emit('restore', item)">{{ t('restore') }}</a-button>
          </div>
        </li>
      </ul>
      <a-empty v-else-if="!firstLoading && !firstFailed" :description="t('empty')" />
      <a-alert v-if="failed || firstFailed" :message="t('load_failed')" type="warning" show-icon />
      <a-button v-if="cursor || failed || firstFailed" type="link" :disabled="firstLoading || loading"
        @click="firstFailed ? $emit('reload') : loadMore()">{{ t(failed || firstFailed ? 'refresh' : 'more') }}</a-button>
    </a-spin>
  </a-drawer>
</template>

<script setup>
import { computed, ref, watch } from 'vue'
import { useRouter } from 'vue-router'
import { FileTextOutlined } from '@ant-design/icons-vue'
import dayjs from 'dayjs'
import { getRobotReleases } from '@/api/robot'
import { useI18n } from '@/hooks/web/useI18n'

const props = defineProps({
  open: Boolean,
  robotId: [String, Number],
  settingsRoute: String,
  firstPage: Object,
  firstLoading: Boolean,
  firstFailed: Boolean,
  busy: Boolean,
  hasDraft: Boolean,
  draftTime: [String, Number],
  selectedId: String
})
defineEmits(['update:open', 'restore', 'select', 'reload', 'afterOpenChange'])
const { t } = useI18n('views.robot.robot-config.basic-config.release')
const router = useRouter()
const more = ref([])
const nextCursor = ref(null)
const versions = computed(() => [...(props.firstPage?.versions || []), ...more.value])
const cursor = computed(() => nextCursor.value ?? props.firstPage?.next_before_id)
const loading = ref(false)
const failed = ref(false)
let read = 0
watch([() => props.firstPage, () => props.open], (_, __, onCleanup) => {
  onCleanup(() => { read++ })
  more.value = []
  nextCursor.value = null
  loading.value = false
  failed.value = false
}, { immediate: true })

async function loadMore() {
  if (loading.value || !props.open || !cursor.value) return
  const current = ++read
  loading.value = true
  failed.value = false
  try {
    const { data } = await getRobotReleases({ id: props.robotId, before_id: cursor.value })
    if (current !== read) return
    more.value.push(...data.versions)
    nextCursor.value = data.next_before_id
  } catch {
    if (current === read) failed.value = true
  } finally {
    if (current === read) loading.value = false
  }
}
const isSelected = item => String(item.version_id) === props.selectedId
const isOnline = item => String(item.version_id) === String(props.firstPage?.online_version_id || '')
const formatTime = time => dayjs.unix(time).format('YYYY-MM-DD HH:mm:ss')
function compareHref(item) {
  return router.resolve({
    name: 'robotReleaseCompare',
    query: { id: props.robotId, version_id: item.version_id, settings: props.settingsRoute }
  }).href
}
</script>

<style lang="less" scoped>
.drawer-intro { margin: 0 0 12px; color: #595959; }
.draft-row, .version-item { border: 1px solid #e5e9ef; border-radius: 8px; background: #fff; }
.draft-row {
  display: flex; flex-wrap: wrap; gap: 4px 10px; width: 100%; min-height: 44px; align-items: center;
  padding: 10px 12px; color: #262626; text-align: start; font: inherit; cursor: pointer;
  span { color: #595959; }
}
.selected { border-color: #146ef5; background: #f3f7ff; }
.draft-row:not(:disabled):hover { border-color: #146ef5; }
.draft-row:focus-visible, .version-select:focus-visible::after, a:focus-visible { outline: 2px solid #146ef5; outline-offset: 2px; }
.history-heading { margin: 20px 0 10px; font-size: 14px; }
.version-list { display: grid; gap: 10px; margin: 0 0 10px; padding: 0; list-style: none; }
.version-item { position: relative; isolation: isolate; min-width: 0; padding: 10px 12px; }
.version-heading { display: flex; justify-content: space-between; align-items: center; gap: 8px; }
.version-select {
  display: flex; align-items: center; flex-wrap: wrap; gap: 6px; min-height: 32px; margin: 0; padding: 0;
  border: 0; border-radius: 4px; color: #1554ad; background: transparent; font: inherit; text-align: start; cursor: pointer;
}
.version-select:disabled, .draft-row:disabled { cursor: default; }
.version-select:focus-visible { outline: none; }
.version-select:not(:disabled)::after {
  content: '';
  position: absolute;
  inset: -1px;
  border-radius: 8px;
}
.version-item a,
.version-item :deep(button:not(.version-select)) {
  position: relative;
  z-index: 1;
}
.online-tag { padding: 1px 6px; border-radius: 4px; background: #e5f6eb; color: #11613a; font-size: 12px; }
.version-date { color: #595959; font-size: 12px; }
.version-desc { margin: 6px 0 0; }
.version-desc, .version-meta, .version-date { overflow-wrap: anywhere; white-space: pre-wrap; }
.version-meta { max-width: min(280px, 75vw); }
.version-links { display: flex; align-items: safe center; flex-wrap: wrap; gap: 4px 12px; margin-top: 4px; }
.version-links :deep(.ant-btn),
.version-links a {
  display: inline-flex;
  align-items: center;
  height: 32px;
  padding: 0;
  border: 0;
  line-height: 22px;
}
</style>

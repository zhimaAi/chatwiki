<template>
  <div class="skill-generate-tool-page">
    <div class="page-header">
      <a-segmented value="generator" :options="titleOptions" @change="handleTitleChange" />
    </div>
    <a-tabs v-model:activeKey="activeTemplate">
      <a-tab-pane key="book" :tab="t('book_template_title')">
        <BookToSkillTab :active="activeTemplate === 'book'" :robot-id="robotId" />
      </a-tab-pane>
      <a-tab-pane key="web" :tab="t('web_template_title')">
        <WebToSkillTab :active="activeTemplate === 'web'" :robot-id="robotId" />
      </a-tab-pane>
    </a-tabs>
  </div>
</template>

<script setup>
import { computed, ref } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { useI18n } from '@/hooks/web/useI18n'
import BookToSkillTab from './components/BookToSkillTab.vue'
import WebToSkillTab from './components/WebToSkillTab.vue'

const route = useRoute()
const router = useRouter()
const { t } = useI18n('views.clawbot.skill-generate-tool.index')

const titleOptions = computed(() => [
  {
    label: t('nav_agent_skills'),
    value: 'agent'
  },
  {
    label: t('nav_skill_library'),
    value: 'library'
  },
  {
    label: t('nav_skill_generator'),
    value: 'generator'
  }
])

const robotId = computed(() => {
  const id = Array.isArray(route.query.id) ? route.query.id[0] : route.query.id
  return id || ''
})

const handleTitleChange = (key) => {
  if (key === 'generator') {
    return
  }

  router.push({
    path: '/clawbot/skills',
    query: {
      ...route.query,
      tab: key === 'library' ? 'library' : 'agent'
    }
  })
}

const activeTemplate = ref('book')
</script>

<style lang="less" scoped>
.skill-generate-tool-page {
  --skills-primary: #2475fc;
  --skills-border: #d9d9d9;
  --skills-text: #595959;
  --skills-text-light: #8c8c8c;

  min-height: 100vh;
  min-width: 0;
  padding: 24px;
  background: #fff;

  :deep(.ant-segmented-item-selected) {
    color: var(--skills-primary);
  }
}

.page-header {
  margin-bottom: 16px;
}

.skill-generate-tool-page :deep(.info-box) {
  padding: 10px 14px;
  border: 1px solid #9bc3ff;
  border-radius: 6px;
  color: #345176;
  background: #eef5ff;
  font-size: 14px;
  line-height: 22px;
}

.skill-generate-tool-page :deep(.add-btn) {
  display: inline-flex;
  align-items: center;
  gap: 4px;
  height: 32px;
  margin-top: 14px;
  padding: 0 14px;
  border-radius: 4px;
  background: var(--skills-primary);
  box-shadow: none;
}

.skill-generate-tool-page :deep(.skill-table) {
  margin-top: 14px;
  color: var(--skills-text);
  font-size: 13px;

  .ant-table {
    color: var(--skills-text);
    font-size: 13px;
  }

  .ant-table-thead > tr > th {
    height: 46px;
    color: #262626;
    background: #f5f5f5;
    font-weight: 400;
  }

  .ant-table-tbody > tr > td {
    height: 45px;
    border-bottom: 1px solid #edf0f2;
  }
}

.skill-generate-tool-page :deep(.skill-name) {
  display: block;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.skill-generate-tool-page :deep(.status-tag) {
  display: inline-flex;
  align-items: center;
  gap: 4px;
  height: 20px;
  padding: 0 7px;
  border-radius: 5px;
  font-size: 12px;
  line-height: 20px;

  &.success {
    color: #12b36f;
    background: #c9f8df;
  }

  &.failed {
    color: #ff7a45;
    background: #ffe6dc;
  }

  &.running,
  &.stopping {
    color: #2475fc;
    background: #dbeaff;
  }

  &.pending,
  &.stopped {
    color: #8c8c8c;
    background: #f0f0f0;
  }
}

.skill-generate-tool-page :deep(.action-list) {
  display: flex;
  align-items: center;
  flex-wrap: wrap;
  gap: 14px;

  a {
    color: var(--skills-primary);
    white-space: nowrap;
  }
}

@media (max-width: 768px) {
  .skill-generate-tool-page {
    padding: 20px 16px 24px;
  }
}
</style>

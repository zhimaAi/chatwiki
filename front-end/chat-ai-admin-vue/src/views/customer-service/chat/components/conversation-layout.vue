<template>
  <div v-if="enabled" class="conversation-layout" @keydown.esc="dismissPreview">
    <aside class="conversation-sidebar" :class="{ 'is-collapsed': collapsed }">
      <div
        ref="panel"
        class="conversation-panel"
        :class="{ 'is-preview': collapsed, 'is-visible': !collapsed || preview }"
        :inert="collapsed && !preview ? true : undefined"
        :aria-hidden="collapsed && !preview"
        @mouseenter="openPreview"
        @mouseleave="scheduleClose"
        @focusin="openPreview"
        @focusout="onFocusOut"
      >
        <h2 class="conversation-title">{{ t('title') }}</h2>
        <div class="new-conversation-wrap">
          <button
            type="button"
            class="new-conversation"
            :disabled="newChatDisabled"
            :aria-disabled="newChatDisabled || newChatBusy"
            @click="emit('new-chat')"
          >
            <span class="new-conversation-icon"><img :src="newChatIcon" alt="" /></span>
            {{ t('new_chat') }}
          </button>
        </div>
        <slot name="sidebar" />
      </div>
    </aside>
    <div class="conversation-main">
      <header class="conversation-header">
        <button
          ref="toggle"
          type="button"
          class="conversation-toggle"
          :aria-label="t(collapsed ? 'expand' : 'collapse')"
          :aria-expanded="!collapsed || preview"
          @click="toggleSidebar"
          @mouseenter="openPreview"
          @mouseleave="scheduleClose"
          @focus="openPreview"
          @blur="onFocusOut"
        ><img :src="toggleIcon" alt="" /></button>
        <slot name="header" />
      </header>
      <slot />
    </div>
  </div>
  <template v-else>
    <slot name="legacy-sidebar" />
    <slot />
  </template>
</template>

<script setup>
import { onBeforeUnmount, ref, watch } from 'vue'
import { useI18n } from '@/hooks/web/useI18n'
import toggleIcon from '@/assets/img/customer-service/chat/toggle-sidebar.svg'
import newChatIcon from '@/assets/img/customer-service/chat/new-chat.svg'

defineProps({
  enabled: { type: Boolean, default: true },
  newChatDisabled: { type: Boolean, default: false },
  newChatBusy: { type: Boolean, default: false }
})
const emit = defineEmits(['new-chat', 'resize'])
const { t } = useI18n('views.customer-service.chat.components.conversation-layout')
const collapsed = ref(false)
const preview = ref(false)
const panel = ref(null)
const toggle = ref(null)
let closeTimer

function openPreview() {
  clearTimeout(closeTimer)
  if (collapsed.value) preview.value = true
}
function scheduleClose() {
  clearTimeout(closeTimer)
  // 留出按钮与浮层之间 8px 空隙的移入时间。
  closeTimer = setTimeout(() => {
    if (!panel.value?.contains(document.activeElement)) preview.value = false
  }, 150)
}
function onFocusOut(event) {
  if (panel.value?.contains(event.relatedTarget) || toggle.value === event.relatedTarget) return
  scheduleClose()
}
function toggleSidebar() {
  clearTimeout(closeTimer)
  collapsed.value = !collapsed.value
  preview.value = false
}
function dismissPreview(event) {
  if (!collapsed.value || !preview.value) return
  event.preventDefault()
  event.stopPropagation()
  clearTimeout(closeTimer)
  toggle.value?.focus()
  preview.value = false
}

// BetterScroll 在浮层和固定侧栏之间切换后需要按新尺寸刷新。
watch([collapsed, preview], () => emit('resize'), { flush: 'post' })
onBeforeUnmount(() => clearTimeout(closeTimer))
</script>

<style lang="less" scoped>
.conversation-layout {
  display: flex;
  flex: 1;
  position: relative;
  min-width: 0;
  min-height: 0;
  height: 100%;
  overflow: hidden;
  border-radius: 12px;
}
.conversation-sidebar { flex: none; width: 264px; min-height: 0; }
.conversation-sidebar.is-collapsed { width: 0; }
.conversation-panel {
  display: flex;
  flex-direction: column;
  width: 264px;
  height: 100%;
  min-height: 0;
  border-right: 1px solid var(--app-border-secondary);
  box-sizing: border-box;
  background: #f9f9f9;
  visibility: hidden;
  &.is-visible { visibility: visible; }
  &.is-preview {
    position: absolute;
    z-index: 10;
    top: 60px;
    left: 16px;
    width: min(280px, calc(100% - 32px));
    height: min(680px, calc(100% - 76px));
    border: 1px solid var(--app-border-secondary);
    border-radius: 12px;
    box-shadow: 0 8px 24px 8px #0808080a, 0 6px 12px #0808080a, 0 4px 8px -8px #0808080f;
    overflow: hidden;
  }
}
.conversation-title {
  display: flex;
  align-items: center;
  flex: none;
  height: 52px;
  margin: 0;
  padding: 0 20px;
  color: var(--app-text-primary);
  font-size: 16px;
  font-weight: 600;
  line-height: 24px;
}
.new-conversation-wrap { flex: none; padding: 8px 12px 12px; }
.new-conversation {
  display: flex;
  align-items: center;
  gap: 12px;
  width: 100%;
  height: 32px;
  padding: 0 12px;
  border: 0;
  border-radius: 6px;
  background: transparent;
  color: var(--app-text-primary);
  font: inherit;
  font-size: 14px;
  font-weight: 500;
  cursor: pointer;
  &:disabled { color: var(--app-text-disabled); cursor: not-allowed; }
}
.new-conversation-icon { display: flex; align-items: center; justify-content: center; flex: none; width: 16px; height: 16px; }
.conversation-main { display: flex; flex-direction: column; flex: 1; min-width: 0; min-height: 0; }
.conversation-header {
  display: flex;
  align-items: center;
  gap: 12px;
  flex: none;
  height: 52px;
  padding: 0 24px;
  border-bottom: 1px solid var(--app-border-secondary);
  box-sizing: border-box;

  :deep(.chat-conversation-bar) { flex: 1; min-width: 0; height: 100%; min-height: 0; padding: 0; border: 0; }
}
.conversation-toggle {
  display: flex;
  align-items: center;
  justify-content: center;
  width: 32px;
  height: 32px;
  padding: 0;
  border: 0;
  border-radius: 6px;
  background: transparent;
  cursor: pointer;
}
.conversation-toggle, .new-conversation {
  &:hover:not(:disabled) { background: var(--app-bg-hover); }
  &:focus-visible { outline: 2px solid var(--app-primary); outline-offset: -2px; }
}
.conversation-panel {
  :deep(.chat-history-wrapper), :deep(.chat-list-box), :deep(.chat-list-item) { background: transparent; }
  :deep(.chat-list-groups) { gap: 8px; padding: 0 12px 16px; }
  :deep(.chat-list-group .chat-list-item) { min-height: 32px; padding: 5px 12px; gap: 12px; }
  :deep(.chat-list-group) { gap: 2px; }
  :deep(.chat-list-title) { height: 36px; padding: 8px 12px; font-size: 12px; line-height: 20px; color: var(--app-text-secondary); }
  :deep(.chat-item-title), :deep(.chat-item-icon) { color: var(--app-text-secondary); }
  :deep(.chat-list-item:hover) { background: var(--app-bg-hover); }
  :deep(.chat-list-item.active) { background: var(--app-selected); }
}
</style>

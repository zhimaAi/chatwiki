<template>
  <div ref="tree" class="library-group-tree">
    <TransitionGroup tag="ul" name="group-order" class="group-list" role="list">
      <li
        v-for="{ group, children } in visibleGroups"
        :key="group.id"
        class="group-item"
      >
        <div class="group-row" :class="rowClass(group)" :data-group-id="group.id" @pointerdown="startDrag($event, group)">
          <button
            v-if="children.length"
            type="button"
            class="group-icon"
            :aria-label="t('toggle_children', { name: group.group_name })"
            :aria-expanded="expanded(group)"
            :aria-controls="childrenId(group)"
            @click="toggle(group)"
          >
            <img class="group-arrow" :class="{ expanded: expanded(group) }" :src="arrowDownIcon" alt="" draggable="false" />
          </button>
          <span v-else class="expand-space"></span>
          <button
            type="button"
            class="group-select"
            :aria-pressed="Number(group.id) === Number(groupId)"
            :title="group.description || group.group_name"
            @click="emit('select', group)"
          >
            <span class="group-name">{{ group.group_name }}</span>
          </button>
          <div v-if="!readonly && Number(group.id) > 0" class="group-actions">
            <a-dropdown :trigger="['click']" placement="bottomRight">
              <button type="button" class="group-icon group-more" :aria-label="t('group_actions', { name: group.group_name })">
                <EllipsisOutlined />
              </button>
              <template #overlay>
                <a-menu @click="({ key }) => menuAction(key, group)">
                  <a-menu-item key="rename">{{ t('title_rename_group') }}</a-menu-item>
                  <a-menu-item key="edit">{{ t('title_edit_group') }}</a-menu-item>
                  <a-menu-item key="add-child">{{ t('title_create_subgroup') }}</a-menu-item>
                  <a-menu-item v-if="!search.trim() && sibling(group, -1)" key="up">{{ t('move_up') }}</a-menu-item>
                  <a-menu-item v-if="!search.trim() && sibling(group, 1)" key="down">{{ t('move_down') }}</a-menu-item>
                  <a-menu-item key="delete" danger>{{ t('delete_group') }}</a-menu-item>
                </a-menu>
              </template>
            </a-dropdown>
          </div>
          <span class="group-count">{{ group.total || 0 }}</span>
        </div>
        <TransitionGroup
          v-if="children.length"
          v-show="expanded(group)"
          :id="childrenId(group)"
          tag="ul"
          name="group-order"
          class="child-list"
          role="list"
        >
          <li v-for="child in children" :key="child.id">
            <div class="group-row" :class="rowClass(child)" :data-group-id="child.id" @pointerdown="startDrag($event, child)">
              <button
                type="button"
                class="group-select"
                :aria-pressed="Number(child.id) === Number(groupId)"
                :title="child.description || child.group_path || child.group_name"
                @click="emit('select', child)"
              >
                <span class="group-name">{{ child.group_name }}</span>
              </button>
              <div v-if="!readonly" class="group-actions">
                <a-dropdown :trigger="['click']" placement="bottomRight">
                  <button type="button" class="group-icon group-more" :aria-label="t('group_actions', { name: child.group_path || child.group_name })">
                    <EllipsisOutlined />
                  </button>
                  <template #overlay>
                    <a-menu @click="({ key }) => menuAction(key, child)">
                      <a-menu-item key="rename">{{ t('title_rename_group') }}</a-menu-item>
                      <a-menu-item key="edit">{{ t('title_edit_group') }}</a-menu-item>
                      <a-menu-item v-if="!search.trim() && sibling(child, -1)" key="up">{{ t('move_up') }}</a-menu-item>
                      <a-menu-item v-if="!search.trim() && sibling(child, 1)" key="down">{{ t('move_down') }}</a-menu-item>
                      <a-menu-item key="delete" danger>{{ t('delete_group') }}</a-menu-item>
                    </a-menu>
                  </template>
                </a-dropdown>
              </div>
              <span class="group-count">{{ child.total || 0 }}</span>
            </div>
          </li>
        </TransitionGroup>
      </li>
    </TransitionGroup>
    <Teleport to="body">
      <div v-if="dragPreview" class="group-drag-preview" :style="dragPreview" aria-hidden="true">
        <span class="group-name">{{ drag.group.group_name }}</span>
      </div>
    </Teleport>
  </div>
</template>

<script setup>
import { computed, onBeforeUnmount, ref, useId, watch } from 'vue'
import { EllipsisOutlined } from '@ant-design/icons-vue'
import arrowDownIcon from '@/assets/img/customer-service/sidebar/arrow-down.svg'
import { useI18n } from '@/hooks/web/useI18n'

const { t } = useI18n('views.library.library-details.qa-knowledge-document.components.add-group')
const props = defineProps({
  groups: { type: Array, required: true },
  groupId: [Number, String],
  libraryId: [Number, String],
  groupType: { type: Number, default: 0 },
  search: { type: String, default: '' },
  readonly: Boolean
})
const emit = defineEmits(['select', 'action', 'move'])
const tree = ref()
const canDrag = computed(() => !props.readonly && !props.search.trim())
const instanceId = useId()
const childrenId = group => `${instanceId}-children-${group.id}`
const parentId = group => Number(group.parent_id || 0)
const storageKey = computed(() => `library_group_folded_${props.groupType}_${props.libraryId}`)
const folded = ref([])
watch(storageKey, key => {
  try {
    const value = JSON.parse(localStorage.getItem(key))
    folded.value = Array.isArray(value) ? value : []
  } catch {
    folded.value = []
  }
}, { immediate: true })
watch(() => props.groupId, id => {
  const group = props.groups.find(item => Number(item.id) === Number(id))
  if (group && parentId(group)) unfold(parentId(group))
})
function unfold(id) {
  folded.value = folded.value.filter(item => item !== id)
  localStorage.setItem(storageKey.value, JSON.stringify(folded.value))
}
function expanded(group) {
  return !!props.search.trim() || !folded.value.includes(Number(group.id))
}
function toggle(group) {
  if (props.search.trim()) return
  const id = Number(group.id)
  if (expanded(group)) {
    folded.value = [...folded.value, id]
    localStorage.setItem(storageKey.value, JSON.stringify(folded.value))
  } else {
    unfold(id)
  }
}

const children = computed(() => {
  const result = new Map()
  for (const group of props.groups) {
    const parent = parentId(group)
    if (!parent) continue
    if (!result.has(parent)) result.set(parent, [])
    result.get(parent).push(group)
  }
  return result
})
const visibleGroups = computed(() => {
  const search = props.search.trim().toLowerCase()
  const matches = group => group.group_name.toLowerCase().includes(search)
  return props.groups.filter(group => !parentId(group)).flatMap(group => {
    const descendants = children.value.get(Number(group.id)) || []
    const matching = matches(group)
    const visibleChildren = matching ? descendants : descendants.filter(matches)
    return matching || visibleChildren.length ? [{ group, children: visibleChildren }] : []
  })
})

const drag = ref(null)
const dragPreview = ref(null)
const dropTarget = ref(null)
let holdTimer
let dragListeners
watch([canDrag, storageKey], clearDrag)
onBeforeUnmount(clearDrag)

function rowClass(group) {
  const id = Number(group.id)
  return {
    active: id === Number(props.groupId),
    dragging: !!dragPreview.value && drag.value?.id === id,
    [`drop-${dropTarget.value?.position}`]: dropTarget.value?.target_id === id
  }
}
function sibling(group, offset) {
  const siblings = props.groups.filter(item => Number(item.id) > 0 && parentId(item) === parentId(group))
  return siblings[siblings.findIndex(item => item.id === group.id) + offset]
}
function menuAction(key, group) {
  if (key === 'up' || key === 'down') {
    const before = key === 'up'
    const target = sibling(group, before ? -1 : 1)
    if (target) emit('move', { id: group.id, target_id: target.id, position: before ? 'before' : 'after' })
    return
  }
  emit('action', { key, record: group })
}
function startDrag(event, group) {
  const id = Number(group.id)
  if (!canDrag.value || !(id > 0) || event.button !== 0 || !event.isPrimary || drag.value || event.target.closest('.group-icon')) return

  const row = event.currentTarget
  const pointerId = event.pointerId
  drag.value = { id, pointerId, group, x: event.clientX, y: event.clientY }
  dragListeners = new AbortController()
  const listeners = { signal: dragListeners.signal }
  document.addEventListener('pointermove', updateDrag, listeners)
  document.addEventListener('pointerup', finishDrag, listeners)
  document.addEventListener('pointercancel', cancelPointerDrag, listeners)
  row.addEventListener('lostpointercapture', cancelPointerDrag, listeners)
  document.addEventListener('keydown', cancelOnEscape, listeners)
  window.addEventListener('blur', clearDrag, listeners)
  if (event.pointerType === 'touch') {
    row.addEventListener('touchmove', preventDragScroll, { ...listeners, passive: false })
  }

  holdTimer = setTimeout(() => {
    if (!row.isConnected) return clearDrag()
    // Capturing on the row once armed preserves normal clicks and keeps the drop from clicking a button.
    row.setPointerCapture(pointerId)
    const rect = row.getBoundingClientRect()
    drag.value.rect = rect
    showDragPreview(rect)
    document.body.classList.add('library-group-tree-dragging')
  }, 250)
}
function preventDragScroll(event) {
  if (dragPreview.value && event.cancelable) event.preventDefault()
}
function cancelPointerDrag(event) {
  if (event.type === 'lostpointercapture' && event.target !== event.currentTarget) return
  if (drag.value?.pointerId === event.pointerId) clearDrag()
}
function cancelOnEscape(event) {
  if (event.key === 'Escape') clearDrag()
}
function showDragPreview(rect, x = 0, y = 0) {
  dragPreview.value = {
    inlineSize: `${rect.width}px`,
    transform: `translate3d(${rect.left + x}px, ${rect.top + y}px, 0)`
  }
}
function updateDrag(event) {
  const current = drag.value
  if (current?.pointerId !== event.pointerId) return
  const x = event.clientX - current.x
  const y = event.clientY - current.y
  if (!current.rect) {
    if (Math.hypot(x, y) >= 6) clearDrag()
    return
  }
  showDragPreview(current.rect, x, y)
  const row = document.elementFromPoint(event.clientX, event.clientY)?.closest('[data-group-id]')
  const target = row && tree.value.contains(row)
    ? props.groups.find(group => Number(group.id) === Number(row.dataset.groupId))
    : null
  const targetId = Number(target?.id)
  if (!(targetId > 0) || targetId === current.id || parentId(target) === current.id) {
    dropTarget.value = null
    return
  }
  const rect = row.getBoundingClientRect()
  const offset = (event.clientY - rect.top) / rect.height
  const position = parentId(target)
    ? (offset < 0.5 ? 'before' : 'after')
    : (offset < 0.25 ? 'before' : offset > 0.75 ? 'after' : 'inside')
  const parent = position === 'inside' ? targetId : parentId(target)
  if (parent && children.value.has(current.id)) {
    dropTarget.value = null
    return
  }
  if (parent !== parentId(current.group) && props.groups.some(group =>
    Number(group.id) !== current.id && parentId(group) === parent && group.group_name === current.group.group_name
  )) {
    dropTarget.value = null
    return
  }
  dropTarget.value = { id: current.id, target_id: targetId, position }
}
function clearDrag() {
  clearTimeout(holdTimer)
  dragListeners?.abort()
  dragListeners = null
  if (dragPreview.value) document.body.classList.remove('library-group-tree-dragging')
  dragPreview.value = null
  drag.value = null
  dropTarget.value = null
}
function finishDrag(event) {
  if (drag.value?.pointerId !== event.pointerId) return
  const move = dropTarget.value
  clearDrag()
  if (move) {
    if (move.position === 'inside') unfold(move.target_id)
    emit('move', move)
  }
}
</script>

<style lang="less" scoped>
.group-list, .child-list { list-style: none; padding: 0; margin: 0; }
.group-list > li, .child-list > li { margin-block-end: 4px; }
.group-order-move { transition: transform 200ms ease; }
.child-list { padding-inline-start: 40px; } // 子级名称比一级名称右移 24px
.group-row {
  position: relative;
  display: flex;
  align-items: center;
  min-block-size: 32px;
  border-radius: 6px;
  color: #595959;
  -webkit-user-select: none;
  user-select: none;
  transition: opacity 200ms ease;
  &:hover, &:focus-within { background: #f5f5f5; }
  &.active { color: #0b62d6; background: #e7f0ff; }
  &.dragging { opacity: 0.55; }
  &.drop-inside { outline: 2px solid #146ef5; outline-offset: -2px; }
  &.drop-before::before, &.drop-after::after {
    content: '';
    position: absolute;
    inset-inline: 0;
    height: 2px;
    background: #146ef5;
    pointer-events: none;
  }
  &.drop-before::before { inset-block-start: 0; }
  &.drop-after::after { inset-block-end: 0; }
}
.group-list > li > .group-row:not(.active) { color: #262626; }
.group-drag-preview {
  position: fixed;
  top: 0;
  left: 0;
  z-index: 1100;
  display: flex;
  align-items: center;
  min-block-size: 32px;
  padding-inline: 8px;
  border-radius: 6px;
  background: #fff;
  box-shadow: 0 4px 12px rgba(0, 0, 0, 0.12);
  color: #595959;
  font-size: 14px;
  pointer-events: none;
}
.group-select, .group-icon {
  color: inherit;
  border: 0;
  background: transparent;
  cursor: pointer;
  &:focus-visible { outline: 2px solid #146ef5; outline-offset: -2px; border-radius: 4px; }
}
.group-icon, .expand-space {
  flex: 0 0 16px;
  min-block-size: 24px;
  padding: 0;
}
.group-icon { display: grid; place-items: center; }
.group-arrow {
  transform: rotate(-90deg);
  &.expanded { transform: rotate(0); }
}
.group-select {
  display: flex;
  align-items: center;
  gap: 6px;
  flex: 1;
  min-inline-size: 0;
  min-block-size: 32px;
  padding: 0 4px;
  text-align: start;
}
.group-name { flex: 1; min-inline-size: 0; overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }
.group-count { flex: 0 0 auto; min-inline-size: 24px; padding-inline-end: 8px; font-size: 12px; color: currentColor; opacity: .45; text-align: end; font-variant-numeric: tabular-nums; }
.group-actions {
  display: flex;
  align-items: center;
  flex: 0 0 auto;
  opacity: 0;
  transition: opacity 150ms ease;
}
.group-row:hover .group-actions, .group-row:focus-within .group-actions { opacity: 1; }
:global(.library-group-tree-dragging), :global(.library-group-tree-dragging *) {
  cursor: grabbing !important;
}
@media (hover: none) {
  .group-actions { opacity: 1; }
}
@media (prefers-reduced-motion: reduce) {
  .group-order-move, .group-row { transition: none; }
}
@media (forced-colors: active) {
  .group-row.drop-inside { outline-color: Highlight; }
  .group-row.drop-before::before, .group-row.drop-after::after { background: Highlight; forced-color-adjust: none; }
}
</style>

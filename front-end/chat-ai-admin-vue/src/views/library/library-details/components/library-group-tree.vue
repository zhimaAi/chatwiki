<template>
  <div ref="tree" class="library-group-tree" @keydown.esc="clearDrag">
    <TransitionGroup tag="ul" name="group-order" class="group-list" role="list">
      <li
        v-for="{ group, children } in visibleGroups"
        :key="group.id"
        class="group-item"
      >
        <div class="group-row" :class="rowClass(group)" :data-group-id="group.id">
          <button
            v-if="children.length"
            type="button"
            class="group-icon"
            :aria-label="t('toggle_children', { name: group.group_name })"
            :aria-expanded="expanded(group)"
            :aria-controls="childrenId(group)"
            @click="toggle(group)"
          >
            <RightOutlined :class="{ expanded: expanded(group) }" />
          </button>
          <span v-else class="expand-space"></span>
          <svg-icon
            v-if="canDrag && Number(group.id) > 0"
            name="drag"
            class="group-drag"
            aria-hidden="true"
            @pointerdown="startDrag($event, group)"
            @pointermove="updateDrag"
            @pointerup="finishDrag"
            @pointercancel="clearDrag"
            @lostpointercapture="clearDrag"
          />
          <span v-else-if="canDrag" class="drag-space" aria-hidden="true"></span>
          <button
            type="button"
            class="group-select"
            :aria-pressed="Number(group.id) === Number(groupId)"
            :title="group.description || group.group_name"
            @click="emit('select', group)"
          >
            <FolderOutlined />
            <span class="group-name">{{ group.group_name }}</span>
            <span class="group-count">{{ group.total || 0 }}</span>
          </button>
          <a-dropdown v-if="!readonly && Number(group.id) > 0" :trigger="['click']" placement="bottomRight">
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
            <div class="group-row" :class="rowClass(child)" :data-group-id="child.id">
              <svg-icon
                v-if="canDrag"
                name="drag"
                class="group-drag"
                aria-hidden="true"
                @pointerdown="startDrag($event, child)"
                @pointermove="updateDrag"
                @pointerup="finishDrag"
                @pointercancel="clearDrag"
                @lostpointercapture="clearDrag"
              />
              <button
                type="button"
                class="group-select"
                :aria-pressed="Number(child.id) === Number(groupId)"
                :title="child.description || child.group_path || child.group_name"
                @click="emit('select', child)"
              >
                <FolderOutlined />
                <span class="group-name">{{ child.group_name }}</span>
                <span class="group-count">{{ child.total || 0 }}</span>
              </button>
              <a-dropdown v-if="!readonly" :trigger="['click']" placement="bottomRight">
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
          </li>
        </TransitionGroup>
      </li>
    </TransitionGroup>
    <button v-if="!readonly && groups.length === 2 && !search.trim()" type="button" class="example-button" @click="emit('action', { key: 'examples' })">
      {{ t('add_examples') }}
    </button>
    <Teleport to="body">
      <div v-if="dragPreview" class="group-drag-preview" :style="dragPreview" aria-hidden="true">
        <svg-icon name="drag" />
        <FolderOutlined />
        <span class="group-name">{{ drag.group.group_name }}</span>
      </div>
    </Teleport>
  </div>
</template>

<script setup>
import { computed, ref, useId, watch } from 'vue'
import { EllipsisOutlined, FolderOutlined, RightOutlined } from '@ant-design/icons-vue'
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
  if (event.button !== 0 || drag.value) return
  const rect = event.currentTarget.closest('.group-row').getBoundingClientRect()
  event.currentTarget.setPointerCapture(event.pointerId)
  drag.value = { id: Number(group.id), pointerId: event.pointerId, group, rect, x: event.clientX, y: event.clientY }
}
function updateDrag(event) {
  const current = drag.value
  if (current?.pointerId !== event.pointerId) return
  const x = event.clientX - current.x
  const y = event.clientY - current.y
  if (!dragPreview.value && Math.hypot(x, y) < 4) return
  dragPreview.value = {
    inlineSize: `${current.rect.width}px`,
    transform: `translate3d(${current.rect.left + x}px, ${current.rect.top + y}px, 0)`
  }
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
.group-list > li, .child-list > li { margin-block-end: 2px; }
.group-order-move { transition: transform 200ms ease; }
.child-list {
  position: relative;
  padding-inline-start: clamp(24px, calc(100% - 124px), 32px);

  &::before {
    content: '';
    position: absolute;
    inset-block: 0 4px;
    inset-inline-start: 12px;
    border-inline-start: 1px solid #d9d9d9;
    pointer-events: none;
  }
}
.group-row {
  position: relative;
  display: flex;
  align-items: center;
  min-block-size: 32px;
  border-radius: 6px;
  color: #595959;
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
.group-drag-preview {
  position: fixed;
  top: 0;
  left: 0;
  z-index: 1100;
  display: flex;
  align-items: center;
  gap: 6px;
  min-block-size: 32px;
  padding-inline: 8px;
  border-radius: 6px;
  background: #fff;
  box-shadow: 0 4px 12px rgba(0, 0, 0, 0.12);
  color: #595959;
  font-size: 14px;
  pointer-events: none;
}
.group-select, .group-icon, .example-button {
  color: inherit;
  border: 0;
  background: transparent;
  cursor: pointer;
  &:focus-visible { outline: 2px solid #146ef5; outline-offset: -2px; border-radius: 4px; }
}
.group-icon, .expand-space {
  flex: 0 0 24px;
  min-block-size: 24px;
  padding: 0;
}
.group-icon .expanded { transform: rotate(90deg); }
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
.group-count { font-size: 12px; font-variant-numeric: tabular-nums; }
.group-drag, .drag-space { flex: 0 0 20px; }
.group-drag {
  justify-content: center;
  align-items: center;
  display: flex;
  min-block-size: 24px;
  cursor: grab;
  touch-action: none;
  -webkit-user-select: none;
  user-select: none;
  &:active { cursor: grabbing; }
}
.group-more, .group-drag { opacity: 0; }
.group-row:hover, .group-row:focus-within {
  .group-more, .group-drag { opacity: 1; }
}
.example-button { min-block-size: 32px; color: #0b62d6; }
@media (hover: none) {
  .group-more, .group-drag { opacity: 1; }
}
@media (prefers-reduced-motion: reduce) {
  .group-order-move, .group-row { transition: none; }
}
@media (forced-colors: active) {
  .group-row.drop-inside { outline-color: Highlight; }
  .group-row.drop-before::before, .group-row.drop-after::after { background: Highlight; forced-color-adjust: none; }
}
</style>

<template>
  <label class="group-field-label" :for="$attrs.id || inputId">{{ label }}</label>
  <a-tree-select
    v-bind="$attrs"
    class="library-group-select"
    :id="$attrs.id || inputId"
    :value="value == null ? undefined : String(value)"
    :tree-data="options"
    tree-node-label-prop="path"
    tree-node-filter-prop="path"
    tree-default-expand-all
    show-search
    @update:value="emit('update:value', $event)"
  />
</template>

<script setup>
import { computed, useId } from 'vue'

defineOptions({ inheritAttrs: false })
const inputId = useId()

const props = defineProps({
  groups: { type: Array, required: true },
  label: { type: String, required: true },
  value: [Number, String]
})
const emit = defineEmits(['update:value'])
const options = computed(() => {
  const groups = props.groups.filter(group => Number(group.id) >= 0)
  const nodes = new Map(groups.map(group => {
    const value = String(group.id)
    return [value, { value, title: group.group_name, path: group.group_path || group.group_name }]
  }))
  const roots = []
  for (const group of groups) {
    const node = nodes.get(String(group.id))
    const parent = Number(group.parent_id) > 0 && nodes.get(String(group.parent_id))
    if (parent) {
      parent.children ||= []
      parent.children.push(node)
    } else {
      roots.push(node)
    }
  }
  return roots
})
</script>

<style scoped>
.library-group-select {
  min-inline-size: 0;
  max-inline-size: 100%;
}

.group-field-label {
  position: absolute;
  width: 1px;
  height: 1px;
  overflow: hidden;
  clip-path: inset(50%);
}
</style>

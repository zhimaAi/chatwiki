import { computed, inject } from 'vue'

export function useSettingsEdit() {
  const settings = inject('robotReleaseSettings', null)
  const isPreview = computed(() => !!settings?.selection.value)
  const readOnly = computed(() => isPreview.value && !settings.canEdit.value)
  return { isPreview, readOnly, edit: settings?.requestEdit || (resume => resume()) }
}

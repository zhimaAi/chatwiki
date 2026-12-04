import { ref } from 'vue'
import { message, Modal } from 'ant-design-vue'
import { deleteLibraryGroup, moveLibraryGroup, saveLibraryGroup } from '@/api/library'
import { useI18n } from '@/hooks/web/useI18n'

export function useLibraryGroupActions({ groupType, libraryId, groups, selectedId, refresh, reset, deleteTitle }) {
  const { t } = useI18n('views.library.library-details.qa-knowledge-document.components.add-group')
  const addGroupRef = ref()
  const groupStatus = ref('')
  let saving = false

  function openGroupModal(record, key) {
    addGroupRef.value.show({ ...record, library_id: libraryId.value }, key)
  }
  function handleDelete(record) {
    Modal.confirm({
      title: deleteTitle(record),
      content: t(groupType === 0 ? 'delete_qa_group_content' : 'delete_file_group_content'),
      okType: 'danger',
      async onOk() {
        await deleteLibraryGroup({ id: record.id, group_type: groupType })
        const selected = groups.value.find(group => Number(group.id) === Number(selectedId.value))
        if (Number(selected?.id) === Number(record.id) || Number(selected?.parent_id) === Number(record.id)) reset()
        await refresh()
      }
    })
  }
  async function handleGroupAction({ key, record }) {
    if (key === 'examples') {
      if (saving) return
      saving = true
      try {
        await saveLibraryGroup({ library_id: libraryId.value, group_type: groupType, examples: true })
        await refresh()
        message.success(t('add_examples_success'))
      } finally {
        saving = false
      }
      return
    }
    if (key === 'delete') return handleDelete(record)
    openGroupModal(record, key)
  }
  async function handleGroupMove(move) {
    if (saving) return
    saving = true
    groupStatus.value = ''
    try {
      await moveLibraryGroup({ ...move, library_id: libraryId.value, group_type: groupType })
      await refresh()
      const moved = groups.value.find(group => Number(group.id) === Number(move.id))
      if (moved) groupStatus.value = t('group_moved', { name: moved.group_path || moved.group_name })
    } finally {
      saving = false
    }
  }
  return { addGroupRef, groupStatus, openGroupModal, handleGroupAction, handleGroupMove }
}

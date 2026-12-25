<template>
  <div class="schedule">
    <div class="schedule-title">
      <strong>{{ t('schedule_title') }}</strong>
      <span>{{ t('schedule_tip') }}</span>
    </div>
    <a-radio-group :value="schedule.auto_update_type" :disabled="disabled" @change="changeType">
      <a-radio v-for="(label, index) in options" :key="index" :value="index">{{ label }}</a-radio>
    </a-radio-group>
    <div v-if="dayCount" class="days" :class="{ monthly: dayCount === 31 }">
      <button
        v-for="day in dayCount"
        :key="day"
        type="button"
        :disabled="disabled"
        :aria-pressed="schedule.auto_update_days.includes(day)"
        @click="toggleDay(day)"
      >
        {{ dayCount === 7 ? weekdays[day - 1] : day }}
      </button>
    </div>
  </div>
</template>

<script setup>
import { computed } from 'vue'
import { message } from 'ant-design-vue'
import { useI18n } from '@/hooks/web/useI18n'

const { t } = useI18n('views.clawbot.skill-generate-tool.index')
const schedule = defineModel({ type: Object, required: true })
defineProps({ disabled: Boolean })
const options = computed(() => [
  t('schedule_off'), t('schedule_daily'), t('schedule_weekly'), t('schedule_monthly')
])
const weekdays = computed(() => t('schedule_weekdays').split(','))
const dayCount = computed(() => [0, 0, 7, 31][schedule.value.auto_update_type])

const changeType = (event) => {
  schedule.value = { auto_update_type: event.target.value, auto_update_days: [] }
}

const toggleDay = (day) => {
  const days = schedule.value.auto_update_days
  schedule.value = {
    ...schedule.value,
    auto_update_days: days.includes(day)
      ? days.filter((value) => value !== day)
      : [...days, day].sort((a, b) => a - b)
  }
}

const validate = () => {
  if (dayCount.value && !schedule.value.auto_update_days.length) {
    message.error(t('schedule_days_required'))
    return false
  }
  return true
}
defineExpose({ validate })
</script>

<style lang="less" scoped>
.schedule {
  padding: 16px;
  border: 1px solid #e1e3e8;
  border-radius: 10px;
  background: #f6f7f9;
}

.schedule-title {
  display: flex;
  flex-wrap: wrap;
  align-items: baseline;
  gap: 4px 10px;
  margin-bottom: 12px;

  span {
    color: #80848c;
    font-size: 12px;
  }
}

.days {
  display: grid;
  grid-template-columns: repeat(7, minmax(0, 1fr));
  gap: 6px;
  margin-top: 12px;

  &.monthly {
    grid-template-columns: repeat(8, minmax(0, 1fr));
  }

  button {
    padding: 5px 0;
    border-radius: 6px;
    border: 1px solid #d9d9d9;
    background: #fff;
    color: #595959;
    cursor: pointer;

    &:hover, &[aria-pressed='true'] {
      color: #1677ff;
      border-color: #1677ff;
    }

    &[aria-pressed='true'] {
      background: #e6f4ff;
    }
  }
}

@media (max-width: 480px) {
  .days, .days.monthly {
    grid-template-columns: repeat(4, minmax(0, 1fr));
  }
}
</style>

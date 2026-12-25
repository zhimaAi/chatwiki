<style lang="less" scoped>
.switch-box {
  display: flex;
  align-items: center;
  padding: 16px;
  border-radius: 6px;
  background-color: #f2f4f7;
  overflow: hidden;
  .switch-box-body {
    flex: 1;
  }

  .switch-box-header {
    display: flex;
    justify-content: space-between;
    align-items: center;

    .left-box {
      display: flex;
      align-items: center;
    }

    .right-box {
      display: flex;
      align-items: center;
    }

    .switch-box-icon {
      margin-right: 8px;
      font-size: 18px;
      color: #262626;
    }

    .switch-box-title {
      line-height: 24px;
      font-size: 16px;
      font-weight: 600;
      color: #262626;
    }
    .title-tip {
      margin-left: 4px;
    }
  }

  .switch-desc {
    line-height: 22px;
    font-size: 14px;
    font-weight: 400;
    color: #595959;
  }
}
</style>

<template>
  <EditBox v-if="compact" :compact="true" :title="title" :icon-name="iconName">
    <template #extra><slot name="extra"><span></span></slot></template>
    <template #tip><slot name="tip"></slot></template>
    <template #switch>
      <a-switch
        :checked="value"
        :disabled="disabled"
        @change="handleChange"
        :checked-children="t('btn_switch_on')"
        :un-checked-children="t('btn_switch_off')"
      />
    </template>
    <div class="robot-prompt"><slot></slot></div>
  </EditBox>
  <div v-else class="switch-box">
    <div class="switch-box-body">
      <div class="switch-box-header">
        <div class="left-box">
          <svg-icon class="switch-box-icon" :name="props.iconName"></svg-icon>
          <span class="switch-box-title">{{ props.title }}</span>
          <span class="title-tip" v-if="$slots.tip">
            <slot name="tip"></slot>
          </span>
        </div>
        <div class="right-box">
          <div class="extra-box">
            <slot name="extra">
              <div class="extra-box"></div>
            </slot>
          </div>
        </div>
      </div>

      <div class="switch-desc">
        <slot></slot>
      </div>
    </div>

    <div class="switch-box-right">
      <a-switch
        :checked="value"
        :disabled="disabled"
        @change="handleChange"
        :checked-children="t('btn_switch_on')"
        :un-checked-children="t('btn_switch_off')"
      />
    </div>
  </div>
</template>

<script setup>
import { useI18n } from '@/hooks/web/useI18n'
import EditBox from './edit-box.vue'

const { t } = useI18n('views.robot.robot-config.basic-config.components.switch-box')
const emit = defineEmits(['update:value', 'change'])

const props = defineProps({
  compact: { type: Boolean, default: false },
  disabled: Boolean,
  iconName: {
    type: String,
    default: ''
  },
  title: {
    type: String,
    default: ''
  },
  value: {
    type: Boolean,
    default: false
  }
})

const handleChange = (val) => {
  emit('update:value', val)
  emit('change', val)
}
</script>

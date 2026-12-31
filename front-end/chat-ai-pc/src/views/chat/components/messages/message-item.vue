<style lang="less" scoped>
.message-item {
  display: flex;
  margin: 45px 12px;

  .markdown-content{
    white-space: normal !important;
  }

  .message-item-body {
    flex: 1;
    min-width: 0;
    padding-left: 8px;
  }

  &.hide-avatar-message-item {
    .message-item-body {
      padding-left: 0;
    }

    // 不显示头像时，消息气泡铺满，去掉为头像预留的边距
    .message-content {
      margin-right: 0;
    }

    &.user-message-item {
      .message-item-body {
        padding-right: 0;
      }

      .message-content {
        margin-left: 0;
      }
    }
  }

  .avatar {
    display: block;
    width: 40px;
    height: 40px;
    border-radius: 50%;
    background-color: #fff;
    box-shadow: 0 2px 4px 0 rgba(0, 0, 0, 0.08);
  }

  .msg-img {
    width: 100%;
    height: 100%;
    max-width: 260px;
    max-height: 260px;
  }

  .message-content {
    position: relative;
    margin-right: 40px;
    &:hover {
      .hover-copy-tool-block {
        opacity: 1;
      }
    }
  }

  &.process-message-item {
    .message-content {
      display: inline-block;
      width: 100%;
      padding: 16px 12px;
      border-radius: 4px 16px 16px 16px;
      background: #fff;
      white-space: normal;
      word-break: break-word;
    }

    .text-message {
      display: block;
      min-height: auto;
      color: #262626;
      white-space: normal;
      word-break: break-word;
    }
  }

  .text-message {
    position: relative;
    display: inline-block;
    padding: 12px;
    font-size: 14px;
    min-height: 44px;
    line-height: 20px;
    text-align: left;
    font-weight: 400;
    white-space: pre-wrap;
    word-break: break-all;
    max-width: 100%;
  }

  .multiple-message-item{
    display: inline-block;
    padding: 12px;
    border-radius: 16px 4px 16px 16px;
    color: #333;
    background-color: #e6eefc;
  }

  &.robot-message-item {
    .text-message {
      color: #1a1a1a;
      background-color: #edeff2;
      border-radius: 4px 16px 16px 16px;
    }
    .hover-copy-tool-block {
      bottom: -26px;
      right: 8px;
      left: auto;
    }
    .reply-item {
      background-color: #edeff2;
    }
    .text-message.is-question-title{
      border-radius: 4px 16px 0 0;
    }
  }

  &.user-message-item {
    flex-direction: row-reverse;

    .message-item-body {
      text-align: right;
      padding-left: 0;
      padding-right: 8px;
    }

    .message-content {
      margin-left: 40px;
      margin-right: 0;
    }

    .text-message {
      border-radius: 16px 4px 16px 16px;
      color: #333;
      background-color: #e6eefc;
    }
    .hover-copy-tool-block {
      left: -30px;
      width: 36px;
      bottom: 0px;
      height: 46px;
      display: flex;
    }
  }

  &.welcome-message-item {
    .text-message {
      width: 100%;
      border-radius: 4px 16px 16px 16px;
    }
  }

  &.process-message-item.robot-message-item {
    .text-message {
      display: block;
      min-height: auto;
      color: #262626;
      white-space: normal;
      word-break: break-word;
    }
  }

  .question-list {
    border: 1px solid #edeff2;
    border-radius: 0 0 16px 16px;
    background-color: #fff;
    .question-item {
      line-height: 20px;
      padding: 6px 12px;
      font-size: 14px;
      font-weight: 400;
      border-bottom: 1px solid #edeff2;
      color: #2475fc;
      cursor: pointer;

      &:last-child {
        border-bottom: 0;
      }
    }

    .question-item:hover {
      color: #4d94ff;
    }
  }
  .copy-block {
    display: flex;
    align-items: center;
    justify-content: center;
    color: #7a8699;
    font-size: 14px;
    cursor: pointer;
    width: 26px;
    transition: all 0.5s ease;
    padding: 0;
    height: 26px;
    border-radius: 6px;
    span {
      display: flex;
      height: 100%;
      line-height: 25px;
      margin-left: 2px;
    }
    .copy-icon {
      transition: background-image 0.5s ease;
      background-image: url(@/assets/img/copy.png);
      background-size: 16px;
      width: 16px;
      height: 16px;
    }
    &:hover {
      background: #f2f4f7;
      text-align: center;
      color: #3a4559;
      .copy-icon {
        background-image: url(@/assets/img/copy-hover.png);
      }
    }
  }

  .operation {
    display: flex;
    align-items: center;
    justify-content: flex-end;
    margin-top: 12px;

    .operation-divider {
      flex: 0 0 1px;
      width: 1px;
      min-width: 1px;
      height: 12px;
      margin: 0 4px;
      margin: 0 4px;
      background: #d9d9d9;
    }

    .operation-right {
      display: flex;
      gap: 5px;
      align-items: center;
      justify-content: space-between;
    }
  }

  .praise-block {
    text-align: center;
    width: 26px;
    cursor: pointer;
    border-radius: 6px;

    .praise-icon {
      transition: background-image 0.5s ease;
      background-image: url(@/assets/img/praise.png);
      background-size: 26px;
      width: 26px;
      height: 26px;
      margin-right: 2px;
    }
    &:hover {
      background: #f2f4f7;
    }
  }

  .praise-active {
    .praise-icon {
      background-image: url(@/assets/img/praise-hover.png);
    }
  }

  .trample-block {
    text-align: center;
    width: 26px;
    cursor: pointer;
    border-radius: 6px;

    .trample-icon {
      transition: background-image 0.5s ease;
      background-image: url(@/assets/img/trample.png);
      background-size: 26px;
      width: 26px;
      height: 26px;
      margin-right: 2px;
    }
    &:hover {
      background: #f2f4f7;
    }
  }

  .trample-active {
    .trample-icon {
      background-image: url(@/assets/img/trample-hover.png);
    }
  }

  .hover-copy-tool-block {
    padding: 0;
    opacity: 0;
    position: absolute;
    align-items: center;
    justify-content: center;
    transition: all 0.5s ease;

    .copy-block {
      display: flex;
      align-items: center;
      justify-content: center;
      padding: 0;
      width: 26px;
    }

    .operation-divider {
      flex: 0 0 1px;
      width: 1px;
      min-width: 1px;
      height: 12px;
      margin: 0 4px;
      background: #d9d9d9;
    }

    .operation-right {
      display: flex;
      gap: 5px;
      align-items: center;
      justify-content: space-between;
    }
  }
}

.feedback-tags {
  display: flex;
  flex-wrap: wrap;
  gap: 8px;
  margin-bottom: 12px;

  button {
    max-width: 100%;
    min-height: 32px;
    padding: 4px 12px;
    border: 1px solid #d8d8d8;
    border-radius: 6px;
    color: #222;
    background: #fff;
    font-size: 14px;
    line-height: 22px;
    overflow-wrap: anywhere;
    cursor: pointer;

    &[aria-pressed='true'] {
      color: #146ef5;
      border-color: #146ef5;
      background: #f1f6fe;
    }
  }
}

.feedback-modal {
  box-sizing: border-box;
  width: 320px;
  max-width: calc(100vw - 24px);
  overflow-y: auto;
  padding: 16px;
  flex-shrink: 0;
  border-radius: 12px;
  background: var(--Conditional-pop-over, #fff);
  box-shadow:
    0 6px 30px 5px #0000000d,
    0 16px 24px 2px #0000000a,
    0 8px 10px -5px #00000014;

  .modal-title {
    color: #262626;
    text-align: left;
    font-family: 'PingFang SC';
    font-size: 16px;
    font-style: normal;
    font-weight: 600;
    line-height: 24px;
    margin-bottom: 12px;
  }

  .btn-box {
    margin-top: 12px;
    display: flex;
    align-items: center;
    justify-content: flex-end;
    gap: 8px;
  }

  .model-btn {
    min-width: 56px;
    height: 32px;
    display: flex;
    padding: 5px 12px;
    justify-content: center;
    align-items: center;
    border-radius: 6px;
  }
}

.text-input {
  width: 100%;
  height: 84px;
  box-sizing: border-box;
  display: flex;
  padding: 5px 12px;
  color: #666;
  flex-direction: column;
  align-items: flex-start;
  align-self: stretch;
  border-radius: 6px;
  border: 1px solid var(--Neutral-5, #d9d9d9);
  background: var(--Neutral-1, #fff);
}

.label-flex-block {
  display: flex;
  align-items: center;
  gap: 8px;
  flex-wrap: wrap;
}

.stopped-label {
  display: flex;
  align-items: center;
  height: auto;
  padding: 8px 16px;
  border-radius: 8px;
  font-size: 14px;
  font-weight: 400;
  color: #595959;
  background: #e4e6eb;
  margin-bottom: 8px;
}
.reply-list {
  display: flex;
  flex-direction: column;
  gap: 8px;
  margin-bottom: 8px;
}

.reply-url .url-link {
  color: #2475fc;
  font-size: 14px;
  font-style: normal;
  font-weight: 400;
  line-height: 20px;
  text-decoration: none;
}

.reply-url .url-row {
  display: inline-flex;
  align-items: center;
  gap: 12px;
}

.reply-card .card-row {
  display: inline-flex;
  align-items: center;
  gap: 12px;
}

.reply-card .card-title-box {
  display: flex;
  align-items: center;
  gap: 4px;
}

.reply-card .card-thumb {
  width: 40px;
  height: 40px;
  border-radius: 50%;
  object-fit: cover;
}

.reply-card .card-title {
  color: #595959;
  font-size: 14px;
  font-style: normal;
  font-weight: 400;
  line-height: 22px;
}

.reply-imageText .imageText-row {
  display: flex;
  align-items: center;
  gap: 12px;
}

.reply-imageText .imageText-thumb {
  width: 40px;
  height: 40px;
  border-radius: 6px;
  object-fit: cover;
}

.reply-imageText .imageText-text {
  display: flex;
  flex-direction: column;
}

.reply-imageText .imageText-title {
  color: #595959;
  font-size: 14px;
  font-style: normal;
  font-weight: 400;
  line-height: 22px;
}

.reply-imageText .imageText-desc {
  color: #8c8c8c;
  font-size: 12px;
  font-style: normal;
  font-weight: 400;
  line-height: 16px;
}

.reply-item {
  margin-right: 50px;
  border-radius: 4px 16px 16px 16px;
  padding: 16px 12px;
  background: #fff;
}

.reply-image .msg-img {
  max-width: 500px;
}

.reply-smartMenu {
  color: #1a1a1a;
  .smart-menu-box {
    .card-title {
      white-space: pre-wrap;
      align-self: stretch;
      font-size: 14px;
      font-style: normal;
      font-weight: 400;
      line-height: 20px;
      margin-bottom: 14px;
    }
    .card-text {
      display: flex;
      flex-direction: column;
      gap: 10px;
      .reply-line {
        line-height: 22px;
        .line-text {
          color: #3a4559;
        }
        .empty-line {
          height: 22px;
        }
        .link {
          display: flex;
          align-items: center;
          gap: 4px;
        }
      }
    }
  }
}

.knowledge-progress {
  width: 100%;
  padding: 12px;
  margin-bottom: 12px;
  color: #595959;
  background: #f8f9fc;
  border-radius: 12px;
  box-sizing: border-box;

  &.is-loading {
    padding: 0;
    color: #2475fc;
    background: transparent;

    .knowledge-progress-header {
      color: #2475fc;
      font-size: 14px;
      font-weight: 400;
      line-height: 22px;
    }
  }
}

.knowledge-progress-header {
  display: flex;
  align-items: center;
  gap: 6px;
  min-width: 0;
  font-size: 16px;
  line-height: 24px;
  user-select: none;

  &.is-clickable {
    cursor: pointer;
  }
}

.knowledge-loading,
.knowledge-icon,
.knowledge-arrow,
.knowledge-rest,
.knowledge-mobile-count,
.knowledge-summary-separator {
  flex: 0 0 auto;
}

.knowledge-loading {
  width: 16px;
  height: 16px;
  transform: translateY(-2px);
}

.knowledge-icon {
  color: #2475fc;
  font-size: 16px;
}

.knowledge-count {
  flex: 0 1 auto;
  min-width: 0;
  overflow: hidden;
  color: #262626;
  font-weight: 500;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.knowledge-first-title {
  flex: 0 1 auto;
  min-width: 0;
  max-width: 320px;
  overflow: hidden;
  margin-left: 2px;
  color: #2475fc;
  font-size: 14px;
  line-height: 22px;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.knowledge-rest {
  color: #2475fc;
  font-size: 14px;
  line-height: 22px;
}

.knowledge-mobile-count {
  display: none;
  color: #2475fc;
  font-size: 14px;
  line-height: 22px;
}

.knowledge-summary-separator {
  width: 1px;
  height: 12px;
  background: #2475fc;
  border-radius: 1px;
}

.knowledge-arrow {
  margin-left: auto;
  color: #8c8c8c;
  font-size: 16px;
  transform: rotate(-90deg);
  transition: transform 0.2s;

  &.expanded {
    transform: rotate(0deg);
  }
}

.knowledge-list {
  padding-top: 12px;
}

.knowledge-item {
  display: flex;
  align-items: center;
  min-height: 30px;
  color: #1366ec;
  font-size: 16px;
  line-height: 24px;
  cursor: pointer;

  &:first-child {
    min-height: 38px;
  }

  & + & {
    margin-top: 2px;
  }
}

.knowledge-item-number {
  flex: 0 0 auto;
  width: 16px;
  height: 16px;
  margin-right: 12px;
  color: #1366ec;
  font-size: 12px;
  line-height: 16px;
  text-align: center;
  background: #e6eefc;
  border-radius: 4px;
}

.knowledge-item-title {
  min-width: 0;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.message-item.socket-message-item {
  margin-top: 24px;
  margin-bottom: 24px;

  .message-content {
    margin-right: 0;
  }

  &.socket-text-message {
    margin-bottom: 48px;

    .message-content {
      display: inline-block;
    }

    .text-message {
      display: block;
      min-height: auto;
    }

    .operation {
      position: absolute;
      right: 0;
      bottom: -38px;
    }
  }

  &.socket-menu-message {
    .message-content {
      display: block;
      width: 100%;
      max-width: 560px;
      overflow: hidden;
      background: #f8f9fc;
      border-radius: 12px;
    }

    .text-message {
      display: block;
      min-height: auto;
      padding: 12px 16px;
      background: transparent;
      border-radius: 0;
    }

    .question-list {
      padding: 0;
      overflow: hidden;
      background: transparent;
      border: 0;
      border-top: 1px solid #edeff2;
      border-radius: 0;

      .question-item {
        padding: 9px 16px;
        background: transparent;

        &:hover {
          background: #f2f4f7;
        }
      }
    }
  }

  &.socket-image-message {
    .message-content {
      display: inline-block;
      overflow: hidden;
      background: transparent;
      border-radius: 8px;
    }

    .msg-img {
      display: block;
      object-fit: contain;
    }
  }
}

.message-item {
  width: 100%;
  max-width: 924px;
  padding: 0 12px;
  margin: 32px auto;
  box-sizing: border-box;

  .avatar {
    width: 32px;
    height: 32px;
  }

  &.process-message-item {
    .message-content {
      padding: 0;
      margin-right: 0;
    }

    &.robot-message-item .text-message {
      padding: 0;
      background: transparent;
      border-radius: 0;
    }
  }
}

@media (max-width: 600px) {
  .knowledge-progress:not(.is-expanded) {
    .knowledge-first-title,
    .knowledge-rest,
    .knowledge-summary-separator {
      display: none;
    }

    .knowledge-mobile-count {
      display: inline;
    }
  }
}
</style>

<template>
  <div class="message-item" :class="messageItemClasses" :id="'msg-' + msg.uid">
    <div class="message-item-left" v-if="isShowAvatar">
      <!-- {{ props.msg }} -->
      <img class="avatar" :src="props.msg.avatar" />
    </div>
    <div class="message-item-body">
      <template v-if="parseReplyList(props.msg.reply_content_list).length">
        <div class="reply-list">
          <template v-for="(rc, idx) in parseReplyList(props.msg.reply_content_list)" :key="idx">
            <div v-if="(rc.reply_type || rc.type) === 'text'" class="reply-item reply-text">
              <div v-if="rc.send_source === 'work_flow_finish'" class="message-content">
                <cherry-markdown :content="rc.description || ''" />
              </div>
              <div v-else class="message-content" v-html="formatReplyText(rc)"></div>
            </div>
            <div v-else-if="(rc.reply_type || rc.type) === 'image'" class="reply-item reply-image">
              <div class="message-content">
                <img v-viewer class="msg-img" :src="rc.pic || rc.thumb_url" />
              </div>
            </div>
            <div v-else-if="(rc.reply_type || rc.type) === 'voice'" class="reply-item reply-voice">
              <VoicePlayer :url="rc.url" />
            </div>
            <div v-else-if="(rc.reply_type || rc.type) === 'url'" class="reply-item reply-url">
              <div class="url-row">
                <a class="url-link" :href="rc.url" target="_blank">{{ rc.url }}</a>
              </div>
            </div>
            <div v-else-if="(rc.reply_type || rc.type) === 'card'" class="reply-item reply-card">
              <div class="card-row">
                <img v-if="rc.thumb_url" :src="rc.thumb_url" class="card-thumb" />
                <div class="card-title-box">
                  <svg-icon class="think-icon" name="applet"></svg-icon>
                  <span class="card-title">{{ rc.title }}</span>
                </div>
              </div>
            </div>
            <div v-else-if="(rc.reply_type || rc.type) === 'imageText'" class="reply-item reply-imageText">
              <a class="imageText-row" :href="rc.url" target="_blank">
                <img v-if="rc.thumb_url" :src="rc.thumb_url" class="imageText-thumb" />
                <div class="imageText-text">
                  <div class="imageText-title">{{ rc.title }}</div>
                  <div class="imageText-desc">{{ rc.description }}</div>
                </div>
              </a>
            </div>
            <div v-else-if="(rc.reply_type || rc.type) === 'smartMenu'" class="reply-item reply-smartMenu">
              <div class="smart-menu-box">
                <div class="card-title" v-if="rc.smart_menu && rc.smart_menu.menu_description">{{ rc.smart_menu.menu_description }}</div>
                <div class="card-text">
                  <div v-for="(line, li) in buildMenuLines(rc.smart_menu?.menu_content || [])" :key="li">
                    <div class="reply-line" @click="onSmartReplyLineClick($event)">
                      <span class="line-text" v-if="line.kind === 'text'">{{ line.text }}</span>
                      <div v-else-if="line.kind === 'newline'" class="empty-line"></div>
                      <span v-else-if="line.kind === 'html'" v-html="line.html"></span>
                      <a v-else-if="line.kind === 'keyword'" href="javascript:;" class="link" @click.prevent="onClickSmartMenuKeyword(line.text)">
                        <div v-if="line.serial_no">{{ line.serial_no }}</div>
                        {{ line.text }}
                      </a>
                    </div>
                  </div>
                </div>
              </div>
            </div>
          </template>
        </div>
      </template>

      <div
        class="label-flex-block"
        v-if="props.msg.is_stopped && !shouldShowProcessTimeline(props.msg) && !shouldShowQuoteProgress"
      >
        <div class="stopped-label">{{ t('label_stopped') }}</div>
      </div>

      <div class="message-content" :data-msg-type="props.msg.msg_type" v-if="isShowMessageBody(props.msg)">
        <div
          class="knowledge-progress"
          :class="{
            'is-loading': props.msg.quote_loading,
            'is-expanded': props.msg.show_quote_file
          }"
          v-if="shouldShowQuoteProgress"
        >
          <div
            class="knowledge-progress-header"
            :class="{ 'is-clickable': !props.msg.quote_loading && quoteCount > 0 }"
            @click="toggleQuoteFileList"
          >
            <template v-if="props.msg.quote_loading">
              <van-loading class="knowledge-loading" color="#2475fc" size="16px" type="spinner" />
              <span>{{ t('msg_querying_kb') }}</span>
            </template>
            <template v-else>
              <van-icon class="knowledge-icon" name="passed" />
              <span class="knowledge-count">{{ t(quoteCount === 1 ? 'msg_found_document_in_kb' : 'msg_found_documents_in_kb', { count: quoteCount }) }}</span>
              <template v-if="!props.msg.show_quote_file">
                <span class="knowledge-first-title" :title="firstQuoteTitle">{{ firstQuoteTitle }}</span>
                <span class="knowledge-summary-separator" v-if="remainingQuoteCount > 0"></span>
                <span class="knowledge-rest" v-if="remainingQuoteCount > 0">+{{ remainingQuoteCount }}</span>
                <span class="knowledge-mobile-count">+{{ quoteCount }}</span>
              </template>
              <svg-icon
                name="down-arrow"
                class="knowledge-arrow"
                :class="{ expanded: props.msg.show_quote_file }"
              />
            </template>
          </div>
          <div class="knowledge-list" v-if="!props.msg.quote_loading && props.msg.show_quote_file">
            <div
              class="knowledge-item"
              v-for="(item, index) in quoteFiles"
              :key="item.id || index"
              @click="handleToLink(item)"
            >
              <span class="knowledge-item-number">{{ index + 1 }}</span>
              <span class="knowledge-item-title">{{ getQuoteTitle(item) }}</span>
            </div>
          </div>
        </div>
        <ProcessTimeline
          v-if="shouldShowProcessTimeline(props.msg)"
          :item="props.msg"
          :running-label="processRunningLabel"
          :quote-loading-visible="isShowQuoteFileProgress && props.msg.quote_loading"
        />
        <template v-if="props.msg.msg_type == 1">
          <div class="text-message" v-if="props.msg.content !== ''" v-viewer>
            <template v-if="props.msg.is_customer == 1">
              <template v-if="props.msg.received_message_type == 'image' && props.msg.media_id_to_oss_url">
                <img v-viewer class="msg-img" :src="props.msg.media_id_to_oss_url" />
              </template>
              <div v-else v-html="props.msg.content"></div>
            </template>
            <cherry-markdown :content="props.msg.content" v-else />
          </div>
          <div
            class="question-list"
            v-if="props.msg.menu_json && props.msg.menu_json.question.length"
          >
            <div
              class="question-item"
              @click="sendTextMessage(item)"
              v-for="(item, index) in props.msg.menu_json.question"
              :key="index"
            >
              {{ item }}
            </div>
          </div>
            <div class="operation" v-if="isShowCopy">
              <div @click="handleCopy" class="copy-block">
                <div class="copy-icon"></div>
              </div>
              <template v-if="!isCustomerMessage && !isWelcomeMessage && robot.feedback_switch">
                <div class="operation-divider"></div>
                <div ref="operationRef" class="operation-right">
                <div
                  v-tooltip="t('btn_like')"
                  @click="handlePraise(props.msg)"
                  class="praise-block"
                  :class="{ 'praise-active': !isTrampleClick && isPraiseActive }"
                >
                  <div class="praise-icon"></div>
                </div>
                <van-popover
                  v-if="!isTrampleActive"
                  :placement="feedbackPlacement"
                  :offset="[feedbackOffset, 8]"
                  :show-arrow="!feedbackOffset"
                  @close="onCancel"
                >
                  <div class="feedback-modal" :style="{ maxHeight: feedbackMaxHeight }">
                    <div class="modal-title">{{ t('title_result_feedback') }}</div>
                    <div v-if="robot.feedback_tags.length" class="feedback-tags">
                      <button
                        v-for="tag in robot.feedback_tags"
                        :key="tag"
                        type="button"
                        :aria-pressed="selectedFeedbackTags.includes(tag)"
                        :disabled="submitting"
                        @click="toggleFeedbackTag(tag)"
                      >{{ tag }}</button>
                    </div>
                    <div class="content">
                      <textarea
                        class="text-input"
                        v-model="feedbackContent"
                        :placeholder="t('ph_feedback')"
                      ></textarea>
                    </div>
                    <div class="btn-box">
                      <van-button class="model-btn cancel-btn" type="default" :disabled="submitting" @click="onCancel"
                        >{{ t('btn_cancel') }}</van-button
                      >
                      <van-button class="model-btn submit-btn" type="primary" :disabled="!canSubmit" @click="onSubmit"
                        >{{ t('btn_submit') }}</van-button
                      >
                    </div>
                  </div>
                  <template #reference>
                    <div
                      v-tooltip="t('btn_dislike')"
                      @click="handleTrample(props.msg, $event)"
                      class="trample-block"
                      :class="{ 'trample-active': isTrampleClick }"
                    >
                      <div class="trample-icon"></div>
                    </div>
                  </template>
                </van-popover>
                  <div
                    v-tooltip="t('btn_dislike')"
                    v-else
                    @click="handleTrample(props.msg, $event)"
                    class="trample-block"
                    :class="{ 'trample-active': isTrampleActive }"
                  >
                  <div class="trample-icon"></div>
                </div>
                </div>
              </template>
            </div>
            <div class="hover-copy-tool-block" v-if="isShowHoverCopy">
              <div ref="operationRef" class="operation-right">
                <div v-tooltip="t('btn_copy')" @click="handleCopy" class="copy-block">
                  <div class="copy-icon"></div>
                </div>
                <template v-if="!isCustomerMessage && !isWelcomeMessage && robot.feedback_switch">
                  <div class="operation-divider"></div>
                  <div
                    v-tooltip="t('btn_like')"
                    @click="handlePraise(props.msg)"
                    class="praise-block"
                    :class="{ 'praise-active': !isTrampleClick && isPraiseActive }"
                  >
                    <div class="praise-icon"></div>
                  </div>
                  <van-popover
                    v-if="!isTrampleActive"
                    :placement="feedbackPlacement"
                    :offset="[feedbackOffset, 8]"
                    :show-arrow="!feedbackOffset"
                    @close="onCancel"
                  >
                    <div class="feedback-modal" :style="{ maxHeight: feedbackMaxHeight }">
                      <div class="modal-title">{{ t('title_result_feedback') }}</div>
                      <div v-if="robot.feedback_tags.length" class="feedback-tags">
                        <button
                          v-for="tag in robot.feedback_tags"
                          :key="tag"
                          type="button"
                          :aria-pressed="selectedFeedbackTags.includes(tag)"
                          :disabled="submitting"
                          @click="toggleFeedbackTag(tag)"
                        >{{ tag }}</button>
                      </div>
                      <div class="content">
                        <textarea
                          class="text-input"
                          v-model="feedbackContent"
                          :placeholder="t('ph_feedback')"
                        ></textarea>
                      </div>
                      <div class="btn-box">
                        <van-button class="model-btn cancel-btn" type="default" :disabled="submitting" @click="onCancel"
                          >{{ t('btn_cancel') }}</van-button
                        >
                        <van-button class="model-btn submit-btn" type="primary" :disabled="!canSubmit" @click="onSubmit"
                          >{{ t('btn_submit') }}</van-button
                        >
                      </div>
                    </div>
                    <template #reference>
                      <div
                        v-tooltip="t('btn_dislike')"
                        @click="handleTrample(props.msg, $event)"
                        class="trample-block"
                        :class="{ 'trample-active': isTrampleClick }"
                      >
                        <div class="trample-icon"></div>
                      </div>
                    </template>
                  </van-popover>
                  <div
                    v-else
                    v-tooltip="t('btn_dislike')"
                    @click="handleTrample(props.msg, $event)"
                    class="trample-block"
                    :class="{ 'trample-active': isTrampleActive }"
                  >
                    <div class="trample-icon"></div>
                  </div>
                </template>
              </div>
            </div>
        </template>

        <template v-else-if="props.msg.msg_type == 2">
          <template v-if="props.msg.menu_json.content">
            <cherry-markdown class="text-message markdown-content" :class="{'is-question-title': props.msg.menu_json && props.msg.menu_json.question.length }" :content="props.msg.menu_json.content" v-if="props.msg.isWelcome" />
            <div class="text-message" v-html="escapeHTML(props.msg.menu_json.content)" v-else></div>
          </template>
          <div
            class="question-list"
            v-if="props.msg.menu_json && props.msg.menu_json.question.length"
          >
            <div
              class="question-item"
              v-for="item in props.msg.menu_json.question"
              :key="item"
              @click="sendTextMessage(item)"
            >
              <span>{{ item }}</span>
            </div>
          </div>
        </template>

        <template v-else-if="props.msg.msg_type == 3">
          <img v-viewer class="msg-img" :src="props.msg.content" />
        </template>

        <template v-else-if="props.msg.msg_type == 99">
          <div class="multiple-message-item">
            <MultipleMessage :message="props.msg.content" />
          </div>
        </template>
      </div>
        <!-- 语音消息 -->
      <div :style="{'margin-top': props.msg.content == '' ? '-24px' : ''}" v-if="props.msg.voice_content && props.msg.voice_content.length && !isWorkFlowFinishReplyList(props.msg.reply_content_list)">
        <VoiceMessage :voice_content="props.msg.voice_content" />
      </div>
    </div>
    <quote-modal ref="quoteModalRef"></quote-modal>
  </div>
</template>

<script setup lang="ts">
import { computed, ref } from 'vue'
import CherryMarkdown from '@/components/cherry-markdown/index.vue'
import type { Message } from '@/stores/modules/chat'
import { useChatStore } from '@/stores/modules/chat'
import { escapeHTML } from '@/utils/index'
import { showToast } from 'vant'
import useClipboard from 'vue-clipboard3'
import QuoteModal from '../quote-modal/index.vue'
import { useI18n } from '@/hooks/web/useI18n'
import VoiceMessage from './voice-message.vue'
import VoicePlayer from './voice-player.vue'
import MultipleMessage from './multiple-message.vue'
import ProcessTimeline from './process-timeline.vue'


interface praiseParams {
  ai_message_id: string
  type: number
  customer_message_id?: string
}

const { toClipboard } = useClipboard()

// 初始化 i18n
const { t } = useI18n('views.chat.components.messages.message-item')

const emit = defineEmits(['sendTextMessage', 'toggleQuoteFiel'])
const chatStore = useChatStore()
const { robot, onAddFeedback, onDelFeedback, externalConfigPC } = chatStore

const feedbackContent = ref('')
const selectedFeedbackTags = ref<string[]>([])
const submitting = ref(false)
const canSubmit = computed(() => !submitting.value && (selectedFeedbackTags.value.length > 0 || !!feedbackContent.value.trim()))

const toggleFeedbackTag = (tag: string) => {
  const index = selectedFeedbackTags.value.indexOf(tag)
  if (index >= 0) selectedFeedbackTags.value.splice(index, 1)
  else selectedFeedbackTags.value.push(tag)
}

const ai_message_id = ref('')
const customer_message_id = ref<any>('')

const props = defineProps({
  msg: {
    type: Object as () => Message,
    required: true
  },
  index: {
    type: [Number, String]
  },
  messageLength: {
    type: Number,
    default: 0
  },
  prevMsg: {
    type: Object as () => Message
  }
})

const isTrampleClick = ref(false)
const isPraiseActive = ref(props.msg.feedback_type == '1' ? true : false)
const isTrampleActive = ref(props.msg.feedback_type == '2' ? true : false)
const msgId = computed(() => props.msg.message_id || props.msg.id)

const isShowCopy = computed(() => {
  // 最后一条消息 机器人的消息 消息类型为1 不是正在发送
  return (
    props.index === props.messageLength - 1 &&
    props.msg.msg_type == 1 &&
    !robot.is_sending &&
    !isCustomerMessage.value
  )
})

const isShowHoverCopy = computed(() => {
  return !isShowCopy.value && props.index !== props.messageLength - 1
})

const handleCopy = async () => {
  isTrampleClick.value = false
  await toClipboard(props.msg.content)
  showToast(t('msg_copied_successfully'))
}

const handlePraise = async (item) => {
  isTrampleClick.value = false
  if (props.prevMsg && props.prevMsg.is_customer == 1) {
    customer_message_id.value = props.prevMsg.id
  }
  ai_message_id.value = item.id
  const params: praiseParams = {
    ai_message_id: ai_message_id.value,
    type: 1
  }
  if (!isPraiseActive.value) {
    params.customer_message_id = customer_message_id.value
    await onAddFeedback(params)
    isTrampleClick.value = false
    isTrampleActive.value = false
    isPraiseActive.value = true
  } else {
    await onDelFeedback(params)
    isPraiseActive.value = false
  }
  // showToast('操作成功')
}

const feedbackPlacement = ref<'top-end' | 'bottom-end'>('top-end')
const feedbackOffset = ref(0)
const feedbackMaxHeight = ref('')

// Keep the right-aligned popover on screen for short replies and older messages.
const handleTrample = async (item, event: MouseEvent) => {
  if (!isTrampleActive.value) {
    const { top, right, bottom } = (event.currentTarget as HTMLElement).getBoundingClientRect()
    const below = window.innerHeight - bottom
    const width = Math.min(320, window.innerWidth - 24)
    feedbackPlacement.value = top >= below ? 'top-end' : 'bottom-end'
    feedbackOffset.value = Math.max(width + 12 - right, Math.min(0, window.innerWidth - 12 - right))
    feedbackMaxHeight.value = Math.min(538, Math.max(top, below) - 20) + 'px'
  }
  isTrampleClick.value = true
  if (props.prevMsg && props.prevMsg.is_customer == 1) {
    customer_message_id.value = props.prevMsg.id
  }
  ai_message_id.value = item.id
  if (isTrampleActive.value) {
    // 取消踩
    const params = {
      ai_message_id: ai_message_id.value
    }
    await onDelFeedback(params)
    isTrampleActive.value = false
    isTrampleClick.value = false
    showToast(t('msg_operation_success'))
  }
}

// Closing without submitting keeps the original bare dislike and discards the draft.
const onCancel = () => saveDislike(false)
const onSubmit = () => saveDislike(true)

const saveDislike = async (submit: boolean) => {
  if (submitting.value || isTrampleActive.value || (submit && !canSubmit.value)) return
  submitting.value = true
  try {
    await onAddFeedback({
      ai_message_id: ai_message_id.value,
      customer_message_id: customer_message_id.value,
      type: 2,
      content: submit ? feedbackContent.value : '',
      tags: submit ? selectedFeedbackTags.value : []
    })
    isTrampleActive.value = true
    isPraiseActive.value = false
    feedbackContent.value = ''
    selectedFeedbackTags.value = []
    if (submit) showToast(t('msg_feedback_received'))
  } finally {
    submitting.value = false
  }
}

// 检查是否为用户消息
const isCustomerMessage = computed(() => props.msg.is_customer == 1)

// 是否显示引用
const isShowQuoteFileProgress = computed(() => {
  return (robot.chat_type == 1 || robot.chat_type == 3) && robot.answer_source_switch && robot.application_type == '0'
})

const tips_before_answer_content = computed(() => robot.tips_before_answer_content)
const tips_before_answer_switch = computed(() => robot.tips_before_answer_switch)
const processRunningLabel = computed(() => {
  if (!tips_before_answer_switch.value) {
    return ''
  }
  return tips_before_answer_content.value?.trim() || ''
})

const quoteFiles = computed<any[]>(() => {
  return Array.isArray(props.msg.quote_file) ? props.msg.quote_file : []
})
const quoteCount = computed(() => quoteFiles.value.length)
const remainingQuoteCount = computed(() => Math.max(quoteCount.value - 1, 0))
const getQuoteTitle = (item: any) => {
  return item?.file_name || (item?.library_name ? `${item.library_name}-${t('label_featured')}` : t('label_featured'))
}
const firstQuoteTitle = computed(() => getQuoteTitle(quoteFiles.value[0]))
const shouldShowQuoteProgress = computed(() => {
  return props.msg.is_customer == 0 &&
    props.msg.msg_type == 1 &&
    isShowQuoteFileProgress.value &&
    (props.msg.quote_loading || quoteCount.value > 0)
})

// 是否为欢迎语
const isWelcomeMessage = computed(() => props.msg.msg_type == 2)

const isShowAvatar = computed(() => externalConfigPC.avatarShow !== 2)

// 计算消息项的类
const messageItemClasses = computed(() => ({
  'user-message-item': isCustomerMessage.value === true,
  'robot-message-item': isCustomerMessage.value === false,
  'welcome-message-item': props.msg.menu_json && props.msg.menu_json.question,
  'process-message-item': shouldShowProcessTimeline(props.msg) || shouldShowQuoteProgress.value,
  'socket-message-item': props.msg.is_socket_message === true,
  'socket-text-message': props.msg.is_socket_message === true && props.msg.msg_type == 1,
  'socket-menu-message': props.msg.is_socket_message === true && props.msg.msg_type == 2,
  'socket-image-message': props.msg.is_socket_message === true && props.msg.msg_type == 3,
  'hide-avatar-message-item': !isShowAvatar.value
}))

const sendTextMessage = (text: string) => {
  emit('sendTextMessage', text)
}
const quoteModalRef = ref<any>(null)
const parseAnswerSourceData = (value: any) => {
  if (value && typeof value === 'object') {
    return value
  }
  if (!value || typeof value !== 'string') {
    return null
  }
  try {
    return JSON.parse(value)
  } catch (_error) {
    return null
  }
}
const handleToLink = (item: any) => {
    quoteModalRef.value?.showPopup({
      message_id: item.message_id || props.msg.id,
      file_id: item.id,
      robot_key: robot.robot_key,
      openid: robot.openid,
      file_name: getQuoteTitle(item),
      answer_source_data: parseAnswerSourceData(item.answer_source_data)
    })
}

const toggleQuoteFiel = () => {
  emit('toggleQuoteFiel', msgId.value)
}

const toggleQuoteFileList = () => {
  if (!props.msg.quote_loading && quoteCount.value > 0) {
    toggleQuoteFiel()
  }
}

function parseReplyList(val) {
  try {
    if (!val) return []
    if (Array.isArray(val)) return val
    if (typeof val === 'string') return JSON.parse(val || '[]')
    return []
  } catch (_e) {
    return []
  }
}

const isWorkFlowFinishReplyList = (val) => {
  return parseReplyList(val).some((rc) => rc?.send_source === 'work_flow_finish')
}

const formatReplyText = (rc) => {
  return rc?.description || ''
}

const hasProcessSteps = (item: any) => {
  if (!Array.isArray(item?.process_steps)) {
    return false
  }
  return item.process_steps.some((step: any) => {
    if (step?.hidden === true) {
      return false
    }
    if (step?.type === 'tool' || step?.type === 'skill') {
      return !!step.title || !!step.paramsText || !!step.resultText || step.status === 'running'
    }
    return !!step.contentText || !!step.resultText || step.status === 'running'
  })
}

const shouldShowProcessTimeline = (item: any) => {
  const isRobotTextMessage = item?.is_customer != 1 && item?.msg_type == 1
  return isRobotTextMessage && (
    hasProcessSteps(item) || (!!item?.startLoading && !item?.is_stopped)
  )
}

type SmartMenuLine =
  | { kind: 'text'; text: string }
  | { kind: 'newline' }
  | { kind: 'html'; html: string }
  | { kind: 'keyword'; text: string; serial_no?: string }

function buildMenuLines(menu_content: Array<Record<string, any>> | undefined | null): SmartMenuLine[] {
  const out: SmartMenuLine[] = []
  ;(Array.isArray(menu_content) ? menu_content : []).forEach((mc) => {
    const t = String(mc?.menu_type || '')
    const txt = String(mc?.content || '')
    if (t === '0') {
      if (txt === '') { out.push({ kind: 'newline' }) }
      else if (/<a[\s\S]*?<\/a>/.test(txt)) {
        const sanitized = /href\s*=\s*['"]\s*#\s*['"]/i.test(txt)
          ? txt.replace(/href\s*=\s*['"]\s*#\s*['"]/ig, 'href="javascript:;"')
          : txt.replace(/href=/ig, 'target="_blank" href=')
        out.push({ kind: 'html', html: sanitized })
      } else { out.push({ kind: 'text', text: txt }) }
    } else if (t === '1') { out.push({ kind: 'keyword', text: txt, serial_no: mc?.serial_no || '' }) }
  })
  return out.slice(0, 20)
}

function onSmartReplyLineClick(e: any) {
  const a = (e?.target && (e.target.closest && e.target.closest('a'))) || null
  if (!a) return
  const href = String(a.getAttribute('href') || '')
  if (href === '#' || href === 'javascript:;') { e.preventDefault() }
}

function onClickSmartMenuKeyword(text: string) {
  const t = String(text || '').trim()
  if (!t) return
  emit('sendTextMessage', t)
}

const isShowMessageBody = (item: any) => {
  if (shouldShowProcessTimeline(item) || shouldShowQuoteProgress.value) {
    return true
  }
  if (parseReplyList(item.reply_content_list).length && (item.content == '' || isWorkFlowFinishReplyList(item.reply_content_list))) {
    return false
  }
  return true
}

</script>

import request from '@/utils/http/axios'

export const getChatReplyError = (rid) =>
  request.get({
    url: '/manage/getChatReplyError',
    params: { rid },
    hideErrorMessage: true
  })

import { createRouter, createWebHashHistory } from 'vue-router'
import user from './user'
import robot from './robot'
import explore from './explore'
import library from './library'
import authority from './authority'
import database from './database'
import librarySearch from './library-search'
import publicLibrary from './public-library'
import chatMonitor from './chat-monitor'
import noPermission from './no-permission'
import AiExtractFaq from './ai-extract-faq'
import triggerStatics from './trigger-statics'
import plugins from './plugins'
import mcp from './mcp'
import templates from './templates'
import guide from './guide'
import workbench from './workbench'
import clawbot from './clawbot'
import customerService from './customer-service'
import { redirectRobotFunctionNavigation } from './robot-function-center'
import SetToken from '../views/set-token/index.vue'

const routes = [
  {
    path: '/',
    name: 'Root',
    component: () => import('@/views/home/index.vue')
  },
  {
    path: '/mode-select',
    name: 'ModeSelect',
    component: () => import('@/views/mode-select/index.vue'),
    meta: { title: 'routes.basic.system_mode', noCache: true, hidden: true }
  },
  {
    path: '/login',
    name: 'Login',
    component: () => import('../views/login/login.vue'),
    meta: {
      title: 'routes.basic.login',
      noCache: true,
      hidden: true
    }
  },
  {
    path: '/set_token',
    name: 'SetToken',
    component: SetToken,
    meta: {
      title: 'routes.basic.login',
      noCache: true,
      hidden: true
    }
  },
  {
    path: '/chatclaw/login',
    name: 'ChatClawLogin',
    component: () => import('../views/chatclaw/login.vue'),
    meta: {
      title: 'ChatClaw 登录',
      noCache: true,
      hidden: true
    }
  },
  {
    path: '/privacy_policy',
    name: 'PrivacyPolicy',
    component: () => import('../views/privacy-policy/index.vue'),
    meta: {
      title: 'routes.basic.privacy_policy',
      noCache: true,
      hidden: true
    }
  },
  user,
  guide,
  robot,
  explore,
  library,
  librarySearch,
  ...publicLibrary,
  authority,
  noPermission,
  database,
  chatMonitor,
  AiExtractFaq,
  triggerStatics,
  plugins,
  mcp,
  templates,
  workbench,
  clawbot,
  customerService,
]

if (import.meta.env.DEV) {
  routes.push({
    path: '/icons',
    name: 'icons',
    component: () => import('../views/icons/index.vue'),
    meta: {
      title: 'icons',
      noCache: true,
      hidden: true
    }
  })
}

const router = createRouter({
  history: createWebHashHistory(),
  routes: routes
})

router.beforeEach(redirectRobotFunctionNavigation)

export default router

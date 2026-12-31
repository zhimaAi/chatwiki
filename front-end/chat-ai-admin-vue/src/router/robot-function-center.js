import explore from './explore'
import robot from './robot'
import { pickCustomerServiceRobotQuery } from '@/views/customer-service/navigation'

const home = '/customer-service/function-center'
const destinations = new Map()
const robotPages = robot.children.find(page => page.name === 'robotDetails').children

function reusePage(page, feature, legacyRoot, back) {
  const path = `${home}/${feature}${page.path.slice(legacyRoot.length)}`
  const name = `customerFunction-${page.name}`
  const result = {
    path,
    name,
    component: page.component,
    meta: {
      title: page.meta.title,
      robotFunction: feature,
      functionBack: back,
      legacyFunctionName: page.name
    }
  }
  destinations.set(page.path, result)
  if (page.children) {
    result.children = page.children.map(child => reusePage(child, feature, legacyRoot,
      child.name === 'exploreAiCommentManagementCreateCustomRule' ? `${path}/custom-rule` : home))
    result.redirect = to => ({ name: result.children[0].name, query: to.query })
  }
  return result
}

export const robotFunctionRoutes = [
  { path: 'rate', name: 'customerFunction-rate', meta: { robotFunction: 'rate', functionBack: home } },
  ...[
    ['auto-reply', '/robot/ability/auto-reply', robotPages, ['add-rule', 'add-reply']],
    ['payment', '/robot/ability/payment', robotPages, ['-guide']],
    ['smart-menu', '/robot/ability/smart-menu', robotPages, ['add-rule']],
    ['subscribe-reply', '/explore/index/subscribe-reply', explore.children, ['add-rule']],
    ['custom-menu', '/explore/index/custom-menu', explore.children, []],
    ['article-group-send', '/explore/index/article-group-send', explore.children, []],
    ['ai-comment', '/explore/index/ai-comment-management', explore.children, []]
  ].flatMap(([feature, root, pages, subpages]) => [
    reusePage(pages.find(page => page.path === root), feature, root, home),
    ...subpages.map(suffix => {
      const path = root + (suffix.startsWith('-') ? suffix : `/${suffix}`)
      return reusePage(pages.find(page => page.path === path), feature, root, `${home}/${feature}`)
    })
  ])
]

// Keep the current robot and workspace when following legacy detail links.
export function redirectRobotFunctionNavigation(to, from) {
  if (!from.meta.robotFunction) return
  const identity = pickCustomerServiceRobotQuery(from.query)
  if (to.name === 'functionCenter') return { path: home, query: identity }
  const target = destinations.get(to.path)
  if (!target) return

  const query = { ...to.query, ...identity }
  if (to.name === 'exploreAiCommentManagementCreateCustomRule' && to.query.id) {
    query.rule_id = to.query.id
  }
  return { name: target.name, query }
}

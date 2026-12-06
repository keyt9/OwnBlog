import { createRouter, createWebHistory, type RouteRecordRaw } from 'vue-router'
import { token } from '@/utils/request'

/**
 * 全站结构：
 * - 首页是「单页 + 锚点」，只有内容页走独立路由
 * - 文章详情挂在 /posts 下作为子路由，父级列表页不卸载 → 天然实现"全屏覆盖层"
 * - 直接访问 /posts/xxx 也能打开（父级列表渲染在背后），刷新不空白
 */
const routes: RouteRecordRaw[] = [
  {
    path: '/',
    component: () => import('@/layouts/blogLayout.vue'),
    children: [
      { path: '', name: 'home', component: () => import('@/views/home/homeView/index.vue') },
      {
        path: 'posts',
        name: 'posts',
        component: () => import('@/views/post/postListView/index.vue'),
        children: [
          {
            path: ':slug',
            name: 'postDetail',
            component: () => import('@/views/post/postDetailView/index.vue'),
            meta: { overlay: true },
            props: true,
          },
        ],
      },
      {
        path: 'login',
        name: 'login',
        component: () => import('@/views/authentication/loginView/index.vue'),
      },
      {
        path: ':pathMatch(.*)*',
        name: 'notFound',
        component: () => import('@/views/error/notFoundView/index.vue'),
      },
    ],
  },
  {
    path: '/admin',
    component: () => import('@/layouts/adminLayout.vue'),
    meta: { requiresAuthentication: true },
    children: [
      {
        path: '',
        name: 'adminDashboard',
        component: () => import('@/views/adminDashboard/dashboardView/index.vue'),
      },
      {
        path: 'posts',
        name: 'adminPosts',
        component: () => import('@/views/adminPost/postListView/index.vue'),
      },
      {
        path: 'posts/new',
        name: 'adminPostNew',
        component: () => import('@/views/adminPost/postEditView/index.vue'),
      },
      {
        path: 'posts/:id/edit',
        name: 'adminPostEdit',
        component: () => import('@/views/adminPost/postEditView/index.vue'),
      },
      {
        path: 'comments',
        name: 'adminComments',
        component: () => import('@/views/adminComment/commentsView/index.vue'),
      },
      {
        path: 'taxonomy',
        name: 'adminTaxonomy',
        component: () => import('@/views/adminTaxonomy/taxonomyView/index.vue'),
      },
      {
        path: 'showcase',
        name: 'adminShowcase',
        component: () => import('@/views/adminShowcase/showcaseView/index.vue'),
      },
      {
        path: 'footprints',
        name: 'adminFootprints',
        component: () => import('@/views/adminFootprint/footprintsView/index.vue'),
      },
    ],
  },
]

const router = createRouter({
  history: createWebHistory(),
  routes,
  scrollBehavior(to, _from, saved) {
    if (to.hash) {
      return { el: to.hash, behavior: 'smooth', top: 72 }
    }
    if (saved) return saved
    return { top: 0 }
  },
})

// 后台守卫：没凭证直接去登录页，带上回跳地址。
// 真正的权限校验在后端，这里只是别让人看到一堆 401。
router.beforeEach((to) => {
  if (to.meta.requiresAuthentication && !token.get()) {
    return { name: 'login', query: { redirect: to.fullPath } }
  }
  return true
})

export default router

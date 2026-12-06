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
    component: () => import('@/layouts/BlogLayout.vue'),
    children: [
      { path: '', name: 'home', component: () => import('@/modules/home/views/HomeView/index.vue') },
      {
        path: 'posts',
        name: 'posts',
        component: () => import('@/modules/post/views/PostListView/index.vue'),
        children: [
          {
            path: ':slug',
            name: 'post-detail',
            component: () => import('@/modules/post/views/PostDetailView/index.vue'),
            meta: { overlay: true },
            props: true,
          },
        ],
      },
      {
        path: 'login',
        name: 'login',
        component: () => import('@/modules/auth/views/LoginView/index.vue'),
      },
      {
        path: ':pathMatch(.*)*',
        name: 'not-found',
        component: () => import('@/modules/error/views/NotFoundView/index.vue'),
      },
    ],
  },
  {
    path: '/admin',
    component: () => import('@/layouts/AdminLayout.vue'),
    meta: { requiresAuth: true },
    children: [
      {
        path: '',
        name: 'admin-dashboard',
        component: () => import('@/modules/admin-dashboard/views/DashboardView/index.vue'),
      },
      {
        path: 'posts',
        name: 'admin-posts',
        component: () => import('@/modules/admin-post/views/PostListView/index.vue'),
      },
      {
        path: 'posts/new',
        name: 'admin-post-new',
        component: () => import('@/modules/admin-post/views/PostEditView/index.vue'),
      },
      {
        path: 'posts/:id/edit',
        name: 'admin-post-edit',
        component: () => import('@/modules/admin-post/views/PostEditView/index.vue'),
      },
      {
        path: 'comments',
        name: 'admin-comments',
        component: () => import('@/modules/admin-comment/views/CommentsView/index.vue'),
      },
      {
        path: 'taxonomy',
        name: 'admin-taxonomy',
        component: () => import('@/modules/admin-taxonomy/views/TaxonomyView/index.vue'),
      },
      {
        path: 'showcase',
        name: 'admin-showcase',
        component: () => import('@/modules/admin-showcase/views/ShowcaseView/index.vue'),
      },
      {
        path: 'footprints',
        name: 'admin-footprints',
        component: () => import('@/modules/admin-footprint/views/FootprintsView/index.vue'),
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
  if (to.meta.requiresAuth && !token.get()) {
    return { name: 'login', query: { redirect: to.fullPath } }
  }
  return true
})

export default router

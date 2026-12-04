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
      { path: '', name: 'home', component: () => import('@/views/blog/HomeView.vue') },
      {
        path: 'posts',
        name: 'posts',
        component: () => import('@/views/blog/PostListView.vue'),
        children: [
          {
            path: ':slug',
            name: 'post-detail',
            component: () => import('@/views/blog/PostDetailView.vue'),
            meta: { overlay: true },
            props: true,
          },
        ],
      },
      { path: 'login', name: 'login', component: () => import('@/views/blog/LoginView.vue') },
      {
        path: ':pathMatch(.*)*',
        name: 'not-found',
        component: () => import('@/views/blog/NotFoundView.vue'),
      },
    ],
  },
  {
    path: '/admin',
    component: () => import('@/layouts/AdminLayout.vue'),
    meta: { requiresAuth: true },
    children: [
      { path: '', name: 'admin-dashboard', component: () => import('@/views/admin/DashboardView.vue') },
      { path: 'posts', name: 'admin-posts', component: () => import('@/views/admin/PostListView.vue') },
      {
        path: 'posts/new',
        name: 'admin-post-new',
        component: () => import('@/views/admin/PostEditView.vue'),
      },
      {
        path: 'posts/:id/edit',
        name: 'admin-post-edit',
        component: () => import('@/views/admin/PostEditView.vue'),
      },
      { path: 'comments', name: 'admin-comments', component: () => import('@/views/admin/CommentsView.vue') },
      { path: 'taxonomy', name: 'admin-taxonomy', component: () => import('@/views/admin/TaxonomyView.vue') },
      { path: 'showcase', name: 'admin-showcase', component: () => import('@/views/admin/ShowcaseView.vue') },
      { path: 'footprints', name: 'admin-footprints', component: () => import('@/views/admin/FootprintsView.vue') },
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

import { request } from '@/utils/request'
import type { FeatureFlags, SiteInfo } from '@/types/api'

export const siteApi = {
  detail: () =>
    request<{ site: SiteInfo | null; features: FeatureFlags | null }>({
      method: 'POST',
      url: '/site/detail',
    }),
}

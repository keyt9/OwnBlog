import { post } from '@/utils/request'
import type { FeatureFlags, SiteInfo } from '@/types/api'

export const siteApi = {
  detail: () => post<{ site: SiteInfo | null; features: FeatureFlags | null }>('/site/detail'),
}

export type VisitVisibility = 'public' | 'enterprise' | 'private'
export type VisitStatus = 'draft' | 'published' | 'archived'

export interface User { id: string; email: string; display_name: string; role: 'platform_admin' | 'user' }
export interface Visit {
  id: string
  enterprise_id: string
  title: string
  body: string
  type: string
  visibility: VisitVisibility
  status: VisitStatus
  priority: number
  tags: string[]
  creator_id: string
  updated_at: string
}
export interface Page<T> { items: T[]; page: number; page_size: number }

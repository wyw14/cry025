import { defineStore } from 'pinia'
import { api } from '../services/api'
import type { Visit, Page } from '../types'

export const useVisitsStore = defineStore('visits', {
  state: () => ({ items: [] as Visit[], loading: false, query: '' }),
  actions: {
    async search(enterpriseID: string) {
      this.loading = true
      try {
        const { data } = await api.get<Page<Visit>>(`/enterprises/${enterpriseID}/visits`, { params: { q: this.query, page: 1, page_size: 50 } })
        this.items = data.items
      } finally { this.loading = false }
    },
    async create(enterpriseID: string, visit: Pick<Visit, 'title'|'body'|'type'|'visibility'|'priority'|'tags'>) {
      const { data } = await api.post(`/enterprises/${enterpriseID}/visits`, visit, { headers: { 'Idempotency-Key': crypto.randomUUID() } })
      this.items.unshift(data)
    }
  }
})

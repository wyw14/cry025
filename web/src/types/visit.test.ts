import { describe, expect, it } from 'vitest'
import type { Visit } from './index'

describe('idea visit contract', () => {
  it('keeps visibility explicit', () => {
    const visit: Visit = { id: '1', enterprise_id: 'w', title: 'Boss', body: '', type: 'mechanic', visibility: 'private', status: 'draft', priority: 5, tags: [], creator_id: 'u', updated_at: new Date(0).toISOString() }
    expect(visit.visibility).toBe('private')
  })
})

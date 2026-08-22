import { describe, expect, it } from 'vitest'
import type { BranchState } from '../types/workflow'

describe('workflow types', () => {
  it('keeps branch states explicit', () => {
    const state: BranchState = 'ready'
    expect(['draft', 'ready', 'active', 'closed']).toContain(state)
  })
})

import { describe, expect, it } from 'vitest'
import { countText } from './items'

describe('item counts', () => {
  it('shows a count only when there is one', () => {
    expect(countText({ count: 12 })).toBe('×12')
    expect(countText({ count: 0 })).toBe('×0')
    expect(countText({ count: null })).toBe('')
  })
})

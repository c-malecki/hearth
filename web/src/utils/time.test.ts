import { describe, expect, it } from 'vitest'
import { whenText } from './time'

describe('whenText', () => {
  const now = new Date('2026-12-09T15:00:00Z')
  it('says just now for the last few seconds', () => {
    expect(whenText('2026-12-09T14:59:30Z', now)).toBe('just now')
  })
  it('counts minutes within the hour', () => {
    expect(whenText('2026-12-09T14:50:00Z', now)).toBe('10 min ago')
  })
  it('falls back to a date for older events', () => {
    expect(whenText('2026-11-01T10:00:00Z', now)).toMatch(/Nov|11/)
  })
})

import { describe, expect, it } from 'vitest'
import { toContentSlug } from '../utils/content'

describe('public content presentation', () => {
  it('creates clean route slugs without encoding business rules', () => {
    expect(toContentSlug('Government and Public Services')).toBe('government-and-public-services')
    expect(toContentSlug('Data & Analytics')).toBe('data-and-analytics')
  })
})

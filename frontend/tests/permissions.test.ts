import { describe, expect, it } from 'vitest'
import { hasPermission } from '../utils/permissions'

describe('permission-aware presentation', () => {
  it('shows only permissions returned by the backend', () => {
    expect(hasPermission(['users.view'], 'users.view')).toBe(true)
    expect(hasPermission(['users.view'], 'users.update')).toBe(false)
    expect(hasPermission(undefined, 'users.view')).toBe(false)
  })
})

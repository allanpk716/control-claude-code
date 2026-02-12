/**
 * Vitest test setup file.
 * Configure test environment and global utilities here.
 */

import { vi } from 'vitest'

// Mock crypto.randomUUID for tests
vi.stubGlobal('crypto', {
  randomUUID: () => 'test-uuid-' + Math.random().toString(36).slice(2),
})

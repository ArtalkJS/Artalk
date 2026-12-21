import { describe, expect, it } from 'vitest'
import { pageScope, requestScope, userScope } from './scope'
import type { Config, Context, LocalUser } from '@/types'

function makeUser(overrides: Partial<LocalUser> = {}): LocalUser {
  return {
    name: 'Alice',
    email: 'alice@example.com',
    link: 'https://alice.example',
    token: 'token-1',
    is_admin: false,
    ...overrides,
  }
}

function makeConf(overrides: Partial<Config> = {}): Pick<Config, 'server' | 'site' | 'pageKey'> {
  return {
    server: 'https://example.com',
    site: 'Test',
    pageKey: '/post',
    ...overrides,
  }
}

describe('request scope helpers', () => {
  it('distinguishes server, site, and pageKey without delimiter collisions', () => {
    const base = pageScope(makeConf())
    expect(pageScope(makeConf({ server: 'https://other.example' }))).not.toBe(base)
    expect(pageScope(makeConf({ site: 'Other' }))).not.toBe(base)
    expect(pageScope(makeConf({ pageKey: '/other' }))).not.toBe(base)

    expect(pageScope(makeConf({ site: 'a', pageKey: 'b","c' }))).not.toBe(
      pageScope(makeConf({ site: 'a","b', pageKey: 'c' })),
    )
  })

  it('tracks token only when includeToken is true and ignores non-identity fields', () => {
    const alice = makeUser()
    expect(userScope(makeUser({ link: 'https://other.example' }))).toBe(userScope(alice))
    expect(userScope(makeUser({ token: 'token-2' }))).not.toBe(userScope(alice))
    expect(userScope(makeUser({ token: 'token-2' }), false)).toBe(userScope(alice, false))
    expect(userScope(makeUser({ name: 'Bob' }), false)).not.toBe(userScope(alice, false))
    expect(userScope(makeUser({ email: 'bob@example.com' }), false)).not.toBe(
      userScope(alice, false),
    )
  })

  it('combines page and user scopes without boundary collisions', () => {
    const makeCtx = (
      conf: Pick<Config, 'server' | 'site' | 'pageKey'>,
      user: LocalUser,
    ): Pick<Context, 'getConf' | 'getUser'> => ({
      getConf: () => conf as Config,
      getUser: () =>
        ({ getData: () => user }) as Context['getUser'] extends () => infer R ? R : never,
    })

    const first = requestScope(makeCtx(makeConf({ pageKey: '/a]:["b' }), makeUser({ name: 'c' })))
    const second = requestScope(makeCtx(makeConf({ pageKey: '/a' }), makeUser({ name: 'b]:["c' })))
    expect(first).not.toBe(second)
  })
})

import type { Config, Context, LocalUser } from '@/types'

export function pageScope(conf: Pick<Config, 'server' | 'site' | 'pageKey'>) {
  return JSON.stringify([conf.server, conf.site, conf.pageKey])
}

export function userScope(user: Pick<LocalUser, 'name' | 'email' | 'token'>, includeToken = true) {
  return JSON.stringify(
    includeToken ? [user.name, user.email, user.token] : [user.name, user.email],
  )
}

export function requestScope(ctx: Pick<Context, 'getConf' | 'getUser'>) {
  return `${pageScope(ctx.getConf())}:${userScope(ctx.getUser().getData())}`
}

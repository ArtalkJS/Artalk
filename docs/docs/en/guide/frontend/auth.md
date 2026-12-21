# Social Sign-In

By default, visitors can post comments by entering a nickname and email address with no email verification.

Enable Social Sign-In if you want visitors to sign in with an external account or verify their email address before commenting.

Artalk supports these sign-in methods:

| Method | Provider Docs | Method | Provider Docs | Method | Provider Docs |
| --- | --- | --- | --- | --- | --- |
| Google | [Docs](https://developers.google.com/identity/protocols/oauth2) | Microsoft | [Docs](https://docs.microsoft.com/en-us/azure/active-directory/develop/v2-oauth2-auth-code-flow) | Apple | [Docs](https://developer.apple.com/documentation/sign_in_with_apple/sign_in_with_apple_js/configuring_your_webpage_for_sign_in_with_apple) |
| Facebook | [Docs](https://developers.facebook.com/docs/facebook-login/) | Twitter | [Docs](https://developer.twitter.com/en/docs/basics/authentication/overview) | Discord | [Docs](https://discord.com/developers/docs/topics/oauth2) |
| Slack | [Docs](https://api.slack.com/authentication/oauth-v2) | GitHub | [Docs](https://developer.github.com/apps/building-oauth-apps/authorizing-oauth-apps/) | TikTok | [Docs](https://developers.tiktok.com/doc/login) |
| Steam | [Docs](https://partner.steamgames.com/doc/webapi_overview/auth) | WeChat | [Docs](https://developers.weixin.qq.com/doc/oplatform/Website_App/WeChat_Login/Wechat_Login.html) | LINE | [Docs](https://developers.line.biz/en/docs/line-login/integrate-line-login/) |
| GitLab | [Docs](https://docs.gitlab.com/ee/api/oauth2.html) | Mastodon | [Docs](https://docs.joinmastodon.org/api/authentication/) | Patreon | [Docs](https://docs.patreon.com/#oauth) |
| Email and Password | [Guide](#email-and-password) | | | | |
| Auth0 | [Guide](#auth0) | Okta | [Guide](#okta) | Gitea | [Guide](#self-hosted-gitea) |

To enable Social Sign-In, open Settings in the [Dashboard](./sidebar.md#settings), turn on Social Sign-In, and enter the provider credentials. You can also configure it in the [configuration file](../backend/config.md) or with [environment variables](../env.md#social-sign-in).

## Email and Password

![Email sign-in](/images/auth/email_login.png)

When email and password sign-in is enabled, the nickname and email fields at the top of the comment box are hidden. The Send button changes to a Sign in button. Click Sign in to open the sign-in dialog and comment with an email and password. Comments from signed-in users show an Email Verified badge.

<img src="/images/auth/email_verified.png" width="550" alt="Email Verified badge">

New users can register with an email address. Artalk sends a verification code that is valid for 10 minutes and rate-limited to one email per minute.

![Email registration](/images/auth/email_register.png)

You can customize the verification email subject and template in Settings under Social Sign-In, or in the configuration file with `auth.email.verify_subject` and `auth.email.verify_tpl`:

```yaml
auth:
  enabled: true
  email:
    enabled: true
    verify_subject: "Your Code - {{code}}"
    verify_tpl: default
```

Default template:

```html
Your verification code is {{code}}. Use this code to verify your email and sign in to Artalk. If you did not request this code, ignore this message.
```

![Skip verification](/images/auth/login_skip.png)

When email and password sign-in is enabled, users can still comment as guests if anonymous comments are allowed. The sign-in dialog shows a "Skip verification" link at the bottom that restores the nickname, email, and website fields. Change this behavior with the "Allow anonymous comments" option in Settings.

## Account Merge Tool

If Artalk finds unclaimed guest profiles with the same email after sign-in, the account merge tool opens. Regular users with email sign-in enabled can verify their email code to merge guest comments, notifications, and votes into their account. If the email belongs to an admin, only the signed-in admin can merge those guest profiles by entering their admin password (email sign-in is not required).

After merging, Artalk deletes the claimed guest profiles and updates their comments to the signed-in username. Accounts that already have a password, a linked social provider, or verified comments stay separate.

![Account merge tool](/images/auth/merge_accounts.png)

## Multiple Sign-In Methods

Artalk supports multiple sign-in providers at the same time so that users can pick any enabled method.

![Multiple sign-in methods](/images/auth/multi_login.png)

If only one social provider is enabled, such as GitHub, clicking Sign in opens that provider's authorization page directly.

![GitHub authorization popup](/images/auth/github_login.png)

To set up GitHub sign-in, follow [Creating an OAuth app](https://docs.github.com/en/developers/apps/building-oauth-apps/creating-an-oauth-app). Copy the Client ID and Client Secret into the GitHub section under Social Sign-In in Dashboard Settings.

## SSO Token Exchange

If your site runs inside an application that authenticates users through an external OIDC (OpenID Connect) identity provider such as Auth0, Keycloak, or Okta, Artalk can reuse that session. The host application exchanges the identity provider access token for an Artalk session token so that signed-in users can comment without a second sign-in prompt.

This feature is disabled by default. Enable it in the [configuration file](../backend/config.md) or with [environment variables](../env.md#social-sign-in) by setting your provider's OIDC issuer:

```yaml
auth:
  enabled: true
  sso:
    enabled: true
    issuer: "https://tenant.auth0.com" # For example, "tenant.auth0.com" or "https://tenant.auth0.com"
```

After enabling SSO, send the identity provider access token from your host application to the exchange endpoint:

```
POST /api/v2/sso/exchange
Content-Type: application/json

{ "token": "<external IdP access token>" }
```

Artalk calls the issuer's `/userinfo` endpoint and reads the `email` claim. Because the identity provider verifies the token on its own server, Artalk does not need signing keys. Artalk finds or creates a user only when `/userinfo` returns `email_verified: true`. The response matches other sign-in endpoints:

```json
{
  "token": "<Artalk session token>",
  "user": { "name": "...", "email": "...", "is_admin": false }
}
```

Write this payload to `localStorage["ArtalkUser"]` before calling `Artalk.init()`. The Artalk client treats the user as signed in with no sign-in dialog and no admin password prompt:

```js
const res = await fetch('https://comments.example.com/api/v2/sso/exchange', {
  method: 'POST',
  headers: { 'Content-Type': 'application/json' },
  body: JSON.stringify({ token: idpAccessToken }), // Access token from your identity provider
})
const { token, user } = await res.json()

// Store the Artalk session before mounting the client
localStorage.setItem('ArtalkUser', JSON.stringify({ ...user, token }))

Artalk.init({ el: '#Comments', server: 'https://comments.example.com', site: 'Blog' })
```

The endpoint returns `404` when SSO is disabled, `401` when the identity provider rejects the token or the email is unverified, and `400` when the token has no `email` claim. Artalk does not offer an option to bypass email verification.

::: tip

Token verification relies on the issuer's `/userinfo` endpoint rejecting invalid or revoked tokens, and users match by the `email` claim. Enable SSO only for an issuer that you trust. Because an unverified email can impersonate an existing user or admin, Artalk requires `email_verified: true`.

:::

## Auth0

In Auth0, create a Regular Web Application. Add `<Artalk public origin>/api/v2/auth/auth0/callback` to Allowed Callback URLs. Copy the Domain, Client ID, and Client Secret from the application settings.

```yaml
auth:
  enabled: true
  callback: 'https://comments.example.com/api/v2/auth/{provider}/callback'
  auth0:
    enabled: true
    client_id: 'YOUR_CLIENT_ID'
    client_secret: 'YOUR_CLIENT_SECRET'
    domain: 'YOUR_TENANT.auth0.com'
```

Replace `https://comments.example.com` with your public Artalk server URL. Set `domain` to the Auth0 hostname without `https://` or a path. Enable the sign-in methods that you need in the Auth0 application. Read [Auth0 application settings](https://auth0.com/docs/get-started/applications/application-settings).

## Okta

In Okta, create an OIDC Web Application with the Authorization Code grant. Assign the users or groups that can sign in. Set the sign-in redirect URI to `<Artalk public origin>/api/v2/auth/okta/callback`.

```yaml
auth:
  enabled: true
  callback: 'https://comments.example.com/api/v2/auth/{provider}/callback'
  okta:
    enabled: true
    client_id: 'YOUR_CLIENT_ID'
    client_secret: 'YOUR_CLIENT_SECRET'
    issuer: 'https://example.okta.com'
```

Replace `https://comments.example.com` with your public Artalk server URL.

The issuer identifies your authorization server. Use `https://example.okta.com` for the org server, or `https://example.okta.com/oauth2/default` for the default custom server. Other custom servers use `https://example.okta.com/oauth2/<server-id>`. Set an access policy for a custom server. Read [Okta authorization servers](https://developer.okta.com/docs/concepts/auth-servers/).

Use HTTPS. Do not include `/v1/authorize` in the issuer. `ATK_AUTH_OKTA_ISSUER` sets the same value.

Okta accounts stay separate from existing Artalk accounts, even when names and emails match. Changing the issuer creates separate accounts. Existing comments stay with their original accounts.

## Self-hosted Gitea

Set `auth.gitea.site_url` to your Gitea base URL, for example `https://git.example.com/gitea`. Leave it empty for `https://gitea.com`. You can use HTTP, HTTPS, ports, and paths such as `/gitea`.

`ATK_AUTH_GITEA_SITE_URL` sets the same value. In Gitea, set the sign-in redirect URI to `<Artalk public origin>/api/v2/auth/gitea/callback`.

Existing `gitea.com` accounts stay unchanged. Each custom server URL has separate accounts, even when names and emails match. If you switch to a different server or path, Artalk uses a separate account. Existing comments stay with the original account.

## Plugin Development

Social Sign-In runs as an independent Solid.js plugin in [@ArtalkJS/Artalk/ui/plugin-auth](https://github.com/ArtalkJS/Artalk/tree/master/ui/plugin-auth).

When you enable Social Sign-In in the Dashboard, the Artalk client loads the plugin automatically.

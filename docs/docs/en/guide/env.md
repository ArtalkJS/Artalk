# Environment Variables

Artalk supports configuration through environment variables. This simplifies containerized deployments such as Docker.

Environment variable names start with `ATK_` in uppercase. Each name maps to a key in the [configuration file](./backend/config.md).

Environment variables override the configuration file. Run this command to make sure that your configuration is active:

```bash
artalk config
```

To deploy Artalk with Docker Compose, add environment variables in `compose.yml`. For example:

```yaml
version: '3.8'
services:
  artalk:
    container_name: artalk
    image: artalk/artalk-go
    restart: unless-stopped
    ports:
      - 8080:23366
    volumes:
      - ./data:/data
    environment:
      - TZ=America/New_York
      - ATK_TIMEZONE=America/New_York
      - ATK_LOCALE=en
      - ATK_SITE_DEFAULT=Artalk's Blog
      - ATK_SITE_URL=https://example.com
      - ATK_TRUSTED_DOMAINS=https://dev.example.com https://localhost:8080
      - ATK_ADMIN_USERS_0_NAME=admin
      - ATK_ADMIN_USERS_0_EMAIL=admin@example.org
      - ATK_ADMIN_USERS_0_PASSWORD=(bcrypt)$2y$10$ti4vZYIrxVN8rLcYXVgXCO.GJND0dyI49r7IoF3xqIx8bBRmIBZRm
      - ATK_ADMIN_USERS_0_BADGE_NAME=Admin
      - ATK_ADMIN_USERS_0_BADGE_COLOR=#0083FF
```

`TZ` sets the container or host process time zone. `ATK_TIMEZONE` sets the Artalk application time zone. The two values can differ. Artalk reads the application time zone only during process startup. After you change `ATK_TIMEZONE`, restart the Artalk process or container.

If a variable is an array, set its values with a space-separated string or numeric indices. For example:

```
ATK_TRUSTED_DOMAINS="https://a.com https://b.com"
ATK_TRUSTED_DOMAINS_0="https://a.com"
```

<style>
.env-table table {
  table-layout: fixed;
  word-break: break-word;
  
  th:first-of-type, td:first-of-type {
    width: 30%;
  }
  th:nth-of-type(2), td:nth-of-type(2) {
    width: 20%;
  }
  th:nth-of-type(3), td:nth-of-type(3) {
    width: 20%;
  }
  th:nth-of-type(4), td:nth-of-type(4) {
    width: 30%;
  }
}
</style>

<div class="env-table">
<!-- env-variables -->

## General

| Env | Default | Desc | Path |
| --- | --- | --- | --- |
| **ATK_APP_KEY** | `""` | App key (used to sign JWT tokens) | app_key (App key) |
| **ATK_DEBUG** | `false` | Debug mode | debug (Debug mode) |
| **ATK_HOST** | `"0.0.0.0"` | Listen host | host (Listen host) |
| **ATK_LOCALE** | `"en"` | Language (Unicode BCP 47) (options: `["en", "zh-CN", "zh-TW", "ja", "fr", "ko", "ru", "tr", "pt-PT", "ar"]`) | locale (Language) |
| **ATK_LOGIN_TIMEOUT** | `259200` | Sign-in timeout (in seconds) | login_timeout (Sign-in timeout) |
| **ATK_PAGE_TITLE_AUTO_FETCH** | `false` | Auto-fetch page titles (disabled by default for security; manual fetching stays available) | page_title_auto_fetch (Auto-fetch page titles) |
| **ATK_PORT** | `23366` | Listen port | port (Listen port) |
| **ATK_SITE_DEFAULT** | `"Default Site"` | Default site name (created on first startup) | site_default (Default site name) |
| **ATK_SITE_URL** | `""` | Default site URL | site_url (Default site URL) |
| **ATK_TIMEZONE** | `"Asia/Shanghai"` | Time zone (IANA Time Zone Database) | timezone (Time zone) |
| **ATK_TRUSTED_DOMAINS** | `[]` | Trusted domains | trusted_domains (Trusted domains) |


## Push Notifications

| Env | Default | Desc | Path |
| --- | --- | --- | --- |
| **ATK_ADMIN_NOTIFY_BARK_ENABLED** | `false` | Enabled | admin_notify.bark.enabled (Push Notifications > Bark > Enabled) |
| **ATK_ADMIN_NOTIFY_BARK_SERVER** | `"http://day.app/xxxxxxx/"` | Server | admin_notify.bark.server (Push Notifications > Bark > Server) |
| **ATK_ADMIN_NOTIFY_DING_TALK_ENABLED** | `false` | Enabled | admin_notify.ding_talk.enabled (Push Notifications > DingTalk > Enabled) |
| **ATK_ADMIN_NOTIFY_DING_TALK_SECRET** | `""` | Secret | admin_notify.ding_talk.secret (Push Notifications > DingTalk > Secret) |
| **ATK_ADMIN_NOTIFY_DING_TALK_TOKEN** | `""` | Token | admin_notify.ding_talk.token (Push Notifications > DingTalk > Token) |
| **ATK_ADMIN_NOTIFY_EMAIL_ENABLED** | `true` | Enable (disable when using other push channels for admins) | admin_notify.email.enabled (Push Notifications > Admin email notifications > Enable) |
| **ATK_ADMIN_NOTIFY_EMAIL_MAIL_SUBJECT** | `"[{{site_name}}] New comment on \"{{page_title}}\""` | Email subject (subject line for admin emails) | admin_notify.email.mail_subject (Push Notifications > Admin email notifications > Email subject) |
| **ATK_ADMIN_NOTIFY_EMAIL_MAIL_TPL** | `""` | Admin email template file (set to a file path to use a custom template) | admin_notify.email.mail_tpl (Push Notifications > Admin email notifications > Admin email template file) |
| **ATK_ADMIN_NOTIFY_LARK_ENABLED** | `false` | Enabled | admin_notify.lark.enabled (Push Notifications > Lark > Enabled) |
| **ATK_ADMIN_NOTIFY_LARK_MSG_TYPE** | `"text"` | Message type (options: `["text", "card"]`) | admin_notify.lark.msg_type (Push Notifications > Lark > Message type) |
| **ATK_ADMIN_NOTIFY_LARK_WEBHOOK_URL** | `""` | WebhookUrl | admin_notify.lark.webhook_url (Push Notifications > Lark > WebhookUrl) |
| **ATK_ADMIN_NOTIFY_LINE_CHANNEL_ACCESS_TOKEN** | `""` | ChannelAccessToken | admin_notify.line.channel_access_token (Push Notifications > LINE > ChannelAccessToken) |
| **ATK_ADMIN_NOTIFY_LINE_CHANNEL_SECRET** | `""` | ChannelSecret | admin_notify.line.channel_secret (Push Notifications > LINE > ChannelSecret) |
| **ATK_ADMIN_NOTIFY_LINE_ENABLED** | `false` | Enabled | admin_notify.line.enabled (Push Notifications > LINE > Enabled) |
| **ATK_ADMIN_NOTIFY_LINE_RECEIVERS** | `[USER_ID_1 GROUP_ID_1]` | Receivers | admin_notify.line.receivers (Push Notifications > LINE > Receivers) |
| **ATK_ADMIN_NOTIFY_NOISE_MODE** | `false` | Noise mode | admin_notify.noise_mode (Push Notifications > Noise mode) |
| **ATK_ADMIN_NOTIFY_NOTIFY_PENDING** | `false` | Notify on pending comments (send notifications even when comments are held for review) | admin_notify.notify_pending (Push Notifications > Notify on pending comments) |
| **ATK_ADMIN_NOTIFY_NOTIFY_TPL** | `"default"` | Notification template (set to a file path to use a custom template) | admin_notify.notify_tpl (Push Notifications > Notification template) |
| **ATK_ADMIN_NOTIFY_SLACK_ENABLED** | `false` | Enabled | admin_notify.slack.enabled (Push Notifications > Slack > Enabled) |
| **ATK_ADMIN_NOTIFY_SLACK_OAUTH_TOKEN** | `""` | OauthToken | admin_notify.slack.oauth_token (Push Notifications > Slack > OauthToken) |
| **ATK_ADMIN_NOTIFY_SLACK_RECEIVERS** | `[CHANNEL_ID]` | Receivers | admin_notify.slack.receivers (Push Notifications > Slack > Receivers) |
| **ATK_ADMIN_NOTIFY_TELEGRAM_API_TOKEN** | `""` | ApiToken | admin_notify.telegram.api_token (Push Notifications > Telegram > ApiToken) |
| **ATK_ADMIN_NOTIFY_TELEGRAM_ENABLED** | `false` | Enabled | admin_notify.telegram.enabled (Push Notifications > Telegram > Enabled) |
| **ATK_ADMIN_NOTIFY_TELEGRAM_RECEIVERS** | `[7777777]` | Receivers | admin_notify.telegram.receivers (Push Notifications > Telegram > Receivers) |
| **ATK_ADMIN_NOTIFY_WEBHOOK_ENABLED** | `false` | Enabled | admin_notify.webhook.enabled (Push Notifications > WebHook > Enabled) |
| **ATK_ADMIN_NOTIFY_WEBHOOK_URL** | `""` | Url | admin_notify.webhook.url (Push Notifications > WebHook > Url) |
| **ATK_ADMIN_NOTIFY_WXPUSHER_ENABLED** | `false` | Enabled | admin_notify.wxpusher.enabled (Push Notifications > WxPusher > Enabled) |
| **ATK_ADMIN_NOTIFY_WXPUSHER_SPT** | `""` | SPT (Simple Push Token) | admin_notify.wxpusher.spt (Push Notifications > WxPusher > SPT) |


## Social Sign-In

| Env | Default | Desc | Path |
| --- | --- | --- | --- |
| **ATK_AUTH_ANONYMOUS** | `false` | Allow anonymous comments (let visitors skip verification and enter a nickname and email) | auth.anonymous (Social Sign-In > Allow anonymous comments) |
| **ATK_AUTH_APPLE_CLIENT_ID** | `""` | ClientId | auth.apple.client_id (Social Sign-In > Apple > ClientId) |
| **ATK_AUTH_APPLE_CLIENT_SECRET** | `""` | ClientSecret | auth.apple.client_secret (Social Sign-In > Apple > ClientSecret) |
| **ATK_AUTH_APPLE_ENABLED** | `false` | Enabled | auth.apple.enabled (Social Sign-In > Apple > Enabled) |
| **ATK_AUTH_AUTH0_CLIENT_ID** | `""` | ClientId | auth.auth0.client_id (Social Sign-In > Auth0 > ClientId) |
| **ATK_AUTH_AUTH0_CLIENT_SECRET** | `""` | ClientSecret | auth.auth0.client_secret (Social Sign-In > Auth0 > ClientSecret) |
| **ATK_AUTH_AUTH0_DOMAIN** | `""` | Domain | auth.auth0.domain (Social Sign-In > Auth0 > Domain) |
| **ATK_AUTH_AUTH0_ENABLED** | `false` | Enabled | auth.auth0.enabled (Social Sign-In > Auth0 > Enabled) |
| **ATK_AUTH_CALLBACK** | `"http://localhost:23366/api/v2/auth/{provider}/callback"` | Callback URL (https://example.com/api/v2/auth/{provider}/callback) | auth.callback (Social Sign-In > Callback URL) |
| **ATK_AUTH_DISCORD_CLIENT_ID** | `""` | ClientId | auth.discord.client_id (Social Sign-In > Discord > ClientId) |
| **ATK_AUTH_DISCORD_CLIENT_SECRET** | `""` | ClientSecret | auth.discord.client_secret (Social Sign-In > Discord > ClientSecret) |
| **ATK_AUTH_DISCORD_ENABLED** | `false` | Enabled | auth.discord.enabled (Social Sign-In > Discord > Enabled) |
| **ATK_AUTH_EMAIL_ENABLED** | `true` | Enable email and password sign-in | auth.email.enabled (Social Sign-In > Email > Enable email and password sign-in) |
| **ATK_AUTH_EMAIL_VERIFY_SUBJECT** | `"Your Code - {{code}}"` | Verification email subject | auth.email.verify_subject (Social Sign-In > Email > Verification email subject) |
| **ATK_AUTH_EMAIL_VERIFY_TPL** | `"default"` | Verification email template (set to a file path to use a custom template) | auth.email.verify_tpl (Social Sign-In > Email > Verification email template) |
| **ATK_AUTH_ENABLED** | `false` | Enable Social Sign-In | auth.enabled (Social Sign-In > Enable Social Sign-In) |
| **ATK_AUTH_FACEBOOK_CLIENT_ID** | `""` | ClientId | auth.facebook.client_id (Social Sign-In > Facebook > ClientId) |
| **ATK_AUTH_FACEBOOK_CLIENT_SECRET** | `""` | ClientSecret | auth.facebook.client_secret (Social Sign-In > Facebook > ClientSecret) |
| **ATK_AUTH_FACEBOOK_ENABLED** | `false` | Enabled | auth.facebook.enabled (Social Sign-In > Facebook > Enabled) |
| **ATK_AUTH_GITEA_CLIENT_ID** | `""` | ClientId | auth.gitea.client_id (Social Sign-In > Gitea > ClientId) |
| **ATK_AUTH_GITEA_CLIENT_SECRET** | `""` | ClientSecret | auth.gitea.client_secret (Social Sign-In > Gitea > ClientSecret) |
| **ATK_AUTH_GITEA_ENABLED** | `false` | Enabled | auth.gitea.enabled (Social Sign-In > Gitea > Enabled) |
| **ATK_AUTH_GITEA_SITE_URL** | `""` | Server URL (leave empty for https://gitea.com, supports ports and subpaths) | auth.gitea.site_url (Social Sign-In > Gitea > Server URL) |
| **ATK_AUTH_GITHUB_CLIENT_ID** | `""` | ClientId | auth.github.client_id (Social Sign-In > GitHub > ClientId) |
| **ATK_AUTH_GITHUB_CLIENT_SECRET** | `""` | ClientSecret | auth.github.client_secret (Social Sign-In > GitHub > ClientSecret) |
| **ATK_AUTH_GITHUB_ENABLED** | `false` | Enabled | auth.github.enabled (Social Sign-In > GitHub > Enabled) |
| **ATK_AUTH_GITLAB_CLIENT_ID** | `""` | ClientId | auth.gitlab.client_id (Social Sign-In > GitLab > ClientId) |
| **ATK_AUTH_GITLAB_CLIENT_SECRET** | `""` | ClientSecret | auth.gitlab.client_secret (Social Sign-In > GitLab > ClientSecret) |
| **ATK_AUTH_GITLAB_ENABLED** | `false` | Enabled | auth.gitlab.enabled (Social Sign-In > GitLab > Enabled) |
| **ATK_AUTH_GOOGLE_CLIENT_ID** | `""` | ClientId | auth.google.client_id (Social Sign-In > Google > ClientId) |
| **ATK_AUTH_GOOGLE_CLIENT_SECRET** | `""` | ClientSecret | auth.google.client_secret (Social Sign-In > Google > ClientSecret) |
| **ATK_AUTH_GOOGLE_ENABLED** | `false` | Enabled | auth.google.enabled (Social Sign-In > Google > Enabled) |
| **ATK_AUTH_LINE_CLIENT_ID** | `""` | ClientId | auth.line.client_id (Social Sign-In > LINE > ClientId) |
| **ATK_AUTH_LINE_CLIENT_SECRET** | `""` | ClientSecret | auth.line.client_secret (Social Sign-In > LINE > ClientSecret) |
| **ATK_AUTH_LINE_ENABLED** | `false` | Enabled | auth.line.enabled (Social Sign-In > LINE > Enabled) |
| **ATK_AUTH_MASTODON_CLIENT_ID** | `""` | ClientId | auth.mastodon.client_id (Social Sign-In > Mastodon > ClientId) |
| **ATK_AUTH_MASTODON_CLIENT_SECRET** | `""` | ClientSecret | auth.mastodon.client_secret (Social Sign-In > Mastodon > ClientSecret) |
| **ATK_AUTH_MASTODON_ENABLED** | `false` | Enabled | auth.mastodon.enabled (Social Sign-In > Mastodon > Enabled) |
| **ATK_AUTH_MICROSOFT_CLIENT_ID** | `""` | ClientId | auth.microsoft.client_id (Social Sign-In > Microsoft > ClientId) |
| **ATK_AUTH_MICROSOFT_CLIENT_SECRET** | `""` | ClientSecret | auth.microsoft.client_secret (Social Sign-In > Microsoft > ClientSecret) |
| **ATK_AUTH_MICROSOFT_ENABLED** | `false` | Enabled | auth.microsoft.enabled (Social Sign-In > Microsoft > Enabled) |
| **ATK_AUTH_OKTA_CLIENT_ID** | `""` | ClientId | auth.okta.client_id (Social Sign-In > Okta > ClientId) |
| **ATK_AUTH_OKTA_CLIENT_SECRET** | `""` | ClientSecret | auth.okta.client_secret (Social Sign-In > Okta > ClientSecret) |
| **ATK_AUTH_OKTA_ENABLED** | `false` | Enabled | auth.okta.enabled (Social Sign-In > Okta > Enabled) |
| **ATK_AUTH_OKTA_ISSUER** | `""` | Issuer URL (HTTPS, for example https://example.okta.com/oauth2/default) | auth.okta.issuer (Social Sign-In > Okta > Issuer URL) |
| **ATK_AUTH_PATREON_CLIENT_ID** | `""` | ClientId | auth.patreon.client_id (Social Sign-In > Patreon > ClientId) |
| **ATK_AUTH_PATREON_CLIENT_SECRET** | `""` | ClientSecret | auth.patreon.client_secret (Social Sign-In > Patreon > ClientSecret) |
| **ATK_AUTH_PATREON_ENABLED** | `false` | Enabled | auth.patreon.enabled (Social Sign-In > Patreon > Enabled) |
| **ATK_AUTH_SLACK_CLIENT_ID** | `""` | ClientId | auth.slack.client_id (Social Sign-In > Slack > ClientId) |
| **ATK_AUTH_SLACK_CLIENT_SECRET** | `""` | ClientSecret | auth.slack.client_secret (Social Sign-In > Slack > ClientSecret) |
| **ATK_AUTH_SLACK_ENABLED** | `false` | Enabled | auth.slack.enabled (Social Sign-In > Slack > Enabled) |
| **ATK_AUTH_SSO_ENABLED** | `false` | Enable SSO token exchange | auth.sso.enabled (Social Sign-In > SSO > Enable SSO token exchange) |
| **ATK_AUTH_SSO_ISSUER** | `""` | OIDC issuer URL (for example "tenant.auth0.com" or "https://tenant.auth0.com") | auth.sso.issuer (Social Sign-In > SSO > OIDC issuer URL) |
| **ATK_AUTH_STEAM_API_KEY** | `""` | ApiKey | auth.steam.api_key (Social Sign-In > Steam > ApiKey) |
| **ATK_AUTH_STEAM_ENABLED** | `false` | Enabled | auth.steam.enabled (Social Sign-In > Steam > Enabled) |
| **ATK_AUTH_TIKTOK_CLIENT_ID** | `""` | ClientId | auth.tiktok.client_id (Social Sign-In > TikTok > ClientId) |
| **ATK_AUTH_TIKTOK_CLIENT_SECRET** | `""` | ClientSecret | auth.tiktok.client_secret (Social Sign-In > TikTok > ClientSecret) |
| **ATK_AUTH_TIKTOK_ENABLED** | `false` | Enabled | auth.tiktok.enabled (Social Sign-In > TikTok > Enabled) |
| **ATK_AUTH_TWITTER_CLIENT_ID** | `""` | ClientId | auth.twitter.client_id (Social Sign-In > Twitter > ClientId) |
| **ATK_AUTH_TWITTER_CLIENT_SECRET** | `""` | ClientSecret | auth.twitter.client_secret (Social Sign-In > Twitter > ClientSecret) |
| **ATK_AUTH_TWITTER_ENABLED** | `false` | Enabled | auth.twitter.enabled (Social Sign-In > Twitter > Enabled) |
| **ATK_AUTH_WECHAT_CLIENT_ID** | `""` | ClientId | auth.wechat.client_id (Social Sign-In > WeChat > ClientId) |
| **ATK_AUTH_WECHAT_CLIENT_SECRET** | `""` | ClientSecret | auth.wechat.client_secret (Social Sign-In > WeChat > ClientSecret) |
| **ATK_AUTH_WECHAT_ENABLED** | `false` | Enabled | auth.wechat.enabled (Social Sign-In > WeChat > Enabled) |


## Cache

| Env | Default | Desc | Path |
| --- | --- | --- | --- |
| **ATK_CACHE_ENABLED** | `false` | Enable cache | cache.enabled (Cache > Enable cache) |
| **ATK_CACHE_EXPIRES** | `30` | Cache expiration time (in minutes) | cache.expires (Cache > Cache expiration time) |
| **ATK_CACHE_REDIS_DB** | `0` | Redis database index (for example 0) | cache.redis.db (Cache > Redis configuration > Redis database index) |
| **ATK_CACHE_REDIS_NETWORK** | `"tcp"` | Connection type (options: `["tcp", "unix"]`) | cache.redis.network (Cache > Redis configuration > Connection type) |
| **ATK_CACHE_REDIS_PASSWORD** | `""` | Redis password | cache.redis.password (Cache > Redis configuration > Redis password) |
| **ATK_CACHE_REDIS_USERNAME** | `""` | Redis username | cache.redis.username (Cache > Redis configuration > Redis username) |
| **ATK_CACHE_SERVER** | `""` | Cache server address (for example "localhost:6379") | cache.server (Cache > Cache server address) |
| **ATK_CACHE_TYPE** | `"builtin"` | Cache type (options: `["redis", "memcache", "builtin"]`) | cache.type (Cache > Cache type) |
| **ATK_CACHE_WARM_UP** | `false` | Cache warm-up (warm up the cache when the server starts) | cache.warm_up (Cache > Cache warm-up) |


## CAPTCHA

| Env | Default | Desc | Path |
| --- | --- | --- | --- |
| **ATK_CAPTCHA_ACTION_LIMIT** | `3` | Action limit (number of actions allowed before requiring CAPTCHA) | captcha.action_limit (CAPTCHA > Action limit) |
| **ATK_CAPTCHA_ACTION_RESET** | `60` | Reset timeout (seconds before resetting the action counter, or -1 to never reset) | captcha.action_reset (CAPTCHA > Reset timeout) |
| **ATK_CAPTCHA_ALWAYS** | `false` | Always require CAPTCHA | captcha.always (CAPTCHA > Always require CAPTCHA) |
| **ATK_CAPTCHA_CAPJS_API_ENDPOINT** | `""` | ApiEndpoint | captcha.capjs.api_endpoint (CAPTCHA > Cap > ApiEndpoint) |
| **ATK_CAPTCHA_CAPJS_KEY_ID** | `""` | KeyId | captcha.capjs.key_id (CAPTCHA > Cap > KeyId) |
| **ATK_CAPTCHA_CAPJS_SECRET_KEY** | `""` | SecretKey | captcha.capjs.secret_key (CAPTCHA > Cap > SecretKey) |
| **ATK_CAPTCHA_CAPTCHA_TYPE** | `"image"` | CAPTCHA provider (options: `["image", "turnstile", "recaptcha", "hcaptcha", "geetest", "capjs"]`) | captcha.captcha_type (CAPTCHA > CAPTCHA provider) |
| **ATK_CAPTCHA_ENABLED** | `true` | Enable CAPTCHA | captcha.enabled (CAPTCHA > Enable CAPTCHA) |
| **ATK_CAPTCHA_GEETEST_CAPTCHA_ID** | `""` | CaptchaId | captcha.geetest.captcha_id (CAPTCHA > GeeTest > CaptchaId) |
| **ATK_CAPTCHA_GEETEST_CAPTCHA_KEY** | `""` | CaptchaKey | captcha.geetest.captcha_key (CAPTCHA > GeeTest > CaptchaKey) |
| **ATK_CAPTCHA_HCAPTCHA_SECRET_KEY** | `""` | SecretKey | captcha.hcaptcha.secret_key (CAPTCHA > hCaptcha > SecretKey) |
| **ATK_CAPTCHA_HCAPTCHA_SITE_KEY** | `""` | SiteKey | captcha.hcaptcha.site_key (CAPTCHA > hCaptcha > SiteKey) |
| **ATK_CAPTCHA_RECAPTCHA_SECRET_KEY** | `""` | SecretKey | captcha.recaptcha.secret_key (CAPTCHA > reCAPTCHA > SecretKey) |
| **ATK_CAPTCHA_RECAPTCHA_SITE_KEY** | `""` | SiteKey | captcha.recaptcha.site_key (CAPTCHA > reCAPTCHA > SiteKey) |
| **ATK_CAPTCHA_TURNSTILE_SECRET_KEY** | `""` | SecretKey | captcha.turnstile.secret_key (CAPTCHA > Turnstile > SecretKey) |
| **ATK_CAPTCHA_TURNSTILE_SITE_KEY** | `""` | SiteKey | captcha.turnstile.site_key (CAPTCHA > Turnstile > SiteKey) |


## Database

| Env | Default | Desc | Path |
| --- | --- | --- | --- |
| **ATK_DB_CHARSET** | `"utf8mb4"` | Database charset | db.charset (Database > Database charset) |
| **ATK_DB_FILE** | `"./data/artalk.db"` | Database file (only for SQLite) | db.file (Database > Database file) |
| **ATK_DB_HOST** | `"localhost"` | Host address | db.host (Database > Host address) |
| **ATK_DB_NAME** | `"artalk"` | Database name | db.name (Database > Database name) |
| **ATK_DB_PASSWORD** | `""` | Database password | db.password (Database > Database password) |
| **ATK_DB_PORT** | `3306` | Host port | db.port (Database > Host port) |
| **ATK_DB_PREPARE_STMT** | `true` | Prepared statements | db.prepare_stmt (Database > Prepared statements) |
| **ATK_DB_SSL** | `false` | Enable SSL mode | db.ssl (Database > Enable SSL mode) |
| **ATK_DB_TABLE_PREFIX** | `""` | Table prefix (for example "atk_") | db.table_prefix (Database > Table prefix) |
| **ATK_DB_TYPE** | `"sqlite"` | Database type (options: `["sqlite", "mysql", "pgsql"]`) | db.type (Database > Database type) |
| **ATK_DB_USER** | `"root"` | Database user | db.user (Database > Database user) |


## Email Notifications

| Env | Default | Desc | Path |
| --- | --- | --- | --- |
| **ATK_EMAIL_ALI_DM_ACCESS_KEY_ID** | `""` | AccessKeyId | email.ali_dm.access_key_id (Email Notifications > Alibaba Cloud DirectMail > AccessKeyId) |
| **ATK_EMAIL_ALI_DM_ACCESS_KEY_SECRET** | `""` | AccessKeySecret | email.ali_dm.access_key_secret (Email Notifications > Alibaba Cloud DirectMail > AccessKeySecret) |
| **ATK_EMAIL_ALI_DM_ACCOUNT_NAME** | `"noreply@example.com"` | AccountName | email.ali_dm.account_name (Email Notifications > Alibaba Cloud DirectMail > AccountName) |
| **ATK_EMAIL_ENABLED** | `false` | Enable email notifications | email.enabled (Email Notifications > Enable email notifications) |
| **ATK_EMAIL_MAIL_SUBJECT** | `"[{{site_name}}] You received a reply from @{{reply_nick}}"` | Email subject | email.mail_subject (Email Notifications > Email subject) |
| **ATK_EMAIL_MAIL_TPL** | `"default"` | Email template file (set to a file path to use a custom template) | email.mail_tpl (Email Notifications > Email template file) |
| **ATK_EMAIL_SEND_ADDR** | `"noreply@example.com"` | Sender email address | email.send_addr (Email Notifications > Sender email address) |
| **ATK_EMAIL_SEND_NAME** | `"{{reply_nick}}"` | Sender nickname | email.send_name (Email Notifications > Sender nickname) |
| **ATK_EMAIL_SEND_TYPE** | `"smtp"` | Delivery method (options: `["smtp", "ali_dm", "sendmail"]`) | email.send_type (Email Notifications > Delivery method) |
| **ATK_EMAIL_SMTP_HOST** | `"smtp.qq.com"` | SMTP host | email.smtp.host (Email Notifications > SMTP > SMTP host) |
| **ATK_EMAIL_SMTP_PASSWORD** | `""` | SMTP password | email.smtp.password (Email Notifications > SMTP > SMTP password) |
| **ATK_EMAIL_SMTP_PORT** | `587` | SMTP port | email.smtp.port (Email Notifications > SMTP > SMTP port) |
| **ATK_EMAIL_SMTP_USERNAME** | `"example@qq.com"` | SMTP username | email.smtp.username (Email Notifications > SMTP > SMTP username) |


## Client Configuration

| Env | Default | Desc | Path |
| --- | --- | --- | --- |
| **ATK_FRONTEND_DARKMODE** | `"inherit"` | Dark mode (options: `["inherit", "auto"]`) | frontend.darkMode (Client Configuration > Dark mode) |
| **ATK_FRONTEND_EDITORTRAVEL** | `true` | Movable comment box | frontend.editorTravel (Client Configuration > Movable comment box) |
| **ATK_FRONTEND_EMOTICONS** | `"https://cdn.jsdelivr.net/gh/ArtalkJS/Emoticons/grps/default.json"` | Emoticons | frontend.emoticons (Client Configuration > Emoticons) |
| **ATK_FRONTEND_FLATMODE** | `"auto"` | Flat mode (options: `["auto", "true", "false"]`) | frontend.flatMode (Client Configuration > Flat mode) |
| **ATK_FRONTEND_GRAVATAR_MIRROR** | `"https://www.gravatar.com/avatar/"` | API URL | frontend.gravatar.mirror (Client Configuration > Gravatar > API URL) |
| **ATK_FRONTEND_GRAVATAR_PARAMS** | `"sha256=1&d=mp&s=240"` | API parameters | frontend.gravatar.params (Client Configuration > Gravatar > API parameters) |
| **ATK_FRONTEND_HEIGHTLIMIT_CHILDREN** | `400` | Nested replies height limit (in px) | frontend.heightLimit.children (Client Configuration > Content height limit > Nested replies height limit) |
| **ATK_FRONTEND_HEIGHTLIMIT_CONTENT** | `300` | Comment height limit (in px) | frontend.heightLimit.content (Client Configuration > Content height limit > Comment height limit) |
| **ATK_FRONTEND_HEIGHTLIMIT_SCROLLABLE** | `false` | Scrollable container (allow scrolling inside the height limit) | frontend.heightLimit.scrollable (Client Configuration > Content height limit > Scrollable container) |
| **ATK_FRONTEND_IMGLAZYLOAD** | `false` | Image lazy loading (options: `["false", "native", "data-src"]`) | frontend.imgLazyLoad (Client Configuration > Image lazy loading) |
| **ATK_FRONTEND_LISTSORT** | `true` | Comment sorting | frontend.listSort (Client Configuration > Comment sorting) |
| **ATK_FRONTEND_NESTMAX** | `2` | Maximum nesting depth | frontend.nestMax (Client Configuration > Maximum nesting depth) |
| **ATK_FRONTEND_NESTSORT** | `"DATE_ASC"` | Nested comment sorting (options: `["DATE_ASC", "DATE_DESC", "VOTE_UP_DESC"]`) | frontend.nestSort (Client Configuration > Nested comment sorting) |
| **ATK_FRONTEND_NOCOMMENT** | `""` | Empty-state text (shown when there are no comments) | frontend.noComment (Client Configuration > Empty-state text) |
| **ATK_FRONTEND_PAGINATION_AUTOLOAD** | `true` | Infinite scroll | frontend.pagination.autoLoad (Client Configuration > Comment pagination > Infinite scroll) |
| **ATK_FRONTEND_PAGINATION_PAGESIZE** | `20` | Comments per page | frontend.pagination.pageSize (Client Configuration > Comment pagination > Comments per page) |
| **ATK_FRONTEND_PAGINATION_READMORE** | `true` | Load-more button (disable to show page numbers) | frontend.pagination.readMore (Client Configuration > Comment pagination > Load-more button) |
| **ATK_FRONTEND_PLACEHOLDER** | `""` | Comment box placeholder | frontend.placeholder (Client Configuration > Comment box placeholder) |
| **ATK_FRONTEND_PLUGINURLS** | `[]` | Plugins | frontend.pluginURLs (Client Configuration > Plugins) |
| **ATK_FRONTEND_PREVIEW** | `true` | Live preview | frontend.preview (Client Configuration > Live preview) |
| **ATK_FRONTEND_REQTIMEOUT** | `15000` | Request timeout (in ms) | frontend.reqTimeout (Client Configuration > Request timeout) |
| **ATK_FRONTEND_SENDBTN** | `""` | Send button text | frontend.sendBtn (Client Configuration > Send button text) |
| **ATK_FRONTEND_UABADGE** | `false` | User-Agent badge | frontend.uaBadge (Client Configuration > User-Agent badge) |
| **ATK_FRONTEND_VERSIONCHECK** | `true` | Version check | frontend.versionCheck (Client Configuration > Version check) |
| **ATK_FRONTEND_VOTE** | `true` | Vote button | frontend.vote (Client Configuration > Vote button) |
| **ATK_FRONTEND_VOTEDOWN** | `false` | Downvote button | frontend.voteDown (Client Configuration > Downvote button) |


## Web Server

| Env | Default | Desc | Path |
| --- | --- | --- | --- |
| **ATK_HTTP_BODY_LIMIT** | `100` | Request body size limit (in MB) | http.body_limit (Web Server > Request body size limit) |
| **ATK_HTTP_PROXY_HEADER** | `""` | Proxy header (set to `X-Forwarded-For` behind a trusted reverse proxy or CDN to get the visitor IP) | http.proxy_header (Web Server > Proxy header) |


## Image Upload

| Env | Default | Desc | Path |
| --- | --- | --- | --- |
| **ATK_IMG_UPLOAD_ENABLED** | `true` | Enable image upload | img_upload.enabled (Image Upload > Enable image upload) |
| **ATK_IMG_UPLOAD_MAX_SIZE** | `5` | Maximum file size (in MB) | img_upload.max_size (Image Upload > Maximum file size) |
| **ATK_IMG_UPLOAD_PATH** | `"./data/artalk-img/"` | Image storage directory | img_upload.path (Image Upload > Image storage directory) |
| **ATK_IMG_UPLOAD_PUBLIC_PATH** | `<nil>` | Base URL for image links (defaults to "/static/images/") | img_upload.public_path (Image Upload > Base URL for image links) |
| **ATK_IMG_UPLOAD_UPGIT_DEL_LOCAL** | `true` | Delete local image after upload | img_upload.upgit.del_local (Image Upload > UpGit configuration > Delete local image after upload) |
| **ATK_IMG_UPLOAD_UPGIT_ENABLED** | `false` | Enable UpGit | img_upload.upgit.enabled (Image Upload > UpGit configuration > Enable UpGit) |
| **ATK_IMG_UPLOAD_UPGIT_EXEC** | `"upgit -c UPGIT_CONF_FILE_PATH -t /artalk-img"` | Command line arguments | img_upload.upgit.exec (Image Upload > UpGit configuration > Command line arguments) |


## Logging

| Env | Default | Desc | Path |
| --- | --- | --- | --- |
| **ATK_LOG_ENABLED** | `true` | Enable logging | log.enabled (Logging > Enable logging) |
| **ATK_LOG_FILENAME** | `"./data/artalk.log"` | Log file path | log.filename (Logging > Log file path) |


## Comment Moderation

| Env | Default | Desc | Path |
| --- | --- | --- | --- |
| **ATK_MODERATOR_AKISMET_KEY** | `""` | Akismet API key (Akismet anti-spam service, https://akismet.com) | moderator.akismet_key (Comment Moderation > Akismet API key) |
| **ATK_MODERATOR_ALIYUN_ACCESS_KEY_ID** | `""` | AccessKeyId | moderator.aliyun.access_key_id (Comment Moderation > Alibaba Cloud Content Safety > AccessKeyId) |
| **ATK_MODERATOR_ALIYUN_ACCESS_KEY_SECRET** | `""` | AccessKeySecret | moderator.aliyun.access_key_secret (Comment Moderation > Alibaba Cloud Content Safety > AccessKeySecret) |
| **ATK_MODERATOR_ALIYUN_ENABLED** | `false` | Enabled | moderator.aliyun.enabled (Comment Moderation > Alibaba Cloud Content Safety > Enabled) |
| **ATK_MODERATOR_ALIYUN_REGION** | `"cn-shanghai"` | Region | moderator.aliyun.region (Comment Moderation > Alibaba Cloud Content Safety > Region) |
| **ATK_MODERATOR_API_FAIL_BLOCK** | `false` | Block on API failure (set to false to allow comments when the moderation API request fails) | moderator.api_fail_block (Comment Moderation > Block on API failure) |
| **ATK_MODERATOR_KEYWORDS_ENABLED** | `false` | Enable keyword filter | moderator.keywords.enabled (Comment Moderation > Keyword filter > Enable keyword filter) |
| **ATK_MODERATOR_KEYWORDS_FILE_SEP** | `"\n"` | FileSep | moderator.keywords.file_sep (Comment Moderation > Keyword filter > FileSep) |
| **ATK_MODERATOR_KEYWORDS_FILES** | `[./data/keywords_1.txt]` | Keyword files (supports multiple files) | moderator.keywords.files (Comment Moderation > Keyword filter > Keyword files) |
| **ATK_MODERATOR_KEYWORDS_PENDING** | `false` | Hold matched comments for review | moderator.keywords.pending (Comment Moderation > Keyword filter > Hold matched comments for review) |
| **ATK_MODERATOR_KEYWORDS_REPLACE_TO** | `"x"` | ReplaceTo | moderator.keywords.replace_to (Comment Moderation > Keyword filter > ReplaceTo) |
| **ATK_MODERATOR_PENDING_DEFAULT** | `false` | Hold new comments for review (require admin approval before publishing) | moderator.pending_default (Comment Moderation > Hold new comments for review) |
| **ATK_MODERATOR_TENCENT_ENABLED** | `false` | Enabled | moderator.tencent.enabled (Comment Moderation > Tencent Cloud Text Content Safety > Enabled) |
| **ATK_MODERATOR_TENCENT_REGION** | `"ap-guangzhou"` | Region | moderator.tencent.region (Comment Moderation > Tencent Cloud Text Content Safety > Region) |
| **ATK_MODERATOR_TENCENT_SECRET_ID** | `""` | SecretId | moderator.tencent.secret_id (Comment Moderation > Tencent Cloud Text Content Safety > SecretId) |
| **ATK_MODERATOR_TENCENT_SECRET_KEY** | `""` | SecretKey | moderator.tencent.secret_key (Comment Moderation > Tencent Cloud Text Content Safety > SecretKey) |


## SSL

| Env | Default | Desc | Path |
| --- | --- | --- | --- |
| **ATK_SSL_CERT_PATH** | `""` | Certificate file path (for example "/etc/letsencrypt/live/example.com/fullchain.pem") | ssl.cert_path (SSL > Certificate file path) |
| **ATK_SSL_ENABLED** | `false` | Enable SSL | ssl.enabled (SSL > Enable SSL) |
| **ATK_SSL_KEY_PATH** | `""` | Key file path (for example "/etc/letsencrypt/live/example.com/privkey.pem") | ssl.key_path (SSL > Key file path) |

<!-- /env-variables -->
</div>

## Developers

Set `ATK_DEBUG=1` to enable developer mode.

The Artalk developer tool generates this document. Run `make update-conf-docs` to update this page from the template configuration file ([conf/artalk.example.zh-CN.yml](https://github.com/ArtalkJS/Artalk/tree/master/conf/artalk.example.zh-CN.yml)).

Find the related code in [@ArtalkJS/Artalk:/internal/config/](https://github.com/ArtalkJS/Artalk/tree/master/internal/config/).

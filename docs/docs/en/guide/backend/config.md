# Configuration File

## Easy Configuration

Change the configuration through the graphical interface in the sidebar [Dashboard](../frontend/sidebar.md#dashboard). You do not need to edit the configuration file manually.

## Environment Variables

You can also configure Artalk with environment variables. See [Environment Variables](../env.md).

## Specifying the Configuration File Path

By default, Artalk reads `artalk.yml` in the working directory. Pass the `-c` flag to specify a different file:

```bash
artalk -c ./conf.yml
```

## Obtaining a Template Configuration File

View a complete template configuration file here: [artalk.example.zh-CN.yml](https://github.com/ArtalkJS/Artalk/blob/master/conf/artalk.example.zh-CN.yml)

### Generate Configuration File Using the `gen` Command

Use the `gen` command to generate a new configuration file:

```bash
artalk gen conf -lang zh-CN ./artalk.yml
```

### Download Configuration File via Command Line

```bash
wget -O artalk.yml https://raw.githubusercontent.com/ArtalkJS/Artalk/master/conf/artalk.example.zh-CN.yml
```

## Encryption Key `app_key`

Before you start Artalk, set an `app_key` to encrypt site data:

```yaml
app_key: <any random characters>
```

## Language `locale`

Set the language for Artalk. This option follows the Unicode BCP 47 standard and defaults to `zh-CN` (Simplified Chinese).

```yaml
locale: zh-CN
```

For details, see [Multi-Language](../frontend/i18n.md).

## Database `db`

Artalk supports SQLite, MySQL, and PostgreSQL.

#### SQLite

SQLite stores all data in a single file and needs no separate database server. It works well for small sites such as personal blogs.

```yaml
db:
  type: sqlite
  file: ./data/artalk.db
```

#### MySQL / PostgreSQL

Set `type` to your database type:

```yaml
db:
  type: mysql # sqlite, mysql, pgsql
  name: artalk # Database name
  host: localhost # Address
  port: 3306 # Port
  user: root # Username
  password: '' # Password
  charset: utf8mb4 # Charset
  table_prefix: '' # Table prefix (for example, "atk_")
  ssl: false # Enable SSL
  prepare_stmt: true # Prepared statements
```

Artalk creates the database tables automatically on startup.

#### Database Connection String (DSN)

If you need custom connection parameters, set `db.dsn` directly. For example:

```yaml
db:
  type: mysql
  dsn: mysql://myuser:mypassword@localhost:3306/mydatabase?tls=skip-verify
```

For more details, see [@go-sql-driver/mysql:README.md](https://github.com/go-sql-driver/mysql).

## Server `http`

```yaml
http:
  # Request body size limit (unit: MB)
  body_limit: 100
  # Proxy header name (when using a CDN, set `X-Forwarded-For` to get the user's real IP)
  proxy_header: ""
```

## Admin Users `admin_users`

Configure admin accounts to manage site content through the [Dashboard](../frontend/sidebar.md#dashboard).

Artalk supports multiple sites. You can create multiple admin accounts and assign sites to each account so others can share one Artalk server.

For details, see [Accounts and Multi-Site](./multi-site.md).

## Trusted Domains `trusted_domains`

```yaml
trusted_domains:
  - https://frontend.domainA.com
  - https://frontend.domainB.com
```

Only domains in this list can access the Artalk server API. Artalk blocks cross-origin requests from all other domains.

::: tip

Add the URL of your client page to the trusted domains list.

If the page uses a port other than 80 or 443, include the port number. For example, `https://example.com:8080`.

:::

You can also configure site URLs in the sidebar [Dashboard](../frontend/sidebar.md#dashboard). Open the "Sites" tab, select a site, and edit its URL. Separate multiple URLs with commas (`,`). After you save changes, restart Artalk.

Artalk adds the default site URL (`ATK_SITE_URL`) to the trusted domains list automatically.

You can also set trusted domains with the `ATK_TRUSTED_DOMAINS` environment variable on startup. For example:

```bash
ATK_TRUSTED_DOMAINS="https://a.com https://b.org" artalk server
```

Environment variables override the configuration file.

Technical details: `trusted_domains` restricts cross-origin requests by setting the `Access-Control-Allow-Origin` HTTP response header. See [W3C Cross-Origin Resource Sharing](https://fetch.spec.whatwg.org/#http-cors-protocol) and the [OWASP Security Cheat Sheet](https://cheatsheetseries.owasp.org/cheatsheets/Cross-Site_Request_Forgery_Prevention_Cheat_Sheet.html).

Use `https://*.example.com` in either list to allow browser requests from one subdomain level, such as `https://blog.example.com`. It does not match `example.com` or `a.b.example.com`. The scheme and port must match. Use a wildcard only if you trust all matching subdomains. For relative page keys, keep a concrete URL first in the site URL list.

Page-title fetching uses the same trusted list: `trusted_domains` and the site URLs configured in the Dashboard. The initial request and every HTTP or HTML redirect must match a listed scheme, host, and port. Paths in configuration entries are ignored. Wildcards do not authorize title fetching, so add each destination URL explicitly. If your pages redirect to another origin, add that site URL too.

Explicitly listed private-network sites and `localhost` remain supported. The server's `HTTP_PROXY`, `HTTPS_PROXY`, and `NO_PROXY` environment variables also apply. Add only sites that you trust Artalk to access, because this list authorizes outbound requests to those sites.

When enabled, automatic title discovery triggered by comments starts at most one task per second per Artalk instance, with at most four tasks running concurrently. Artalk does not fetch an in-progress URL again. When busy, Artalk skips automatic discovery without affecting comment submission. A later comment or a Dashboard refresh can retry it. Manual and bulk admin refreshes bypass the automatic rate limit, but still apply the trusted list. Each task follows at most 10 redirects and has a 30-second total deadline. Artalk reads only the first 2 MiB of the document head, so a large body does not invalidate an already-read title.

## Auto-Fetch Page Titles `page_title_auto_fetch`

```yaml
# Disabled by default for security; manual fetching remains available.
page_title_auto_fetch: false
```

This option is disabled by default, including when omitted from an existing configuration file. Set it to `true` to let comments trigger automatic title fetching for pages without titles. Titles sent by the client are still saved. Page creation and Page Views counting are unaffected. Admins can still refresh individual or all page titles manually. Manual fetching still enforces trusted origins, timeouts, size limits, and redirect limits.

Set `ATK_PAGE_TITLE_AUTO_FETCH=true` to enable this option through an environment variable.

## Default Site `site_default`

If you do not plan to use multiple sites, set this option to your site name. For example:

```yaml
site_default: Artalk Official Website
```

Then pass the same site name in the Artalk client:

```js
Artalk.init({ site: 'Artalk Official Website' })
```

With this configuration, you do not need to create the site manually in the [Dashboard](../frontend/sidebar.md#dashboard).

## Frontend Configuration `frontend`

Set the `frontend` key in `artalk.yml` to configure the Artalk client interface. For example:

```yaml
frontend:
  placeholder: Type content...
  noComment: "Silence is golden"
  sendBtn: Send Comment
  emoticons: 'https://raw.githubusercontent.com/ArtalkJS/Emoticons/master/grps/default.json'
  # ----- Omitted -------
  # Use the same names as the Artalk client configuration options
```

See the complete `frontend` section in [artalk.example.zh-CN.yml](https://github.com/ArtalkJS/Artalk/blob/master/conf/artalk.example.zh-CN.yml).

## Email Notifications `email`

Configure Email Notifications to notify users of replies by email. You can customize the sender name, subject, and template.

For details, see [Email Notifications](./email.md).

## Push Notifications `admin_notify`

Configure Push Notifications to notify admins when new comments arrive. Supported channels include Lark, Telegram, and others.

For details, see [Push Notifications](./admin_notify.md).

## Comment Moderation `moderator`

Configure comment moderation to intercept spam comments automatically.

For details, see [Comment Moderation](./moderator.md).

## CAPTCHA `captcha`

Artalk supports image and third-party CAPTCHA providers to limit request rates.

For details, see [CAPTCHA](./captcha.md).

## Cache `cache`

Caching is disabled by default to save memory. If your site needs higher performance, enable it manually. Artalk supports built-in caching, Redis, and Memcache.

```yaml
cache:
  enabled: true # Enable cache (default is off)
  type: builtin # Supports redis, memcache, builtin (built-in cache)
  expires: 30 # Cache expiration time (unit: minutes)
  warm_up: false # Warm up cache on program startup
  server: '' # Connect to cache server (for example, "localhost:6379")
```

- `warm_up`: Cache warm-up feature. When set to `true`, Artalk caches all database content on startup. If you have many comments, startup takes longer.
- `type`: Cache type. Defaults to `builtin`. Supported values are `redis`, `memcache`, and `builtin`.

If you modify the database outside Artalk, refresh the Artalk cache to load the changes.

---

Redis authentication and database configuration:

```yaml
# Cache
cache:
  # Omit other configurations...
  redis:
    network: tcp # Connection method (tcp or unix)
    username: '' # Username
    password: '' # Password
    db: 0 # Use database 0
```

<!-- Technical details: [Artalk Cache Mechanism Sequence Diagram.png](/images/artalk/artalk-cache.png) -->
<!-- ![](/images/artalk/artalk-cache.png) -->

## Listening Address `host`

The default HTTP port for Artalk is `23366`. Set the listening address and port in the configuration file:

```yaml
host: '0.0.0.0'
port: 23366
```

Setting `host` to `0.0.0.0` exposes the Artalk server to the entire network.

Use `host: '::'` to listen on IPv6. Artalk accepts both bare IPv6 addresses and bracketed addresses such as `[::1]`. On dual-stack systems, `0.0.0.0` and `::` accept both IPv4 and IPv6 connections.

For local access only, use `127.0.0.1` for IPv4 or `::1` for IPv6. These values apply to both HTTP and HTTPS.

When you start Artalk from the command line, pass `--host` and `--port` to override these values. For example:

```bash
artalk server --host 127.0.0.1 --port 8080
```

## Encrypted Transmission `ssl`

```yaml
ssl:
  enabled: true
  cert_path: ''
  key_path: ''
```

Enable this section to serve HTTPS directly over SSL.

- `cert_path`: Path to the SSL certificate public key file.
- `key_path`: Path to the SSL certificate private key file.

You can also place a reverse proxy such as Nginx in front of the local Artalk server and enable HTTPS there.

## Time Zone Configuration `timezone`

```yaml
timezone: Asia/Shanghai
```

Set your IANA time zone name. See [Wikipedia](https://en.wikipedia.org/wiki/List_of_tz_database_time_zones) or [RFC-6557](https://www.rfc-editor.org/rfc/rfc6557.html).

`timezone` sets the time zone used by the Artalk application. It can differ from the host system or container `TZ` variable. You can also set it with `ATK_TIMEZONE`:

```bash
ATK_TIMEZONE=America/New_York artalk server
```

::: warning Restart required
The application time zone is a process-level fixed value set only when Artalk starts. Artalk cannot change it at runtime. After you change it in the configuration file, environment, or Dashboard, restart the Artalk process or container.
:::

```
UTC+08:00   Asia/Shanghai
UTC+09:00   Asia/Tokyo
UTC-07:00   America/Los_Angeles
UTC-04:00   America/New_York
```

## Login Timeout `login_timeout`

This option sets the lifetime of the admin sign-in JWT token in seconds.

For example, for 3 days:

```yaml
login_timeout: 259200
```

## Log Configuration `log`

When logging is enabled, Artalk writes system errors and other events to the configured file.

```yaml
log:
  enabled: true # Master switch
  filename: ./data/artalk.log # Log file path
```

Logs use JSON format. On Linux, view them with `tail` and `jq`:

```bash
tail -f ./data/artalk.log | jq
```

If you use Grafana, you can collect and query logs with Loki and Promtail.

## Debug Mode `debug`

Set `debug` to `true` to enable debug mode.

```yaml
debug: true
```

## Working Directory `-w` Parameter

If you do not specify a working directory, Artalk uses the directory where you started the process.

```bash
pwd  # Display the current directory path
```

Pass `-w` to set the working directory, usually as an absolute path. For example:

```bash
artalk -w /root/artalk -c ./conf.yml
```

A relative path in `-c` resolves against `-w`. In the example above, Artalk reads `/root/artalk/conf.yml`.

Relative paths inside the configuration file also resolve against the working directory.

For example, if `conf.yml` contains:

```yaml
test_file: ./data/artalk.log
```

Artalk reads `/root/artalk/data/artalk.log`.

::: tip

Configuration file source code: [/internal/config/config.go](https://github.com/ArtalkJS/Artalk/blob/master/internal/config/config.go)

Next: [UI Configuration](../frontend/config.md)
:::

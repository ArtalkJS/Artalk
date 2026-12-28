# Push Notifications

Artalk can send admin notifications through multiple channels at the same time. Supported platforms are Telegram, Lark, DingTalk, Bark, WxPusher, Slack, LINE, and WebHook.

You can edit this configuration in [Dashboard Settings](../frontend/sidebar.md#settings), in the [configuration file](./config.md#push-notifications-admin_notify), or with [environment variables](../env.md#push-notifications).

## Configuration File

Full `admin_notify` configuration:

::: details View YAML

```yaml
# Push Notifications
admin_notify:
  # Notification Template
  notify_tpl: default
  noise_mode: false
  # Admin email notifications
  email:
    enabled: true # Disable if you use other push channels for admins
    mail_subject: '[{{site_name}}] New reply on "{{page_title}}"'
    mail_tpl: ''
  # Telegram
  telegram:
    enabled: false
    api_token: ''
    receivers:
      - 7777777
  # Lark
  lark:
    enabled: false
    webhook_url: ''
  # DingTalk
  ding_talk:
    enabled: false
    token: ''
    secret: ''
  # Bark
  bark:
    enabled: false
    server: http://day.app/xxxxxxx/
  # WxPusher
  wxpusher:
    enabled: false
    spt: ''
  # Slack
  slack:
    enabled: false
    oauth_token: ''
    receivers:
      - CHANNEL_ID
  # LINE
  line:
    enabled: false
    channel_secret: ''
    channel_access_token: ''
    receivers:
      - USER_ID_1
      - GROUP_ID_1
  # WebHook
  webhook:
    enabled: false
    url: ''
```

:::

## Email Notifications

Send admin notifications by email:

```yaml
admin_notify:
  email:
    enabled: true # Disable if you use other push channels for admins
    mail_subject: '[{{site_name}}] New reply on "{{page_title}}"'
    mail_tpl: ''
```

If you use another notification channel for admins, you can disable admin email notifications here.

Before using this option, configure global [Email Notifications](./email.md).

### Admin Email Template

- `mail_subject`: Subject line for admin emails.
- `mail_tpl`: File path to a custom HTML [email template](./email.md#email-templates) for admins. If empty, Artalk uses `email.mail_tpl`.

## Telegram

```yaml
admin_notify:
  # Telegram
  telegram:
    enabled: true
    api_token: ''
    receivers:
      - 7777777
```

- `api_token`: API token for your Telegram bot.
- `receivers`: Numeric chat IDs that receive notifications. You can add multiple IDs.

### Create a Telegram Bot

1. Search for `@BotFather` on Telegram, send `/newbot`, and follow the prompts to create a bot.

![](/images/notify/tg-1.png)

2. Copy the API token highlighted above into `api_token`.
3. Send a message to `@RawDataBot` to get your numeric chat ID, then add it to `receivers`:

![](/images/notify/tg-2.png)

Read the [Telegram Bot documentation](https://core.telegram.org/bots) for details.

::: tip

If your host needs a proxy to reach Telegram, set `https_proxy` before starting Artalk:

```sh
export https_proxy=http://127.0.0.1:7890
```

:::

## Lark

```yaml
admin_notify:
  # Lark
  lark:
    enabled: true
    webhook_url: ''
```

- `webhook_url`: Webhook URL created for your Lark group bot.

### Create a Group Bot

1. Click the plus icon at the top of Lark to create a new group:

![](/images/notify/lark-1.png)

2. Open Group Settings on the right, select Bots, click Add Bot, choose Custom Bot, and finish setup.

<img src="/images/notify/lark-2.png" width="700px">

3. Copy the webhook URL and set it in `webhook_url`:

<img src="/images/notify/lark-3.png" width="400px">

Read the [Lark custom bot guide](https://www.feishu.cn/hc/zh-CN/articles/360024984973) for details.

## DingTalk

```yaml
admin_notify:
  # DingTalk
  ding_talk:
    enabled: true
    token: ''
    secret: ''
```

Read the [DingTalk custom bot documentation](https://open.dingtalk.com/document/robots/custom-robot-access) for setup details.

## Bark

```yaml
admin_notify:
  # Bark
  bark:
    enabled: true
    server: http://day.app/xxxxxxx/
```

[Bark](https://github.com/Finb/Bark) is an open-source iOS app that supports [self-hosting](https://github.com/Finb/bark-server) and sends push notifications to iOS devices.

Install Bark from the App Store and copy your personal push URL into `server`:

<img src="/images/notify/bark.png" width="700px">

## WxPusher

To receive comment alerts on one administrator's account, obtain a Simple Push Token (SPT) in WxPusher. Set `ATK_ADMIN_NOTIFY_WXPUSHER_SPT` to the token and `ATK_ADMIN_NOTIFY_WXPUSHER_ENABLED` to `true`. Keep the SPT private. Anyone with this token can send notifications to the account.

This channel sends a fixed alert for a new comment or a comment awaiting review. Open the Artalk dashboard for details. The usual `notify_pending` and `noise_mode` rules apply. The alert excludes the rendered subject and body, commenter details and page URL.

## Slack

```yaml
admin_notify:
  # Slack
  slack:
    enabled: true
    oauth_token: ''
    receivers:
      - CHANNEL_ID
```

## LINE

```yaml
admin_notify:
  # LINE
  line:
    enabled: true
    channel_secret: ''
    channel_access_token: ''
    receivers:
      - USER_ID_1
      - GROUP_ID_1
```

## Notification Template

```yaml
admin_notify:
  notify_tpl: default
```

Set `admin_notify.notify_tpl` to a file path on the server to use a custom notification template. Default template:

```
@{{reply_nick}}:

{{reply_content}}

{{link_to_reply}}
```

Notification templates support the same variables as [Email Templates](./email.md#email-templates).

## Notify on Pending Comments (`notify_pending`)

```yaml
admin_notify:
  notify_pending: false
```

`notify_pending` is `false` by default. When `false`, pending comments do not trigger notifications. View all pending comments in the Dashboard.

## Noise Mode (`noise_mode`)

```yaml
admin_notify:
  noise_mode: false
```

`noise_mode` is `false` by default. When `false`, admins receive notifications only for root comments and direct replies to an admin. Replies between two regular users do not notify admins.

Note: When `moderator.pending_default` is `true`, `noise_mode` is always enabled.

## WebHook Callback

When WebHook is enabled, Artalk sends an HTTP `POST` request with an `application/json` body to `url` whenever a new comment is created.

Configuration:

```yaml
admin_notify:
  webhook:
    enabled: true
    url: http://localhost:8080/
```

JSON payload fields:

| Key | Type | Description |
| --- | --- | --- |
| `notify_subject` | String | Notification subject from `admin_notify.notify_subject` |
| `notify_body` | String | Rendered notification text from `admin_notify.notify_tpl` |
| `comment` | Object | New comment object |
| `parent_comment` | Object | Parent comment object, or `null` for a root comment |

Sample JSON payload:

```js
{
  "notify_subject": "",
  "notify_body": "@TestUser:\n\nTestContent\n\nhttps://127.0.0.1/index.html?atk_comment=1057",
  "comment": {
    "id": 1057,
    "content": "TestContent",
    "user_id": 226,
    "nick": "TestUser",
    "email_encrypted": "654236c1e78i4c09a17c4869c9d43910",
    "link": "https://qwqaq.com",
    "ua": "Mozilla/5.0 (Macintosh; Intel Mac OS X 12_4_0) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/101.0.4951.64 Safari/537.36",
    "date": "2022-05-23 17:00:23",
    "is_collapsed": false,
    "is_pending": false,
    "is_pinned": false,
    "is_allow_reply": false,
    "rid": 0,
    "badge_name": "",
    "badge_color": "",
    "visible": true,
    "vote_up": 0,
    "vote_down": 0,
    "page_key": "/index.html",
    "page_url": "https://127.0.0.1/index.html",
    "site_name": "ArtalkDocs"
  },
  "parent_comment": null
}
```

### Node.js Express Example

```js
const express = require('express')

const app = express()

app.use(express.json()) // Use JSON middleware

app.post('/', (request, response) => {
  console.log(request.body)

  const notifySubject = request.body.notify_subject
  const notifyBody = request.body.notify_body
  console.log(notifySubject, notifyBody)

  response.send(request.body)
})

app.listen(8080)
```

### Node.js HTTP Example

```js
const http = require('http')

const requestListener = (req, res) => {
  // receive json request
  let body = ''
  req.on('data', (data) => {
    body += data
  })
  req.on('end', () => {
    let json = ''
    try {
      json = JSON.parse(body)
    } catch {}

    // do something with json
    console.log(json)
    res.end()
  })

  res.writeHead(200)
  res.end('Hello, World!')
}

const server = http.createServer(requestListener)
server.listen(8080)
```

### PHP Laravel Example

```php
Route::post('/', function (Request $request) {
    $data = $request->json()->all();
    $notify_subject = $data["notify_subject"];
    $notify_body    = $data["notify_body"];
});
```

### Go `net/http` Example

```go
package main

import (
    "encoding/json"
    "log"
    "net/http"
)

type ArtalkNotify struct {
  NotifySubject string      `json:"notify_subject"`
  NotifyBody    string      `json:"notify_body"`
  Comment       interface{} `json:"comment"`
  ParentComment interface{} `json:"parent_comment"`
}

func webhookHandler(rw http.ResponseWriter, req *http.Request) {
    decoder := json.NewDecoder(req.Body)
    var notify ArtalkNotify
    err := decoder.Decode(&notify)
    if err != nil {
        panic(err)
    }
    log.Println(notify.NotifyBody)
}

func main() {
    http.HandleFunc("/webhook", webhookHandler)
    log.Fatal(http.ListenAndServe(":8080", nil))
}
```

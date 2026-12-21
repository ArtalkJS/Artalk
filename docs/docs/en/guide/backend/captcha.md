# CAPTCHA

Artalk includes a built-in image CAPTCHA with rate limits. When an IP address exceeds the action limit, Artalk requires a CAPTCHA challenge.

Artalk also supports third-party CAPTCHA providers: Turnstile, reCAPTCHA, hCaptcha, GeeTest, and Cap.

You can edit this configuration in [Dashboard Settings](../frontend/sidebar.md#settings), in the [configuration file](./config.md#captcha-captcha), or with [environment variables](../env.md#captcha).

## Configuration File

Full `captcha` configuration:

```yaml
# CAPTCHA
captcha:
  enabled: true # Enable CAPTCHA
  always: false # Require CAPTCHA on every action
  captcha_type: image # CAPTCHA provider
  action_limit: 3 # Number of actions allowed before requiring CAPTCHA
  action_reset: 60 # Seconds before resetting the action counter (-1 disables reset)
  # Turnstile
  # (https://www.cloudflare.com/products/turnstile/)
  turnstile:
    site_key: ''
    secret_key: ''
  # reCAPTCHA
  # (https://www.google.com/recaptcha/about/)
  recaptcha:
    site_key: ''
    secret_key: ''
  # hCaptcha (https://www.hcaptcha.com/)
  hcaptcha:
    site_key: ''
    secret_key: ''
  # GeeTest (https://www.geetest.com)
  geetest:
    captcha_id: ''
    captcha_key: ''
  # Cap (https://capjs.js.org/)
  capjs:
    key_id: ''
    secret_key: ''
    api_endpoint: ''
```

Option reference:

- `always`: Requires a CAPTCHA on every action when set to `true`.
- `captcha_type`: Provider to use: `image`, `turnstile`, `recaptcha`, `hcaptcha`, `geetest`, or `capjs`.
- `action_limit`: Number of actions allowed before Artalk requires a CAPTCHA.
- `action_reset`: Seconds before the action counter resets. Set to `-1` to never reset.

When `always` is `true`, Artalk ignores `action_limit` and `action_reset`.

## Configuration Examples

### Example 1

Require a CAPTCHA after 3 actions within 60 seconds:

```yaml
captcha:
  action_limit: 3
  action_reset: 60
```

After 60 seconds, the counter resets and the visitor gets 3 more actions without a CAPTCHA.

### Example 2

Require a CAPTCHA after 5 actions from an IP address, with no time reset:

```yaml
captcha:
  action_limit: 5
  action_reset: -1
```

### Example 3

Require a CAPTCHA on every action:

```yaml
captcha:
  always: true
```

## What Counts as an Action

Each comment, vote, image upload, or password check from an IP address counts as one action.

## Turnstile

[Turnstile](https://www.cloudflare.com/products/turnstile/) is a CAPTCHA service from Cloudflare. Get `site_key` and `secret_key` from the Cloudflare dashboard, enter them in Dashboard Settings, and set `captcha_type` to `turnstile`.

<img src="/images/captcha/cf-turnstile-1.png" width="400px">

<img src="/images/captcha/cf-turnstile-2.png" width="400px">

Configuration file:

```yaml
captcha:
  # Other options omitted...
  captcha_type: turnstile
  turnstile:
    site_key: ''
    secret_key: ''
```

## reCAPTCHA

[reCAPTCHA](https://developers.google.com/recaptcha) is a CAPTCHA service from Google. Artalk supports reCAPTCHA v3. Get `site_key` and `secret_key` from the Google reCAPTCHA console, enter them in Dashboard Settings, and set `captcha_type` to `recaptcha`.

Configuration file:

```yaml
captcha:
  # Other options omitted...
  captcha_type: recaptcha
  recaptcha:
    site_key: ''
    secret_key: ''
```

If your host cannot reach Google APIs directly, configure a system proxy before starting Artalk.

For automated testing, use Google's [reCAPTCHA test keys](https://developers.google.com/recaptcha/docs/faq?hl=en#id-like-to-run-automated-tests-with-recaptcha.-what-should-i-do).

## hCaptcha

[hCaptcha](https://www.hcaptcha.com/) is an independent CAPTCHA service. Get `site_key` and `secret_key` from the hCaptcha dashboard, enter them in Dashboard Settings, and set `captcha_type` to `hcaptcha`.

Configuration file:

```yaml
captcha:
  # Other options omitted...
  captcha_type: hcaptcha
  hcaptcha:
    site_key: ''
    secret_key: ''
```

For automated testing, use [hCaptcha test keys](https://docs.hcaptcha.com/#integration-testing-test-keys).

## GeeTest

Artalk supports [GeeTest](https://www.geetest.com/adaptive-captcha) v4 behavioral CAPTCHA.

Register an account on GeeTest to get `captcha_id` and `captcha_key`. Enter them in Dashboard Settings and set `captcha_type` to `geetest`.

Configuration file:

```yaml
captcha:
  # Other options omitted...
  captcha_type: geetest
  geetest:
    captcha_id: ''
    captcha_key: ''
```

## Cap

[Cap](https://capjs.js.org/guide/standalone/) is a self-hosted verification service. Artalk connects to Cap Standalone and verifies each token on the server.

Deploy Cap Standalone with Redis or Valkey. Set `ENABLE_ASSETS_SERVER=true` so that Cap serves the widget and WebAssembly files. Create a site key in the Cap dashboard, then set these options:

```yaml
captcha:
  captcha_type: capjs
  capjs:
    key_id: 'YOUR_SITE_KEY_ID'
    secret_key: 'YOUR_SITE_SECRET'
    api_endpoint: 'https://cap.example.com'
```

Set `api_endpoint` to the Cap server URL without the site key or `/siteverify` path. Both the browser and the Artalk server must reach this URL. Use HTTPS when Artalk uses HTTPS. Keep the secret key on the server. If you restrict origins in Cap, allow the Artalk server origin that hosts the verification frame.

This integration was tested with Cap Standalone 3.1.13, widget 0.1.58, and WebAssembly 0.0.8. Set `WIDGET_VERSION=0.1.58` and `WASM_VERSION=0.0.8` in Cap to pin these assets. Cap downloads them on the server. The browser loads them from your Cap URL.

Cap adds work for automated clients, but it does not guarantee that a visitor is human. Keep Artalk rate limits and comment moderation enabled.

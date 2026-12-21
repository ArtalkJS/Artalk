<p align="center">
<img src="https://user-images.githubusercontent.com/22412567/171680920-6e74b77c-c565-487b-bff1-4f94976ecbe7.png" alt="Artalk - Self-Hosted Open-Source Comment System" width="100%">
</p>

# Artalk

[![npm version](https://img.shields.io/npm/v/artalk.svg?style=flat-square)](https://www.npmjs.com/package/artalk)
[![npm downloads](https://img.shields.io/npm/dt/artalk.svg?style=flat-square)](https://www.npmjs.com/package/artalk)
[![Docker Pulls](https://img.shields.io/docker/pulls/artalk/artalk-go?style=flat-square)](https://hub.docker.com/r/artalk/artalk-go)
[![Go Reference](https://pkg.go.dev/badge/github.com/artalkjs/artalk/v2.svg)](https://pkg.go.dev/github.com/artalkjs/artalk/v2)
[![Test Go](https://img.shields.io/github/actions/workflow/status/ArtalkJS/Artalk/test-app.yml?branch=master&style=flat-square&label=CI%20Go)](https://github.com/ArtalkJS/Artalk/actions/workflows/test-app.yml)
[![Test Frontend](https://img.shields.io/github/actions/workflow/status/ArtalkJS/Artalk/test-frontend.yml?branch=master&style=flat-square&label=CI%20Frontend)](https://github.com/ArtalkJS/Artalk/actions/workflows/test-frontend.yml)
[![Codecov](https://img.shields.io/codecov/c/gh/ArtalkJS/Artalk?style=flat-square)](https://codecov.io/gh/ArtalkJS/Artalk)
[![npm bundle size](https://img.shields.io/bundlejs/size/artalk?style=flat-square)](https://bundlejs.com/?q=artalk)

[Homepage](https://artalk.js.org) • [Documentation](https://artalk.js.org/en/guide/deploy.html) • [Latest Release](https://github.com/ArtalkJS/Artalk/releases) • [Changelog](https://github.com/ArtalkJS/Artalk/blob/master/CHANGELOG.md) • [简体中文](./README.zh.md) • [日本語](./README.ja.md)

**Artalk** is a fast, lightweight, self-hosted open-source comment system built with **Go** and **Vanilla JS**. Add privacy-first comments to any blog, static site, or web app in minutes — with a built-in admin Dashboard, spam moderation, multi-channel notifications, and multi-site management out of the box.

- 🍃 **Lightweight Client (~40 KB gzipped)** — Pure Vanilla JS & TypeScript with zero framework dependencies; works with Hugo, Hexo, VitePress, WordPress, Typecho, React, Vue, and Svelte
- 🍱 **Fast Go Server** — Single cross-platform binary with low memory footprint and SQLite, MySQL, and PostgreSQL support
- 🐳 **One-Command Docker Deployment** — Production-ready in seconds with Docker, Docker Compose, Linux packages, or `go install`
- 🌈 **Open-Source & Privacy-First** — MIT-licensed with 100% self-hosted data ownership and easy migration from Disqus, WordPress, Waline, Valine, Twikoo, Commento, and Typecho

## Features

<!-- prettier-ignore-start -->

<!-- features -->
* [Sidebar](https://artalk.js.org/guide/frontend/sidebar.html): Built-in admin Dashboard and notification panel
* [Social Sign-In](https://artalk.js.org/guide/frontend/auth.html): OAuth2, OIDC, SSO, and email sign-in
* [Email Notifications](https://artalk.js.org/guide/backend/email.html): SMTP, Alibaba Cloud DirectMail, and HTML templates
* [Push Notifications](https://artalk.js.org/guide/backend/admin_notify.html): Telegram, Slack, Lark, DingTalk, Bark, LINE, WebHook
* [In-App Notifications](https://artalk.js.org/guide/frontend/sidebar.html): Unread badges, replies, and mentions list
* [CAPTCHA](https://artalk.js.org/guide/backend/captcha.html): Turnstile, reCAPTCHA, hCaptcha, GeeTest, Cap, image
* [Comment Moderation](https://artalk.js.org/guide/backend/moderator.html): Akismet, cloud anti-spam APIs, and keyword filters
* [Image Upload](https://artalk.js.org/guide/backend/img-upload.html): Local storage, UpGit image hosts, and custom APIs
* [Markdown](https://artalk.js.org/guide/intro.html): Rich Markdown comments with code highlighting
* [Emoticons](https://artalk.js.org/guide/frontend/emoticons.html): OwO-compatible custom emoji and sticker packs
* [Multi-Site](https://artalk.js.org/guide/backend/multi-site.html): Host and isolate multiple sites in one server
* [Admin](https://artalk.js.org/guide/backend/multi-site.html): Password protection and custom admin role badges
* [Page Management](https://artalk.js.org/guide/frontend/sidebar.html): Manage pages, auto-fetch titles, and jump in one click
* [Page Views](https://artalk.js.org/guide/frontend/pv.html): Built-in lightweight page view counter
* [Nested Comments](https://artalk.js.org/guide/frontend/config.html#nestmax): Threaded replies with pagination and infinite scroll
* [Comment Voting](https://artalk.js.org/guide/frontend/config.html#vote): Upvote and downvote comments and pages
* [Comment Sorting](https://artalk.js.org/guide/frontend/config.html#listsort): Sort comments by latest, oldest, or top voted
* [Comment Search](https://artalk.js.org/guide/frontend/sidebar.html): Full-text comment search in the sidebar
* [Pinned Comments](https://artalk.js.org/guide/frontend/sidebar.html): Pin important announcements and replies to the top
* [Author-Only Filter](https://artalk.js.org/guide/frontend/config.html): Filter discussions to show the page author only
* [Jump to Comment](https://artalk.js.org/guide/intro.html): Jump directly to any quoted or linked comment
* [Auto-Save](https://artalk.js.org/guide/frontend/config.html): Automatic browser draft recovery to prevent data loss
* [IP Region](https://artalk.js.org/guide/frontend/ip-region.html): Display commenter IP geolocation using offline databases
* [Data Migration](https://artalk.js.org/guide/transfer.html): Migrate from Disqus, WordPress, Waline, Twikoo, and more
* [Image Lightbox](https://artalk.js.org/guide/frontend/lightbox.html): Built-in lightbox zoom for comment images
* [Image Lazy Loading](https://artalk.js.org/guide/frontend/img-lazy-load.html): On-demand image loading for faster page speed
* [LaTeX](https://artalk.js.org/guide/frontend/latex.html): KaTeX formula rendering for math and technical blogs
* [Dark Mode](https://artalk.js.org/guide/frontend/config.html#darkmode): Automatic and manual light/dark theme switching
* [Plugins](https://artalk.js.org/develop/plugin.html): Modular plugin system for custom features and themes
* [Multi-Language](https://artalk.js.org/guide/frontend/i18n.html): Built-in i18n with 10+ interface languages
* [CLI](https://artalk.js.org/guide/backend/config.html): Full CLI for server management, import, and export
* [API Documentation](https://artalk.js.org/http-api.html): Complete OpenAPI / Swagger HTTP API reference
* [Upgrades](https://artalk.js.org/guide/backend/update.html): Version checks and one-command binary upgrades
<!-- /features -->

<!-- prettier-ignore-end -->

## Quick Start

Deploy the Artalk server with Docker in one command:

```bash
docker run -d \
    --name artalk \
    -p 8080:23366 \
    -v $(pwd)/data:/data \
    -e "TZ=America/New_York" \
    -e "ATK_LOCALE=en" \
    -e "ATK_SITE_DEFAULT=Artalk Blog" \
    -e "ATK_SITE_URL=https://example.com" \
    artalk/artalk-go
```

Embed the Artalk client on any webpage:

<!-- prettier-ignore-start -->

```ts
Artalk.init({
  el:      '#Comments',
  site:    'Artalk Blog',
  server:  'https://artalk.example.com',
  pageKey: '/2018/10/02/hello-world.html'
})
```

<!-- prettier-ignore-end -->

Also available via prebuilt binaries, `go install`, Docker Compose, and Linux package managers (Fedora Copr, Arch AUR, NixOS, Termux).

[**Read the Deployment Guide →**](https://artalk.js.org/en/guide/deploy.html)

## For Developers

Pull requests are welcome!

Read the [Developer Documentation](https://artalk.js.org/en/develop/) and [Contributing Guide](./CONTRIBUTING.md) to set up a local development environment, build plugins, or contribute changes.

## Contributors

Thank you to everyone who contributes code, documentation, translations, and feedback to Artalk! 🥰

[![](https://contrib.rocks/image?repo=ArtalkJS/Artalk)](https://github.com/ArtalkJS/Artalk/graphs/contributors)

## Repobeats Analytics

![Repobeats analytics](https://repobeats.axiom.co/api/embed/a9fc9191ac561bc5a8ee2cddc81e635ecaebafb6.svg 'Repobeats analytics image')

## Stargazers over time

<a href="https://trendshift.io/repositories/6290" target="_blank"><img src="https://trendshift.io/api/badge/repositories/6290" alt="ArtalkJS/Artalk | Trendshift" style="width: 250px; height: 55px;" width="250" height="55"/></a>

[![Stargazers over time](https://starchart.cc/ArtalkJS/Artalk.svg)](https://starchart.cc/ArtalkJS/Artalk)

## License

[MIT](./LICENSE)

[![FOSSA Status](https://app.fossa.com/api/projects/git%2Bgithub.com%2FArtalkJS%2FArtalk.svg?type=shield)](https://app.fossa.com/projects/git%2Bgithub.com%2FArtalkJS%2FArtalk?ref=badge_shield)

[![FOSSA Status](https://app.fossa.com/api/projects/git%2Bgithub.com%2FArtalkJS%2FArtalk.svg?type=large)](https://app.fossa.com/projects/git%2Bgithub.com%2FArtalkJS%2FArtalk?ref=badge_large)

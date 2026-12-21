# Introduction

Artalk is a fast, lightweight, self-hosted open-source comment system built with Go and Vanilla JS. You can deploy it with Docker or a single binary and add privacy-first comments to any blog, static site, or web application.

## Key Features

### Lightweight Design

The Artalk client uses TypeScript and Vanilla JS with no framework dependencies. The gzipped bundle is about 40 KB.

The Artalk server (v2) is written in Go with SQLite, MySQL, and PostgreSQL support. It compiles to a single cross-platform binary with low memory usage.

### Built-In Features

Artalk includes these features by default:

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

### Wide Compatibility

You can add Artalk to web frameworks such as Vue, React, and Svelte. You can also add it to blog platforms and static site generators such as WordPress, Typecho, Hugo, Hexo, and VitePress.

## User Experience

Clean design helps readers focus on discussion. Artalk was designed in Figma so that its interface fits into modern websites. It includes role badges, flat and nested thread modes, pagination, and responsive layouts for desktop and mobile screens.

Artalk stores profile fields and comment drafts in the browser cache. Visitors do not lose their text if a page reloads or closes by mistake.

Artalk includes a default set of emoticons and supports custom image emoticons.

Site admins manage multiple sites from the [Dashboard](./frontend/sidebar.md#dashboard) in the sidebar. All requests use a standard HTTP API and run asynchronously to reduce server load. Built-in moderation rules block spam comments automatically.

## Community

Artalk keeps setup simple while providing complete features.

We pushed the [first commit](https://github.com/ArtalkJS/Artalk/commit/66128e2c8d9a8ac00a8d1498ff0ec035a7727daf) to GitHub on October 2, 2018, and released v2 on October 20, 2021. The maintainer team is small, so community reports and contributions matter.

Contributors of all experience levels are welcome. If you find a bug or a missing feature, open a thread in [Issues](https://github.com/ArtalkJS/Artalk/issues) or [Discussions](https://github.com/ArtalkJS/Artalk/discussions). If you want to write code, browse the source repositories at [@ArtalkJS](https://github.com/ArtalkJS).

Keep discussions direct and respectful. Before you ask a question, read [How to Ask Questions the Smart Way](http://www.catb.org/~esr/faqs/smart-questions.html). Give clear steps to reproduce your problem and avoid personal attacks.

The Artalk source code uses the [MIT](https://github.com/ArtalkJS/Artalk/blob/master/LICENSE) license. The documentation uses the [CC BY-NC-SA 4.0](https://creativecommons.org/licenses/by-nc-sa/4.0/) license.

::: tip How to Contribute

- Read the [Developer Documentation](../develop/index.md) and [CONTRIBUTING.md](https://github.com/ArtalkJS/Artalk/blob/master/CONTRIBUTING.md)
- Maintain the Artalk server in [@ArtalkJS/Artalk](https://github.com/ArtalkJS/Artalk)
- Maintain the Artalk client in [@ArtalkJS/Artalk/ui](https://github.com/ArtalkJS/Artalk/tree/master/ui)
- Improve the documentation in [@ArtalkJS/Artalk/docs](https://github.com/ArtalkJS/Artalk/tree/master/docs)
- Translate interface text by following the [Multi-Language Guide](./frontend/i18n.html)
- Improve the migration tool in [@ArtalkJS/Artransfer](https://github.com/ArtalkJS/Artransfer)
- Share ideas in the comments below or in [Discussions](https://github.com/ArtalkJS/Artalk/discussions)
- Build plugins and write deployment guides

:::

# UI Configuration

UI configuration controls the Artalk client interface.

You can change UI configuration in the [Dashboard](./sidebar.md#dashboard) without editing client code. Artalk also supports [configuration files](../backend/config.md#frontend-configuration-frontend) and [environment variables](../env.md#client-configuration).

UI configuration follows this priority order:

```
Client Code > Environment Variables > Dashboard = Configuration File
```

If changes in environment variables, the configuration file, or the Dashboard do not take effect, make sure that client code does not override them.

## Configuring the Interface via `Artalk.init`

Pass configuration options to `Artalk.init` when you initialize Artalk on a page. This page lists all available configuration options.

```js
const artalk = Artalk.init({
  el:        '#Comments',
  pageKey:   '/post/1', 
  pageTitle: 'Page Title',
  server:    'http://your_domain:8080',
  site:      'Artalk Blog',
})

// Update configuration
artalk.update({ ... })
```

- Default configuration: [defaults.ts](https://github.com/ArtalkJS/Artalk/blob/master/ui/artalk/src/defaults.ts)
- Type definitions: [config.ts](https://github.com/ArtalkJS/Artalk/blob/master/ui/artalk/src/types/config.ts)

## Basic Configuration (Required)

### el

Mount element selector.

- Type: `String|HTMLElement`
- Default: `undefined`

> Example: `#Comments` matches `<div id="Comments"></div>`.

### pageKey

Page address (relative path or full URL).

- Type: `String`
- Default: `location.pathname`

Leave this option empty to use the relative path of the current page.

You can pass a blog permalink, but relative paths make future domain changes simpler.

See [Relative Paths](../backend/relative-path.md).

### pageTitle

Page title, used in the Dashboard list and Email Notifications.

- Type: `String`
- Default: `document.title`

Leave this option empty to read the page `<title>` tag automatically.

### server

Artalk server API URL.

- Type: `String`
- Default: `undefined`

Deploy the Artalk server and make sure that the client can reach this URL.

> Example: `http://yourdomain.xxx`

### site

Site name.

- Type: `String`
- Default: `undefined`

Artalk supports multiple sites. This option separates data by site.

### preferRemoteConf

Prefer remote configuration.

- Type: `Boolean`
- Default: `false` (disabled by default)

When disabled, Artalk prefers local configuration passed to `Artalk.init` in client code.

When enabled, Artalk prefers remote configuration returned by the Artalk server. If a remote option is missing, Artalk falls back to local configuration. You can edit remote UI configuration in the [Dashboard](./sidebar.md#dashboard).

::: warning Update Notice
Starting in v2.10.0, `useBackendConf` is deprecated and is always `true`. Use `preferRemoteConf` instead.
:::

## Internationalization (i18n)

### locale

Interface language.

- Type: `String|Object|"auto"`
- Default: `"zh-CN"`

This option follows the Unicode BCP 47 standard and defaults to `"zh-CN"` (Simplified Chinese).

You can submit a pull request to help translate Artalk into more languages.

For details, see [Multi-Language](./i18n.md).

### dateFormatter

Custom date formatting function.

- Type: `(date: Date) => string`
- Default: `undefined`

By default, Artalk shows relative times (seconds, minutes, hours, or days ago). For dates older than 7 days, it shows `YYYY-MM-DD`.

You can provide a custom function. This example uses [toLocaleString](https://developer.mozilla.org/docs/Web/JavaScript/Reference/Global_Objects/Date/toLocaleString) and [dayjs](https://day.js.org/):

```js
import dayjs from 'dayjs'

Artalk.init({
  dateFormatter: (date) => {
    // return date.toLocaleString()  // '2024/8/28 17:51:31'
    return dayjs(date).fromNow("MMMM D, YYYY h:mm A")  // 'August 28, 2024 5:51 PM'
  },
})
```

## Requests

### reqTimeout

Request timeout in milliseconds.

- Type: `Number`
- Default: `15000`

If a request takes longer than this value, Artalk aborts it and reports an error.

## Emoticons

### emoticons

Emoticons configuration.

- Type: `Object|Array|String|Boolean`
- Default: `"https://cdn.jsdelivr.net/gh/ArtalkJS/Emoticons/grps/default.json"`

For details, see [Emoticons](./emoticons.md).

Artalk supports the [OwO format](https://github.com/DIYgod/OwO) and dynamic loading from a URL.

Set this option to `false` to disable emoticons.

## Interface

### placeholder

Comment box placeholder text.

- Type: `String`
- Default: `"Type something..."`

### noComment

Text displayed when there are no comments.

- Type: `String`
- Default: `"「Silence is golden」"`

### sendBtn

Send button text.

- Type: `String`
- Default: `"Post Comment"`

### editorTravel

Movable comment box.

- Type: `Boolean`
- Default: `true`

When set to `true`, the comment box moves next to the comment you reply to instead of staying fixed.

### darkMode

Dark Mode configuration.

- Type: `Boolean|"auto"`
- Default: `false`

Artalk reads this value during initialization to decide whether to enable Dark Mode.

To change Dark Mode dynamically:

```js
artalk.setDarkMode(true)
```

> Reference code: [index.html](https://github.com/ArtalkJS/Artalk/blob/master/ui/artalk/index.html#L97-L150)

When set to `"auto"`, Artalk listens to `(prefers-color-scheme: dark)` and follows the operating system theme.

### flatMode

Flat display mode.

- Type: `Boolean|"auto"`
- Default: `"auto"`

The default `"auto"` enables flat mode on small screens (width under 768px).

Set to `true` to always display comments in flat mode.

Set to `false` to display comments in Nested Comments mode.

### nestMax

Maximum nesting levels for Nested Comments mode.

- Type: `Number`
- Default: `2`

### nestSort

Sorting rule for Nested Comments.

- Type: `"DATE_ASC"|"DATE_DESC"|"VOTE_UP_DESC"`
- Default: `"DATE_ASC"`

By default, nested replies sort by date in ascending order (newest replies at the end).

## Features

### pvEl

Page Views binding element selector.

- Type: `String`
- Default: `".artalk-pv-count"`

Place `<span class="artalk-pv-count"></span>` anywhere on the page. When Artalk finishes loading, it fills this element with the page view count.

### countEl

Comment count binding element selector.

- Type: `String`
- Default: `".artalk-comment-count"`

Place `<span class="artalk-comment-count"></span>` anywhere on the page to display the comment count for the current page.

::: tip

Both `pvEl` and `countEl` elements accept a `data-page-key` attribute to query a specific page. For example: `<span class="artalk-comment-count" data-page-key="/t/1.html"></span>`.

For details, see [Page Views](./pv.md#loading-statistics-for-multiple-pages-simultaneously).

:::

### statPageKeyAttr

Attribute name for the statistics component page key.

- Type: `String`
- Default: `"data-page-key"`

When querying comment counts and Page Views, Artalk reads this attribute to identify the target page. For example: `<span data-page-key="/t/1.html"></span>`.

To match your theme, change this attribute name. For example, set it to `data-path` and use `<span data-path="/t/1.html"></span>`.

### pageVote

Page voting buttons.

- Type: `Boolean | { upBtnEl: string; downBtnEl: string; upCountEl: string; downCountEl: string; activeClass: string }`
- Default: `true`

Enables page voting (upvote and downvote).

For details, see [Page Voting](./voting.md#page-voting).

### vote

Comment voting buttons.

- Type: `Boolean`
- Default: `true`

Enables comment voting (upvote and downvote).

### voteDown

Downvote button.

- Type: `Boolean`
- Default: `false`

Shows the downvote button when set to `true`. Hidden by default.

### uaBadge

User-Agent information badge.

- Type: `Boolean`
- Default: `false`

### listSort

Comment sorting menu.

- Type: `Boolean`
- Default: `true`

Hover over the comment count at the top left of the comment list to open a dropdown menu. Users can sort and filter comments by latest, hottest, earliest, or author.

### imgUpload

Image upload button.

- Type: `Boolean`
- Default: `true`

This option follows the Artalk server configuration automatically. When image upload is disabled on the server, only admins see the upload button.

### imgUploader

Custom image uploader function.

- Type: `(file: File) => Promise<string>`
- Default: `undefined`

Example:

```js
Artalk.init({
  imgUploader: async (file) => {
    const form = new FormData()
    form.set('file', file)

    const imgUrl = await fetch('https://api.example.org/upload', {
      method: 'POST',
      body: form,
    })

    return imgUrl
  },
})
```

### imgLazyLoad

Image Lazy Loading.

- Type: `"native"|"data-src"|Boolean`
- Default: `false`

Enables lazy loading for images in comments.

For details, see [Image Lazy Loading](./img-lazy-load.md).

### preview

Editor real-time preview.

- Type: `Boolean`
- Default: `true`

Displays the "Preview" button in the editor.

## Avatars

```js
gravatar: {
  mirror: '<Gravatar Mirror URL>',
  default: 'mp',
}
```

### gravatar.mirror

Gravatar mirror URL.

- Type: `String`
- Default: `"https://www.gravatar.com/avatar/"`

If Gravatar loads slowly, replace this URL with a mirror. For example:

- WeAvatar: `https://weavatar.com/avatar/`
- Cravatar: `https://cravatar.cn/avatar/`
- V2EX: `https://cdn.v2ex.com/gravatar/`
- Geekzu: `https://sdn.geekzu.org/avatar/`
- Loli: `https://gravatar.loli.net/avatar/`

### gravatar.params

Gravatar API query parameters.

- Type: `String`
- Default: `"sha256=1&d=mp&s=240"`

Use HTTP query format to set options such as the default avatar (`d=mp`) and avatar size (`s=240`).

See [Gravatar API Documentation](http://cn.gravatar.org/site/implement/images/).

::: warning Update Notice

v2.8.7 adds SHA256 Gravatar hashes to improve user privacy. Include `sha256=1` in `params` to enable SHA256 hashing ([#874](https://github.com/ArtalkJS/Artalk/issues/874)).

v2.5.5 deprecated `gravatar.default`. Use `gravatar.params` instead.

:::

### avatarURLBuilder

Custom avatar URL generator.

- Type: `(comment: CommentData) => string`
- Default: `undefined`

Example:

```js
Artalk.init({
  avatarURLBuilder: (comment) => {
    return `/api/avatar?email=${comment.email_encrypted}`
  },
})
```

## Comment Pagination

```js
pagination: {
  pageSize: 20,   // Number of comments per page
  readMore: true, // Load more or pagination
  autoLoad: true, // Auto-load (load more)
}
```

### pagination.readMore

Load more mode.

- Type: `Boolean`
- Default: `true`

Set to `true` for "Load More" mode.

Set to `false` for "Pagination" mode.

### pagination.autoLoad

Auto-load on scroll.

- Type: `Boolean`
- Default: `true`

Requires `readMore` to be `true`.

### pagination.pageSize

Number of comments per request.

- Type: `Number`
- Default: `20`

## Content Height Limit

Content taller than the configured limit is hidden behind a "Read More" button.

```js
heightLimit: {
  content: 300, // Comment content height limit
  children: 400, // Child comment area height limit
  scrollable: false, // Height limit scrolling
}
```

### heightLimit.content

Comment content height limit.

- Type: `Number`
- Default: `300`

> Set to `0` to disable the height limit.

### heightLimit.children

Child comment area height limit.

- Type: `Number`
- Default: `400`

### heightLimit.scrollable

Scrollable height-limited area.

- Type: `Boolean`
- Default: `false`

Allows the height-limited area to scroll.

## Version Check

### versionCheck

Version check.

- Type: `Boolean`
- Default: `true`

Displays a warning when the Artalk client and Artalk server versions are incompatible.

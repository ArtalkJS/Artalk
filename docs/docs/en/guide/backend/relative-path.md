# Relative Paths

Artalk can resolve relative paths for `pageKey`. Pass a relative path in the Artalk client configuration:

```js
Artalk.init({
  site: 'Example Site', // Your site name
  pageKey: '/relative-path/xx.html', // Relative path
})
```

Use relative paths so that you can change your site domain later without migrating comment keys.

Next, open [Dashboard](../frontend/sidebar.md#dashboard) > Site in the sidebar, select `Example Site`, and set the site URL.

![](/images/relative-path/1.png)

Artalk resolves every relative `pageKey` against that site URL:

```bash
"/relative-path/xx.html"
         ↓ resolves to
"https://set-example-site-url.xxx/relative-path/xx.html"
```

## Where Resolved URLs Are Used

Artalk combines the site URL and relative `pageKey` for:

- Reply links in email notifications
- Comment jump links in the sidebar
- Page links in Dashboard page management
- Automatic page title fetching

## Multiple Site URLs

You can set multiple URLs for one site to allow trusted referer origins and cross-origin requests.

In [Dashboard](../frontend/sidebar.md#dashboard) > Site, separate multiple URLs with commas `,`.

When a site has multiple URLs, Artalk resolves relative paths against the first URL in the list.

## Absolute Paths

You can also pass a full URL in `pageKey`:

```js
Artalk.init({
  pageKey: 'https://your_domain.com/relative-path/xx.html', // Absolute URL
})
```

When `pageKey` is an absolute URL, the Artalk server does not modify it and uses it directly in emails, the sidebar, and page links.

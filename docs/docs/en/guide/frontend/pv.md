# Page Views

Artalk includes built-in page view and comment count statistics. Add these elements to display the page view count and comment count on a page:

```html
Views: <span class="artalk-pv-count"></span>
Comments: <span class="artalk-comment-count"></span>
```

## Loading Placeholder

Artalk takes a short time to load counts. You can place fallback text inside the counter element:

```html
<span class="artalk-pv-count">Loading...</span>
```

## Loading Statistics for Multiple Pages Simultaneously

On an article list page, you can show the view count and comment count for each article.

Call `Artalk.loadCountWidget` without calling `Artalk.init`. Loading the comment list increments the page view count by 1.

<!-- prettier-ignore-start -->

```js
Artalk.loadCountWidget({
  server: 'server address',
  site: 'site name',
  pvEl: '.artalk-pv-count',
  countEl: '.artalk-comment-count',
  statPageKeyAttr: 'data-page-key',
})
```

<!-- prettier-ignore-end -->

Place elements with the `artalk-pv-count` class and set `data-page-key` to the page path to query:

```html
<span class="artalk-pv-count" data-page-key="/test/1.html"></span>
<span class="artalk-pv-count" data-page-key="/test/2.html"></span>
<span class="artalk-pv-count" data-page-key="/test/3.html"></span>
```

Use the same pattern for comment counts:

```html
<span class="artalk-comment-count" data-page-key="/test/1.html"></span>
<span class="artalk-comment-count" data-page-key="/test/2.html"></span>
<span class="artalk-comment-count" data-page-key="/test/3.html"></span>
```

## Custom Element Selectors

Use `pvEl` and `countEl` to set custom selectors for page views and comment counts:

```js
Artalk.init({
  pvEl: '.your_pv_count_element',  // Selector for page view elements
  countEl: '.your_comment_count_element',  // Selector for comment count elements
})
```

## Custom `data-page-key` Attribute Name

The default value of `statPageKeyAttr` is `data-page-key`. Artalk reads this attribute to query the target page. To match your blog theme, change it to another attribute name, for example `data-path`:

```js
Artalk.loadCountWidget({
  statPageKeyAttr: 'data-path',
})
```

Update the HTML elements to use `data-path`:

```html
<span class="artalk-pv-count" data-path="/test/1.html"></span>
```

Artalk then reads `data-path` to query the target page.

## Automatic Page Registration and Abuse Protection

Artalk registers a page automatically on its first visit and counts its views with no manual setup. To limit database writes from random page keys, each server process allows PV requests to create up to 60 pages per IP and 600 pages total per minute across all sites. These quotas are independent of CAPTCHA configuration.

When a quota is reached, Artalk skips the new-page registration and returns a PV of 0 without prompting for a CAPTCHA. A later visit can try again after the one-minute window resets, and skipped views are not added retroactively. Existing pages continue counting views, and comment submissions follow their normal flow. Behind a reverse proxy, configure trusted proxies so the server can read real visitor IP addresses.

The Dashboard page list shows only pages with comments, including pages with only pending comments. Filtering does not delete records or change page views, votes, or other statistics. The page list API keeps `has_comments` optional, so omitting it still returns all pages for existing clients.

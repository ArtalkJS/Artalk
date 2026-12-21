# Image Lazy Loading

Artalk can lazy-load images inside comments to reduce page load time. This feature is disabled by default. To enable it, open the Dashboard, go to `Settings` > `UI Configuration`, and change `Image Lazy Load` (`frontend.imgLazyLoad`):

| Configuration Value | Description |
| --- | --- |
| `native` | Use the browser native image lazy loading |
| `data-src` | Use a lazy loading library |
| `false` | Disable image lazy loading |

## Native Browser Support

When you set image lazy loading to `native`, Artalk adds `loading="lazy"` to each image tag:

```html
<img src="1.png" loading="lazy" />
```

This option needs no extra libraries or code. However, some browsers do not support this attribute or apply different loading rules. For more details, see [MDN - Lazy Loading](https://developer.mozilla.org/en-US/docs/Web/Performance/Lazy_loading).

## Lazy Loading Library

A lazy loading library gives consistent behavior across browsers and supports extra features, for example loading animations. If your blog theme includes a lazy loading library, you can reuse it with Artalk.

When you set image lazy loading to `data-src`, Artalk adds `class="lazyload"` and `data-src` to each image tag:

```html
<img data-src="1.png" class="lazyload" />
```

Add an image lazy loading library such as [vanilla-lazyload](https://github.com/verlok/vanilla-lazyload) to the `<head>` of your page:

```html
<script src="https://unpkg.com/vanilla-lazyload/dist/lazyload.iife.min.js"></script>
```

Before you initialize Artalk, add a listener that calls `update` when the comment list loads:

```js
// Initialize the image lazy loading library
const lazyLoadInstance = new LazyLoad({
  elements_selector: '.lazyload',
  threshold: 0,
})

// Listen to Artalk events
Artalk.use((ctx) => {
  ctx.on('list-loaded', () => lazyLoadInstance.update())
})

// Initialize Artalk
const artalk = Artalk.init({ /* ... */ })
```

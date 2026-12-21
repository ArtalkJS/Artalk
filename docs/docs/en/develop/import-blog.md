# Blog Integration

## General Method

<<< @/code/quick-start/cdn.html

### When to execute `Artalk.init({})`?

- You can include JS and CSS resources anywhere on the page. Make sure that you include the JS file before you run `Artalk.init({})`.
- Make sure that `<div id="artalk"></div>` exists in the page before you run `Artalk.init({ el: '#artalk' })`.

## Hugo

Create the template file `/themes/YOUR_THEME/layouts/partials/comment/artalk.html`:

<!-- prettier-ignore-start -->

```html
<link href="/lib/artalk/Artalk.css" rel="stylesheet" />
<script src="/lib/artalk/Artalk.js"></script>

<!-- Artalk -->
<div id="Comments"></div>

<script>
  Artalk.init({
    el: '#Comments',
    pageKey: '{{ .Permalink }}',
    pageTitle: '{{ .Title }}',
    server: '{{ $.Site.Params.artalk.server }}',
    site: '{{ $.Site.Params.artalk.site }}',
    // ...your additional configuration
  })
</script>
```

<!-- prettier-ignore-end -->

Add this code to your article template `/themes/YOUR_THEME/layouts/_default/single.html`:

```html
<div class="article-comments">{{- partial "comment/artalk" . -}}</div>
```

Edit the Hugo configuration file:

::: code-group

```toml [config.toml]
[params.artalk]
server = 'https://artalk.example.org'
site = 'Your Site Name'
```

```yaml [config.yaml]
params:
  artalk:
    server: 'https://artalk.example.org'
    site: 'Your Site Name'
```

:::

## Hexo

Create `/themes/YOUR_THEME/layout/comment/artalk.ejs`:

```html
<link href="/lib/artalk/Artalk.css" rel="stylesheet" />
<script src="/lib/artalk/Artalk.js"></script>

<div id="Comments"></div>

<script>
  var artalk = Artalk.init({
    el: '#Comments',
    pageKey: '<%= page.permalink %>',
    pageTitle: '<%= page.title %>',
    server: '<%= theme.comment.artalk.server %>',
    site: '<%= theme.comment.artalk.site %>',
  })
</script>
```

Edit the article template file, for example `/themes/YOUR_THEME/layout/post.ejs`:

```html
<div class="article-comments"><%- partial('comment/artalk') %></div>
```

Edit the theme configuration `/themes/YOUR_THEME/_config.yml`:

```yaml
comment:
  artalk:
    site: 'Your Site Name'
    server: 'https://artalk.example.org'
```

::: tip

For the NexT theme, you can install the [Artalk plugin for Hexo NexT theme](https://github.com/leirock/hexo-next-artalk).

:::

## VitePress

See [docs/.vitepress](https://github.com/ArtalkJS/Artalk/tree/master/docs/docs/.vitepress):

- Edit `config.ts` to include CSS resources.
- Create the `theme/Artalk.vue` component.
- Register the component in `theme/index.ts`.
- Use the component in `theme/Layout.vue`.

Sample code: [docs/.vitepress/theme/Artalk.vue](https://github.com/ArtalkJS/Artalk/blob/master/docs/docs/.vitepress/theme/Artalk.vue)

## VuePress

To be added.

::: tip

See [Framework Integration](./import-framework.md).

:::

## Typecho

Edit the theme article template file, for example `post.php`:

```php
<!-- CSS -->
<link href="/lib/artalk/Artalk.css" rel="stylesheet">

<!-- JS -->
<script src="/lib/artalk/Artalk.js"></script>

<!-- Artalk -->
<div id="Comments"></div>
<script>
 Artalk.init({
   el:        '#Comments',
   pageKey:   '<?php $this->permalink() ?>',
   pageTitle: '<?php $this->title() ?>',
   server:    '<Server Address>',
   site:      '<?php $this->options->title() ?>',
   // ...your additional configuration
 })
</script>
```

## WordPress

Edit the theme article template file, for example `single.php`:

```php
<!-- CSS -->
<link href="/lib/artalk/Artalk.css" rel="stylesheet">

<!-- JS -->
<script src="/lib/artalk/Artalk.js"></script>

<!-- Artalk -->
<div id="Comments"></div>
<script>
 Artalk.init({
   el:        '#Comments',
   pageKey:   '<?= addslashes(get_permalink()) ?>',
   pageTitle: '<?= addslashes(get_the_title()) ?>',
   server:    '<Server Address>',
   site:      '<?= addslashes(get_bloginfo('name')) ?>',
   // ...your additional configuration
 })
</script>
```

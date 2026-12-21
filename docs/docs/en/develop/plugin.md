# Plugin Development

## Developing with Vite

We provide an integrated Vite plugin to build Artalk plugins with default Vite configuration.

Reference documentation: [@artalk/plugin-kit](https://github.com/ArtalkJS/Artalk/blob/master/ui/plugin-kit/README.md).

You can also fork the template repository to build your plugins: [artalk-plugin-sample](https://github.com/ArtalkJS/artalk-plugin-sample).

With Vite and the client ecosystem, you can build Artalk plugins with any framework you prefer, such as Vue, React, Svelte, or SolidJS.

## `Artalk.use`

Extend Artalk features with `Artalk.use`.

```js
import Artalk from 'artalk'

Artalk.use((ctx) => {
  ctx.on('list-loaded', () => {
    console.log('Comment list loaded')
    ctx.getCommentNodes().forEach((node) => {
      node.getEl().style.background = 'red'
    })
  })
})

Artalk.use((ctx) => {
  let el = null

  ctx.on('mounted', () => {
    el = document.createElement('div')
    document.body.appendChild(el)
    console.log('Artalk instance mounted')
  })

  ctx.on('unmounted', () => {
    el.remove()
    console.log('Artalk instance unmounted')
  })
})

const artalk = Artalk.init({ ... })
```

Keep these rules in mind:

- Call `Artalk.use` before `Artalk.init` so the plugin takes effect.
- Do not rely on plugin load order. Listen for events to run plugin logic.
- Artalk triggers the `created` event after all plugins load.
- Artalk triggers the `mounted` event after plugins and configuration load.
- Artalk triggers the `unmounted` event when the Artalk instance is destroyed.
- Artalk triggers the `updated` event when the configuration changes.

Inside the `Artalk.use` callback, you can access the Artalk Context object through `ctx`.

### Configurable Plugin Options

In TypeScript, you can define a plugin with options using `ArtalkPlugin<T>`.

```ts
export interface DemoPluginOptions {
  foo?: string
}

export const ArtalkDemoPlugin: ArtalkPlugin<DemoPluginOptions> = (ctx, options = {}) => {
  console.log(options.foo)
}
```

Pass options when you call `Artalk.use`:

```ts
import { ArtalkDemoPlugin } from 'artalk-plugin-demo'

Artalk.use(ArtalkDemoPlugin, { foo: 'bar' })
```

## Context API

The Context object contains Artalk contextual information.

| Member                | Description           |
| --------------------- | --------------------- |
| `ctx.getEl`           | Get container element |
| `ctx.getConf`         | Get configuration     |
| `ctx.updateConf`      | Update configuration  |
| `ctx.watchConf`       | Watch configuration   |
| `ctx.setDarkMode`     | Set Dark Mode         |
| `ctx.getApi`          | Get API client object |
| --                    | --                    |
| `ctx.fetch`           | Fetch comment data    |
| `ctx.reload`          | Reload comment list   |
| `ctx.getComments`     | Get all comment data  |
| `ctx.getCommentNodes` | Get all comment nodes |
| --                    | --                    |
| `ctx.on`              | Add event listener    |
| `ctx.off`             | Remove event listener |
| `ctx.trigger`         | Trigger event         |
| --                    | --                    |
| `ctx.get`             | Get dependency        |
| `ctx.inject`          | Inject dependency     |

::: warning
The Context API is unstable and can change. Read the CHANGELOG when you upgrade.
:::

Reference: [@artalk/src/types/context.ts](https://github.com/ArtalkJS/Artalk/blob/master/ui/artalk/src/types/context.ts)

Artalk includes full TypeScript type definitions. You can explore the API with editor autocompletion.

## Sample Plugins

These are externally maintained Artalk plugins:

| Plugin                                                                                       | Description           |
| -------------------------------------------------------------------------------------------- | --------------------- |
| [artalk-plugin-sample](https://github.com/ArtalkJS/artalk-plugin-sample)                     | Sample Plugin         |
| [@artalk/plugin-katex](https://github.com/ArtalkJS/Artalk/tree/master/ui/plugin-katex)       | LaTeX Formula Plugin  |
| [@artalk/plugin-auth](https://github.com/ArtalkJS/Artalk/tree/master/ui/plugin-auth)         | Auth Plugin (SolidJS) |
| [@artalk/plugin-lightbox](https://github.com/ArtalkJS/Artalk/tree/master/ui/plugin-lightbox) | Basic Image Lightbox  |

Artalk also includes built-in plugins that you can read as examples:

[@ArtalkJS/Artalk - src/plugins](https://github.com/ArtalkJS/Artalk/tree/master/ui/artalk/src/plugins)

## Server Plugin Development

To be added.

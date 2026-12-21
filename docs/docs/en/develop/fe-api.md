# Client API

This page lists the main Artalk client APIs for controlling an Artalk instance in client code.

For complete API details, read the [TypeDoc documentation](https://artalk.js.org/typedoc/).

## Install Dependencies

Use your preferred package manager to install Artalk:

```bash
pnpm add artalk
# or using npm
npm install artalk
```

## Create Instance `init`

Call `Artalk.init` to create and return an Artalk instance for later operations.

<!-- prettier-ignore-start -->

```js
import Artalk from 'artalk'

const artalk = Artalk.init({
  el:        '#Comments',
  pageKey:   '/post/1',
  pageTitle: 'About Introducing Artalk',
  server:    'http://your_domain:8080',
  site:      'Artalk Blog',
})
```

<!-- prettier-ignore-end -->

This function sends asynchronous requests to the Artalk server to:

1. Fetch client configuration.
2. Fetch the comment list.

Artalk triggers the `mounted` event after it loads the configuration and plugins.

Artalk triggers the `list-loaded` event after it loads the comment list.

> Note: The server can override the client UI configuration. See [UI Configuration](../guide/frontend/config.md).

## Release Resources `destroy`

Destroy the Artalk instance to release resources.

```js
const artalk = Artalk.init({ ... })

artalk.destroy()
```

This function triggers the `unmounted` event. It removes the DOM nodes that Artalk mounted and removes Artalk event listeners. After this function completes, you cannot use the Artalk instance again.

In frameworks such as Vue or React, call this function when the component unmounts to prevent memory leaks:

```ts
import { onUnmounted } from 'vue'

onUnmounted(() => {
  artalk.destroy()
})
```

## Update Configuration `update`

Modify the current Artalk configuration.

```js
const artalk = Artalk.init({ ... })

artalk.update({
  // new configuration...
})
```

This function triggers the `updated` event.

Updating the configuration does not refresh the comment list automatically. Call `artalk.reload()` if you need to refresh the list.

This function is an instance method, not a global function.

Client configuration reference: [Client Configuration](../guide/frontend/config.md)

## Reload `reload`

Reload the Artalk comment list from the Artalk server.

```js
const artalk = Artalk.init({ ... })

artalk.reload()
```

Artalk triggers the `list-load` event before it loads the list. It triggers the `list-loaded` event after loading completes.

## Listen to Events `on`

Add an Artalk event listener.

```js
const artalk = Artalk.init({ ... })

artalk.on('list-loaded', (comments) => {
  // 'comments' contains all comments on the current page (not just the comments fetched in this request)
  console.log('Comments have been loaded: ', comments)
})
```

See [Client Events](./event.md).

## Remove Event Listeners `off`

Remove an Artalk event listener.

```js
const artalk = Artalk.init({ ... })

const handler = () => {
  alert('Comments have been loaded')
}

artalk.on('list-loaded', handler)
artalk.off('list-loaded', handler)
```

## Trigger Events `trigger`

Trigger an Artalk event.

```js
const artalk = Artalk.init({ ... })

artalk.trigger('list-loaded', [...])
```

## Load Plugins `use`

Load plugins with `Artalk.use`. This function is a global function, not an instance method. Plugins loaded with `Artalk.use` apply to all Artalk instances.

```js
import Artalk from 'artalk'

Artalk.use((ctx) => {
  ctx.editor.setContent("Hello World")
})

const artalk = Artalk.init({ ... })
```

See [Plugin Development](./plugin.md).

## Dark Mode `setDarkMode`

Toggle Dark Mode. You can call this function with your blog theme, for example when a user clicks a Dark Mode toggle button.

```js
const artalk = Artalk.init({ ... })

artalk.setDarkMode(true)
```

You can also set the initial Dark Mode state by passing the `darkMode` parameter to `Artalk.init`.

```js
const artalk = Artalk.init({
  // ...other configurations
  darkMode: 'auto',
})
```

## View Count Widget `loadCountWidget`

See [Page Views](../guide/frontend/pv.md).

## Get Configuration `getConf`

Get the current Artalk configuration.

```js
const artalk = Artalk.init({ ... })

const conf = artalk.getConf()
```

## Get Mounted Element `getEl`

Get the DOM element where Artalk is mounted.

```js
const artalk = Artalk.init({ ... })

const el = artalk.getEl()
```

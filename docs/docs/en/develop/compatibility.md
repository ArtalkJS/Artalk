# Compatibility

## Browser Compatibility

Artalk builds the client production code with esbuild and targets `es2015`. The build only transpiles syntax to match the `es2015` standard. It does not handle API compatibility and does not include polyfills.

If your project must support older browsers and devices, include global polyfills in your bundled application. We recommend [Polyfill.io](https://polyfill.io/), which returns the required polyfills based on the user's User-Agent. You can also add polyfills manually with [core-js](https://github.com/zloirock/core-js) or [Babel](https://babeljs.io/).

Artalk uses these modern browser features:

- [All ECMAScript 2015 (ES6) features](https://compat-table.github.io/compat-table/es6/)
- [Fetch](https://developer.mozilla.org/en-US/docs/Web/API/Fetch_API)
- [AbortController](https://developer.mozilla.org/en-US/docs/Web/API/AbortController)
- [Intersection Observer](https://developer.mozilla.org/en-US/docs/Web/API/Intersection_Observer_API)

## Server Compatibility

The Artalk server uses Go and supports Linux, Windows, and macOS. You can view the current Go version for Artalk in [go.mod](https://github.com/ArtalkJS/Artalk/blob/master/go.mod#L3). For the minimum operating system requirements for Go, read the [Go Wiki](https://go.dev/wiki/MinimumRequirements).

# ArtalkLite

ArtalkLite is a smaller build of the Artalk client with these differences from the standard build:

- Smaller bundle with zero third-party dependencies, rendering comments as plain text only (no Markdown parsing).
- Removes emoticons, image upload, editor preview, and User-Agent badges, with voting disabled by default.

ArtalkLite ships alongside the standard build. To load it from a CDN, change the filename in the CDN URL to `ArtalkLite`:

```
https://unpkg.com/artalk@:ArtalkVersion:/dist/ArtalkLite.js
```

```
https://unpkg.com/artalk@:ArtalkVersion:/dist/ArtalkLite.css
```

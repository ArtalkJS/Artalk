# Deployment

This guide explains how to deploy the Artalk server and add the Artalk client to your website or blog.

## Docker

Use Docker for the fastest deployment of the Artalk server and client.

### Launch Server

1. Install [Docker Engine](https://docs.docker.com/engine/install/) on your host.
2. Create a working directory on the host.
3. Run this command to start the Artalk container in the background:

```bash
docker run -d \
    --name artalk \
    -p 8080:23366 \
    -v $(pwd)/data:/data \
    -e "TZ=America/New_York" \
    -e "ATK_LOCALE=en" \
    -e "ATK_SITE_DEFAULT=Artalk Blog" \
    -e "ATK_SITE_URL=https://example.com" \
    artalk/artalk-go
```

If you prefer Docker Compose, read [Docker Compose](#docker-compose).

4. Create an admin account inside the container:

```bash
docker exec -it artalk artalk admin
```

5. Open `http://artalk.example.com:8080` in your browser to sign in to the Artalk Dashboard.

### Integrate Client

The Artalk server serves the client JS and CSS files directly. Add them to your webpage and initialize Artalk:

```html
<!-- CSS -->
<link href="http://artalk.example.com:8080/dist/Artalk.css" rel="stylesheet" />

<!-- JS -->
<script src="http://artalk.example.com:8080/dist/Artalk.js"></script>

<!-- Artalk -->
<div id="Comments"></div>
<script>
Artalk.init({
  el:        '#Comments',                       // Selector of the container element
  pageKey:   '/post/1',                         // Permalink of the page
  pageTitle: 'About Artalk',                    // Page title (leave blank to auto-detect)
  server:    'http://artalk.example.com:8080',  // Artalk server URL
  site:      'Artalk Blog',                     // Site name
})
</script>
```

Enter your admin username and email in the comment box. A Dashboard button appears at the bottom right of the comment box.

In the Dashboard, you can [configure Artalk](./backend/config.md) or [migrate comments from another system](./transfer.md).

## Binary

1. Download the archive for your OS and CPU architecture from [GitHub Releases](https://github.com/ArtalkJS/Artalk/releases).
2. Extract the archive with `tar -zxvf artalk_version_system_architecture.tar.gz`.
3. Start the Artalk server with `./artalk server`.
4. Add and initialize the Artalk client on your webpage:

   ```js
   Artalk.init({ server: 'http://artalk.example.com:23366' })
   ```

For production setups, read these guides:

- [Daemon (Systemd, Supervisor)](./backend/daemon.md)
- [Reverse Proxy (Caddy, Nginx, Apache)](./backend/reverse-proxy.md)
- [Build from Source](https://github.com/ArtalkJS/Artalk/blob/master/CONTRIBUTING.md)

## Go Install

If the Go toolchain is installed on your host, compile and install the latest Artalk server:

```bash
go install github.com/artalkjs/artalk/v2@latest
```

Start the server:

```bash
artalk server
```

Then follow [Integrate Client](#integrate-client) to add the client to your site.

## Linux Distributions

Fedora (Copr):

```bash
dnf install 'dnf-command(copr)'
dnf copr enable @artalk/artalk
dnf install artalk
```

Arch Linux (AUR):

```bash
paru -S artalk
```

NixOS:

```bash
nix-env -iA nixpkgs.artalk
```

Termux:

```bash
pkg install artalk
```

[![Packaging status](https://repology.org/badge/vertical-allrepos/artalk.svg)](https://repology.org/project/artalk/versions)

[![Copr status](https://img.shields.io/badge/dynamic/json?color=blue&label=Fedora%20Copr&query=builds.latest.source_package.version&url=https%3A%2F%2Fcopr.fedorainfracloud.org%2Fapi_3%2Fpackage%3Fownername%3D%40artalk%26projectname%3Dartalk%26packagename%3Dartalk%26with_latest_build%3DTrue)](https://copr.fedorainfracloud.org/coprs/g/artalk/artalk/)

## Docker Compose

1. Create a working directory on your host.
2. Create a `docker-compose.yml` file with this content:

```yaml
version: '3.8'
services:
  artalk:
    container_name: artalk
    image: artalk/artalk-go
    restart: unless-stopped
    ports:
      - 8080:23366
    volumes:
      - ./data:/data
    environment:
      - TZ=America/New_York
      - ATK_LOCALE=en
      - ATK_SITE_DEFAULT=Artalk Blog
      - ATK_SITE_URL=https://your_domain
```

3. Start the container:

```bash
docker-compose up -d
```

Then follow [Integrate Client](#integrate-client) to add the client to your site.

::: details Common Compose Commands

```bash
docker-compose restart  # Restart the container
docker-compose stop     # Stop the container
docker-compose down     # Remove the container
docker-compose pull     # Update the image
docker-compose exec artalk bash # Open a shell inside the container
```

:::

For more details, read [Docker](./backend/docker.md) and [Environment Variables](./env.md).

## Client

If you use a frontend build tool or a Node.js web project, install the Artalk client as a package.

### Client Installation

Install `artalk` with your package manager:

::: code-group

```sh [npm]
npm install artalk
```

```sh [yarn]
yarn add artalk
```

```sh [pnpm]
pnpm add artalk
```

```sh [bun]
bun add artalk
```

:::

You can also load the client from a [CDN](#client-cdn-resources).

### Client Usage

Import the styles and script in your project:

```js
import 'artalk/Artalk.css'
import Artalk from 'artalk'

const artalk = Artalk.init({
  el:        document.querySelector('#Comments'), // Container element
  pageKey:   '/post/1',                           // Permalink of the page
  pageTitle: 'About Artalk',                      // Page title
  server:    'http://artalk.example.com:8080',    // Artalk server URL
  site:      'Artalk Blog',                       // Site name
})
```

For integration details, read these references:

- [Blog Integration](../develop/import-blog.md)
- [Framework Integration](../develop/import-framework.md)
- [Client API](../develop/fe-api.md)
- [Client Configuration](./frontend/config.md)

### Client CDN Resources

Modern browsers support [ES modules](https://developer.mozilla.org/en-US/docs/Web/JavaScript/Guide/Modules). Load Artalk from [esm.sh](https://esm.sh) or [esm.run](https://esm.run), or use a classic script tag:

::: code-group

```html [ES Module]
<body>
  <div id="Comments"></div>

  <script type="module">
    import Artalk from 'https://esm.sh/artalk@:ArtalkVersion:'

    Artalk.init({
      el: '#Comments',
    })
  </script>
</body>
```

```html [Legacy]
<body>
  <div id="Comments"></div>

  <script src="https://cdnjs.cloudflare.com/ajax/libs/artalk/:ArtalkVersion:/Artalk.js"></script>
  <script>
    Artalk.init({
      el: '#Comments',
    })
  </script>
</body>
```

:::

Include the CSS file in your page head:

```html
<link rel="stylesheet" href="https://cdnjs.cloudflare.com/ajax/libs/artalk/:ArtalkVersion:/Artalk.css">
```

::: tip Latest Artalk Version

The latest Artalk client version is `:ArtalkVersion:`.

To upgrade the client, replace the version number in the URL.
:::

The Artalk server embeds matching client files. If you use a public CDN, make sure that the client version matches your Artalk server version.

::: details Alternative CDNs

CDNJS:

```
https://cdnjs.cloudflare.com/ajax/libs/artalk/:ArtalkVersion:/Artalk.js
```

```
https://cdnjs.cloudflare.com/ajax/libs/artalk/:ArtalkVersion:/Artalk.css
```

jsDelivr:

```
https://cdn.jsdelivr.net/npm/artalk@:ArtalkVersion:/dist/Artalk.js
```

```
https://cdn.jsdelivr.net/npm/artalk@:ArtalkVersion:/dist/Artalk.css
```

UNPKG:

```
https://unpkg.com/artalk@:ArtalkVersion:/dist/Artalk.js
```

```
https://unpkg.com/artalk@:ArtalkVersion:/dist/Artalk.css
```

:::

## Data Migration

To import comments from another comment system, read [Data Migration](./transfer.md).

## ArtalkLite

ArtalkLite is a smaller build of the Artalk client with core comment features only. Read [ArtalkLite](./frontend/artalk-lite.md).

## Development Environment

To set up a local development environment, read the [Contributing Guide](https://github.com/ArtalkJS/Artalk/blob/master/CONTRIBUTING.md).

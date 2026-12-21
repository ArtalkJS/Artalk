# Reverse Proxy

## Caddy

Edit `/etc/caddy/Caddyfile`:

```nginx
artalk.your_domain.com {
  tls /etc/caddy/ssl/cert.pem /etc/caddy/ssl/cert.key

  reverse_proxy http://localhost:23366 {
    header_up X-Forwarded-For {header.X-Forwarded-For}
  }
}
```

Reload Caddy:

```sh
sudo systemctl reload caddy
```

## Nginx

This example uses Ubuntu 20.04 with these values:

- Public domain: `artalk.your_domain.com`
- Local Artalk server address: `http://localhost:23366`

1. Create a site configuration file:

```bash
sudo vim /etc/nginx/sites-available/artalk.your_domain.com
```

2. Add this reverse proxy configuration:

```nginx
server {
  listen 80;
  listen [::]:80;

  server_name artalk.your_domain.com;

  location / {
    proxy_redirect off;
    proxy_set_header Host $host;
    proxy_set_header X-Real-IP $remote_addr;
    proxy_set_header X-Forwarded-For $proxy_add_x_forwarded_for;
    proxy_pass http://localhost:23366/;
  }
}
```

3. Enable the site with a symbolic link:

```bash
sudo ln -s /etc/nginx/sites-available/artalk.your_domain.com /etc/nginx/sites-enabled/
```

4. Make sure that the Nginx configuration is valid:

```bash
sudo nginx -t
```

5. If the test passes, restart Nginx:

```bash
sudo systemctl restart nginx
```

6. Set the Artalk client to use your domain:

```js
Artalk.init({ server: 'http://artalk.your_domain.com' })
```

::: tip
You can add HTTPS and a CDN in front of the reverse proxy.

Make sure that Nginx has permission to read the configuration file and can reach the Artalk server address. If Artalk runs in Docker, make sure that the mapped IP and port are reachable from Nginx.
:::

## Apache

Enable the `mod_proxy.c` module, then add this virtual host configuration:

```apache
<VirtualHost *:80>
    ServerName your_domain.xxx
    ServerAlias

    RewriteEngine On
    RewriteCond %{QUERY_STRING} transport=polling         [NC]
    RewriteRule /(.*)           http://localhost:23366/$1 [P]

    <IfModule mod_proxy.c>
        ProxyRequests Off
        SSLProxyEngine on
        ProxyPass / http://localhost:23366/
        ProxyPassReverse / http://localhost:23366/
    </IfModule>
</VirtualHost>
```

## BT Panel

1. Create a website in BT Panel, for example `artalk.your_domain.com`, and click Settings:

![](/images/baota-proxy/1.png)

2. Open the Reverse Proxy tab and click Add Reverse Proxy.
3. Set Target URL to `http://localhost:<port>` (matching your Artalk port) and set Send Domain to `$host`:

![](/images/baota-proxy/2.png)

## Real Client IP Address

When Artalk runs behind a reverse proxy, configure proxy headers so that Artalk records the real visitor IP address. Read [IP Region](../frontend/ip-region.md#obtaining-the-correct-ip-address) for setup details.

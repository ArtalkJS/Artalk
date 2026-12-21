# Image Upload

Artalk supports image uploads with file size limits and rate limits. You can store images locally on the server or upload them to an external image host with UpGit.

You can edit this configuration in [Dashboard Settings](../frontend/sidebar.md#settings), in the [configuration file](./config.md), or with [environment variables](../env.md#image-upload).

## Configuration File

Full `img_upload` configuration:

```yaml
# Image Upload
img_upload:
  enabled: true # Enable image uploads
  path: ./data/artalk-img/ # Local storage directory
  max_size: 5 # Maximum file size in MB
  public_path: null # Base URL for image links (defaults to "/static/images/")
  # Upload images to GitHub or an image host with UpGit
  upgit:
    enabled: false # Enable UpGit
    exec: upgit -c <upgit configuration file path> -t /artalk-img
    del_local: true # Delete the local image after upload
```

## Upload to Image Hosts with UpGit

[UpGit](https://github.com/pluveto/upgit) uploads images to GitHub, Gitee, Tencent Cloud COS, Qiniu Cloud, Upyun, SM.MS, and other hosts.

1. Download UpGit and configure your target image host by following the [UpGit README](https://github.com/pluveto/upgit).
2. Add the UpGit binary directory to `PATH` in `~/.bashrc`, or move the binary into `/usr/bin`:

```bash
export PATH=$PATH:/path/to/upgit
```

3. Set the UpGit command options in `img_upload.upgit`:

```yaml
upgit:
  enabled: true # Enable UpGit
  exec: upgit -c <upgit configuration file path> -t /artalk-img
  del_local: true # Delete the local image after upload
```

::: warning Security Change in v2.8.4
Place `upgit` in `PATH` before starting Artalk. Starting in `v2.8.4`, Artalk rejects custom executable paths in `exec` for security.
:::

### Mount UpGit in Docker

If you run Artalk with Docker, mount the `upgit` binary into the container:

```bash
docker run -d --name artalk -v /path/to/upgit:/usr/bin/upgit -v /path/to/artalk:/app/data -p 8080:23366 artalk
```

## Upload Rate Limit

Image uploads share the rate limit configured under `captcha`. When a visitor exceeds the limit, Artalk shows a CAPTCHA challenge.

Read [CAPTCHA](./captcha.md) for details.

## Path

`img_upload.path` sets the local directory where the Artalk server saves uploaded images. Artalk serves this directory at:

```
http://<server address>/static/images/
```

## Public Path

`img_upload.public_path` defaults to `/static/images/`.

If `public_path` is a relative path such as `/static/images/`, the Artalk client renders image URLs relative to `conf.server`:

```html
<img src="http://<server address>/static/images/1.png" />
```

If `public_path` is a full URL such as `https://cdn.github.com/img/`, the Artalk client uses that URL directly:

```html
<img src="https://cdn.github.com/img/1.png" />
```

Use a full URL when you serve uploaded images from a CDN or behind a load balancer.

## Custom Client Upload Handler

Set the `imgUploader` option in the Artalk client to send image uploads to your own API:

```js
Artalk.init({
  imgUploader: async (file) => {
    const form = new FormData()
    form.set('file', file)

    const imgUrl = await fetch('https://api.example.org/upload', {
      method: 'POST',
      body: form,
    })

    return imgUrl
  },
})
```

Read [Client Configuration](../frontend/config.md#imguploader) for details.

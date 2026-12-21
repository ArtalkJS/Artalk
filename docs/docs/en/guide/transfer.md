# Data Migration

## Data Bundle

Artrans (Art + Ran) is the standard format that Artalk uses to import, export, and back up comments.

::: details Artran Format Definition

Each comment object is an Artran. A JSON array of comment objects is Artrans.

```json
{
  "id": "123",
  "rid": "233",
  "content": "Hello Artalk",
  "ua": "Artalk/6.6",
  "ip": "233.233.233.233",
  "created_at": "2021-10-28 20:50:15 +0800",
  "updated_at": "2021-10-28 20:50:15 +0800",
  "is_collapsed": "false",
  "is_pending": "false",
  "vote_up": "666",
  "vote_down": "0",
  "nick": "qwqcode",
  "email": "qwqcode@github.com",
  "link": "https://qwqaq.com",
  "password": "",
  "badge_name": "Admin",
  "badge_color": "#FF716D",
  "page_key": "https://artalk.js.org/guide/transfer.html",
  "page_title": "Data Migration",
  "page_admin_only": "false",
  "site_name": "Artalk",
  "site_urls": "http://localhost:3000/demo/,https://artalk.js.org"
}
```

:::

## Conversion Tool

Use this tool to convert comments from other comment systems into Artrans format before importing them into Artalk. [Open in a new window](https://artransfer.netlify.app)

<Artransfer />

::: tip

The sections below explain how to export source data from each system. If you find a problem, open an [issue](https://github.com/ArtalkJS/Artransfer/issues).

:::

## Data Import

You can import `.artrans` files into Artalk in two ways:

- In the [Dashboard](./frontend/sidebar.md#dashboard), open the Migration tab and follow the on-screen prompts.
- From the command line, follow [Command Line Import](#command-line-import).

## Obtaining Source Data

### Typecho

Option 1: Export with the Typecho plugin.

1. Download the [ArtransExporter plugin](https://github.com/ArtalkJS/Artrans-Typecho/releases/download/v1.0.0/ArtransExporter.zip) and extract it to `/usr/plugins/` in your Typecho directory.
2. Open the Typecho admin panel, go to Console > Plugins, and enable `ArtransExporter`.
3. Go to Console > Export Comments (Artrans) to export all comments in Artrans format.

Option 2: Export directly from the database.

If your Typecho site is offline and you still have the database, use `Artransfer-CLI` to connect to the database directly.

1. Download and extract [Artransfer-CLI](https://github.com/ArtalkJS/Artransfer-CLI/releases).
2. Run this command with your database details:

```sh
./artransfer typecho \
    --db="mysql" \
    --host="localhost" \
    --port="3306" \
    --user="root" \
    --password="123456" \
    --name="typecho_database_name"
```

The command creates an `.artrans` file in the current directory:

```sh
> ls
typecho-20220424-202246.artrans
```

`Artransfer-CLI` supports multiple database engines. See the [Artransfer-CLI repository](https://github.com/ArtalkJS/Artransfer-CLI) for details.

### WordPress

Open the WordPress admin panel, go to Tools > Export, select All Content, and export the file. Convert the exported file with the [conversion tool](#conversion-tool).

![](/images/transfer/wordpress.png)

### Valine

Open the [LeanCloud Console](https://console.leancloud.cn/) and export your comment table as a JSON file. Convert the file with the [conversion tool](#conversion-tool).

![](/images/transfer/leancloud.png)

### Waline

If your Waline instance uses LeanCloud, follow the Valine steps above.

If you self-host Waline with your own database, use [Artransfer-CLI](https://github.com/ArtalkJS/Artransfer-CLI/releases) to export directly:

```bash
./artransfer waline \
    --db="mysql" \
    --host="localhost" \
    --port="3306" \
    --user="root" \
    --password="123456" \
    --name="waline_database_name" \
    --table-prefix="wl_"
```

After the command creates the `.artrans` file, follow [Data Import](#data-import).

`Artransfer-CLI` supports multiple database engines. See the [Artransfer-CLI repository](https://github.com/ArtalkJS/Artransfer-CLI) for details.

### Disqus

Open [Disqus Admin](https://disqus.com/admin), go to Moderation > Export, and start an export. Disqus sends a `.gz` archive to your email. Extract the `.xml` file from the archive and convert it with the [conversion tool](#conversion-tool).

![](/images/transfer/disqus.png)

### Commento

Open the Commento admin panel, go to General > Export, and download the JSON file. Convert the file with the [conversion tool](#conversion-tool).

![](/images/transfer/commento.png)

### Twikoo

Open the Twikoo admin panel and export the JSON file from the Export section. Convert the file with the [conversion tool](#conversion-tool).

![](/images/transfer/twikoo-control.png)

If your Twikoo instance runs on Tencent CloudBase, you can also export the comment JSON file from the [Tencent Cloud Console](https://console.cloud.tencent.com/tcb).

<img src="/images/transfer/tencent-tcb.png" style="max-width: 480px;">

### Artalk v1 (PHP Server)

[Artalk v1](https://github.com/ArtalkJS/ArtalkPHP) is the legacy PHP server. Artalk v2 uses Go and a redesigned database schema. Convert your v1 data file with the [conversion tool](#conversion-tool) before importing into v2.

The v1 data file is located at `/data/comments.data.json`.

## Command Line Import

Run `artalk import -h` to print the command help.

```bash
./artalk import [parameters...] [filename]
```

Pass import parameters as JSON with the `-p` flag:

```bash
./artalk import -p '{ "target_site_name": "Site", "target_site_url": "https://xx.com", "json_file": "", "url_resolver": true }' ./artrans.json
```

If you import from the Dashboard, enter the same JSON in the payload box:

```json
{
  "target_site_name": "Site",
  "target_site_url": "https://xx.com",
  "json_file": "path on the server",
  "url_resolver": true
}
```

Import parameters:

| Parameter | Type | Description |
| :--: | --- | --- |
| `target_site_name` | String | Name of the target site |
| `target_site_url` | String | Base URL of the target site |
| `url_resolver` | Boolean | Off by default. Combines `target_site_url` with each comment's `page_key` to build full URLs |
| `url_keep_domain` | Boolean | Off by default. Keeps the domain in `pageKey` when enabled, or strips the domain when disabled. Enabled automatically when `url_resolver` is `true` |
| `json_file` | String | Path to the JSON data file on the server |
| `json_data` | String | Raw JSON string to import |
| `assumeyes` | Boolean | Runs the import without asking for `y/n` confirmation |

## Data Backup

Open the Migration tab in the [Dashboard](./frontend/sidebar.md#dashboard) to export all comments in Artrans format.

### Command Line Backup

- Export comments: `artalk export ./artrans`
- Import comments: `artalk import ./artrans`

### Advanced Usage

Run `artalk export` without a filename to write Artrans JSON to standard output. You can pipe or redirect the output, for example to back up over SSH:

```bash
artalk export | gzip -9 | ssh username@remote_ip "cat > ~/backup/artrans.gz"
```

## Unsupported Systems

Artalk supports migration from Typecho, WordPress, Valine, Waline, Disqus, Commento, and Twikoo.

If your comment system is not listed, you can build a converter using the Artrans format above. Submit your converter to the [Artransfer repository](https://github.com/ArtalkJS/Artransfer) to share it with other users.

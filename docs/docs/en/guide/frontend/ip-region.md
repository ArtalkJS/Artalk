# IP Region

Artalk can display the geographic region of each commenter IP address. You can set the display precision to country, province, or city.

This feature is disabled by default. Enable it in the Artalk Dashboard `Settings`.

## IP Region Database

Artalk supports two database formats. Choose one format. Existing configurations and database files continue to work.

### qqwry standard edition (`.ipdb`, recommended)

The standard edition of [metowolf/qqwry.ipdb](https://github.com/metowolf/qqwry.ipdb) provides Chinese country, province, and city fields. One file supports both IPv4 and IPv6.

- [Download standard edition](https://cdn.jsdelivr.net/npm/qqwry.ipdb/qqwry.ipdb) / [Alternative download](https://unpkg.com/qqwry.ipdb/qqwry.ipdb)

Save the file as `./data/qqwry.ipdb`, and set `ip_region.db_path` to that path. Keep the `.ipdb` extension so Artalk selects the IPDB reader automatically. Do not use `qqwry.raw.ipdb` because it lacks the separate province and city fields that precision levels need.

The IPDB reader loads the full file into memory on the first query and reuses it for later queries, regardless of `cache.enabled`. After you replace an IPDB file, restart Artalk to load the new data.

### ip2region (`.xdb`)

- [GitHub Download (IPv4)](https://github.com/lionsoul2014/ip2region/raw/master/data/ip2region_v4.xdb) / [Mirror Download](https://gh-proxy.com/?q=https%3A%2F%2Fgithub.com%2Flionsoul2014%2Fip2region%2Fblob%2Fmaster%2Fdata%2Fip2region_v4.xdb) (recommended within China)

After you download the file, place it in `./data/` and name it `ip2region.xdb`.

Artalk supports both the legacy (`country|area|province|city|ISP`) and current (`country|province|city|ISP|country code`) upstream ip2region data layouts. You do not need to rename or convert existing databases.

## Precision Configuration

You can find this configuration option in `Settings`.

| Precision Level | Description | Example |
| --- | --- | --- |
| `province` | Province (default) | `Sichuan` |
| `city` | City | `Sichuan Chengdu` |
| `country` | Country/Region | `China` |

When province data is missing, `province` precision falls back to the country or region without showing the city.

Configuration file:

```yaml
# IP Region
ip_region:
  # Enable IP region display
  enabled: false
  # Data file path (.xdb or standard .ipdb)
  db_path: ./data/qqwry.ipdb
  # Display precision ["province", "city", "country"]
  precision: province
```

## Obtaining the Correct IP Address

If you use a CDN or a trusted reverse proxy such as Nginx, set the request header name that carries the real client IP. Open `Settings` > `Server` > `Proxy Header Name` (`http.proxy_header`) and enter the header name, for example `X-Real-IP`. For security, this field is empty by default. After you change it, restart the Artalk server to apply the change.

If you do not set this header behind a reverse proxy, Artalk cannot read the real client IP address. In Docker, Artalk will often see `172.17.0.X`, which is the IP address of the Docker virtual network interface.

## Privacy Policy

Artalk records the `IP` and `User-Agent` of each commenter. Because this data relates to user privacy, disclose it in your website privacy policy and inform users before they comment.

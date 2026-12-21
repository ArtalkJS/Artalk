# Comment Moderation

Artalk blocks spam comments with online moderation APIs and local keyword filters. Supported online services are Akismet, Tencent Cloud Text Content Safety, and Alibaba Cloud Content Safety. Combine moderation with [CAPTCHA](./captcha.md) for stronger spam protection.

You can edit this configuration in [Dashboard Settings](../frontend/sidebar.md#settings), in the [configuration file](./config.md#comment-moderation-moderator), or with [environment variables](../env.md#comment-moderation).

## Configuration File

Full `moderator` configuration:

```yaml
# Comment Moderation
moderator:
  pending_default: false # Hold all new comments for review
  api_fail_block: false # Hold comments if the moderation API request fails
  # akismet.com anti-spam
  akismet_key: ''
  # Tencent Cloud Text Content Safety (tms)
  tencent: # https://cloud.tencent.com/document/product/1124/64508
    enabled: false
    secret_id: ''
    secret_key: ''
    region: ap-guangzhou
  # Alibaba Cloud Content Safety
  aliyun: # https://help.aliyun.com/document_detail/28417.html
    enabled: false
    access_key_id: ''
    access_key_secret: ''
    region: cn-shanghai
  # Keyword filtering
  keywords:
    enabled: false
    pending: false # Hold matched comments for review
    files: # Supports multiple keyword files
      - './data/keyword_1.txt'
    file_sep: "\n" # Separator between keywords in the file
    replace_to: 'x' # Replacement character
```

## Default Pending Mode

Set `pending_default` to `true` to hold every new comment for manual review:

```yaml
moderator:
  pending_default: true
```

## Akismet

[Akismet](https://akismet.com/) is an anti-spam API from Automattic that works well for English spam comments. Its Personal plan is free for non-commercial personal blogs.

![](/images/akismet/1.png)

Get an API key from [Akismet](https://akismet.com/) and set `akismet_key` in your configuration file:

![](/images/akismet/2.png)

```yaml
moderator:
  akismet_key: your_key
```

## Tencent Cloud Text Content Safety

Read the [Tencent Cloud documentation](https://cloud.tencent.com/document/product/1124/64508) to enable Text Content Safety.

In the Tencent Cloud Console, open Access Management > API Key Management, create a key pair with moderation permissions, and set it in your configuration file:

```yaml
moderator:
  tencent:
    enabled: true
    secret_id: ''
    secret_key: ''
    region: ap-guangzhou
```

## Alibaba Cloud Content Safety

Read the [Alibaba Cloud documentation](https://help.aliyun.com/document_detail/28417.html) to enable Content Safety.

In the Alibaba Cloud Console, create an Access Key and set it in your configuration file:

```yaml
moderator:
  aliyun:
    enabled: true
    access_key_id: ''
    access_key_secret: ''
    region: cn-shanghai
```

## Keyword Filtering

If you do not want to call a remote API, configure local keyword files so that Artalk filters comments offline:

```yaml
moderator:
  keywords:
    enabled: true
    pending: false # Hold matched comments for review
    files: # Supports multiple keyword files
      - ./data/keyword_1.txt
    file_sep: "\n" # Separator between keywords in the file
    replace_to: 'x' # Replacement character
```

Option reference:

- `pending`: Holds matched comments for review when set to `true`.
- `files`: Paths to keyword files. Artalk merges all listed files when the server starts.
- `file_sep`: Separator between keywords in each file, such as `\n` for one keyword per line. This value cannot be empty. The Dashboard displays line feeds, carriage returns, and tabs as `\n`, `\r`, and `\t`. Enter `\\n` when the separator must be the literal characters `\n`.
- `replace_to`: Replacement character used when `pending` is `false`. Artalk publishes the comment and replaces matched keywords with this character, for example `fxxk` or `xxxx`.

Do not use `*` for `replace_to`. Asterisks conflict with Markdown bold syntax.

## Using CAPTCHA

Artalk also includes built-in image CAPTCHA and third-party CAPTCHA providers. Read [CAPTCHA](./captcha.md).

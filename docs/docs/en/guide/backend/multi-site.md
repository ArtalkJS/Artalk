# Accounts and Multi-Site

Artalk supports multiple sites on one server. Admins can create sites and manage comments, pages, and users across all sites from the Dashboard.

## Create an Admin Account

Run this command on your server and follow the prompts to create an admin account:

```sh
./artalk admin
```

If you run Artalk in Docker, execute the command inside the container:

```sh
docker exec -it artalk artalk admin
```

After creating the first admin account, sign in to the Dashboard to create more accounts from the Users page without editing the configuration file.

## Create and Manage Sites

Open the [Dashboard](../frontend/sidebar.md#dashboard) in the sidebar to create sites, edit site settings, and switch between sites.

## Admin Configuration

You can configure multiple admin accounts. When someone enters an admin username and email in the comment box, Artalk asks for the admin password. Only admins can open the Dashboard and manage comments.

You can also define admin accounts in the configuration file:

```yaml
admin_users:
  - name: admin
    email: admin@example.com
    password: (bcrypt)$2y$10$ti4vZYIrxVN8rLcYXVgXCO.GJND0dyI49r7IoF3xqIx8bBRmIBZRm
    badge_name: Admin
    badge_color: '#0083FF'
  - name: admin2
    email: admin2@example.com
    password: (bcrypt)$2y$10$ti4vZYIrxVN8rLcYXVgXCO.GJND0dyI49r7IoF3xqIx8bBRmIBZRm
    badge_name: Moderator
    badge_color: '#0083FF'
```

Field reference:

- `name` and `email`: Admin username and email address. Both values are case-insensitive.
- `password`: Password hash using `bcrypt` or `md5`, for example `"(md5)50c21190c6e4e5418c6a90d2b5031119"`. Use `bcrypt` for stronger security. On Linux, generate a `bcrypt` hash with [htpasswd](https://httpd.apache.org/docs/2.4/programs/htpasswd.html):

  ```bash
  unset HISTFILE # Disable shell history so the password is not saved
  htpasswd -bnBC 10 "" "your_password" | tr -d ':'
  ```

  Prefix the hash with `(bcrypt)`, for example `"(bcrypt)$2y$10$ti4vZYIrxVN8rLcY..."`. See [Compute bcrypt hash from command line](https://unix.stackexchange.com/questions/307994/compute-bcrypt-hash-from-command-line#answer-419855) for flag details.

- `badge_name`: Role badge text displayed next to the admin's name.
- `badge_color`: Background color of the role badge.

::: tip

You can also define admin accounts with environment variables. Read [Environment Variables](../env.md).

:::

### Control Admin Email Notifications

By default, Artalk sends an email to every admin when a new comment is posted. Set `receive_email` to `false` to stop page-level comment emails for a specific admin account.

This option is useful when multiple admin accounts are configured and only some of them need new-comment notifications.

- `receive_email`: When set to `false`, Artalk does not notify this admin about new root comments on a page. The admin still receives emails for direct replies to their own comments.

```yaml
admin_users:
  - name: admin
    receive_email: false # Disable new-comment emails for this admin
```

# Daemon

## Systemd

Prerequisites:

- The Artalk binary from [GitHub Releases](https://github.com/ArtalkJS/Artalk/releases)
- `systemctl --version` 232 or later
- `sudo` access on the server

1. Move the `artalk` binary into `PATH`:

```bash
sudo mv artalk /usr/bin/
```

2. Make sure that the binary runs:

```bash
artalk version
```

3. Create a system group named `artalk`:

```bash
sudo groupadd --system artalk
```

4. Create a system user named `artalk` with a writable home directory:

```bash
sudo useradd --system \
    --gid artalk \
    --create-home \
    --home-dir /var/lib/artalk \
    --shell /usr/sbin/nologin \
    --comment "Artalk server" \
    artalk
```

If you already have an Artalk configuration file, make sure that the `artalk` user has read permission for it.

5. Create the systemd unit file at `/etc/systemd/system/artalk.service`:

```bash
sudo vim /etc/systemd/system/artalk.service
```

```ini
[Unit]
Description=Artalk
Documentation=https://artalk.js.org
After=network.target network-online.target
Requires=network-online.target

[Service]
Type=simple
User=artalk
Group=artalk
ExecStart=/usr/bin/artalk server -w /var/lib/artalk -c /etc/artalk/artalk.yml
ExecReload=/bin/kill -s HUP $MAINPID
ExecStop=/bin/kill -s QUIT $MAINPID
TimeoutStopSec=5s
LimitNOFILE=1048576
LimitNPROC=512
PrivateTmp=true
ProtectSystem=full
AmbientCapabilities=CAP_NET_ADMIN CAP_NET_BIND_SERVICE

[Install]
WantedBy=multi-user.target
```

Make sure that `ExecStart` and `ExecReload` match your binary path and flags. Use `-c` to set the configuration file path and `-w` to set the working directory.

Relative paths in the configuration file resolve from the working directory. For example, with `-w /var/lib/artalk`, `./data/` maps to `/var/lib/artalk/data/`. Make sure that the `artalk` user can read and write files in that directory.

6. Reload systemd and enable the service on boot:

```bash
sudo systemctl daemon-reload
sudo systemctl enable --now artalk
```

7. Make sure that the service is active:

```bash
systemctl status artalk
```

Common systemd commands:

- Start the service: `systemctl start artalk`
- Stop the service: `systemctl stop artalk`
- Show service status: `systemctl status artalk`
- View logs: `journalctl -u artalk --no-pager | less +G`

## Tmux

`tmux` runs Artalk in a persistent terminal session that stays active after you close SSH.

If the server reboots, `tmux` sessions stop and you must start Artalk again manually.

1. Create a session: `tmux new -s artalk`
2. Start the server: `./artalk server`
3. Reattach to the session: `tmux attach -t artalk`
4. List active sessions: `tmux ls`

## Supervisor

This example uses BT Panel:

1. Open the Software Store in BT Panel, search for Supervisor Manager, and install it:

![](/images/baota-supervisor/0.png)

2. Open Supervisor Manager and click Add Daemon:

![](/images/baota-supervisor/1.png)

3. Fill in these fields:

- Startup User: `root` or another user with file permissions
- Working Directory: your Artalk directory
- Startup Command: `./artalk server`

## Docker

Set the Docker [restart policy](https://docs.docker.com/config/containers/start-containers-automatically/#use-a-restart-policy) so that the container restarts automatically:

```bash
docker update --restart=unless-stopped artalk
```

## Docker Compose

Add `restart: unless-stopped` to the `artalk` service in `docker-compose.yml`:

```diff
version: '3'
services:
  artalk:
+   restart: unless-stopped
```

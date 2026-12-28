# Remote Debug Platform

[中文](README.md)

[![License](https://img.shields.io/badge/license-MIT-blue.svg)](LICENSE)

A self-hosted server for debugging phone automation scripts from a browser. Each user gets their own port and token; devices running Auto.js, LazyMan (懒人精灵), EasyClick or any WebSocket client connect to it, and you run code on them and read their logs from the web page.

![Port management page](docs/images/ports.png)

The web interface is in Chinese.

## Features

- **Users**: sign-up, login, JWT authentication, admin role
- **Ports**: allocated per user, with renewal, port change and token reset
- **Devices**: online status, latency, remote code execution, logs
- **Billing**: balances, charges per port and day, order history
- **Admin pages**: users, top-ups, ports, devices, statistics
- **Protocols**: Auto.js, LazyMan, EasyClick, generic WebSocket

## Install

### Linux

```bash
git clone https://github.com/xiaobai7891/remote-debug-platform.git
cd remote-debug-platform
chmod +x install.sh
sudo ./install.sh
```

The script installs Docker, generates random secrets, starts the service, and prints the address and the admin password.

### Windows

Install and start Docker Desktop, clone the repository, then run `install.bat`.

### Docker Compose

```bash
cp backend/config.yaml deploy/config.yaml
docker compose up -d --build

# The generated admin password, shown once on first start
docker compose logs app | grep 初始密码
```

Then open http://localhost and log in as `admin`.

## Develop

```bash
# Backend, http://localhost:3000. The first start logs the admin password.
cd backend
go run .

# Frontend, http://localhost:5173
cd frontend
npm install
npm run dev
```

The backend uses SQLite through cgo, so it needs a C compiler. Run the tests with `go test ./...` in `backend`.

## Configure

Edit `backend/config.yaml` for development or `deploy/config.yaml` for Docker, then restart.

| Key | Default | Meaning |
|-----|---------|---------|
| `server.http_port` | 3000 | Web page and API |
| `port_pool.min`, `port_pool.max` | 10000, 10099 | Ports handed out to users |
| `jwt.secret` | empty | Empty: generated and stored in the database |
| `pricing.port_per_day` | 1.0 | Price of one port per day |
| `admin.password` | empty | Empty: generated on first start |

To offer more than 100 ports, change `port_pool`, the port mapping in `docker-compose.yml` and your firewall together. Docker starts separate processes for every mapped port, so keep the range moderate.

## Connect a device

Send this message after opening a WebSocket to your port:

```json
{
  "type": "register",
  "token": "your-token",
  "device": { "id": "unique-id", "name": "Pixel 7", "os": "Android 14" }
}
```

The server replies with `auth_success`, then sends `{"type": "exec", "code": "..."}` when you run code. Complete client examples are in [docs/CLIENT.md](docs/CLIENT.md) (Chinese).

## Security

- The platform runs arbitrary code on connected devices. Connect only devices you own or are authorised to use, and keep port tokens private.
- Earlier versions shipped a public default password (`admin123`) and a sample JWT secret. The sample secret is no longer used, so users have to log in again after upgrading. If the admin password is still `admin123`, the server logs a warning at startup: change it right away.
- Enable HTTPS for the web page before exposing it to the internet, as described below.

## Enable HTTPS

By default only port 80 is used and 443 stays free.

1. Put the certificate and key at `deploy/ssl/cert.pem` and `deploy/ssl/key.pem`.
2. Uncomment the HTTPS example at the end of `deploy/nginx.conf` and set your domain. The install scripts rewrite this file; if the example is missing, copy it from `git show HEAD:deploy/nginx.conf`.
3. Uncomment the `443:443` line in `docker-compose.yml`.
4. Run `docker compose up -d --force-recreate nginx` and allow port 443 in your firewall.

Running an install script again overwrites steps 2 and 3. Earlier versions mapped 443 by default, so if you already use HTTPS, repeat step 3 after upgrading.

## License

[MIT](LICENSE)

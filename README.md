# 🚀 远程调试 SaaS 平台

[English](README.en.md)

[![License](https://img.shields.io/badge/license-MIT-blue.svg)](LICENSE)
[![Go](https://img.shields.io/badge/Go-1.21+-00ADD8?logo=go)](https://golang.org)
[![Vue](https://img.shields.io/badge/Vue-3.4+-4FC08D?logo=vue.js)](https://vuejs.org)

一个支持 Auto.js、懒人精灵、EasyClick 等自动化工具的远程调试平台，支持多用户、端口动态分配、计费等功能。

![端口管理页面](docs/images/ports.png)

## ✨ 功能特性

- 🔐 **用户系统** - 注册、登录、JWT 认证、权限管理
- 🔌 **端口管理** - 动态分配、续费、一键更换、状态监控
- 📱 **设备管理** - 实时上下线、延迟检测、远程执行代码、日志查看
- 💰 **计费系统** - 余额管理、消费记录、灵活定价
- 🛠 **管理后台** - 用户管理、充值、数据统计、系统监控
- 🔗 **多协议支持** - Auto.js、懒人精灵、EasyClick、通用 WebSocket

## 🚀 一键部署

### Linux (推荐)

```bash
# 克隆项目
git clone https://github.com/xiaobai7891/remote-debug-platform.git
cd remote-debug-platform

# 一键部署
chmod +x install.sh
sudo ./install.sh
```

脚本会安装 Docker、生成随机密钥并启动服务，结束时显示访问地址和管理员密码。

### Windows

先安装并启动 Docker Desktop，克隆项目后双击运行 `install.bat`。

### 手动部署

```bash
# 准备配置文件，按需修改
cp backend/config.yaml deploy/config.yaml

# 构建并启动
docker compose up -d --build

# 查看自动生成的管理员密码（只在首次启动时显示一次）
docker compose logs app | grep 初始密码

# 访问 http://localhost
```

## 📦 本地开发

### 后端

```bash
cd backend
go run .
# 服务运行在 http://localhost:3000，首次启动时日志里会显示管理员密码
```

### 前端

```bash
cd frontend
npm install
npm run dev
# 访问 http://localhost:5173
```

## ⚙️ 配置说明

本地开发编辑 `backend/config.yaml`，Docker 部署编辑 `deploy/config.yaml`，改完重启服务生效:

```yaml
server:
  http_port: 3000           # API 端口

port_pool:
  min: 10000                # 端口池起始
  max: 10099                # 端口池结束

jwt:
  secret: ""                # 留空则自动生成并保存在数据库里

pricing:
  port_per_day: 1.0         # 每端口每天价格

admin:
  username: "admin"         # 管理员用户名
  password: ""              # 留空则首次启动时随机生成
```

默认开放 100 个端口。需要更多时，同时修改 `port_pool`、`docker-compose.yml` 里的端口映射和防火墙规则。Docker 会为每个映射的端口单独启动进程，范围不要设得太大。

## 🔒 安全提示

- 平台可以在已连接的设备上执行任意代码。只接入你自己的或已获得授权的设备，不要公开端口的连接密钥。
- 旧版本的默认密码 `admin123` 和示例 JWT 密钥是公开的。升级后不再使用示例 JWT 密钥，用户需要重新登录；如果管理员密码仍是 `admin123`，启动日志会给出警告，请立即修改。
- 对公网开放时，请给网页启用 HTTPS，步骤见下一节。

## 🔑 启用 HTTPS

默认只使用 80 端口，不占用 443。

1. 把证书和私钥放到 `deploy/ssl/cert.pem` 和 `deploy/ssl/key.pem`。
2. 取消 `deploy/nginx.conf` 末尾 HTTPS 示例的注释，并改成你的域名。一键脚本会重写这个文件，看不到示例时用 `git show HEAD:deploy/nginx.conf` 查看，再复制进去。
3. 取消 `docker-compose.yml` 里 `443:443` 那一行的注释。
4. 运行 `docker compose up -d --force-recreate nginx`，并确认防火墙放行 443。

重新运行一键脚本会覆盖第 2、3 步的修改。旧版本默认映射了 443，已经启用 HTTPS 的，升级后要重做第 3 步。

## 📱 客户端接入

### Auto.js

```javascript
var ws = new WebSocket("ws://your-server:10086");

ws.on("open", function() {
    ws.send(JSON.stringify({
        type: "register",
        token: "your-token",
        device: {
            id: device.getAndroidId(),
            name: device.brand + " " + device.model,
            os: "Android " + device.release
        }
    }));
});

ws.on("message", function(msg) {
    var data = JSON.parse(msg);
    if (data.type === "exec") {
        eval(data.code);
    }
});
```

更多客户端示例请查看 [客户端接入文档](docs/CLIENT.md)

## 📖 文档

- [API 文档](docs/API.md)
- [客户端接入文档](docs/CLIENT.md)

## 🏗 项目结构

```
remote-debug-platform/
├── backend/                # Go 后端
│   ├── handlers/           # API 处理器
│   ├── models/             # 数据模型
│   ├── services/           # 业务服务
│   └── protocols/          # 协议适配器
├── frontend/               # Vue 前端
│   └── src/views/          # 页面组件
├── deploy/                 # 部署配置
├── install.sh              # Linux 一键部署
└── install.bat             # Windows 一键部署
```

## 🤝 贡献

欢迎提交 Issue 和 Pull Request！

请阅读 [贡献指南](CONTRIBUTING.md) 了解详情。

## 📄 许可证

[MIT License](LICENSE)

## 🙏 鸣谢

- [Gin](https://github.com/gin-gonic/gin) - Go Web 框架
- [Vue.js](https://vuejs.org/) - 前端框架
- [Element Plus](https://element-plus.org/) - UI 组件库

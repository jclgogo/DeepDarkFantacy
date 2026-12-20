# DeepDarkFantacy · 新日暮里放映厅

本目录可以独立复制到部署机。宿主机 NGINX 终止 TLS，保留原有欢迎页，把 /van/ 原样代理到 127.0.0.1:18080。容器内 NGINX 用 auth_request 向 Go 校验 Cookie，校验通过后直接从只读目录返回文件。

## Ubuntu 24.04.5 LTS x86_64 离线部署

在打包机的 code 目录执行 `./scripts/package.sh`。需要 Go 1.25+、Docker 和 Bash，首次需拉取 amd64 版 nginx:1.30-alpine。固定使用 CGO_ENABLED=0、GOOS=linux、GOARCH=amd64、GOAMD64=v1，执行 Go 测试和交叉编译。认证镜像基于 scratch，只含静态二进制。离线包还包含独立的 NGINX 镜像、站点文件、配置和启动脚本。不要在 static 下放未打算交付的媒体。

将 dist/ddf-linux-amd64.tar.gz 和同名 .sha256 文件传到服务器。服务器有 Docker Compose v2、curl、OpenSSL 即可运行容器，公网入口使用已有的 HTTPS NGINX。

```bash
sha256sum -c ddf-linux-amd64.tar.gz.sha256
tar -xzf ddf-linux-amd64.tar.gz
cd ddf-linux-amd64
./deploy.sh https://example.com
```

域名换成你的实际 HTTPS 来源。未传入 VAN_PASSWORD 时，首次运行会在解压目录的 .env 中生成随机口令。也可用 `VAN_PASSWORD='自选口令' ./deploy.sh https://example.com`，传入的口令不会写入文件。把 host-nginx.conf 的 location 合入宿主机 443 server 后检查并重载。详见[包内说明](scripts/ubuntu/README.md)。下文的 scripts/.env 和 site.sh 适用于源代码目录，离线包独立使用解压目录的 .env 和 deploy.sh。

## 启动时设置口令

Go 每次启动读取 `VAN_PASSWORD`，没有内置口令。未设置或全为空白时拒绝启动。选一种方式配置即可。

- 临时传入：`VAN_PASSWORD='自选口令' ./scripts/site.sh up`。命令可能进入 shell 历史，日常建议用下面的方式。
- 当前终端：在 Bash 中运行 `read -rsp '口令: ' VAN_PASSWORD && export VAN_PASSWORD`，再运行启动脚本。
- 持久配置：创建权限 600 的 `scripts/.env`，写入一行 `VAN_PASSWORD='自选口令'`。该文件已被 Git 忽略。

已导出的环境变量优先于 .env。使用 `unset VAN_PASSWORD` 可恢复文件配置。若只在命令前临时设置且没有 .env，后续 Compose 命令也需提供变量。Docker 管理员可以查看容器环境，请勿分享完整的 docker inspect 或 docker compose config 输出。

修改口令后，在 scripts 目录运行 `docker compose up -d --no-build --force-recreate auth`。已有会话立即失效。仅 restart 不会更新容器环境。首次从旧版升级时先运行一次构建启动命令。

## 本地启动

在 code 目录执行以下命令。安装 Docker Desktop 或 Docker Engine 与 Compose v2，启动引擎后选择一种构建方式。

```sh
# 本机已装 Go 1.25 或更高版本时，可跳过 Go 构建镜像下载
./scripts/up-local.sh

# 或使用 Docker 多阶段构建，本机不需要 Go
./scripts/site.sh up
```

打开 [http://localhost:18080/van/](http://localhost:18080/van/)，输入配置的口令。请使用 localhost，换成 127.0.0.1 会因浏览器来源不同而被拒绝。直接打开 [静态首页](static/index.html) 也能预览，但不会经过认证。

```sh
./scripts/site.sh ps      # 查看两个容器
./scripts/site.sh check   # 检查 Compose 和运行中的 NGINX
./scripts/site.sh logs    # 最近的服务日志
./scripts/site.sh down    # 停止并移除本项目容器
(cd go && go test ./...)  # 认证服务单元测试
```

## 轮播与选片

自动轮播和「下一张」都从其他照片中重新随机抽取。「上一张」回退到实际显示过的照片，没有历史时随机切换。新照片解码成功后，图片、姓名和播放列表一起更新。

[媒体清单](static/library.js) 按人物维护。每次点击只从当前人物的 clips 中抽一段 MP4。合演按主要出镜者归类，不要将同一片段挂到另一位人物的列表。VAN 有 3 段，比利、木吉、贝奥兰迪各有 1 段。原有 MP3 文件保留，不参与抽取。

## 目录与维护

| 路径 | 说明 |
| --- | --- |
| [go/main.go](go/main.go) | 共享口令、登录、校验、退出、24 小时内存会话 |
| [go/main_test.go](go/main_test.go) | 校验请求来源、错误口令、Cookie 属性、过期与注销 |
| [static/login.html](static/login.html) | 唯一匿名登录页面，使用文字彩蛋，不公开人物媒体 |
| [static/index.html](static/index.html) | 放映厅入口，8 秒轮播，点击随机有声播放 |
| [static/library.js](static/library.js)、[static/player.js](static/player.js) | 四人的媒体清单和交互，URL 相对当前目录 |
| [static/resources](static/resources/) | 从项目原始资源复制的 10 张照片、6 个视频和 1 个音频 |
| [scripts/compose.yaml](scripts/compose.yaml)、[Dockerfile](scripts/Dockerfile) | 容器编排、Go 构建及最小运行镜像 |
| [scripts/default.conf](scripts/default.conf) | 内层 NGINX，直接挂载到容器 |
| [scripts/host-nginx.conf](scripts/host-nginx.conf) | 宿主机 443 server 内使用的配置片段 |

项目根目录的 resources 是原始素材库，和 static/resources 相互独立。修改原始文件不会自动同步。添加素材时复制选定文件并修改 library.js，不要拷贝来源记录、私密文件或整个项目。静态目录只读挂载，改完刷新可见。修改 Go 或环境变量后重新运行启动命令。

## 接入公网前

1. 先复核素材与发布权限。当前为本地预览素材。仅把 static 挂载给内部 NGINX，不能把它同时放进外部欢迎页目录。
2. 使用独立的随机长口令，不要提交 .env。
3. PUBLIC_ORIGIN 填浏览器看到的 HTTPS 来源，不含 /van/ 或尾部斜杠。示例中替换域名和口令后再启动。

```dotenv
PUBLIC_ORIGIN=https://example.com
VAN_PASSWORD='替换为独立的随机长口令'
```

4. 外层直接在宿主机运行时，把 host-nginx.conf 合并到已有 443 server。80 端口对 /van 和 /van/ 下的请求跳转 HTTPS，保留原有根路径。执行 nginx -t 通过后再 reload。不要在 proxy_pass 的端口后加斜杠。外层需覆盖 X-Real-IP，禁用这条路径的公共缓存。
5. 只向本机发布 18080。Go 不映射端口。内层通过 Docker DNS 的 auth:8080 调用 Go。使用带 http_auth_request_module、支持 upstream resolve 的 NGINX 1.27.3 或以上版本。

## 登录和验收

- 匿名 GET /van/ 跳转到 /van/login。POST /van/api/login 提交 JSON，成功为 204。错误为 401，来源不匹配为 403。内层 NGINX 按 IP 对登录请求限流，平均每分钟 5 次，突发超过限制返回 429。
- Cookie 仅用于 /van/，HttpOnly、SameSite=Lax，HTTPS 模式另设 Secure。令牌随机生成，Go 只保留会话摘要。重启认证服务使全部会话失效。
- 登录后确认照片可见、视频有声并可拖动。媒体 Range 请求应得到 206。离场会 POST /van/api/logout，随后旧媒体直链应返回 401。匿名访问 /_van_auth 应返回 404。
- 内外层的会话保护仅限制 HTTP 访问，无法阻止已获授权的访客保存文件。

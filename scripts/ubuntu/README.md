# Ubuntu 24.04.5 LTS x86_64 离线部署

服务器准备 Docker Engine、Compose v2、curl、OpenSSL 和已配置证书的宿主机 NGINX。将压缩包和同名 .sha256 放入同一目录。确认使用许可后执行以下命令，把域名换成你的实际公网来源。

```bash
sha256sum -c ddf-linux-amd64.tar.gz.sha256
tar -xzf ddf-linux-amd64.tar.gz
cd ddf-linux-amd64
./deploy.sh https://example.com
```

也可在首次运行时传入环境变量，后续部署同样支持覆盖。

```bash
read -rsp '输入放映厅口令: ' VAN_PASSWORD && export VAN_PASSWORD
./deploy.sh https://example.com
```

启动命令中的 VAN_PASSWORD 优先于 .env，脚本不把外部传入的值写入文件。首次传入口令时，.env 只生成 PUBLIC_ORIGIN。此后运行 Compose 命令需保持变量已导出，或手动将口令写入 .env。已有 .env 的情况下，取消导出后重新部署会恢复文件中的口令。

只换口令时，在解压目录更新环境变量或 .env 后执行 `docker compose up -d --pull never --no-build --force-recreate auth`，无需重新打包。旧会话失效。

未指定环境变量时，首次启动生成权限 600 的 .env。登录口令在 VAN_PASSWORD，按需修改后执行 ./deploy.sh。保留该文件并限制访问，不要把它发给别人。配置中的域名不带 /van/，非标准端口要写上端口号。不要在此目录上直接开 HTTP 文件服务。

将 host-nginx.conf 里的两个 location 合入宿主机现有 HTTPS server，保留欢迎页和证书。80 端口的 /van 和 /van/ 跳转到 HTTPS。检查通过后再重载。

```bash
sudo nginx -t && sudo nginx -s reload
docker compose ps
```

从 https://example.com/van/ 登录。匿名访问 /van/ 应跳转到登录页，/van/library.js 应返回 401。内层只监听宿主机 127.0.0.1:18080，Go 无宿主机端口。服务端不需要 Go、源代码或连接镜像仓库。

升级前保留旧包和 .env。在新目录解压，复制原 .env 到新目录，执行 ./deploy.sh。脚本会重建此 Compose 项目的容器，已有会话失效。切回旧版本时在旧目录执行同一脚本。停止服务用 docker compose down，排查用 docker compose logs --tail 50。

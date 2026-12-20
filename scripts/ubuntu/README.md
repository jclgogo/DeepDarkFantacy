# Ubuntu 24.04.5 LTS x86_64 离线部署

服务器准备 Docker Engine、Compose v2、curl、OpenSSL 和已配置证书的宿主机 NGINX。将压缩包和同名 .sha256 放入同一目录。确认使用许可后执行以下命令，把域名换成你的实际公网来源。

```bash
sha256sum -c ddf-linux-amd64.tar.gz.sha256
tar -xzf ddf-linux-amd64.tar.gz
cd ddf-linux-amd64
./deploy.sh https://example.com
```

首次启动生成权限 600 的 .env。登录口令在 VAN_PASSWORD，按需修改后执行 ./deploy.sh。保留该文件并限制访问，不要把它发给别人。配置中的域名不带 /van/，非标准端口要写上端口号。不要在此目录上直接开 HTTP 文件服务。

将 host-nginx.conf 里的两个 location 合入宿主机现有 HTTPS server，保留欢迎页和证书。80 端口的 /van 和 /van/ 跳转到 HTTPS。检查通过后再重载。

```bash
sudo nginx -t && sudo nginx -s reload
docker compose ps
```

从 https://example.com/van/ 登录。匿名访问 /van/ 应跳转到登录页，/van/library.js 应返回 401。内层只监听宿主机 127.0.0.1:18080，Go 无宿主机端口。服务端不需要 Go、源代码或连接镜像仓库。

升级前保留旧包和 .env。在新目录解压，复制原 .env 到新目录，执行 ./deploy.sh。脚本会重建此 Compose 项目的容器，已有会话失效。切回旧版本时在旧目录执行同一脚本。停止服务用 docker compose down，排查用 docker compose logs --tail 50。

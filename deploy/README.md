## 部署说明
1. 修改 deploy/.env 文件, 配置域名，端口号
```shell
BUYER_DOMAIN=dev-m-buyer.demo.com
SELLER_PC_DOMAIN=dev-seller.demo.com
ADMIN_DOMAIN=dev-m.demo.com
NGINX_HTTPS_PORT=443
```
2. 执行安装脚本
```shell
# 打包镜像
make image
# 部署服务
cd ./deploy
# 初始化环境
bash init.sh init
# 部署服务
docker compose -f docker-compose.yml up -d
# 升级数据库
bash init.sh migrate 
```
3. 访问系统
   - 采购商H5: https://dev-m-buyer.demo.com
   - 供应商后台管理: https://dev-seller.demo.com
   - 系统管理后台: https://dev-m.demo.com
      - 账号：admin
      - 密码：a12345678


## 注意事项
1. 请确保服务器已安装 Docker 和 Docker Compose
2. 请确保服务器已配置域名解析，指向服务器 IP 地址
3. 请确保服务器已开启 HTTPS 端口（默认 443）

## 其他说明
1. 前端镜像在./lib/images.tar.gz
2. 后端镜像，需要自己打包，在根目录下执行 
```shell
make image
```

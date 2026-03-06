# Sub2API 快速部署说明（只发代码，不动数据库）

本文档用于后续维护者在修改代码后，**快速部署到服务器**。

## 目标

- 上传最新后端代码并重启服务
- **不导出本地数据库**
- **不覆盖服务器数据库**
- **不创建/修改数据库账号和库**

> 只要保持 `MIGRATE_DATABASE=false` 且 `REMOTE_BOOTSTRAP_DB=false`，本流程就是“纯代码部署”。

---

## 一、部署前确认

先确认以下条件：

- 本地已经拉到最新代码并完成修改
- 本地可以正常编译
- 已配置服务器 SSH 登录
- 已准备好部署环境文件 `deploy/server_migrate.env`

如果还没有环境文件，先复制模板：

```bash
cp deploy/server_migrate.env.example deploy/server_migrate.env
```

---

## 二、最重要的安全开关

打开 `deploy/server_migrate.env`，**必须确认以下两个配置**：

```env
MIGRATE_DATABASE=false
REMOTE_BOOTSTRAP_DB=false
```

### 这两个配置的含义

- `MIGRATE_DATABASE=false`
  - 不导出本地 PostgreSQL
  - 不上传数据库 dump
  - 不在服务器上执行 `pg_restore`

- `REMOTE_BOOTSTRAP_DB=false`
  - 不自动创建远程数据库
  - 不自动创建/修改远程数据库用户

> 如果把 `MIGRATE_DATABASE` 改成 `true`，部署脚本会执行数据库导出和远端恢复。
> 这**不是**常规发代码流程，除非你明确要迁库，否则不要打开。

---

## 三、建议检查的环境项

`deploy/server_migrate.env` 至少确认这些值正确：

```env
SSH_HOST=你的服务器IP
SSH_USER=root
SSH_PORT=22

REMOTE_APP_DIR=/opt/sub2api
SERVICE_NAME=sub2api

APP_SERVER_PORT=8080
APP_DATABASE_HOST=127.0.0.1
APP_DATABASE_PORT=5432
APP_DATABASE_USER=sub2api
APP_DATABASE_PASSWORD=你的数据库密码
APP_DATABASE_NAME=sub2api
APP_DATABASE_SSLMODE=disable

APP_REDIS_HOST=127.0.0.1
APP_REDIS_PORT=6379
APP_REDIS_PASSWORD=
APP_REDIS_DB=0
```

如果服务器上的环境没变，通常只需要确认：

- `SSH_HOST`
- `SSH_USER`
- `APP_DATABASE_PASSWORD`
- `APP_JWT_SECRET`
- `APP_TOTP_ENCRYPTION_KEY`

---

## 四、标准部署命令

在项目根目录执行：

```bash
bash deploy/server_migrate.sh deploy/server_migrate.env
```

脚本会做这些事情：

1. 本地编译 Linux 版后端二进制
2. 打包二进制、`config.yaml`、`resources`
3. 上传到服务器
4. 更新服务器上的服务环境文件
5. 重启 `systemd` 服务
6. 访问 `/health` 做基础检查

### 这个命令在当前安全配置下**不会做的事**

只要保持以下配置不变：

```env
MIGRATE_DATABASE=false
REMOTE_BOOTSTRAP_DB=false
```

就**不会**：

- 导出本地数据库
- 上传数据库备份到服务器
- 执行 `pg_restore`
- 清空或覆盖服务器数据库
- 创建/修改数据库角色
- 创建新数据库

---

## 五、部署完成后验证

### 1）看服务状态

```bash
ssh root@你的服务器 "systemctl status sub2api --no-pager -l"
```

### 2）看最近日志

```bash
ssh root@你的服务器 "journalctl -u sub2api -n 100 --no-pager"
```

### 3）持续跟日志

```bash
ssh root@你的服务器 "journalctl -u sub2api -f"
```

### 4）检查健康接口

```bash
curl http://你的服务器IP:8080/health
```

预期返回：

```json
{"status":"ok"}
```

---

## 六、推荐的发布前自检

部署前建议至少做一次本地检查：

```bash
go test ./...
```

如果只想快速检查核心模块，也可以按改动范围跑定向测试。

---

## 七、常见问题

### 1）担心会不会动数据库？

不会，只要 `MIGRATE_DATABASE=false`。

### 2）担心会不会自动创建数据库或改密码？

不会，只要 `REMOTE_BOOTSTRAP_DB=false`。

### 3）部署后服务没起来怎么办？

先看日志：

```bash
ssh root@你的服务器 "journalctl -u sub2api -n 200 --no-pager"
```

常见原因：

- 数据库密码填错
- Redis 未启动
- 端口被占用
- 服务环境变量缺失

### 4）是否会自动跑 SQL migration？

常规这套脚本是**代码部署脚本**，不是数据库迁移脚本。
只要你没有打开 `MIGRATE_DATABASE=true`，它就不会做数据库导入恢复。

---

## 八、给后续维护者的固定流程

以后每次改完代码，按下面做就行：

```bash
# 1. 确认安全开关
rg -n "MIGRATE_DATABASE|REMOTE_BOOTSTRAP_DB" deploy/server_migrate.env

# 2. 确保它们都是 false
# MIGRATE_DATABASE=false
# REMOTE_BOOTSTRAP_DB=false

# 3. 执行部署
bash deploy/server_migrate.sh deploy/server_migrate.env

# 4. 检查服务
ssh root@你的服务器 "systemctl status sub2api --no-pager -l"

# 5. 检查健康状态
curl http://你的服务器IP:8080/health
```

---

## 九、禁止事项

除非你非常确定要迁库，否则**不要**做下面这些事：

- 不要把 `MIGRATE_DATABASE` 改成 `true`
- 不要把 `REMOTE_BOOTSTRAP_DB` 改成 `true`
- 不要手动执行 `pg_restore --clean`
- 不要在生产库上随便导入本地 dump
- 不要修改已经执行过的旧 migration 文件

---

## 十、最短版命令

如果你只记一条：

```bash
bash deploy/server_migrate.sh deploy/server_migrate.env
```

但在这之前，**一定先确认**：

```env
MIGRATE_DATABASE=false
REMOTE_BOOTSTRAP_DB=false
```

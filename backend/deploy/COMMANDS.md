# Sub2API Server Recovery Commands

This file contains copy-paste commands for common post-deploy fixes.

## 1) Install and start Redis (Ubuntu)

```bash
while fuser /var/lib/dpkg/lock-frontend >/dev/null 2>&1; do
  echo "[wait] dpkg lock..."
  sleep 5
done

apt-get update
DEBIAN_FRONTEND=noninteractive apt-get install -y redis-server
systemctl enable --now redis-server
systemctl status redis-server --no-pager -l
```

## 2) Fix admin login + enable registration

Uses:
- admin email: `yuhangnie@qq.com`
- temp password: `Admin@123456`
- bcrypt hash: `$2a$10$812YOBqOtS7Zzw8.LxB/i.tyFw4dNdM9OX.2mIh4l6okeHBwc9acG`

```bash
sudo -u postgres psql -d sub2api <<'SQL'
INSERT INTO settings(key,value,updated_at)
VALUES ('registration_enabled','true',NOW())
ON CONFLICT (key) DO UPDATE
SET value=EXCLUDED.value, updated_at=NOW();

DO $$
BEGIN
  IF EXISTS (SELECT 1 FROM users WHERE email='yuhangnie@qq.com') THEN
    UPDATE users
    SET role='admin',
        status='active',
        deleted_at=NULL,
        password_hash='$2a$10$812YOBqOtS7Zzw8.LxB/i.tyFw4dNdM9OX.2mIh4l6okeHBwc9acG',
        updated_at=NOW()
    WHERE email='yuhangnie@qq.com';
  ELSE
    INSERT INTO users (email,password_hash,role,balance,concurrency,status,created_at,updated_at,username,notes)
    VALUES ('yuhangnie@qq.com','$2a$10$812YOBqOtS7Zzw8.LxB/i.tyFw4dNdM9OX.2mIh4l6okeHBwc9acG','admin',0,5,'active',NOW(),NOW(),'','');
  END IF;
END $$;

SELECT id,email,role,status,deleted_at FROM users ORDER BY id;
SELECT key,value FROM settings WHERE key='registration_enabled';
SQL
```

## 3) Restart service and verify

```bash
systemctl restart sub2api
systemctl status sub2api --no-pager -l
journalctl -u sub2api -n 80 --no-pager
curl -sS http://127.0.0.1:8080/health
```

Expected health response:

```json
{"status":"ok"}
```

## 4) Disable registration again (optional)

```bash
sudo -u postgres psql -d sub2api -c \
"UPDATE settings SET value='false', updated_at=NOW() WHERE key='registration_enabled';"
```

## 5) Fast code-only update (no DB overwrite)

Set this in `deploy/server_migrate.env`:

```env
MIGRATE_DATABASE=false
```

Then run:

```bash
bash deploy/server_migrate.sh deploy/server_migrate.env
```

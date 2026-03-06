#!/usr/bin/env bash
set -euo pipefail

ROOT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
ENV_FILE="${1:-${ROOT_DIR}/deploy/server_migrate.env}"

if [[ ! -f "${ENV_FILE}" ]]; then
  echo "env file not found: ${ENV_FILE}"
  echo "copy template first:"
  echo "  cp deploy/server_migrate.env.example deploy/server_migrate.env"
  exit 1
fi

# shellcheck disable=SC1090
source "${ENV_FILE}"

required_vars=(
  SSH_HOST
  SSH_USER
)

for v in "${required_vars[@]}"; do
  if [[ -z "${!v:-}" ]]; then
    echo "missing required var: ${v}"
    exit 1
  fi
done

SSH_PORT="${SSH_PORT:-22}"
REMOTE_APP_DIR="${REMOTE_APP_DIR:-/opt/sub2api}"
SERVICE_NAME="${SERVICE_NAME:-sub2api}"
GOOS_TARGET="${GOOS_TARGET:-linux}"
GOARCH_TARGET="${GOARCH_TARGET:-amd64}"
BUILD_TAGS="${BUILD_TAGS:-embed}"
INCLUDE_CONFIG="${INCLUDE_CONFIG:-true}"
INCLUDE_RESOURCES="${INCLUDE_RESOURCES:-true}"
INSTALL_DEPS="${INSTALL_DEPS:-false}"
SETUP_SYSTEMD="${SETUP_SYSTEMD:-true}"
MIGRATE_DATABASE="${MIGRATE_DATABASE:-false}"
REMOTE_BOOTSTRAP_DB="${REMOTE_BOOTSTRAP_DB:-false}"

APP_SERVER_HOST="${APP_SERVER_HOST:-127.0.0.1}"
APP_SERVER_PORT="${APP_SERVER_PORT:-8080}"
APP_RUN_MODE="${APP_RUN_MODE:-standard}"
APP_FRONTEND_URL="${APP_FRONTEND_URL:-}"
APP_DATA_DIR="${APP_DATA_DIR:-${REMOTE_APP_DIR}}"

APP_DATABASE_HOST="${APP_DATABASE_HOST:-127.0.0.1}"
APP_DATABASE_PORT="${APP_DATABASE_PORT:-5432}"
APP_DATABASE_USER="${APP_DATABASE_USER:-sub2api}"
APP_DATABASE_PASSWORD="${APP_DATABASE_PASSWORD:-}"
APP_DATABASE_NAME="${APP_DATABASE_NAME:-sub2api}"
APP_DATABASE_SSLMODE="${APP_DATABASE_SSLMODE:-disable}"

REMOTE_DB_HOST="${REMOTE_DB_HOST:-${APP_DATABASE_HOST}}"
REMOTE_DB_PORT="${REMOTE_DB_PORT:-${APP_DATABASE_PORT}}"
REMOTE_DB_NAME="${REMOTE_DB_NAME:-${APP_DATABASE_NAME}}"
REMOTE_DB_USER="${REMOTE_DB_USER:-${APP_DATABASE_USER}}"
REMOTE_DB_PASSWORD="${REMOTE_DB_PASSWORD:-${APP_DATABASE_PASSWORD}}"
REMOTE_DB_SSLMODE="${REMOTE_DB_SSLMODE:-${APP_DATABASE_SSLMODE}}"
REMOTE_DB_ADMIN_USER="${REMOTE_DB_ADMIN_USER:-}"
REMOTE_DB_ADMIN_PASSWORD="${REMOTE_DB_ADMIN_PASSWORD:-}"
REMOTE_DB_ADMIN_DB="${REMOTE_DB_ADMIN_DB:-postgres}"
REMOTE_DB_ADMIN_USER_ARG="${REMOTE_DB_ADMIN_USER:-__EMPTY__}"
REMOTE_DB_ADMIN_PASSWORD_ARG="${REMOTE_DB_ADMIN_PASSWORD:-__EMPTY__}"
REMOTE_DB_ADMIN_DB_ARG="${REMOTE_DB_ADMIN_DB:-__EMPTY__}"

APP_REDIS_HOST="${APP_REDIS_HOST:-127.0.0.1}"
APP_REDIS_PORT="${APP_REDIS_PORT:-6379}"
APP_REDIS_PASSWORD="${APP_REDIS_PASSWORD:-}"
APP_REDIS_DB="${APP_REDIS_DB:-0}"

APP_TOTP_ENCRYPTION_KEY="${APP_TOTP_ENCRYPTION_KEY:-}"
APP_JWT_SECRET="${APP_JWT_SECRET:-}"

if [[ "${MIGRATE_DATABASE}" == "true" ]]; then
  local_db_required=(
    LOCAL_DB_HOST
    LOCAL_DB_PORT
    LOCAL_DB_USER
    LOCAL_DB_NAME
  )
  for v in "${local_db_required[@]}"; do
    if [[ -z "${!v:-}" ]]; then
      echo "MIGRATE_DATABASE=true but missing var: ${v}"
      exit 1
    fi
  done
fi

cmd_required=(go tar scp ssh)
for c in "${cmd_required[@]}"; do
  if ! command -v "${c}" >/dev/null 2>&1; then
    echo "missing command: ${c}"
    exit 1
  fi
done

find_pg_dump() {
  if command -v pg_dump >/dev/null 2>&1; then
    command -v pg_dump
    return
  fi

  local candidates=(
    "/opt/homebrew/opt/postgresql@16/bin/pg_dump"
    "/opt/homebrew/opt/libpq/bin/pg_dump"
    "/usr/local/opt/postgresql@16/bin/pg_dump"
    "/usr/local/opt/libpq/bin/pg_dump"
    "/usr/bin/pg_dump"
  )
  local p
  for p in "${candidates[@]}"; do
    if [[ -x "${p}" ]]; then
      echo "${p}"
      return
    fi
  done

  echo ""
}

WORK_DIR="$(mktemp -d)"
REMOTE=""
SSH_MUX_DIR="${HOME}/.ssh/cm"
mkdir -p "${SSH_MUX_DIR}"
chmod 700 "${SSH_MUX_DIR}" >/dev/null 2>&1 || true
SSH_MUX_PATH="${SSH_MUX_DIR}/%C"
cleanup() {
  if [[ -n "${REMOTE}" ]]; then
    ssh -p "${SSH_PORT}" -o ControlPath="${SSH_MUX_PATH}" -O exit "${REMOTE}" >/dev/null 2>&1 || true
  fi
  rm -rf "${WORK_DIR}"
}
trap cleanup EXIT

ARCHIVE_NAME="sub2api-${GOOS_TARGET}-${GOARCH_TARGET}.tar.gz"
ARCHIVE_PATH="${WORK_DIR}/${ARCHIVE_NAME}"
PKG_DIR="${WORK_DIR}/package"
mkdir -p "${PKG_DIR}"

echo "[1/6] build binary..."
(
  cd "${ROOT_DIR}"
  CGO_ENABLED=0 GOOS="${GOOS_TARGET}" GOARCH="${GOARCH_TARGET}" \
    go build -tags "${BUILD_TAGS}" -o "${PKG_DIR}/sub2api" ./cmd/server
)

if [[ "${INCLUDE_CONFIG}" == "true" ]]; then
  cp "${ROOT_DIR}/config.yaml" "${PKG_DIR}/config.yaml"
fi

if [[ "${INCLUDE_RESOURCES}" == "true" ]]; then
  cp -R "${ROOT_DIR}/resources" "${PKG_DIR}/resources"
fi

echo "[2/6] build package..."
tar -C "${PKG_DIR}" -czf "${ARCHIVE_PATH}" .

ENV_OUT="${WORK_DIR}/${SERVICE_NAME}.env"
{
  echo "DATA_DIR=${APP_DATA_DIR}"
  echo "SERVER_HOST=${APP_SERVER_HOST}"
  echo "SERVER_PORT=${APP_SERVER_PORT}"
  echo "RUN_MODE=${APP_RUN_MODE}"
  echo "SERVER_FRONTEND_URL=${APP_FRONTEND_URL}"
  echo "DATABASE_HOST=${APP_DATABASE_HOST}"
  echo "DATABASE_PORT=${APP_DATABASE_PORT}"
  echo "DATABASE_USER=${APP_DATABASE_USER}"
  echo "DATABASE_PASSWORD=${APP_DATABASE_PASSWORD}"
  echo "DATABASE_DBNAME=${APP_DATABASE_NAME}"
  echo "DATABASE_SSLMODE=${APP_DATABASE_SSLMODE}"
  echo "REDIS_HOST=${APP_REDIS_HOST}"
  echo "REDIS_PORT=${APP_REDIS_PORT}"
  echo "REDIS_PASSWORD=${APP_REDIS_PASSWORD}"
  echo "REDIS_DB=${APP_REDIS_DB}"
  if [[ -n "${APP_TOTP_ENCRYPTION_KEY}" ]]; then
    echo "TOTP_ENCRYPTION_KEY=${APP_TOTP_ENCRYPTION_KEY}"
  fi
  if [[ -n "${APP_JWT_SECRET}" ]]; then
    echo "JWT_SECRET=${APP_JWT_SECRET}"
  fi
} > "${ENV_OUT}"

SERVICE_OUT="${WORK_DIR}/${SERVICE_NAME}.service"
cat > "${SERVICE_OUT}" <<EOF
[Unit]
Description=Sub2API
After=network.target

[Service]
Type=simple
WorkingDirectory=${REMOTE_APP_DIR}
ExecStart=${REMOTE_APP_DIR}/sub2api
Restart=always
RestartSec=3
EnvironmentFile=-/etc/sub2api/${SERVICE_NAME}.env

[Install]
WantedBy=multi-user.target
EOF

DB_DUMP_NAME="sub2api.dump"
DB_DUMP_PATH="${WORK_DIR}/${DB_DUMP_NAME}"

if [[ "${MIGRATE_DATABASE}" == "true" ]]; then
  PG_DUMP_BIN="$(find_pg_dump)"
  if [[ -z "${PG_DUMP_BIN}" ]]; then
    echo "pg_dump not found, cannot migrate database"
    exit 1
  fi

  echo "[3/6] export local database..."
  PGPASSWORD="${LOCAL_DB_PASSWORD:-}" \
    "${PG_DUMP_BIN}" \
    -h "${LOCAL_DB_HOST}" \
    -p "${LOCAL_DB_PORT}" \
    -U "${LOCAL_DB_USER}" \
    -d "${LOCAL_DB_NAME}" \
    -Fc \
    -f "${DB_DUMP_PATH}"
fi

REMOTE="${SSH_USER}@${SSH_HOST}"
echo "[4/6] upload package..."
SSH_REUSE_OPTS=(
  -o ControlMaster=auto
  -o ControlPersist=600
  -o ControlPath="${SSH_MUX_PATH}"
)

# Warm up a master SSH connection so later scp/ssh reuses it (single password prompt).
ssh -p "${SSH_PORT}" "${SSH_REUSE_OPTS[@]}" "${REMOTE}" "true"

scp -P "${SSH_PORT}" "${SSH_REUSE_OPTS[@]}" "${ARCHIVE_PATH}" "${REMOTE}:/tmp/${ARCHIVE_NAME}"
scp -P "${SSH_PORT}" "${SSH_REUSE_OPTS[@]}" "${ENV_OUT}" "${REMOTE}:/tmp/${SERVICE_NAME}.env"

if [[ "${SETUP_SYSTEMD}" == "true" ]]; then
  scp -P "${SSH_PORT}" "${SSH_REUSE_OPTS[@]}" "${SERVICE_OUT}" "${REMOTE}:/tmp/${SERVICE_NAME}.service"
fi

if [[ "${MIGRATE_DATABASE}" == "true" ]]; then
  scp -P "${SSH_PORT}" "${SSH_REUSE_OPTS[@]}" "${DB_DUMP_PATH}" "${REMOTE}:/tmp/${DB_DUMP_NAME}"
fi

echo "[5/6] deploy on server..."
ssh -p "${SSH_PORT}" "${SSH_REUSE_OPTS[@]}" "${REMOTE}" bash -s -- \
  "${REMOTE_APP_DIR}" \
  "${SERVICE_NAME}" \
  "${ARCHIVE_NAME}" \
  "${DB_DUMP_NAME}" \
  "${INSTALL_DEPS}" \
  "${SETUP_SYSTEMD}" \
  "${MIGRATE_DATABASE}" \
  "${REMOTE_BOOTSTRAP_DB}" \
  "${REMOTE_DB_HOST}" \
  "${REMOTE_DB_PORT}" \
  "${REMOTE_DB_NAME}" \
  "${REMOTE_DB_USER}" \
  "${REMOTE_DB_PASSWORD}" \
  "${REMOTE_DB_SSLMODE}" \
  "${APP_SERVER_PORT}" \
  "${REMOTE_DB_ADMIN_USER_ARG}" \
  "${REMOTE_DB_ADMIN_PASSWORD_ARG}" \
  "${REMOTE_DB_ADMIN_DB_ARG}" <<'REMOTE_SCRIPT'
set -euo pipefail

REMOTE_APP_DIR="$1"
SERVICE_NAME="$2"
ARCHIVE_NAME="$3"
DB_DUMP_NAME="$4"
INSTALL_DEPS="$5"
SETUP_SYSTEMD="$6"
MIGRATE_DATABASE="$7"
REMOTE_BOOTSTRAP_DB="$8"
REMOTE_DB_HOST="$9"
REMOTE_DB_PORT="${10}"
REMOTE_DB_NAME="${11}"
REMOTE_DB_USER="${12}"
REMOTE_DB_PASSWORD="${13}"
REMOTE_DB_SSLMODE="${14}"
APP_SERVER_PORT="${15}"
REMOTE_DB_ADMIN_USER="${16-__EMPTY__}"
REMOTE_DB_ADMIN_PASSWORD="${17-__EMPTY__}"
REMOTE_DB_ADMIN_DB="${18-__EMPTY__}"

if [[ "${REMOTE_DB_ADMIN_USER}" == "__EMPTY__" ]]; then
  REMOTE_DB_ADMIN_USER=""
fi
if [[ "${REMOTE_DB_ADMIN_PASSWORD}" == "__EMPTY__" ]]; then
  REMOTE_DB_ADMIN_PASSWORD=""
fi
if [[ "${REMOTE_DB_ADMIN_DB}" == "__EMPTY__" ]]; then
  REMOTE_DB_ADMIN_DB="postgres"
fi

if [[ "$(id -u)" -eq 0 ]]; then
  SUDO=""
else
  if command -v sudo >/dev/null 2>&1; then
    SUDO="sudo"
  else
    echo "sudo not found and current user is not root"
    exit 1
  fi
fi

run_root() {
  if [[ -n "${SUDO}" ]]; then
    ${SUDO} "$@"
  else
    "$@"
  fi
}

run_as_postgres() {
  if [[ -n "${SUDO}" ]]; then
    ${SUDO} -u postgres "$@"
    return
  fi
  if [[ "$(id -un)" == "postgres" ]]; then
    "$@"
    return
  fi
  if [[ "$(id -u)" -eq 0 ]]; then
    su -s /bin/bash postgres -c "$(printf '%q ' "$@")"
    return
  fi
  echo "cannot run as postgres user"
  return 1
}

has_postgres_os_user() {
  id postgres >/dev/null 2>&1
}

is_local_db_host() {
  case "${REMOTE_DB_HOST}" in
    ""|"127.0.0.1"|"localhost"|"::1")
      return 0
      ;;
    *)
      return 1
      ;;
  esac
}

if [[ "${INSTALL_DEPS}" == "true" ]]; then
  if command -v apt-get >/dev/null 2>&1; then
    run_root apt-get update
    run_root env DEBIAN_FRONTEND=noninteractive apt-get install -y postgresql redis-server
  elif command -v dnf >/dev/null 2>&1; then
    run_root dnf install -y postgresql-server postgresql redis
  elif command -v yum >/dev/null 2>&1; then
    run_root yum install -y postgresql-server postgresql redis
  else
    echo "skip INSTALL_DEPS: no supported package manager found"
  fi
fi

find_pg_restore() {
  if command -v pg_restore >/dev/null 2>&1; then
    command -v pg_restore
    return
  fi

  local c
  for c in /usr/pgsql-*/bin/pg_restore /usr/lib/postgresql/*/bin/pg_restore /usr/bin/pg_restore; do
    if [[ -x "${c}" ]]; then
      echo "${c}"
      return
    fi
  done

  echo ""
}

install_pg_client() {
  if command -v apt-get >/dev/null 2>&1; then
    run_root apt-get update
    run_root env DEBIAN_FRONTEND=noninteractive apt-get install -y postgresql-client
    return
  fi
  if command -v dnf >/dev/null 2>&1; then
    run_root dnf install -y postgresql
    return
  fi
  if command -v yum >/dev/null 2>&1; then
    run_root yum install -y postgresql
    return
  fi

  echo "cannot auto-install pg_restore: no supported package manager"
}

install_pg_server_local() {
  if command -v apt-get >/dev/null 2>&1; then
    run_root apt-get update
    run_root env DEBIAN_FRONTEND=noninteractive apt-get install -y postgresql
    return
  fi
  if command -v dnf >/dev/null 2>&1; then
    run_root dnf install -y postgresql-server
    if command -v postgresql-setup >/dev/null 2>&1; then
      run_root postgresql-setup --initdb >/dev/null 2>&1 || true
    fi
    return
  fi
  if command -v yum >/dev/null 2>&1; then
    run_root yum install -y postgresql-server
    if command -v postgresql-setup >/dev/null 2>&1; then
      run_root postgresql-setup --initdb >/dev/null 2>&1 || true
    fi
    return
  fi
}

start_postgres_service() {
  if command -v systemctl >/dev/null 2>&1; then
    if run_root systemctl start postgresql >/dev/null 2>&1; then return 0; fi
    if run_root systemctl start postgresql.service >/dev/null 2>&1; then return 0; fi
    if run_root systemctl start postgresql@16-main >/dev/null 2>&1; then return 0; fi
    if run_root systemctl start postgresql-16 >/dev/null 2>&1; then return 0; fi
  fi
  if command -v service >/dev/null 2>&1; then
    if run_root service postgresql start >/dev/null 2>&1; then return 0; fi
    if run_root service postgresql-16 start >/dev/null 2>&1; then return 0; fi
  fi
  return 1
}

run_root mkdir -p "${REMOTE_APP_DIR}"
run_root tar -xzf "/tmp/${ARCHIVE_NAME}" -C "${REMOTE_APP_DIR}"
run_root mkdir -p "${REMOTE_APP_DIR}/data" "${REMOTE_APP_DIR}/logs" "/etc/sub2api"

run_root mv "/tmp/${SERVICE_NAME}.env" "/etc/sub2api/${SERVICE_NAME}.env"
run_root chmod 600 "/etc/sub2api/${SERVICE_NAME}.env"

if [[ "${SETUP_SYSTEMD}" == "true" ]]; then
  run_root mv "/tmp/${SERVICE_NAME}.service" "/etc/systemd/system/${SERVICE_NAME}.service"
  run_root systemctl daemon-reload
  run_root systemctl enable "${SERVICE_NAME}"
fi

if [[ "${MIGRATE_DATABASE}" == "true" ]]; then
  REMOTE_DB_HOST_EFFECTIVE="${REMOTE_DB_HOST}"

  PG_RESTORE_BIN="$(find_pg_restore)"
  if [[ -z "${PG_RESTORE_BIN}" ]]; then
    echo "pg_restore not found, trying to install PostgreSQL client..."
    install_pg_client
    PG_RESTORE_BIN="$(find_pg_restore)"
  fi
  if [[ -z "${PG_RESTORE_BIN}" ]]; then
    echo "pg_restore not found on server after install attempt"
    exit 1
  fi

  if ! command -v pg_isready >/dev/null 2>&1; then
    install_pg_client
  fi

  if is_local_db_host; then
    if ! pg_isready -h "${REMOTE_DB_HOST_EFFECTIVE}" -p "${REMOTE_DB_PORT}" >/dev/null 2>&1; then
      echo "local PostgreSQL is not ready, trying to install/start service..."
      install_pg_server_local
      start_postgres_service || true
    fi

    if ! pg_isready -h "${REMOTE_DB_HOST_EFFECTIVE}" -p "${REMOTE_DB_PORT}" >/dev/null 2>&1; then
      if pg_isready -h "/var/run/postgresql" -p "${REMOTE_DB_PORT}" >/dev/null 2>&1; then
        REMOTE_DB_HOST_EFFECTIVE="/var/run/postgresql"
      fi
    fi
  fi

  if ! pg_isready -h "${REMOTE_DB_HOST_EFFECTIVE}" -p "${REMOTE_DB_PORT}" >/dev/null 2>&1; then
    echo "PostgreSQL is not reachable at ${REMOTE_DB_HOST}:${REMOTE_DB_PORT}"
    echo "Please ensure DB is running and set REMOTE_DB_HOST/REMOTE_DB_PORT correctly."
    exit 1
  fi

  AUTO_BOOTSTRAP_LOCAL_DB="false"
  if is_local_db_host && has_postgres_os_user; then
    AUTO_BOOTSTRAP_LOCAL_DB="true"
  fi

  if [[ "${REMOTE_BOOTSTRAP_DB}" == "true" || "${AUTO_BOOTSTRAP_LOCAL_DB}" == "true" ]]; then
    if has_postgres_os_user; then
      run_as_postgres psql -v ON_ERROR_STOP=1 <<SQL
DO \$\$
BEGIN
  IF NOT EXISTS (SELECT 1 FROM pg_roles WHERE rolname = '${REMOTE_DB_USER}') THEN
    EXECUTE format('CREATE ROLE %I LOGIN PASSWORD %L', '${REMOTE_DB_USER}', '${REMOTE_DB_PASSWORD}');
  ELSE
    EXECUTE format('ALTER ROLE %I LOGIN PASSWORD %L', '${REMOTE_DB_USER}', '${REMOTE_DB_PASSWORD}');
  END IF;
END
\$\$;
SELECT format('CREATE DATABASE %I OWNER %I', '${REMOTE_DB_NAME}', '${REMOTE_DB_USER}')
WHERE NOT EXISTS (SELECT 1 FROM pg_database WHERE datname = '${REMOTE_DB_NAME}')
\gexec
SQL
    elif [[ -n "${REMOTE_DB_ADMIN_USER}" ]]; then
      if ! command -v psql >/dev/null 2>&1; then
        echo "psql not found on server for bootstrap"
        exit 1
      fi
      PGPASSWORD="${REMOTE_DB_ADMIN_PASSWORD}" PGSSLMODE="${REMOTE_DB_SSLMODE}" \
        psql \
          -v ON_ERROR_STOP=1 \
          -h "${REMOTE_DB_HOST_EFFECTIVE}" \
          -p "${REMOTE_DB_PORT}" \
          -U "${REMOTE_DB_ADMIN_USER}" \
          -d "${REMOTE_DB_ADMIN_DB}" <<SQL
DO \$\$
BEGIN
  IF NOT EXISTS (SELECT 1 FROM pg_roles WHERE rolname = '${REMOTE_DB_USER}') THEN
    EXECUTE format('CREATE ROLE %I LOGIN PASSWORD %L', '${REMOTE_DB_USER}', '${REMOTE_DB_PASSWORD}');
  ELSE
    EXECUTE format('ALTER ROLE %I LOGIN PASSWORD %L', '${REMOTE_DB_USER}', '${REMOTE_DB_PASSWORD}');
  END IF;
END
\$\$;
SELECT format('CREATE DATABASE %I OWNER %I', '${REMOTE_DB_NAME}', '${REMOTE_DB_USER}')
WHERE NOT EXISTS (SELECT 1 FROM pg_database WHERE datname = '${REMOTE_DB_NAME}')
\gexec
SQL
    else
      if [[ "${REMOTE_BOOTSTRAP_DB}" == "true" ]]; then
        echo "REMOTE_BOOTSTRAP_DB=true but no postgres OS user and no REMOTE_DB_ADMIN_USER provided"
        exit 1
      fi
    fi
  fi

  PGPASSWORD="${REMOTE_DB_PASSWORD}" PGSSLMODE="${REMOTE_DB_SSLMODE}" \
    "${PG_RESTORE_BIN}" \
    --clean \
    --if-exists \
    --no-owner \
    --no-privileges \
    -h "${REMOTE_DB_HOST_EFFECTIVE}" \
    -p "${REMOTE_DB_PORT}" \
    -U "${REMOTE_DB_USER}" \
    --dbname="${REMOTE_DB_NAME}" \
    "/tmp/${DB_DUMP_NAME}"
fi

if [[ "${SETUP_SYSTEMD}" == "true" ]]; then
  run_root systemctl restart "${SERVICE_NAME}"
  run_root systemctl --no-pager --full status "${SERVICE_NAME}" || true
fi

if command -v curl >/dev/null 2>&1; then
  curl -fsS "http://127.0.0.1:${APP_SERVER_PORT}/health" || true
fi

rm -f "/tmp/${ARCHIVE_NAME}" "/tmp/${DB_DUMP_NAME}"
REMOTE_SCRIPT

echo "[6/6] done"
echo "service logs:"
echo "  ssh -p ${SSH_PORT} ${REMOTE} 'sudo journalctl -u ${SERVICE_NAME} -f'"
echo "health:"
echo "  curl http://${SSH_HOST}:${APP_SERVER_PORT}/health"

#!/usr/bin/env bash
# Smoke-test the Compose image with fresh in-memory storage and no host ports.
set -euo pipefail
cd "$(dirname "$0")/.."

compose=(docker compose --env-file /dev/null -f docker-compose.yml config)
unset MYSQL_PASSWORD MYSQL_ROOT_PASSWORD JWT_SECRET
if "${compose[@]}" --quiet >/dev/null 2>&1; then
  echo 'Compose accepted missing credentials' >&2
  exit 1
fi
export MYSQL_PASSWORD=fixture-only MYSQL_ROOT_PASSWORD=fixture-admin-only
export JWT_SECRET=fixture-only-secret-for-compose-validation
image=$("${compose[@]}" --images | grep '^mysql:')
[[ "$image" = mysql:8.4.13.1 ]]
"${compose[@]}" --volumes | grep -qx mysql_data_84

cat backend/migrations/init.sql backend/migrations/insert_test_data.sql |
  docker run --rm -i --pull=never --network=none --user mysql:mysql \
    --cap-drop=ALL --security-opt=no-new-privileges \
    --tmpfs /var/lib/mysql:rw,mode=1777,size=1024m \
    --tmpfs /var/run/mysqld:rw,mode=1777 \
    --tmpfs /docker-entrypoint-initdb.d:rw,mode=1777 \
    --entrypoint bash "$image" -c '
set -euo pipefail
export MYSQL_USER=user MYSQL_DATABASE=flowgrid MYSQL_ROOT_HOST=localhost
export MYSQL_PASSWORD="$(od -An -N24 -tx1 /dev/urandom | tr -d " \n")"
export MYSQL_ROOT_PASSWORD="$(od -An -N24 -tx1 /dev/urandom | tr -d " \n")"
[[ ${#MYSQL_PASSWORD} = 48 && ${#MYSQL_ROOT_PASSWORD} = 48 ]]
cat > /docker-entrypoint-initdb.d/fixture.sql
docker-entrypoint.sh mysqld --skip-log-bin >/tmp/init.log 2>&1 &
server=$!
query() {
  MYSQL_PWD="$MYSQL_PASSWORD" mysql --protocol=tcp -h127.0.0.1 -uuser -BN flowgrid -e "$1"
}
for attempt in {1..90}; do
  if ! kill -0 "$server" 2>/dev/null; then
    grep "ERROR" /tmp/init.log >&2 || true
    exit 1
  fi
  if query "SELECT 1" >/dev/null 2>&1; then break; fi
  sleep 1
done
[[ "$(query "SELECT @@version_with_update")" = 8.4.13.1 ]]
[[ "$(query "SELECT COUNT(*) FROM information_schema.tables WHERE table_schema=DATABASE()")" -eq 11 ]]
[[ "$(query "SELECT COUNT(*) FROM information_schema.referential_constraints WHERE constraint_schema=DATABASE()")" -eq 14 ]]
[[ "$(query "SELECT COUNT(*) FROM tasks")" -gt 0 ]]
remote=$(MYSQL_PWD="$MYSQL_ROOT_PASSWORD" mysql --protocol=socket -uroot -BN \
  -e "SELECT COUNT(*) FROM mysql.user WHERE User=\"root\" AND Host<>\"localhost\"")
[[ "$remote" -eq 0 ]]
MYSQL_PWD="$MYSQL_ROOT_PASSWORD" mysqladmin --protocol=socket -uroot shutdown
wait "$server"
echo "MySQL initialization, schema, sample data and local root access OK"
'

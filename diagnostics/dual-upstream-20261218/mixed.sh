#!/bin/sh
set -eu
case "${SUB2API_TEST_EXTERNAL_POSTGRES_DSN:-}" in
  postgres://*@dual-upstream-test-pg-20261218:5432/dual_mixed_*\?sslmode=disable) ;;
  *) echo "disposable PostgreSQL fixture required" >&2; exit 1 ;;
esac
test "${SUB2API_TEST_EXTERNAL_REDIS_ADDR:-}" = dual-upstream-test-redis-20261218:6379
cd /src
for version in c0c7121fc 319f9f6e24; do
 mkdir "/tmp/$version"
 git -c safe.directory=/src archive "$version" backend | tar -xf - -C "/tmp/$version"
 cp diagnostics/dual-upstream-20261218/mixed_test.go.txt "/tmp/$version/backend/internal/infrastructure/repository/dual_rolling_test.go"
 (cd "/tmp/$version/backend" && go test -tags=integration -c -o "/tmp/$version/run" ./internal/infrastructure/repository)
done
run_phase() {
 (cd "/tmp/$1/backend/internal/infrastructure/repository" && DUAL_PHASE="$2" "/tmp/$1/run" -test.run '^TestDualRolling$' -test.v -test.timeout=5m)
}
if [ "${DUAL_FRESH_ONLY:-}" = 1 ]; then
 run_phase 319f9f6e24 fresh
 exit 0
fi
run_phase c0c7121fc old &
old_pid=$!
for n in $(seq 1 90); do
 test ! -e /tmp/old-ready || break
 kill -0 "$old_pid"
 sleep 1
done
test -e /tmp/old-ready
run_phase 319f9f6e24 new
wait "$old_pid"
run_phase c0c7121fc rollback

#!/bin/bash
# Run the test programs on an installed machine, as the server's account. Run as
# root: ./test.sh <folder with the *.test programs> [test flags]
set -euo pipefail
from=$(realpath "$1")
shift
units=/run/systemd/system
cleanup() {
	systemctl stop octopark-probe.socket 2>/dev/null || true
	rm -f /run/systemd/system/octopark-probe.socket /run/systemd/system/octopark-probe@.service
	rm -f /run/systemd/system/octopark-probe@.service.d/zzzz-isolation.conf /opt/octopark/probe
	systemctl daemon-reload
}
trap cleanup EXIT

# The same units as for scripts, but running the test program.
install -m 755 "$from/resort.test" /opt/octopark/probe
sed 's#script.sock#probe.sock#' /etc/systemd/system/octopark-script.socket >"$units/octopark-probe.socket"
sed -e 's#^ExecStart=.*#ExecStart=/opt/octopark/probe#' -e 's#OCTOPARK_WORKER=1#OCTOPARK_PROBE=1#' \
	/etc/systemd/system/octopark-script@.service >"$units/octopark-probe@.service"
mkdir -p "$units/octopark-probe@.service.d"
sed 's#/opt/octopark/resort#/opt/octopark/probe#' /etc/systemd/system/octopark-script@.service.d/zzzz-isolation.conf \
	>"$units/octopark-probe@.service.d/zzzz-isolation.conf"
systemctl daemon-reload
systemctl start octopark-probe.socket

status=0
for test in "$from"/*.test; do
	echo "== $(basename "$test")"
	(cd "$from" && GOMAXPROCS=2 setpriv --reuid octopark --regid octopark --init-groups nice "$test" -test.timeout 1500s "$@") || status=1
done
exit $status

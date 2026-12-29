#!/bin/bash
# Usage, from the top folder:  bash 11-Experiment/capture.sh
# Captures 3 connections of each setup at a 50 ms round trip
set -e
cd "$(dirname "$0")"
HERE=$(basename "$PWD")
on() { docker compose exec -T "$@"; }

docker compose up -d
on router go build -o /tmp/router $HERE/router.go
on collector go build -o /tmp/collector $HERE/collector.go
for m in router collector; do
  on $m ethtool -K eth0 tso off gso off gro off
  on $m tc qdisc replace dev eth0 root netem delay 25ms limit 100000
done

for setup in today pq pq-ica; do
  docker compose exec -d router /tmp/router -setup $setup
  docker compose exec -d collector tcpdump -i eth0 -U -w $HERE/$setup.pcap tcp port 9339
  sleep 2
  on collector /tmp/collector -setup $setup -rtt 50 -runs 3
  sleep 1
  on collector pkill tcpdump
  on router pkill -f /tmp/router
done
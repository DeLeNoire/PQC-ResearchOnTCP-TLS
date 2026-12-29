#!/bin/bash
# Usage, from the top folder:  bash 11-Experiment/run.sh
# Runs every setup at every delay and writes results.csv
set -e

cd "$(dirname "$0")"     # work from this script's own folder
HERE=$(basename "$PWD")  # its name, such as 11-Experiment

# stop early if a file from an earlier block is missing
for f in go.mod \
  8-mTLS/Router/{root.crt,router.crt,router.key} \
  8-mTLS/Collector/{root.crt,collector.crt,collector.key} \
  10-ML-DSA/Router/{root.crt,router.crt,router.key} \
  10-ML-DSA/Collector/{root.crt,collector.crt,collector.key} \
  10-ML-DSA/Router/ica-{root.crt,intermediate.crt,router.crt,router.key} \
  10-ML-DSA/Collector/ica-{root.crt,intermediate.crt,collector.crt,collector.key}; do
  if [ ! -f "../$f" ]; then echo "missing: $f"; exit 1; fi
done

RTTS="0 10 50 100" # round trip in ms
SETUPS="today pq pq-ica"
RUNS=30

on() { docker compose exec -T "$@"; }

docker compose up -d --build
on router go build -o /tmp/router $HERE/router.go
on collector go build -o /tmp/collector $HERE/collector.go

# send normal 1500-byte packets instead of large merged ones
for m in router collector; do
  on $m ethtool -K eth0 tso off gso off gro off
done

echo "setup,rtt_ms,run,dial_ms,reply_ms" > results.csv

for rtt in $RTTS; do
  # half the delay on each side adds up to one round trip
  for m in router collector; do
    on $m tc qdisc replace dev eth0 root netem delay $((rtt * 500))us limit 100000
  done
  on collector ping -c 3 -q router | tail -1

  for setup in $SETUPS; do
    docker compose exec -d router /tmp/router -setup $setup
    sleep 1
    on collector /tmp/collector -setup $setup -rtt $rtt -runs $RUNS >> results.csv
    on router pkill -f /tmp/router
    echo "done: $setup at $rtt ms"
  done
done
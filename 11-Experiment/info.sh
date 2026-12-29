#!/bin/bash
# Usage, from the top folder:  bash 11-Experiment/info.sh
# Collects everything the README needs into info.txt. Changes nothing else.
cd "$(dirname "$0")"
on() { docker compose exec -T "$@" 2>&1; }
{
  echo "chip:    $(uname -m), $(sysctl -n machdep.cpu.brand_string 2>/dev/null)"
  echo "macos:   $(sw_vers -productVersion 2>/dev/null)"
  echo "docker:  $(docker --version)"
  echo "commit:  $(git rev-parse --short HEAD 2>&1)"
  docker compose up -d >/dev/null 2>&1
  echo "kernel:  $(on router uname -r)"
  echo "go:      $(on router go version)"
  echo "tcp:     $(on collector sysctl -n net.ipv4.tcp_congestion_control)"
  echo "mtu:     $(on router cat /sys/class/net/eth0/mtu)"
  echo
  echo "files:"
  ls -l *.csv *.pcap runs 2>/dev/null
  echo
  bash summary.sh
  for s in today pq pq-ica; do
    if [ -f $s.pcap ]; then
      echo
      echo "$s.pcap, first connection: seconds, port sent to, bytes"
      on collector tcpdump -r "$(basename "$PWD")/$s.pcap" -ttttt -nn 2>/dev/null |
        awk '/length [1-9]/ { if (!p) { split($3, a, "."); p = a[5] } if (index($0, "." p " ") || index($0, "." p ":")) print $1, $5, $NF }'
    else
      echo; echo "$s.pcap: not found, run capture.sh first"
    fi
  done
} | tee info.txt
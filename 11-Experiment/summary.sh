#!/bin/bash
# Usage, from the top folder:  bash 11-Experiment/summary.sh
# Median times in ms. dial = TCP + TLS handshake, rest = request until reply
cd "$(dirname "$0")"

median() { # reads "group value" lines, prints the middle value of each group
  sort -k1,1 -k2,2n | awk '
    function show() { m = n % 2 ? v[(n+1)/2] : (v[n/2] + v[n/2+1]) / 2; print g, m }
    { if (n && $1 != g) { show(); n = 0 } g = $1; v[++n] = $2 }
    END { if (n) show() }'
}
rows() { tail -n +2 results.csv; }

echo "setup    rtt   dial    rest    total"
join <(rows | awk -F, '{print $1 "," $2, $4}' | median) \
     <(rows | awk -F, '{print $1 "," $2, $5 - $4}' | median) |
join - <(rows | awk -F, '{print $1 "," $2, $5}' | median) |
  tr ',' ' ' | sort -k2,2n -k1,1 |
  awk '{printf "%-8s %-5s %-7.1f %-7.1f %.1f\n", $1, $2, $3, $4, $5}'
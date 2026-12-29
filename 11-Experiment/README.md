# Experiment 11: how long does a post-quantum handshake take over distance?

One collector connects to one router, and I measure the time until the first
telemetry reply comes back. I repeat it with today's crypto, with
post-quantum crypto, and with post-quantum crypto plus an intermediate
certificate, at four different network delays.

I expected post-quantum to cost almost nothing on its own, and the
intermediate certificate to add one round trip. The first part held. The
second didn't: it added two.

## Topology

```
 +------------- Linux VM (Docker Desktop on a MacBook Pro) -------------+
 |                                                                      |
 |   collector                                  router                  |
 |   TLS client, runs the clock                 TLS server, port 9339   |
 |   delay: half the RTT                        delay: half the RTT     |
 |       |                                          |                   |
 |       +--------------- Docker bridge ------------+                   |
 |            1,500-byte packets, no speed limit, no loss               |
 +----------------------------------------------------------------------+
```

The collector dials the router, the same direction as gNMI dial-in. The
message itself is a short test string, not real gNMI.

## What I compared

| Setup | Key exchange | Certificates | Sent by each side |
|---|---|---|---|
| `today` | X25519 | Ed25519 | 1 certificate |
| `pq` | X25519 + ML-KEM-768 | ML-DSA-65 | 1 certificate |
| `pq-ica` | X25519 + ML-KEM-768 | ML-DSA-65 | 2 certificates |

In `pq-ica` the chain is root -> intermediate -> router or collector. Both
sides already hold the root, so it is never sent. Every setup uses TLS 1.3
with certificates on both sides.

## Environment

| | |
|---|---|
| Date | 2026-12-29 |
| Machine | MacBook Pro, Apple M1, macOS 27.3.1 |
| Docker | 29.10.2 |
| Linux kernel | 7.0.14-linuxkit |
| Go | 1.27.5, linux/arm64 |
| TCP algorithm | CUBIC |
| MTU | 1500 |
| Commit | 49d867d |

TSO, GSO and GRO are off, so packets on the wire are normal size.

## Running it

From the top folder, with Docker Desktop open:

```bash
go run 8-mTLS/CA/makecerts.go
go run 10-ML-DSA/CA/makecerts.go
go run 10-ML-DSA/CA/makeIntermediateCerts.go

bash 11-Experiment/run.sh
bash 11-Experiment/summary.sh
bash 11-Experiment/capture.sh
bash 11-Experiment/info.sh
```

The first three lines are only needed once. `run.sh` does 30 connections for
each setup at each delay and overwrites `results.csv`, so older runs are kept
in `runs/`. `capture.sh` records a few connections at 50 ms for Wireshark.
`info.sh` prints the environment, the medians and the packet times.

The clock starts when the collector dials and stops when the telemetry reply
arrives. I don't stop it when the handshake finishes, because block 08 showed
that the collector can think it's connected when the router is about to
refuse it.

## Results

Handshake size, in bytes of TCP payload:

| Setup | ClientHello | Router's reply | Collector's reply | Total |
|---|---|---|---|---|
| `today` | 247 | 758 | 478 | 1,483 |
| `pq` | 1,431 | 10,281 | 8,913 | 20,625 |
| `pq-ica` | 1,431 | 15,780 | 14,412 | 31,623 |

Time to the first reply, in ms, median of 30 (slowest in brackets):

| RTT | `today` | `pq` | `pq-ica` |
|---|---|---|---|
| 0 | 1.1 (6.0) | 3.8 (5.5) | 4.2 (7.9) |
| 10 | 34.9 (37.1) | 39.3 (48.2) | 59.7 (68.7) |
| 50 | 159.0 (166.8) | 165.1 (172.0) | 267.2 (275.6) |
| 100 | 308.2 (315.8) | 315.3 (341.9) | 518.4 (525.8) |

Extra time compared with `today`:

| RTT | `pq` | `pq-ica` | `pq-ica` in round trips |
|---|---|---|---|
| 10 | 4.4 | 24.8 | 2.5 |
| 50 | 6.1 | 108.2 | 2.2 |
| 100 | 7.1 | 210.2 | 2.1 |

The same medians split in two. `dial` is TCP plus the TLS handshake, and
`rest` is from sending the request to getting the reply:

| RTT | `today` dial / rest | `pq` dial / rest | `pq-ica` dial / rest |
|---|---|---|---|
| 0 | 0.9 / 0.2 | 3.2 / 0.6 | 3.3 / 0.9 |
| 10 | 23.7 / 11.2 | 27.6 / 11.5 | 37.6 / 22.0 |
| 50 | 106.2 / 51.8 | 112.5 / 52.6 | 164.2 / 103.7 |
| 100 | 205.6 / 101.9 | 212.6 / 102.7 | 314.2 / 203.6 |

Each column is its own median, so the two don't always add up exactly to the
total.

## What is happening

`today` takes about three round trips: one for TCP, one for TLS, and one for
the request and its reply. `pq` takes the same three. Its messages are about
14 times bigger, but they still fit in what TCP will send in one go.

That limit is 10 packets here, or 14,480 bytes. With the intermediate
certificate, both sides run into it. This is the first connection in
`pq-ica.pcap`, at 50 ms RTT:

```
  time (ms)   sent by      packets
     55.8     collector    ClientHello, 1,431 bytes
     82.0     router       10 packets, 14,480 bytes
                           ... waits 50.8 ms ...
    132.8     router       1 packet, the last 1,300 bytes
    159.6     collector    10 packets, 14,412 bytes
                           ... waits 51.1 ms ...
    210.8     collector    1 packet, the 39-byte request
    237.7     router       the reply, 43 bytes
```

The router's wait is the expected one: its reply needs 11 packets. The
collector's is easy to miss, because on paper its reply fits. It does, but it
uses all 10 packets, so the small request behind it has to wait. In `pq.pcap`
the request leaves right behind the certificate, with no gap.

The split medians show the same thing. At 50 ms, `pq-ica` is 58.0 ms slower
than `today` in `dial` (the router's wait) and 51.9 ms slower in `rest` (the
collector's wait).

The collector's wait also seems to depend on the TCP algorithm. My runs used
CUBIC. In a separate check (run by Claude in a Linux sandbox with a simulated
50 ms RTT, 9 connections each), `pq-ica` took 208 ms with BBR and 255 ms with
Reno. That is one extra round trip against two. I haven't repeated that check
myself.

The packet times are taken on the collector's interface, after its own delay
has been added. That is why the router's reply shows up about 26 ms after the
ClientHello and not 50.

## Evidence

| What | Where |
|---|---|
| Raw timings | `runs/mac-docker-run1.csv` |
| Environment, medians and packet times | `info.txt` |
| Packet captures at 50 ms | `today.pcap`, `pq.pcap`, `pq-ica.pcap` |

To see both waits, open `pq-ica.pcap`, filter on
`tcp.stream == 0 && tcp.len > 0`, and follow the Time column.

## What this doesn't show

- It's one router, so it says nothing yet about hundreds reconnecting.
- It ran in a VM on a laptop. The round-trip counts should carry over to
  other machines. The exact milliseconds won't.
- `today` uses Ed25519. The comparison in the paper will use ECDSA P-256.
- There was no packet loss and no speed limit.
- The setups always ran in the same order.

## Related work

The extra round trip from large certificates is already known:

- [The impact of data-heavy, post-quantum TLS 1.3](https://eprint.iacr.org/2024/176.pdf)
- [Post-Quantum OpenID Connect](https://arxiv.org/pdf/2612.40065)
- [The impact of ML-KEM and ML-DSA on mTLS](https://pkic.org/events/2025/pqc-conference-austin-us/THU_BREAKOUT_1200_Mila-Anastasova_The-impact-of-ML-KEM-and-ML-DSA-on-mTLS-connection-Time-To-Last-Byte.pdf) (slides)

I still need to check whether anyone has described the second wait on the
collector's side, or measured one collector reconnecting to many routers.

## Next

Repeat with BBR and Reno, add ECDSA P-256, then move from one router to 50,
200 and 500 with a limited link speed.
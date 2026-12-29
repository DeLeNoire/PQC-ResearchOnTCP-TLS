
- Handshake bytes: 247 + 758 + 478 = 1,483
- Round trips before the request: 1
- Finding: Dial succeeds even when the router refuses the collector



# Block 08: Mutual TLS

## Question

What does it cost for the collector to prove its identity too, and what
happens when it can't?

## What changed from block 07

- The router sends a CertificateRequest and only accepts a collector whose
  certificate was signed by the lab root.
- The collector sends its own Certificate and CertificateVerify.

## Setup

| Item | Value |
|---|---|
| Machine | MacBook Pro, loopback (lo0) |
| Go version | ____ |
| Commit | ____ |
| Protocol | TLS 1.3, session tickets off |
| Key exchange | X25519 |
| Certificates | Ed25519, one per side, signed directly by the root |

## Handshake

```
collector                                            router
  |-- ClientHello --------------------------- 247 --->|
  |                                                   |
  |<- ServerHello                                     |
  |   CertificateRequest                              |
  |   Certificate, CertificateVerify, Finished - 758 -|
  |                                                   |
  |-- Certificate, CertificateVerify, Finished  478 ->|
  |-- request -------------------------------- 39 --->|
  |<- reply ---------------------------------- 43 ----|
```

EncryptedExtensions is left out of the drawing. All sizes are TCP payload
bytes.

## Results

### Bytes sent

| Message | Direction | Good | No collector certificate |
|---|---|---|---|
| ClientHello | to router | 247 | 247 |
| Router's reply | to collector | 758 | 758 |
| Collector's reply | to router | 478 | 94 |
| **Handshake total** | | **1,483** | **1,099** |
| Request | to router | 39 | 39 |
| Telemetry reply | to collector | 43 | none |

Round trips before the request is sent: 1 in both runs.

### How each run ended

| | Good | No collector certificate |
|---|---|---|
| Router | got `get-optical-power` | `client didn't provide a certificate` |
| Collector | got `optical-power=-3.2dBm` | `certificate required` |
| Last TLS message | close_notify | alert: certificate required |
| Where the collector stopped | - | `conn.Read` check, FailureCollector.go line 69 |

## Findings

1. **A successful Dial does not mean the router accepted the collector.**
   In the failure run, Dial returned no error and the request was sent. The
   refusal only appeared at the next Read.
2. **The collector's certificate and signature add 384 bytes** to its reply
   (478 - 94): 285 for the certificate, 64 for the signature, 35 for headers.
3. **A missing certificate is stated, not silent.** The collector sends an
   empty Certificate message and no CertificateVerify.

## What this means for the experiments

- Stop the recovery clock at the first telemetry reply, not at Dial.
- Count a connection as failed only if the reply never arrives.

## Limits

- Loopback: very large packets and no delay, so no timing is reported.
- One collector and one router, one run each.
- Root signs directly. There is no intermediate certificate yet.
- Ed25519 certificates. The Paper A baseline is ECDSA P-256.


## How to rerun

From the top folder, with the router and collector in separate terminals:

```bash
go run 8-mTLS/CA/makecerts.go               # once
go run 8-mTLS/Router/router.go
go run 8-mTLS/Collector/collector.go        # good run
go run 8-mTLS/Collector/FailureCollector.go # failure run, restart router first
```

### Terminal output, failure run

```
router:     panic: tls: client didn't provide a certificate
            8-mTLS/Router/router.go:62
collector:  panic: remote error: tls: certificate required
            8-mTLS/Collector/FailureCollector.go:69
```


____
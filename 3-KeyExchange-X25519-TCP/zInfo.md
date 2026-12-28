The hardcoded keys in the code is not ideal.

The secure thing can be acheived based on the private and public keys. Private keeping it for themselves, and the public being shared.

# Elliptic Curve Diffie-Hellman

## X25519

X25519 is a specific elliptic-curve Diffie-Hellman function. It uses the Curve25519 elliptic curve to perform key agreement.

| Property      | Value                          |
| ------------- | ------------------------------ |
| Algorithm     | ECDH                           |
| Curve         | Curve25519                     |
| Private key   | 32 bytes                       |
| Public key    | 32 bytes                       |
| Shared secret | 32 bytes                       |
| Security      | Approximately 128-bit security |

## Worked example

Simple numbers for how Alice and Bob generate the same secret. This is not actual X25519 mathematics, but the concept is the same.

| Party | Private key |
| ----- | ----------- |
| Alice | 3           |
| Bob   | 7           |

### 1. Agree on public parameters

Both agree on two public numbers. These are not secret. Anyone can know them.

| Parameter | Value |
| --------- | ----- |
| Prime     | 23    |
| Generator | 5     |

### 2. Each side generates a public key

| Party | Has                        | Calculation                   | Public key |
| ----- | -------------------------- | ----------------------------- | ---------- |
| Alice | Private key 3, generator 5 | 5^3 mod 23 = 125 mod 23       | 10         |
| Bob   | Private key 7, generator 5 | 5^7 mod 23 = 78125 mod 23     | 17         |

### 3. Exchange public keys

Alice sends 10 to Bob. Bob sends 17 to Alice.

|         | Alice | Bob |
| ------- | ----- | --- |
| Private | 3     | 7   |
| Public  | 10    | 17  |

### 4. Each side calculates the shared secret

Alice uses Bob's public key (17) and her private key (3). Bob uses Alice's public key (10) and his private key (7).

| Party | Calculation                   | Shared secret |
| ----- | ----------------------------- | ------------- |
| Alice | 17^3 mod 23 = 4913 mod 23     | 14            |
| Bob   | 10^7 mod 23                   | 14            |

Both have the same secret. Alice and Bob independently calculated it without transmitting it.

### 5. What an attacker sees

| Information      | Value |
| ---------------- | ----- |
| Prime            | 23    |
| Generator        | 5     |
| Alice public key | 10    |
| Bob public key   | 17    |

The attacker does not know:

- Alice's private key (3)
- Bob's private key (7)

With real cryptographic parameters, recovering the private key from the public information is computationally infeasible.

---

the both sides can send the keys whenever and whoever first 

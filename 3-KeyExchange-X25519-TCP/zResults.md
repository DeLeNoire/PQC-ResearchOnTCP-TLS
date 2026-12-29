
                  collector sends     router sends      total
X25519            32                  32                64   <- captured

then:  secret = 32 bytes  -->  AES-GCM, 45 and 49   (unchanged)


Solves: two programs that share nothing in advance now get the same key, even while someone records everything. Because the keys are fresh each time, breaking one session doesn't expose the others.


Main limit: you share a secret with someone, but you don't know who. An attacker sitting in the middle can do this:

collector              attacker               router
   |---- A --------------->|                     |
   |                       |---- M ------------->|   swaps in its own key
   |                       |<--- B --------------|
   |<--- M ----------------|                     |
   |                       |                     |
 secret 1 <-- shared --> knows both <-- shared --> secret 2


All the limits, and what fixes each :
Limit in block 03	                                                        Fixed in
No proof of who sent the public key	                                        signatures
Even with signatures, whose signing key is it?	                            certificates
Raw secret used directly as the key, same key both ways	                    HKDF
Old messages could be replayed within a session	                            TLS, which counts records
A quantum computer can work out the secret from the recorded public keys	  ML-KEM


post Quantum algo for the replacement of the x25519 ---> ML-KEM



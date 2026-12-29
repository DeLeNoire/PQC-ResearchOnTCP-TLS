 secret (X25519)  +  hash of A,B
              \      /
               HKDF
              /      \
"collector to router"   "router to collector"
        |                        |
      key 1                    key 2
collector seals           router seals
router opens              collector opens


one shared secret , and as many separate keys as you needed . 
Each key gets a label, so the two directions never share a key. The handshake's fingerprint goes in too, so the keys belong only to this conversation.

This fixes the last question's problem: a nonce must never repeat under the same key. With one key per direction, the two sides can't clash.


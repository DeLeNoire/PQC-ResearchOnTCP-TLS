proving who sent the key. I'll test it first, including an attacker's fake key.


The idea: 
the router gets a second key pair, used only for signing. 
It lasts for years, while the X25519 key lasts one connection. 
The router signs both public keys, so the signature belongs to this conversation only. 

before anything: copy router.pub to the collector

collector                                    router (holds router.key)
   |---- A (32) ------------------------------->|
   |                                            | sign(A + B)
   |<--- B (32) + signature (64) = 96 bytes ----|
   | check with router.pub
   | good: carry on     
     bad: stop


The ED25519 actual maths and concepts : 

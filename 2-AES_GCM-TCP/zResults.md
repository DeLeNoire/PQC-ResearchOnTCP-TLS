The data is 45 Bytes 

17  + 28 =  45    request
21  + 28 =  49    reply
100 + 28 = 128
      |
      +-- 12 nonce  (so the same message never looks the same)
      +-- 16 tag    (so any change is detected)

irrelevent of the meassage size the + 28 is constant.


The Message is same as the BareTCP of 17 Bytes but 

What isn't solved	          The key is hardcoded in both files, so anyone with the repo can decrypt
Also not solved	Replay:     The same 45 bytes sent again would be accepted

The data is not readable in wireshark as it was using aes gcm.seal with an secret key . if it can hace the secret key it can , the same as Man in the middle attack also . 
keys.log need to explore.

since the client / server , here router and connector have same key they can encrypt and decrypt messages sent by each other.

------------------------------------------------------------------------------------------------------------

The middle tampered scenario :

connector                        router
  |-- 45 bytes, 1 bit wrong ------->|
  |                                 | Open checks the tag: mismatch
  |                                 | panic: message authentication failed
  |<-------- connection closes -----|
  | Read gets nothing back
  | panic: EOF

the wireshark having no visible marker of the tampering with the bytes sent . 
sort of symbolizing what the receiver side till the AES concept of the tag is checked with same secret key the tampering is not aparent.
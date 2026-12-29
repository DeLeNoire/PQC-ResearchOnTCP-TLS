What signatures don't solve: \
the signature proves the sender holds some private key, 
but the collector still needed router.pub copied over in advance. 
Scaling Problem : With 500 routers, that's 500 files, and every replaced router means updating the collector.



Block 05: certificates

Trust one key instead of 500. 
A certificate authority (the root CA) signs a statement for each router: "this public key belongs to router-17". 
The collector stores only the root, and each router brings its own certificate.


setup, once:    Root CA --signs--> router-17's certificate
                   | root.crt            | router.crt + router.key
                   v                     v
               Collector               Router

each connection:
collector                                   router
  |---- A (32) ------------------------------>|
  |<--- B (32) + signature (64) + certificate-|
  | 1. did my root sign this certificate?     ( 05)
  | 2. does it say router-17?                 ( 05)
  | 3. does its key match the signature?      ( 04)
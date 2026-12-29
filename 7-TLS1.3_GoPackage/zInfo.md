eal TLS 1.3


collector                                          router
  |-- ClientHello + key share A ------------ 247 -->|
  |<- ServerHello + key share B ------------- 633 --|  readable
  |     - - - - - encryption starts here - - - - -  |
  |   EncryptedExtensions, Certificate,             |  hidden
  |   CertificateVerify, Finished                   |  (same packet)
  |-- Finished ------------------------------- 64 ->|
  |-- request -------------------------------- 39 ->|
  |<- reply ---------------------------------- 43 --|



The big change is the order: 
keys are derived before the certificate is sent, so the certificate is now hidden.

few pointers/func for later ref

replaced	                                    for
X25519 (03)	                                    CurvePreferences
Signing, sending the certificate (04, 05)	    Certificates
Checking the certificate and name (05)	        RootCAs, ServerName
HKDF, AES-GCM, nonces, lengths (02, 06)	        Automatic



TLS adds its own goodbye message, called close_notify, on top of TCP's FIN. 
The router says goodbye and closes completely. 
The collector then sends its goodbye, which reaches a socket that no longer exists, so the router's Mac answers with a RST.

collector                            router
   |<--- reply (43) ------------------|   everything has arrived
   |<--- close_notify (24) + FIN -----|   router closes and is gone
   |                                  |
   |---- close_notify (24) ---------->|   polite goodbye, too late
   |<--- RST -------------------------|   "this socket is gone"


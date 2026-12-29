collector                                            router
  |-- ClientHello --------------------------- 247 --->|
  |<- ServerHello, CertificateRequest (new),          |
  |   Certificate, CertificateVerify, Finished - 758 -|
  |-- Certificate, CertificateVerify (new),           |
  |   Finished ------------------------------ 478 --->|
  |-- request 39 ------------------------------------>|
  |<------------------------------------- reply 43 ---|


  
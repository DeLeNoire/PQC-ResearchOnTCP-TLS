379-byte packet =  [ B 32 ][ signature 64 ][ length 2 ][ certificate 281 ]
                                                          |
                                 key 32 + CA's signature 64 + names, dates ~185
                                 \_____ grows with ML-DSA ____/   stays the same



shreyas@shreyass-MacBook-Pro QuantumResearchTLS % go run 6-HKDF/Router/A_router.go
send key: cf49b27...28395da46a
recv key: d3c6243...51da2
router got: get-optical-power
shreyas@shreyass-MacBook-Pro QuantumResearchTLS % 
shreyas@shreyass-MacBook-Pro QuantumResearchTLS % 




shreyas@shreyass-MacBook-Pro QuantumResearchTLS % go run 6-HKDF/Collector/A_collector.go 
send key: d3c62433cd0a...3ffe732c0fbb2551da2
recv key: cf49b277...95da46a
collector got: optical-power=-3.2dBm
shreyas@shreyass-MacBook-Pro QuantumResearchTLS % 
shreyas@shreyass-MacBook-Pro QuantumResearchTLS % 


            block 05                 block 06
wire        32, 379, 45, 49          32, 379, 45, 49     same
inside      1 key, both directions   2 keys, 1 each way  changed, but not any changes in the packets in wireshark.




Client Hello ---- 1487
Router/server Reply ---- 10337
collectors reply --- 8969



With Intermediate Certificates :

Client hello : 1487
Server/router Hello : 15836
collectorReply : 14468



The usual limit for TCP's first burst is about 14,480 bytes on a normal network.

                        One certificate	            With intermediate	    Fits in 14,480?
ClientHello	                1,431	                    1,431	                yes
Router's reply	            10,281	                    15,836	            no, 1,300 over
Collector's reply	        8,913	                    14,412	            yes, by only 68 bytes
Total	                    20,625	                    31,623



The router's reply goes over the limit, while the collector's just fits. 
A slightly longer name in the certificate might tip it over ? have to check.
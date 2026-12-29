	                Block 06	Block 07
Router's reply	    379	        633
Request	            45	        39
Certificate visible?yes	        no


Why 39 and not 45: TLS never sends the nonce. 
Both sides count messages and work it out, which also blocks replays.
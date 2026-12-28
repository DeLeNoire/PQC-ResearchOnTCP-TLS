Both the client and server sides hold the same key.

AES-GCM (Advanced Encryption Standard – Galois/Counter Mode) is an authenticated encryption algorithm.

It provides two things:
    1. Confidentiality – Encrypts data so nobody can read it.
    2. Integrity – Ensures encrypted data hasn't been modified.



Inputs required AES-GCM requires:

Input	            Purpose
Plaintext	        Original data
Key	Secret          encryption key (128, 192, or 256 bits)
IV / Nonce	        Unique value for every encryption with the same key (typically 96 bits)
AAD	Optional        additional authenticated data



Decryption process

You need the following:
- Ciphertext
- Same secret key
- Same IV
- Same AAD (if used)
- Authentication tag
# CryptoBox Backend

CryptoBox is a Go REST API for the TP1, TP2, and TP3 classical-cryptography exercises. The Swagger UI groups operations by TP tags so frontend work can target each assignment separately.

## Run and test

From the `backend` directory:

```sh
go run ./cmd/cryptobox
```

The API listens on `http://localhost:8080` by default; set `PORT` to change it. Swagger UI is at `/docs/`, and the OpenAPI contract is at `/openapi.yaml`.

```sh
go test ./...
```

## Swagger organization

- **TP1 · Classical ciphers** — Caesar, substitution, transposition, and layered solver.
- **TP2 · Vigenère** — encrypt/decrypt, known-length breaker, solve candidates, and file-upload variants.
- **TP3 · RSA and SHA-256** — toy RSA keygen/encrypt/decrypt/crack, SHA-256 text/file/compare, and the bounded password challenge search.
- **General** — health check.

## TP1 · Classical ciphers

Messages for Caesar, substitution, and transposition use uppercase A–Z. Caesar supports integer shifts. Substitution uses a 26-letter permutation. Columnar transposition pads with X; its decrypt endpoint accepts `originalLength` when preserving trailing X characters matters. The `/api/solve` endpoint reverses substitution → transposition → Caesar and returns the Caesar candidates.

| Endpoint | Purpose |
| --- | --- |
| `POST /api/caesar/encrypt`, `POST /api/caesar/decrypt` | Apply/reverse a Caesar shift |
| `POST /api/caesar/bruteforce` | Return the 25 non-identity Caesar candidates |
| `POST /api/substitution/encrypt`, `POST /api/substitution/decrypt` | Apply/reverse a substitution alphabet |
| `POST /api/transposition/encrypt`, `POST /api/transposition/decrypt` | Apply/reverse columnar transposition |
| `POST /api/solve` | Solve the TP1 layered cipher |

## TP2 · Vigenère

Text is uppercased, French accents are removed, and non-letters (spaces, punctuation, and digits) are copied without consuming a key character. `cipher.EncryptVigenere` uses $C=(P+K)\bmod 26$ and `cipher.DecryptVigenere` uses $P=(C-K+26)\bmod 26$ with A = 0.

`cipher.BreakVigenere` follows the assignment's known-length frequency method: remove non-letters, split into key-length columns, assume the most frequent letter in each column encrypts E, and derive the key shift. This is a simple educational estimate; short or atypical text may need manual review.

| Endpoint | Request | Result |
| --- | --- | --- |
| `POST /api/vigenere/encrypt`, `POST /api/vigenere/decrypt` | JSON `{message, key}` | `{result}` |
| `POST /api/vigenere/break` | JSON `{message, keyLength}` | Estimated `{key, plaintext}` |
| `POST /api/vigenere/break/upload` | Multipart `file`, `keyLength` | Estimated `{key, plaintext}` |
| `POST /api/vigenere/solve` | JSON `{message}` / `{message, keyLength}` / `{message, key}` | Candidate key and plaintext list or direct decrypt candidate |
| `POST /api/vigenere/solve/upload` | Multipart `file` | Candidate keys and plaintexts for lengths 2–10 |

Upload endpoints accept plain-text files up to 1 MiB. The unknown-length solve endpoint returns candidates; the caller checks which plaintext is readable. Swagger exposes the file fields as upload controls.

## TP3 · RSA toy and SHA-256

### Toy RSA

The RSA module intentionally follows the assignment: validate distinct prime p and q, compute `n` and `phi`, check that e and phi are coprime, then search sequentially for d. The modular power operation uses repeated modular multiplication, not a built-in modular-exponentiation function. Text encryption maps A = 0 through Z = 25 and encrypts each letter as its own block. The toy module rejects n ≤ 25 and limits n to 10,000,000 to keep trial factoring and repeated multiplication bounded. **This is educational toy RSA and must not be used to protect real data.**

| Endpoint | Request | Result |
| --- | --- | --- |
| `POST /api/rsa/keygen` | JSON `{p, q, e}` | `{p, q, n, phi, e, d}` |
| `POST /api/rsa/encrypt` | JSON `{message, n, e}` | Numeric `{ciphertext}` blocks |
| `POST /api/rsa/decrypt` | JSON `{ciphertext, n, d}` | `{plaintext}` |
| `POST /api/rsa/crack` | JSON `{ciphertext, n, e}` | Factors, derived d, and decrypted plaintext |

### SHA-256

SHA-256 uses Go's standard `crypto/sha256` package. Digests are lowercase hexadecimal strings. File endpoints use multipart/form-data; each uploaded file is limited to 10 MiB.

| Endpoint | Request | Result |
| --- | --- | --- |
| `POST /api/sha256/text` | JSON `{text}` | `{sha256}` |
| `POST /api/sha256/file` | Multipart `file` | `{sha256}` |
| `POST /api/sha256/compare` | Multipart `firstFile`, `secondFile` | `{identical, firstHash, secondHash}` |
| `POST /api/sha256/bruteforce` | JSON `{sha256}` | Matching A–Z four-letter `{password}` for the TP challenge |

The password search checks exactly the 456,976 strings from `AAAA` through `ZZZZ`, as required by the exercise. It is not a general password-recovery service.

### TP3 challenge endpoint map

- Flag RSA (given private key): `POST /api/rsa/decrypt` with the supplied ciphertext, `n`, and `d`.
- Flag casse RSA (public key only): `POST /api/rsa/crack` with ciphertext, `n`, and `e`; the response includes recovered factors, `d`, and plaintext.
- Bonus SHA-256 password: `POST /api/sha256/bruteforce` with the supplied digest as `sha256`.

---
id: lesson-095
slug: tls
title: TLS
section: core-cs
order: 6
summary: How a client and server agree on secret keys over a public network, and how certificates tell the client who it is talking to.
minutes: 6
has_code: false
related_lessons: [networking, http, security-basics]
related_problems: []
rapid_fire_topics: [security, networking]
self_check:
  - question: A server presents a certificate that is valid and signed by a trusted authority. Why does that alone not prove that you are talking to its owner?
    answer: Certificates are public, so anyone can send a copy. The server must also prove that it holds the matching private key, which it does by signing the data of this handshake.
  - question: Someone records your encrypted traffic today and steals the server's private key next year. Can they read the recording?
    answer: Not if the keys came from an ephemeral key exchange, as in a full TLS 1.3 handshake. The long-term key only signs, and the temporary secrets are discarded. This property is called forward secrecy. Early data and resumption without a new key exchange lack it.
  - question: A client fails with a certificate error in a test environment, and a colleague suggests turning verification off. What is wrong with that?
    answer: The connection stays encrypted, but to anyone who answers, including an attacker in the middle. Add the test authority's certificate to the trust store of the test client only, and keep the name check on.
  - question: What can someone on the network still learn from a TLS connection?
    answer: The addresses and ports, the timing and sizes of the traffic, and often the server name sent in the first message. They can also block or cut the connection.
---

**TLS** (Transport Layer Security) protects a connection between two programs. HTTPS is HTTP inside TLS. It gives you three things:

- **Confidentiality:** others can't read the content.
- **Integrity:** changes are detected.
- **Authentication:** the client knows which server it reached.

Interviewers ask because almost every system depends on it, and because "it's encrypted" skips the harder question: encrypted to whom?

## Intuition

Someone rings your bell and says that they have come to read the gas meter. They show a badge.

The badge is signed by the gas company. You have never seen that signature, but the company shows a license signed by the city, and you know the city's seal. You check the name on the badge and its expiry date. A badge can be copied, so you also think of a word on the spot, ask them to sign it in front of you and compare that signature with the one on the badge.

In TLS, the badge is the server's **certificate**, the city is a **root certificate authority** (CA) that your computer already trusts, the gas company is an **intermediate** CA, and signing in front of you is the proof that the server holds the **private key**.

## How it works

### Two kinds of cryptography

**Symmetric** encryption uses one shared key and is fast. **Public-key** cryptography uses a pair: a private key that stays with its owner and a public key that anyone may see. A private key can **sign** data, and the public key verifies the signature. It is much slower.

TLS uses public-key methods to set up the connection and symmetric keys for the data.

### Agreeing on a key in public

**Diffie-Hellman** lets two parties compute the same secret from messages that everyone can read. This is a toy example with numbers far too small to be secure, so never use it:

```text
public:     p = 29, g = 2
client:     secret a = 5,   sends  2^5  mod 29 = 3
server:     secret b = 12,  sends  2^12 mod 29 = 7
client:     computes 7^5  mod 29 = 16
server:     computes 3^12 mod 29 = 16
```

An observer sees 29, 2, 3 and 7. With real sizes, no practical way is known for today's computers to get the secret from these. TLS commonly does this on elliptic curves (**ECDHE**, the final E for ephemeral: new secrets each time). Because a large quantum computer would break it, RFC 10024 (2026) combines it with a post-quantum method, ML-KEM.

On its own, this exchange says nothing about identity. An attacker who sits between the two could run one exchange with each and pass messages along. Signatures and certificates close that gap.

### The TLS 1.3 handshake

```text
client                                        server
  ClientHello: versions, ciphers,
  key share, server name        ------------>
                                <------------  ServerHello: key share
             (everything below is encrypted)
                                <------------  EncryptedExtensions
                                <------------  Certificate
                                <------------  CertificateVerify
                                <------------  Finished
  Finished, then requests       ------------>
```

- Each side combines its own secret with the other side's share, and both derive the same keys from the result.
- `CertificateVerify` is the server's signature over the handshake so far. Changing or replaying earlier messages breaks it.
- `Finished` confirms that both saw the same handshake with the same keys.

The client can send its first request after one round trip.

The certificate's key only signs. The secrets behind the key shares are temporary and then discarded, so stealing the private key later doesn't decrypt recorded traffic. This is **forward secrecy**.

It doesn't help if the key exchange itself is broken. An attacker can **record now and decrypt later**, once a quantum computer exists, which is why the hybrid exchange matters before then.

### What the client checks

1. **A chain of signatures** from the server's certificate through intermediates to a root in the client's trust store.
2. **The name:** the host that the client asked for must appear in the certificate's `subjectAltName`.
3. **The dates and allowed uses** of each certificate.
4. **Revocation**, a way to withdraw a certificate before it expires, through published lists or status queries. Client support varies.

The server sends the intermediates. A common failure is a server that leaves one out: some clients then fail while others, which have it cached or can fetch it, succeed.

In **mutual TLS**, the server also asks the client for a certificate. Services use it to identify each other.

### Resumption and early data

After a handshake, the server can send a **ticket**, which stands for a secret that both sides derived from that connection. When the client presents it later, both prove that they hold the secret, so the server sends no certificate. This is **resumption**. It also allows **0-RTT** data, sent with the first message. That data has no forward secrecy and can be **replayed** by an attacker, so send only requests that are harmless to repeat.

### Defaults in your code

Keep verification on, and check the library's defaults:

- **Python:** `ssl.create_default_context()` verifies the certificate and the host name.
- **Java:** `HttpsURLConnection` checks the host name by default. With a raw `SSLSocket`, you must set the endpoint identification algorithm.
- **C++:** there is no standard library for TLS. With OpenSSL, load the trusted roots, for example with `SSL_CTX_set_default_verify_paths`, set `SSL_VERIFY_PEER`, name the expected host with `SSL_set1_host` and send the server name with `SSL_set_tlsext_host_name`. In `SSL_VERIFY_NONE` mode, a client continues whatever the check finds.
- **Node:** verification is on unless you set `rejectUnauthorized` to false or the environment variable `NODE_TLS_REJECT_UNAUTHORIZED` to `0`.

## What stays visible

Someone on the path still sees the addresses and ports, the timing and sizes of the traffic, and usually the server name in `ClientHello`, unless the Encrypted Client Hello extension hides it. They can also block or cut the connection.

## Cost

A full TLS 1.3 handshake adds one round trip after the TCP handshake, plus signature and key-exchange computation. Resumption saves computation, and 0-RTT also saves the round trip. QUIC merges the transport and TLS handshakes. Once connected, symmetric encryption adds little for most services, but measure rather than assume. Reusing connections is the simplest saving.

## Common mistakes

- **Disabling verification** to silence an error, and shipping it. For a private authority, add its certificate to the trust store. Trust a test authority only in the test client.
- **Letting certificates expire.** Automate renewal and alert before the date.
- **Committing a private key to a repository.** Removing the file later leaves it in the history. Make a new key, get a new certificate for it and have the old one revoked.
- **Assuming TLS secures the application.** It protects data in transit, not a server that returns another user's data.
- **Forgetting the second hop.** A load balancer that ends TLS (**TLS termination**) sees plaintext. Decide whether the traffic behind it needs TLS too.
- **Reading the padlock as "safe".** It says who controls the name, not whether they are honest.

## When to use it

Use TLS for all traffic over networks that you don't control, and by default inside your own. Use TLS 1.3. Where older clients need 1.2, allow only its cipher suites with ECDHE and authenticated encryption, such as AES-GCM. Don't design your own protocol or implement the cryptography yourself: use the platform's library and keep it updated.

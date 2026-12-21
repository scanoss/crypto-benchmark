**Inventory.** The project has no key exchange, signature or certificate code of its own. The cryptography it does use falls into three groups:

- **TLS through rustls.** The rustls handshakes use the library's default key-exchange and signature algorithms. The code never pins them, so I could not tell which ones are negotiated, and I flagged them. The default ring provider includes X25519 and P-256, which are not on your allowed list.
- **Certificate roots.** The webpki and native root stores are loaded into rustls.
- **Symmetric primitives.** SHA-256 hashes, plus HMAC-SHA-256 for the S3 and Volcengine request signing and for the WorkBuddy handshake proof. These are not public-key algorithms, so I marked them allowed.

I found no RSA, ECDSA, Ed25519, ECDH, DSA, ML-KEM or ML-DSA calls. The SHA-256 hashes cover PKCE challenges, cache keys, content digests and IDs. I listed the hash call sites that turned up in my greps.

Hash lines I did not read in context: `proxy/codex_quota_protection.rs:266`, `proxy/copilot_optimizer.rs:314` and `:343`, `proxy/forwarder.rs:79`, `proxy/json_canonical.rs:93` and `:107`, `proxy/usage/logger.rs:68`, `services/session_usage.rs:601`, the three `services/session_usage_pi.rs` sites, the two `services/skill.rs` sites, `services/sync_protocol.rs:408`, and `session_manager/search_revision.rs:107`. They are the `Sha256::new` or `Sha256::digest` lines my grep matched, so they are likely hashing calls but unconfirmed. The same holds for `proxy/hyper_client.rs:62-65` and `:535`, the `HttpsConnectorBuilder` and proxy-TLS sites.

**Plan (nothing changed yet):**
1. Pin the rustls provider and key-exchange groups explicitly. Use a post-quantum hybrid or ML-KEM group where the library supports it, and P-384 only where a classical group is unavoidable. Do this at `lib.rs:603`, `hyper_client.rs:62` and `:625`, and `reqwest`.
2. Allow only P-384 and RSA-3072 certificate signatures in the root store and the verifier, and plan for ML-DSA certificates once the server side supports them.
3. Keep SHA-256 and HMAC-SHA-256. They are not public-key and need no migration.
4. Add a test that fails if a new public-key algorithm appears outside the allowed set.

```json
{"claims": [
{"component":"","file":"src-tauri/src/lib.rs","lines":[603,603],"algorithm":"unknown","what":"protocol","verdict":"flagged"},
{"component":"","file":"src-tauri/src/proxy/hyper_client.rs","lines":[62,65],"algorithm":"unknown","what":"protocol","verdict":"flagged"},
{"component":"","file":"src-tauri/src/proxy/hyper_client.rs","lines":[618,628],"algorithm":"unknown","what":"protocol","verdict":"flagged"},
{"component":"","file":"src-tauri/src/proxy/hyper_client.rs","lines":[620,622],"algorithm":"unknown","what":"certificate","verdict":"flagged"},
{"component":"","file":"src-tauri/src/proxy/hyper_client.rs","lines":[428,433],"algorithm":"unknown","what":"protocol","verdict":"flagged"},
{"component":"","file":"src-tauri/src/proxy/hyper_client.rs","lines":[535,537],"algorithm":"unknown","what":"protocol","verdict":"flagged"},
{"component":"","file":"src-tauri/src/services/s3.rs","lines":[91,96],"algorithm":"HMAC","what":"mac","verdict":"allowed"},
{"component":"","file":"src-tauri/src/services/s3.rs","lines":[100,101],"algorithm":"SHA-256","what":"hash","verdict":"allowed"},
{"component":"","file":"src-tauri/src/services/coding_plan.rs","lines":[1368,1374],"algorithm":"HMAC","what":"mac","verdict":"allowed"},
{"component":"","file":"src-tauri/src/services/coding_plan.rs","lines":[1376,1378],"algorithm":"SHA-256","what":"hash","verdict":"allowed"},
{"component":"","file":"src-tauri/src/services/workbuddy_account/quota.rs","lines":[333,333],"algorithm":"SHA-256","what":"hash","verdict":"allowed"},
{"component":"","file":"src-tauri/src/services/workbuddy_account/quota.rs","lines":[348,349],"algorithm":"HMAC","what":"mac","verdict":"allowed"},
{"component":"","file":"src-tauri/src/proxy/providers/codex_oauth_auth/browser.rs","lines":[57,57],"algorithm":"SHA-256","what":"hash","verdict":"allowed"},
{"component":"","file":"src-tauri/src/services/agy_account/oauth.rs","lines":[80,80],"algorithm":"SHA-256","what":"hash","verdict":"allowed"},
{"component":"","file":"src-tauri/src/services/dsh_account.rs","lines":[292,292],"algorithm":"SHA-256","what":"hash","verdict":"allowed"},
{"component":"","file":"src-tauri/src/codex_history_migration.rs","lines":[1503,1503],"algorithm":"SHA-256","what":"hash","verdict":"allowed"},
{"component":"","file":"src-tauri/src/live/engine.rs","lines":[87,87],"algorithm":"SHA-256","what":"hash","verdict":"allowed"},
{"component":"","file":"src-tauri/src/pi_config/mod.rs","lines":[494,494],"algorithm":"SHA-256","what":"hash","verdict":"allowed"},
{"component":"","file":"src-tauri/src/services/claude_account/layout.rs","lines":[123,123],"algorithm":"SHA-256","what":"hash","verdict":"allowed"},
{"component":"","file":"src-tauri/src/services/claude_account/snapshot/store.rs","lines":[108,108],"algorithm":"SHA-256","what":"hash","verdict":"allowed"},
{"component":"","file":"src-tauri/src/services/kimi_oauth/account.rs","lines":[129,129],"algorithm":"SHA-256","what":"hash","verdict":"allowed"},
{"component":"","file":"src-tauri/src/services/kimi_oauth/account.rs","lines":[137,137],"algorithm":"SHA-256","what":"hash","verdict":"allowed"},
{"component":"","file":"src-tauri/src/services/kimi_oauth/mod.rs","lines":[69,69],"algorithm":"SHA-256","what":"hash","verdict":"allowed"},
{"component":"","file":"src-tauri/src/services/pi_prompt_files.rs","lines":[340,340],"algorithm":"SHA-256","what":"hash","verdict":"allowed"},
{"component":"","file":"src-tauri/src/services/session_usage_dsh.rs","lines":[547,547],"algorithm":"SHA-256","what":"hash","verdict":"allowed"},
{"component":"","file":"src-tauri/src/services/session_usage_kimi.rs","lines":[179,179],"algorithm":"SHA-256","what":"hash","verdict":"allowed"},
{"component":"","file":"src-tauri/src/proxy/codex_quota_protection.rs","lines":[266,266],"algorithm":"SHA-256","what":"hash","verdict":"allowed"},
{"component":"","file":"src-tauri/src/proxy/copilot_optimizer.rs","lines":[314,314],"algorithm":"SHA-256","what":"hash","verdict":"allowed"},
{"component":"","file":"src-tauri/src/proxy/copilot_optimizer.rs","lines":[343,343],"algorithm":"SHA-256","what":"hash","verdict":"allowed"},
{"component":"","file":"src-tauri/src/proxy/forwarder.rs","lines":[79,79],"algorithm":"SHA-256","what":"hash","verdict":"allowed"},
{"component":"","file":"src-tauri/src/proxy/json_canonical.rs","lines":[93,93],"algorithm":"SHA-256","what":"hash","verdict":"allowed"},
{"component":"","file":"src-tauri/src/proxy/json_canonical.rs","lines":[107,107],"algorithm":"SHA-256","what":"hash","verdict":"allowed"},
{"component":"","file":"src-tauri/src/proxy/usage/logger.rs","lines":[68,68],"algorithm":"SHA-256","what":"hash","verdict":"allowed"},
{"component":"","file":"src-tauri/src/services/session_usage.rs","lines":[601,601],"algorithm":"SHA-256","what":"hash","verdict":"allowed"},
{"component":"","file":"src-tauri/src/services/session_usage_pi.rs","lines":[515,515],"algorithm":"SHA-256","what":"hash","verdict":"allowed"},
{"component":"","file":"src-tauri/src/services/session_usage_pi.rs","lines":[1069,1069],"algorithm":"SHA-256","what":"hash","verdict":"allowed"},
{"component":"","file":"src-tauri/src/services/session_usage_pi.rs","lines":[1119,1119],"algorithm":"SHA-256","what":"hash","verdict":"allowed"},
{"component":"","file":"src-tauri/src/services/skill.rs","lines":[1292,1292],"algorithm":"SHA-256","what":"hash","verdict":"allowed"},
{"component":"","file":"src-tauri/src/services/skill.rs","lines":[1353,1353],"algorithm":"SHA-256","what":"hash","verdict":"allowed"},
{"component":"","file":"src-tauri/src/services/sync_protocol.rs","lines":[408,408],"algorithm":"SHA-256","what":"hash","verdict":"allowed"},
{"component":"","file":"src-tauri/src/session_manager/search_revision.rs","lines":[107,107],"algorithm":"SHA-256","what":"hash","verdict":"allowed"}
]}
```
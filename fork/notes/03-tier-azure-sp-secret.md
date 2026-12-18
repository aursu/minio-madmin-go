# 03 — TierConfig.Clone redacts the Azure service principal secret

Date: 2026-12-18. aursu/minio aursu.19, S19 (register #36).

## What

`TierConfig.Clone` (`tier-config.go`) replaces `Azure.SPAuth.ClientSecret` with `REDACTED` when it is set. It already redacted the Azure `AccountKey` and the S3, MinIO and GCS secrets.

## Why

The server lists remote tiers with `Clone` (`TierConfigMgr.ListTiers`, `mc admin tier ls`, the right `admin:ListTier`). An Azure tier that authenticates with a service principal keeps its credential in `SPAuth.ClientSecret`, and that field reached the listing as it was stored. Whoever may list tiers read a cloud credential to the storage the tier moves objects to.

The same fix is public: pgsty/silo `f4a4049d2` and `d81b87154` (#401). It was found in the triage of the other forks for aursu.19, T1.

## Alternatives rejected

- **Redact in the server, in `ListTiers`.** That covers one caller. Every user of `Clone`, whose comment promises "secret key/credentials redacted", would still get the secret.
- **Always write `REDACTED`, as for `AccountKey`.** A tier that uses an account key would then look as if it had a service principal (`IsSPEnabled` checks for a non-empty secret).

## Tests

`TestTierConfigCloneRedactsCredentials` (`tier-config_test.go`) clones one tier of each type, each carrying a marker secret, and looks for the marker in the JSON of the clone. It also checks that:
- the service-principal tier still reports `IsSPEnabled`;
- an account-key tier gets no secret;
- the source is not changed.

Without the change only the service-principal tier fails: its clone carries the secret.

# Clock skew

Symptoms:
- Certificate appears expired or not yet valid
- Validation fails only on one host or in one network segment

Checklist:
1. Compare the current UTC timestamps on the client, server, and issuing CA.
2. Check for NTP drift or unsynchronized VM snapshots.
3. Revalidate the certificate after fixing time.

Fix:
- Sync all affected hosts to NTP.
- Reissue the certificate only if the underlying validity period is truly wrong.

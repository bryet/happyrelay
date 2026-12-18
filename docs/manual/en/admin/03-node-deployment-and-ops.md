# Node Deployment and Operations

The Node binary is `/opt/happyrelay/node/bin/node`, with environment settings in `/opt/happyrelay/node/config/node.env`. Its signing key, certificates and logs live under the Node's own `keys/`, `certs/` and `logs/`, separate from the Master.

Copy deployment instructions from Node Management and verify Master address, token, ports and protocol. Online commands execute the installer only after a successful download. The installer verifies the Node signature and Linux amd64/arm64 architecture.

On first installation, the script automatically downloads the signing public key and matching node signature from the trusted HTTPS Master and verifies them before installation. No manual key or signature download is needed. Existing nodes retain their trusted local key; key changes are not silently accepted. HTTP is limited to explicitly authorized private networks with previously trusted nodes.

Online and offline packages use the same installer. Offline packages already contain the binary and signature; the first-install public key is automatically obtained from the HTTPS Master. Existing trusted keys or explicitly pinned public-key SHA-256 values can also use local files. Keep credentials private.

The token and connection settings are stored in `/opt/happyrelay/node/config/node.env` with mode `0600`, referenced by systemd. Upgrades preserve the journal directory, technical resource settings in the environment and existing service settings. Failed installations restore the prior binary and configuration.

Use `--state-dir` for an explicit persistent directory. Stop services and perform an explicit `node traffic-migrate` before changing an existing journal directory. The default `--mode preserve` retains host network policy; select `--mode 1` (Cubic) or `--mode 2` (BBR) only when desired.

Inspect heartbeat, hardware metrics, plan receipts and actual traffic. Multiple instances, fallback egress and mTLS remain supported. Offline nodes lose short security leases. Token resets require re-enrollment.

Use probes for weights, disconnection, signed updates and controlled terminals. Nodes must explicitly permit terminals. Audit logs are linked from device management; backup APIs and `/metrics` retain authentication.

New Nodes explicitly reject retired standalone network probe requests from old Masters during rolling upgrades. Rule diagnostics remain supported. Never clear journals, receipts or ACK watermarks during migration.

# Node Deployment and Operations

The Master stores Node distribution files in `/opt/happyrelay/master/public/download/` and serves them through `/download/`. This includes `node_linux_amd64`, `node_linux_arm64`, matching `.sig` files, `release-signing.pub` and both offline packages. After deploying the Master and passing its startup health check, the installer downloads both Node binaries from the same GitHub Release, verifies SHA-256 checksums and architectures, then signs them with the Master's local private key and publishes them. Failed downloads or validation leave existing Node distribution files unchanged and cause the script to fail. Master archives no longer contain Node binaries; installing a local Master archive still requires network access to its corresponding Release.

Online Node installation downloads `/download/node_linux_<arch>` and its signature from the Master specified by `-u`, rather than fetching the binary directly from GitHub. The first-install public key is also obtained automatically over HTTPS from that Master. The verified binary is installed in the Node's own `bin/node`.

All online installation downloads come from the specified Master: the installer, CA certificate, signing public key, Node binary and signature. The online script is fixed to the Master's `/download/happyrelay-install.sh`; distribution metadata cannot select external scripts, and the overseas installer option has been removed. Certificate, script and Node resource downloads reject redirects and ignore local curl configuration files. Node configuration requests also reject redirects. Nodes need no access to GitHub or package repositories; administrators must provide missing local dependencies reported by the installer.

Node Management only manages Tunnel Ingress and Tunnel Egress. Create, edit and deploy single tunnels from the left navigation “Single Tunnel” page; Node Management no longer duplicates that category, listing or creation option.

The Node binary is `/opt/happyrelay/node/bin/node`, with environment settings in `/opt/happyrelay/node/config/node.env`. Its signing key, certificates and logs live under the Node's own `keys/`, `certs/` and `logs/`, separate from the Master.

Copy deployment instructions from Node Management and verify Master address, token, ports and protocol. Online commands execute the installer only after a successful download. The installer verifies the Node signature and Linux amd64/arm64 architecture.

For a self-signed Master, the deployment page reads the Master certificate and embeds its SHA-256 fingerprint in the command. The command downloads the certificate automatically, verifies the fingerprint, then uses it for strict TLS when downloading and executing the installer. Online and offline installation require no manual CA transfer. The installer saves the trust bundle at `/opt/happyrelay/node/certs/node-ca-bundle.crt` for downloads, WSS connections and updates. A fingerprint mismatch prevents executable downloads and installation. Commands remain unavailable if the page cannot read the certificate; use the retry button. The Master address must match the certificate IP. After reissuing a self-signed certificate, copy a new deployment command and update the Node trust configuration.

On first installation, the script automatically downloads the signing public key and matching node signature from the trusted HTTPS Master and verifies them before installation. No manual key or signature download is needed. Existing nodes retain their trusted local key; key changes are not silently accepted. HTTP is limited to explicitly authorized private networks with previously trusted nodes.

Online and offline packages use the same installer. Offline packages already contain the binary and signature; the first-install public key is automatically obtained from the HTTPS Master. Existing trusted keys or explicitly pinned public-key SHA-256 values can also use local files. Keep credentials private.

The token and connection settings are stored in `/opt/happyrelay/node/config/node.env` with mode `0600`, referenced by systemd. Upgrades preserve the journal directory, technical resource settings in the environment and existing service settings. Failed installations restore the prior binary and configuration.

Use `--state-dir` for an explicit persistent directory. Stop services and perform an explicit `node traffic-migrate` before changing an existing journal directory. The default `--mode preserve` retains host network policy; select `--mode 1` (Cubic) or `--mode 2` (BBR) only when desired.

Inspect heartbeat, hardware metrics, plan receipts and actual traffic. Multiple instances and mTLS remain supported. Offline nodes lose short security leases. Token resets require re-enrollment.

Use probes for weights, disconnection, signed updates and controlled terminals. Nodes must explicitly permit terminals. Audit logs are linked from device management; backup APIs and `/metrics` retain authentication.

New Nodes explicitly reject retired standalone network probe requests from old Masters during rolling upgrades. Rule diagnostics remain supported. Never clear journals, receipts or ACK watermarks during migration.

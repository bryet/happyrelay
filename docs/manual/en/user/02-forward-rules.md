# Forward Rules

Create rules at `/forward_rules` by choosing “Tunnel Ingress” and “Tunnel Egress”, a listening port and destinations. The optional “Connection Port” makes ingress connect to the mapped public port and supports create, edit and copy. Leave it blank to retain the existing connection. Egress keeps its original shared tunnel listener, normally `28888` or its existing Node configuration. Direct forwarding uses no NAT egress mapping and depends on Node policy; private destinations and resource budgets are checked.

The dialog uses two rows: Tunnel Ingress beside Listen Port, then Tunnel Egress beside Connection Port. Create, edit and copy dialogs share this layout.

Targets can use `127.0.0.1:8080`, `[::1]:8080` or `localhost:8080`. Loopback refers to the Node that dials the target: the egress Node for tunneled forwarding, or the ingress Node for direct forwarding, rather than the browser or Master. Create, edit and copy operations preserve local targets without an extra loopback allowlist. Explicit destination blocklists, protected Master addresses and invalid/link-local/multicast address restrictions remain active.

For a NAT mapping from public `40000` to local `28888`, configure the egress public connection host and enter `40000` in the rule’s Connection Port field. The Master sends `public-host:40000` to ingress; egress continues listening on `28888` using its existing startup parameters. Changing or clearing this field changes only the ingress endpoint, without modifying egress listeners or adding local ports. Administrators still configure gateway mappings: UDP for QUIC or TCP for TLS. Reverse tunnels and business-data relay through the Master remain unavailable.

Rules selecting the same egress continue sharing its tunnel listener, while each rule keeps its own ingress port and destinations. Rules using one NAT mapping should use the same public mapping port. Existing connection pooling, multiplexing, authorization and raw traffic accounting remain unchanged.

Rules use only the selected egress. When all of its instances are unavailable, the rule fails or pauses; traffic and grants are not sent to another egress.

TCP, UDP, ingress/egress tunnels, PROXY Protocol and supported QUIC, TLS, smux, WS and HTTP tunnel modes remain available. Match node protocol and topology configuration.

Edit, pause, resume, delete, batch create/update, import/export and inspect raw counters. Use rule diagnostics to inspect online, configuration and forwarding state. Check ports, destinations, logs and access policy when a rule fails.

Users can manage only their own rules. Pausing revokes relevant grants. Offline nodes lose security leases and receive recompiled plans after reconnection. Keep journals, receipts and ACK watermarks across upgrades.

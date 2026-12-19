# Node Management and Technical ACL

Node Management offers Tunnel Ingress and Tunnel Egress; single tunnels are managed from their separate left-navigation page.

Add tunnel ingress and tunnel egress nodes at `/admin/device_group`. Filter using the two type buttons; new nodes default to the selected type. Configure address, token, port range, protocol and ordering. Create, edit and deploy single tunnels from the separate left-navigation page.

`access_mode: shared` allows authenticated users. `restricted` permits only comma-separated `allowed_user_ids`. An empty restricted list denies every ordinary user. Administrators retain maintenance access; single tunnels still enforce ownership.

Node types, hidden state, topology policy and target authorization remain checked. Inspect plan receipts and actual forwarding after changes. JSON must satisfy global admission budgets. Expand legacy membership to UID ACL using offline migration before removing the old mapping.

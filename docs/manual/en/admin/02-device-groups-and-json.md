# Node Management and Technical ACL

Add tunnel ingress, tunnel egress and single tunnel nodes at `/admin/device_group`. Filter nodes by the three type buttons; new nodes default to the selected type. Configure address, token, port range, protocol, ordering, fallback egress and allowed ingress/egress.

`access_mode: shared` allows authenticated users. `restricted` permits only comma-separated `allowed_user_ids`. An empty restricted list denies every ordinary user. Administrators retain maintenance access; single tunnels still enforce ownership.

Node types, hidden state, topology policy, target authorization and fallback paths remain checked. Inspect plan receipts and actual forwarding after changes. JSON must satisfy global admission budgets. Expand legacy membership to UID ACL using offline migration before removing the old mapping.

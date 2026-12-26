#!/usr/bin/env python3
"""Local integration tests adapted from HyperRelay v1.1.0. No system service changes."""
from contextlib import ExitStack
import secrets
import argparse
import base64
import hashlib
import json
import os
import pathlib
import shutil
import socket
import ssl
import struct
import subprocess
import tarfile
import tempfile
import threading
import time
import urllib.error
import urllib.request

REPO_ROOT = pathlib.Path(__file__).resolve().parents[2]


def run(cmd, check=True, cwd=None):
    return subprocess.run(cmd, shell=isinstance(cmd, str), check=check, cwd=cwd, capture_output=True, text=True)


def free_port(host="127.0.0.1"):
    with socket.socket(socket.AF_INET, socket.SOCK_STREAM) as s:
        s.bind((host, 0))
        return s.getsockname()[1]


def wait_until(desc, fn, timeout=25.0, interval=0.35):
    deadline = time.time() + timeout
    last_err = None
    while time.time() < deadline:
        try:
            res = fn()
            if res:
                return res
        except Exception as e:
            last_err = e
        time.sleep(interval)
    raise RuntimeError(f"Timeout waiting for {desc}; last_err={last_err}")


def api(base_url, method, path, body=None, token=None, ctx=None):
    data = None if body is None else json.dumps(body).encode("utf-8")
    headers = {"Content-Type": "application/json"}
    if token:
        headers["Authorization"] = token
    req = urllib.request.Request(base_url + path, data=data, headers=headers, method=method)
    try:
        with urllib.request.urlopen(req, timeout=15, context=ctx) as resp:
            return resp.status, json.loads(resp.read().decode("utf-8"))
    except urllib.error.HTTPError as e:
        raw = e.read().decode("utf-8", errors="replace")
        raise RuntimeError(f"HTTP {e.code} {method} {path}: {raw}")


class TLSReverseProxy:
    """Minimal TLS-terminating HTTP/1.1 + WebSocket reverse proxy (models Caddy/Nginx)."""

    def __init__(self, listen_host, listen_port, backend_host, backend_port, cert_file, key_file):
        self.listen_host = listen_host
        self.listen_port = listen_port
        self.backend_host = backend_host
        self.backend_port = backend_port
        self.ssl_ctx = ssl.SSLContext(ssl.PROTOCOL_TLS_SERVER)
        self.ssl_ctx.load_cert_chain(cert_file, key_file)
        self.stop_evt = threading.Event()
        self.sock = None

    def start(self):
        raw = socket.socket(socket.AF_INET, socket.SOCK_STREAM)
        raw.setsockopt(socket.SOL_SOCKET, socket.SO_REUSEADDR, 1)
        raw.bind((self.listen_host, self.listen_port))
        raw.listen(128)
        raw.settimeout(0.5)
        self.sock = raw
        threading.Thread(target=self._accept_loop, daemon=True).start()

    def _accept_loop(self):
        while not self.stop_evt.is_set():
            try:
                client, _ = self.sock.accept()
            except socket.timeout:
                continue
            except OSError:
                break
            threading.Thread(target=self._handle, args=(client,), daemon=True).start()

    def _handle(self, raw_client):
        tls_client = None
        backend = None
        try:
            raw_client.settimeout(15.0)
            tls_client = self.ssl_ctx.wrap_socket(raw_client, server_side=True)
            # Read initial HTTP request head (enough for headers)
            buf = b""
            while b"\r\n\r\n" not in buf and len(buf) < 65536:
                chunk = tls_client.recv(4096)
                if not chunk:
                    return
                buf += chunk
            sep = buf.find(b"\r\n\r\n")
            if sep < 0:
                return
            head_bytes, rest = buf[:sep], buf[sep + 4:]
            lines = head_bytes.decode("latin1").split("\r\n")
            # Strip client-supplied X-Forwarded-Proto and inject trusted https
            filtered = [lines[0]]
            is_upgrade = False
            for ln in lines[1:]:
                low = ln.lower()
                if low.startswith("x-forwarded-proto:") or low.startswith("connection: keep-alive"):
                    continue
                if low.startswith("upgrade:") and "websocket" in low:
                    is_upgrade = True
                filtered.append(ln)
            filtered.append("X-Forwarded-Proto: https")
            if not is_upgrade:
                filtered.append("Connection: close")
            forwarded = ("\r\n".join(filtered) + "\r\n\r\n").encode("latin1") + rest

            backend = socket.create_connection((self.backend_host, self.backend_port), timeout=10.0)
            backend.sendall(forwarded)
            tls_client.settimeout(None)
            backend.settimeout(None)

            def pipe(src, dst):
                try:
                    while True:
                        d = src.recv(65536)
                        if not d:
                            break
                        dst.sendall(d)
                except Exception:
                    pass
                finally:
                    try:
                        dst.shutdown(socket.SHUT_WR)
                    except Exception:
                        pass

            t1 = threading.Thread(target=pipe, args=(tls_client, backend), daemon=True)
            t2 = threading.Thread(target=pipe, args=(backend, tls_client), daemon=True)
            t1.start()
            t2.start()
            t1.join()
            t2.join()
        except Exception:
            pass
        finally:
            for s in (tls_client, backend, raw_client):
                if s:
                    try:
                        s.close()
                    except Exception:
                        pass

    def close(self):
        self.stop_evt.set()
        if self.sock:
            try:
                self.sock.close()
            except Exception:
                pass


def ws_send_frame(sock, opcode, payload_bytes):
    mask = os.urandom(4)
    n = len(payload_bytes)
    if n < 126:
        head = bytes([0x80 | opcode, 0x80 | n])
    elif n < 65536:
        head = bytes([0x80 | opcode, 0x80 | 126]) + struct.pack("!H", n)
    else:
        head = bytes([0x80 | opcode, 0x80 | 127]) + struct.pack("!Q", n)
    masked = bytes(payload_bytes[i] ^ mask[i & 3] for i in range(n))
    sock.sendall(head + mask + masked)


def ws_recv_frame(sock, timeout=8.0):
    sock.settimeout(timeout)

    def read_exact(k):
        out = bytearray()
        while len(out) < k:
            chunk = sock.recv(k - len(out))
            if not chunk:
                raise EOFError("websocket closed")
            out.extend(chunk)
        return bytes(out)

    h = read_exact(2)
    opcode = h[0] & 0x0F
    masked = (h[1] & 0x80) != 0
    length = h[1] & 0x7F
    if length == 126:
        length = struct.unpack("!H", read_exact(2))[0]
    elif length == 127:
        length = struct.unpack("!Q", read_exact(8))[0]
    mask_key = read_exact(4) if masked else None
    data = read_exact(length)
    if mask_key:
        data = bytes(data[i] ^ mask_key[i & 3] for i in range(length))
    return opcode, data


def open_wss(host, port, path, origin, subprotocols, ssl_ctx, extra_headers=None, bind_host=None, use_tls=True):
    raw = socket.socket(socket.AF_INET, socket.SOCK_STREAM)
    raw.settimeout(10.0)
    if bind_host:
        raw.bind((bind_host, 0))
    raw.connect((host, port))
    sock = ssl_ctx.wrap_socket(raw, server_hostname=host) if use_tls else raw
    ws_key = base64.b64encode(os.urandom(16)).decode("ascii")
    hdrs = [
        f"GET {path} HTTP/1.1",
        f"Host: {host}:{port}",
        "Upgrade: websocket",
        "Connection: Upgrade",
        f"Sec-WebSocket-Key: {ws_key}",
        "Sec-WebSocket-Version: 13",
    ]
    if origin:
        hdrs.append(f"Origin: {origin}")
    if subprotocols:
        hdrs.append(f"Sec-WebSocket-Protocol: {', '.join(subprotocols)}")
    for k, v in (extra_headers or {}).items():
        hdrs.append(f"{k}: {v}")
    sock.sendall(("\r\n".join(hdrs) + "\r\n\r\n").encode("latin1"))
    resp = b""
    while b"\r\n\r\n" not in resp:
        chunk = sock.recv(4096)
        if not chunk:
            raise RuntimeError("WebSocket handshake EOF")
        resp += chunk
    status_line = resp.split(b"\r\n", 1)[0].decode("latin1")
    if "101" not in status_line:
        sock.close()
        raise RuntimeError(f"WebSocket handshake failed: {status_line}")
    return sock


class TaggedTCPServer:
    def __init__(self, bind_host, tag):
        self.tag = tag
        self.sock = socket.socket(socket.AF_INET, socket.SOCK_STREAM)
        self.sock.setsockopt(socket.SOL_SOCKET, socket.SO_REUSEADDR, 1)
        self.sock.bind((bind_host, 0))
        self.sock.listen(64)
        self.port = self.sock.getsockname()[1]
        self.stop_event = threading.Event()
        self.received_payloads = []
        self.lock = threading.Lock()
        self.thread = threading.Thread(target=self._serve, daemon=True)
        self.thread.start()

    def _serve(self):
        self.sock.settimeout(0.3)
        while not self.stop_event.is_set():
            try:
                conn, _ = self.sock.accept()
            except socket.timeout:
                continue
            except OSError:
                break
            threading.Thread(target=self._handle, args=(conn,), daemon=True).start()

    def _handle(self, conn):
        try:
            conn.settimeout(5.0)
            data = conn.recv(65536)
            if not data:
                return
            with self.lock:
                self.received_payloads.append(data)
            conn.sendall(f"{self.tag}:".encode("utf-8") + data)
        except Exception:
            pass
        finally:
            try:
                conn.close()
            except Exception:
                pass

    def close(self):
        self.stop_event.set()
        try:
            self.sock.close()
        except Exception:
            pass


class TaggedUDPServer:
    def __init__(self, bind_host, tag):
        self.tag = tag
        self.sock = socket.socket(socket.AF_INET, socket.SOCK_DGRAM)
        self.sock.bind((bind_host, 0))
        self.port = self.sock.getsockname()[1]
        self.stop_event = threading.Event()
        self.thread = threading.Thread(target=self._serve, daemon=True)
        self.thread.start()

    def _serve(self):
        self.sock.settimeout(0.3)
        while not self.stop_event.is_set():
            try:
                data, addr = self.sock.recvfrom(65536)
            except socket.timeout:
                continue
            except OSError:
                break
            self.sock.sendto(f"{self.tag}:".encode("utf-8") + data, addr)

    def close(self):
        self.stop_event.set()
        try:
            self.sock.close()
        except Exception:
            pass


def probe_tls_offload(host, port, sni, alpn_list, payload, cafile=None):
    ctx = ssl.SSLContext(ssl.PROTOCOL_TLS_CLIENT)
    if cafile:
        ctx.load_verify_locations(cafile=cafile)
        ctx.check_hostname = True
        ctx.verify_mode = ssl.CERT_REQUIRED
    else:
        ctx.check_hostname = False
        ctx.verify_mode = ssl.CERT_NONE
    if alpn_list:
        ctx.set_alpn_protocols(alpn_list)
    with socket.create_connection((host, port), timeout=5.0) as raw:
        with ctx.wrap_socket(raw, server_hostname=sni) as tls_sock:
            tls_sock.settimeout(5.0)
            neg_alpn = tls_sock.selected_alpn_protocol()
            tls_sock.sendall(payload)
            chunks = []
            while True:
                try:
                    part = tls_sock.recv(65536)
                except socket.timeout:
                    break
                if not part:
                    break
                chunks.append(part)
                if sum(len(c) for c in chunks) >= len(payload):
                    break
            return b"".join(chunks), neg_alpn



HOST = "127.0.0.1"


class PortMap:
    """Use local sockets to model separate external and internal ports without firewall changes."""
    def __init__(self, local, udp=False):
        self.local = local
        self.hits = 0
        self.sock = socket.socket(socket.AF_INET, socket.SOCK_DGRAM if udp else socket.SOCK_STREAM)
        self.sock.bind((HOST, 0))
        self.port = self.sock.getsockname()[1]
        if not udp:
            self.sock.listen()
        threading.Thread(target=self.serve, args=(udp,), daemon=True).start()

    def serve(self, udp):
        while True:
            try:
                if udp:
                    payload, src = self.sock.recvfrom(65536)
                    with socket.socket(socket.AF_INET, socket.SOCK_DGRAM) as out:
                        out.settimeout(2)
                        out.sendto(payload, (HOST, self.local))
                        self.sock.sendto(out.recv(65536), src)
                else:
                    client, _ = self.sock.accept()
                    threading.Thread(target=self.relay, args=(client,), daemon=True).start()
                self.hits += 1
            except socket.timeout:
                continue
            except OSError:
                break

    def relay(self, client):
        def pipe(src, dst):
            try:
                while data := src.recv(65536):
                    dst.sendall(data)
                dst.shutdown(socket.SHUT_WR)
            except OSError:
                pass
        try:
            with client, socket.create_connection((HOST, self.local), timeout=3) as out:
                out.settimeout(None)
                t = threading.Thread(target=pipe, args=(client, out), daemon=True)
                t.start()
                pipe(out, client)
                t.join(3)
        except OSError:
            pass

    def close(self):
        self.sock.close()


def stop(proc):
    if proc.poll() is None:
        proc.terminate()
        try:
            proc.wait(4)
        except subprocess.TimeoutExpired:
            proc.kill()
            proc.wait()


def check_routes(master, node, work, stack):
    def use(server):
        stack.callback(server.close)
        return server

    def start(name, cmd):
        with (work / (name + '.log')).open('w') as log:
            p = subprocess.Popen(cmd, cwd=work, stdout=log, stderr=log)
        stack.callback(stop, p)
        return p

    base = f'http://{HOST}:{free_port()}'
    config = work / 'config.yml'
    config.write_text(f'listen: "{base[7:]}"\ndatabase-path: "{work}/master.db"\nhtml-path: "{work}/public"\n')
    start('master', [master, '-config', config])
    wait_until('master', lambda: api(base, 'GET', '/api/v1/system/info')[0] == 200)
    token = api(base, 'POST', '/api/v1/auth/login', {'username': 'panel', 'password': os.environ['PANEL_PASS']})[1]['data']

    def req(path, method='GET', body=None, reject=False):
        resp = api(base, method, '/api/v1/'+path, body, token)[1]
        assert (resp['code'] != 0) == reject, (path, resp.get('msg'))
        return resp.get('data')

    # Keep the backend distinct from the protected control server address.
    backend = '127.0.0.2'
    a, b = (use(TaggedTCPServer(backend, tag)) for tag in ['A', 'B'])
    u = use(TaggedUDPServer(backend, 'U'))
    tls, tcp, udp = [use(PortMap(free_port(), udp=i == 2)) for i in range(3)]
    group_path, rules = 'panel/devicegroup', 'user/forward'
    group = req(group_path, 'PUT', {'type':'DeviceGroupType_Inbound', 'name':'Local ingress',
        # The external gateway is independent of the ingress configuration.
        'port_range': ','.join(str(m.local) for m in [tls,tcp,udp]),
        'config': {'direct_policy':1}})
    out = req(group_path, 'PUT', {'type':'DeviceGroupType_OutboundBySite','name':'Pair',
        'config': {'protocol':'tls_simple'}})
    def rule(name, mapping, target, tls_entries=None, reject=False):
        body = {'name':name, 'listen_port':mapping.local, 'device_group_in':group['id'],
                'device_group_out':out['id'], 'protocol':'udp' if mapping == udp else 'tcp',
                'dest':[f'{backend}:{target.port}']}
        if tls_entries:
            body['tls'] = tls_entries
        return req(rules, 'POST', body, reject)

    rule('denied', tls, a, True, True)
    req(group_path+'/'+str(group['id']), 'POST', {'config':{'direct_policy':1,'tls_inbound_policy':1}})
    egress = [use(PortMap(free_port())) for _ in range(2)]
    def launch(name, g, *args):
        return start(name, [node, '-u', base, '-t', g['token'], '-state-dir', work/name,
                            '--trust-private-network', *args])
    out_nodes = [launch(f'out{i}', out, '-o', '--ws-port', str(m.local), '--public-addr',
                        f'{HOST}:{m.port}' if i == 0 else f':{m.port}') for i, m in enumerate(egress)]
    launch('in', group, '--public-addr', ':41000')
    def online():
        info = {g['id']:g['display_num'] for g in req('system/node/status')}
        return info.get(group['id']) == 1 and info.get(out['id']) == 2
    wait_until('1 ingress and 2 egress nodes', online)
    cert, key = work/'server.pem', work/'server.key'
    run(['openssl','req','-x509','-newkey','ec','-pkeyopt','ec_paramgen_curve:prime256v1','-nodes',
         '-keyout',key,'-out',cert,'-days','1','-subj','/CN=b.test','-addext','subjectAltName=DNS:b.test'])
    ra = rule('A', tls, a, [{'sni':'A.test.', 'alpn':['http/1.1']}])
    rb = rule('B', tls, b, [{'sni':'b.test', 'alpn':['h2'], 'cert':cert.read_text(), 'key':key.read_text()}])
    rule('wild', tls, b, [{'sni':'*.edge.test'}])
    rule('duplicate', tls, b, [{'sni':'a.test'}], True)
    rule('plain conflict', tls, a, reject=True)
    rule('plain', tcp, a)
    rule('datagrams', udp, u)
    listed = req(rules+'?page=1&size=20')
    entry = next(r for r in listed if r['id'] == ra['id'])
    assert entry['listen_port'] == tls.local and 'local_listen_port' not in entry
    ingress = next(g for g in req('system/node/status') if g['id'] == group['id'])
    assert not ingress['servers'][0].get('public_addr')
    def probe(sni='a.test', alpn='http/1.1', ca=None):
        return probe_tls_offload(HOST,tls.port,sni,[alpn] if alpn else [],b'ping',ca)
    def denied(sni):
        try:
            probe(sni)
            return False
        except OSError:
            return True
    wait_until('TLS A and ALPN', lambda: probe() == (b'A:ping','http/1.1'))
    assert probe('b.test','h2',str(cert)) == (b'B:ping','h2')
    assert probe('a.edge.test',None) == (b'B:ping',None)
    assert denied('unknown.test')
    with socket.create_connection((HOST,tcp.port),timeout=5) as conn:
        conn.sendall(b'plain')
        assert conn.recv(1024) == b'A:plain'
    with socket.socket(socket.AF_INET, socket.SOCK_DGRAM) as conn:
        conn.settimeout(5)
        conn.sendto(b'data', (HOST, udp.port))
        assert conn.recv(1024) == b'U:data'
    debug = req('client/config_v2?token='+out['token'])
    assert 'PRIVATE KEY' not in json.dumps(debug)
    print('[PASS] local TCP/UDP behind an external gateway, shared SNI, custom certificate, ALPN and wildcard', flush=True)
    req(rules+'/'+str(rb['id']), 'DELETE')
    wait_until('remove only B', lambda: denied('b.test') and probe()[0] == b'A:ping')
    wait_until('both external tunnel ports used',lambda: probe() and all(m.hits for m in egress))
    def servers():
        return next(group for group in req('system/node/status') if group['id'] == out['id'])['servers']
    pair = servers()
    assert {s['tunnel_port'] for s in pair} == {m.local for m in egress}
    assert {s['public_addr'] for s in pair} == {f'{HOST}:{egress[0].port}', f':{egress[1].port}'}
    target = next(s for s in pair if s['tunnel_port'] == egress[0].local)
    for weight in (0, 7):
        req(f"system/node/weight/{out['id']}/{target['handle']}", 'PUT', {'value': weight})
        wait_until('instance weight', lambda: any(s['handle'] == target['handle'] and s['weight'] == weight for s in servers()))
        wait_until('weighted route', lambda: probe()[0] == b'A:ping')
    stop(out_nodes[0])
    wait_until('one egress online', lambda: sum(s['online'] for s in servers()) == 1)
    wait_until('remaining egress',lambda: all(probe()[0] == b'A:ping' for _ in range(4)))
    print('[PASS] hot delete, per-instance public addresses and egress failover', flush=True)


def check_maintenance(master_bin, node_bin, work_dir):
    p1 = os.path.join(work_dir, "part1")
    dl_dir = os.path.join(p1, "public", "download")
    os.makedirs(dl_dir, exist_ok=True)
    os.makedirs(os.path.join(p1, "public", "console"), exist_ok=True)

    # Generate self-signed TLS cert with IP SAN 127.0.0.1 for TLS reverse proxy
    cert_path = os.path.join(p1, "proxy.crt")
    key_path = os.path.join(p1, "proxy.key")
    ext_path = os.path.join(p1, "san.cnf")
    with open(ext_path, "w") as f:
        f.write("[req]\ndistinguished_name=dn\nx509_extensions=v3_req\nprompt=no\n"
                "[dn]\nCN=127.0.0.1\n"
                "[v3_req]\nsubjectAltName=IP:127.0.0.1\n"
                "basicConstraints=critical,CA:TRUE\n"
                "keyUsage=critical,digitalSignature,keyEncipherment,keyCertSign\n")
    run(["openssl", "req", "-x509", "-newkey", "rsa:2048", "-nodes",
         "-keyout", key_path, "-out", cert_path, "-days", "2", "-config", ext_path])

    arch = "arm64" if os.uname().machine in ("aarch64", "arm64") else "amd64"
    rel_name = f"happyrelay-node-linux-{arch}.tar.gz"
    node_exec = os.path.join(p1, "live_node")
    shutil.copy2(node_bin, node_exec)
    os.chmod(node_exec, 0o755)
    v1_sha = hashlib.sha256(open(node_exec, "rb").read()).hexdigest()

    v2_stage = os.path.join(p1, "node_v2")
    shutil.copy2(node_bin, v2_stage)
    with open(v2_stage, "ab") as f:
        f.write(b"\n#happyrelay-ota-e2e-v2-marker\n")
    os.chmod(v2_stage, 0o755)
    v2_sha = hashlib.sha256(open(v2_stage, "rb").read()).hexdigest()
    assert v1_sha != v2_sha

    archive = pathlib.Path(dl_dir) / rel_name
    with tarfile.open(archive, "w:gz") as package:
        package.add(REPO_ROOT / "scripts/release/node.env", arcname="happyrelay/node/config/node.env")
        package.add(v2_stage, arcname="happyrelay/node/bin/node")
        package.add(REPO_ROOT / "scripts/release/start-node.sh", arcname="happyrelay/node/start-node.sh")
    archive_sha = hashlib.sha256(archive.read_bytes()).hexdigest()

    master_port = free_port("127.0.0.1")
    proxy_port = free_port("127.0.0.1")
    cfg_path = os.path.join(p1, "config.yml")
    with open(cfg_path, "w") as f:
        f.write(f"""listen: "127.0.0.1:{master_port}"
database-path: "sqlite3://{p1}/master.db"
html-path: "{p1}/public"
trusted-proxies:
  - "127.0.0.1"
tls-cert: ""
tls-key: ""
""")

    procs = []
    proxy = TLSReverseProxy("127.0.0.1", proxy_port, "127.0.0.1", master_port, cert_path, key_path)
    proxy_url = f"https://127.0.0.1:{proxy_port}"
    client_ssl = ssl.create_default_context(cafile=cert_path)
    term_ws = None
    stop_sup = threading.Event()
    sup_proc_holder = {"p": None, "restarts": 0}

    try:
        mlog = open(os.path.join(p1, "master.log"), "w")
        mp = subprocess.Popen([master_bin, "-config", cfg_path], stdout=mlog, stderr=mlog)
        procs.append(mp)
        proxy.start()

        wait_until("reverse-proxy master ready", lambda: api(proxy_url, "GET", "/api/v1/system/info", ctx=client_ssl)[0] == 200)
        _, login = api(proxy_url, "POST", "/api/v1/auth/login", {"username": "panel", "password": os.environ["PANEL_PASS"]}, ctx=client_ssl)
        jwt = login["data"]
        print(f"[PASS] 2. Master (plaintext + trusted-proxies=[127.0.0.1]) + TLS Reverse Proxy booted ({proxy_url})", flush=True)

        api(proxy_url, "PUT", "/api/v1/panel/devicegroup", {
            "name": "ProxyOTAIn", "type": "DeviceGroupType_Inbound", "port_range": "10000-20000", "down_sec": 30,
        }, jwt, client_ssl)
        _, dgs = api(proxy_url, "GET", "/api/v1/panel/devicegroup", token=jwt, ctx=client_ssl)
        by_name = {g["name"]: g for g in dgs["data"]}
        ota_dg = by_name["ProxyOTAIn"]

        # Test 4: Launch real Linux node v1 under simulated systemd Restart=always supervisor via TLS Reverse Proxy
        node_state = os.path.join(p1, "node-state")
        os.makedirs(node_state, exist_ok=True)
        nlog_path = os.path.join(p1, "node.log")

        def node_supervisor():
            nenv = os.environ.copy()
            nenv["SSL_CERT_FILE"] = cert_path
            nenv["HAPPYRELAY_REMOTE_UPDATE"] = "1"
            nenv["HAPPYRELAY_REMOTE_TERMINAL"] = "1"
            nenv["INVOCATION_ID"] = "e2e-systemd-unit-01"
            while not stop_sup.is_set():
                with open(nlog_path, "a") as lf:
                    p = subprocess.Popen(
                        [node_exec, "-u", proxy_url, "-t", ota_dg["token"], "-state-dir", node_state],
                        env=nenv, stdout=lf, stderr=lf,
                    )
                    sup_proc_holder["p"] = p
                    p.wait()
                if stop_sup.is_set():
                    break
                sup_proc_holder["restarts"] += 1
                time.sleep(0.3)

        sup_thread = threading.Thread(target=node_supervisor, daemon=True)
        sup_thread.start()

        def ota_node_ready():
            _, st = api(proxy_url, "GET", "/api/v1/system/node/status", token=jwt, ctx=client_ssl)
            g = next((x for x in st["data"] if x["id"] == ota_dg["id"]), None)
            if not g or not g.get("online"):
                return None
            sv = g["servers"][0]
            return sv if sv.get("remote_update") is True and sv.get("remote_terminal") is True else None

        ota_sv = wait_until("real node online via reverse proxy with remote_update & remote_terminal", ota_node_ready, timeout=20)
        handle = ota_sv["handle"]
        print(f"[PASS] 4. Real Linux node connected via TLS Reverse Proxy reports remote_update=true & remote_terminal=true ({handle})", flush=True)

        # Test 5: Real Reverse-Proxy Remote Terminal PTY WebSocket E2E
        _, term_resp = api(proxy_url, "POST", f"/api/v1/system/node/terminal/{handle}", {}, jwt, client_ssl)
        ticket = term_resp["data"]
        assert isinstance(ticket, str) and len(ticket) == 48, f"invalid terminal ticket: {term_resp}"
        term_ws = open_wss(
            "127.0.0.1", proxy_port, f"/api/v1/system/node/terminal_ws/{ticket}",
            origin=proxy_url,
            subprotocols=["happyrelay-terminal", f"session.{jwt}"],
            ssl_ctx=client_ssl,
            use_tls=True,
        )
        time.sleep(0.4)
        ws_send_frame(term_ws, 0x2, b"echo REVERSE_PROXY_PTY_OK\n")
        pty_buf = ""
        deadline = time.time() + 10.0
        while time.time() < deadline and "REVERSE_PROXY_PTY_OK" not in pty_buf:
            op, data = ws_recv_frame(term_ws, timeout=5.0)
            if op in (0x1, 0x2):
                pty_buf += data.decode("utf-8", errors="replace")
            elif op == 0x9:  # Ping -> Pong
                ws_send_frame(term_ws, 0xA, data)
        assert "REVERSE_PROXY_PTY_OK" in pty_buf, f"PTY output missing marker: {pty_buf!r}"
        term_ws.close()
        term_ws = None
        print("[PASS] 5. Reverse-proxy HTTPS Remote Terminal PTY WebSocket executed command & returned live output", flush=True)

        # A bad release must leave the working program and its backup untouched.
        good_archive = archive.with_suffix(".saved")
        archive.rename(good_archive)
        archive.write_bytes(b"not a gzip archive")
        _, invalid = api(proxy_url, "POST", "/api/v1/system/node/update", {"target": [handle]}, jwt, client_ssl)
        assert invalid["code"] != 0 and "gzip" in invalid["msg"], invalid
        with tarfile.open(archive, "w:gz") as package:
            package.add(REPO_ROOT / "scripts/release/node.env", arcname="happyrelay/node/bin/node")
        _, invalid = api(proxy_url, "POST", "/api/v1/system/node/update", {"target": [handle]}, jwt, client_ssl)
        invalid_id = invalid["data"][0]["id"]

        def rejected():
            _, result = api(proxy_url, "GET", f"/api/v1/system/node/update/{invalid_id}", token=jwt, ctx=client_ssl)
            return result["data"] if result["data"]["state"] == "failed" else None

        failed = wait_until("invalid executable rejected", rejected, timeout=10)
        assert "节点程序无效" in failed["error"], failed
        assert hashlib.sha256(pathlib.Path(node_exec).read_bytes()).hexdigest() == v1_sha
        assert not os.path.exists(node_exec + ".previous") and sup_proc_holder["restarts"] == 0
        good_archive.replace(archive)
        print("[PASS] Invalid archive and invalid executable both rejected before replacement", flush=True)

        # Test 6: Real Reverse-Proxy OTA Upgrade E2E (v1 -> v2)
        _, upd_resp = api(proxy_url, "POST", "/api/v1/system/node/update", {"target": [handle]}, jwt, client_ssl)
        jobs = upd_resp["data"]
        assert len(jobs) == 1 and jobs[0]["state"] == "queued", f"unexpected update jobs: {upd_resp}"
        assert jobs[0]["sha256"] == v2_sha and jobs[0]["archive_sha256"] == archive_sha, jobs
        job_id = jobs[0]["id"]

        def ota_succeeded():
            _, j = api(proxy_url, "GET", f"/api/v1/system/node/update/{job_id}", token=jwt, ctx=client_ssl)
            state = j["data"]["state"]
            if state == "failed":
                raise RuntimeError(f"OTA job failed: {j['data']}")
            return j["data"] if state == "succeeded" else None

        done_job = wait_until("OTA update job succeeded", ota_succeeded, timeout=30)
        new_sha = hashlib.sha256(open(node_exec, "rb").read()).hexdigest()
        assert new_sha == v2_sha, f"Replaced binary SHA mismatch: got {new_sha} want {v2_sha}"
        assert os.path.isfile(node_exec + ".previous"), "Expected .previous backup file after OTA upgrade"
        assert hashlib.sha256(pathlib.Path(node_exec + ".previous").read_bytes()).hexdigest() == v1_sha
        assert sup_proc_holder["restarts"] >= 1, "Expected node process to restart during OTA"
        current = ota_node_ready()
        _, repeated = api(proxy_url, "POST", "/api/v1/system/node/update", {"target": [current["handle"]]}, jwt, client_ssl)
        assert repeated["code"] != 0 and "已运行当前发行包" in repeated["msg"], repeated
        print(f"[PASS] 6. HTTPS .tar.gz upgrade verified (v1 -> v2, backup, duplicate detection & state={done_job['state']})", flush=True)
    finally:
        stop_sup.set()
        if term_ws:
            try:
                term_ws.close()
            except Exception:
                pass
        if sup_proc_holder["p"]:
            stop(sup_proc_holder["p"])
        if 'sup_thread' in locals():
            sup_thread.join(5)
        proxy.close()
        for proc in procs:
            stop(proc)
        mlog.close()


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument('--suite', choices=['routes','maintenance','all'], default='all')
    args = parser.parse_args()
    os.environ.update(PANEL_USER='panel', PANEL_PASS=secrets.token_urlsafe(24), NO_PROXY=HOST,
                      HAPPYRELAY_REMOTE_TERMINAL='0', HAPPYRELAY_REMOTE_UPDATE='0', HAPPYRELAY_PUBLIC_ADDR='')
    with tempfile.TemporaryDirectory(prefix='happyrelay-e2e-') as tmp:
        work = pathlib.Path(tmp)
        master, node = work/'master', work/'node'
        for program in (master, node):
            subprocess.run(['go','build','-mod=readonly','-o',program,'./cmd/'+program.name],cwd=REPO_ROOT,check=True)
        try:
            if args.suite in ('routes','all'):
                with ExitStack() as stack:
                    check_routes(master,node,work,stack)
            if args.suite in ('maintenance','all'):
                check_maintenance(master,node,work)
        except Exception:
            for log in work.rglob('*.log'):
                tail = log.read_text(errors='replace')[-1400:]
                print(log.name, tail.replace(os.environ['PANEL_PASS'],'[redacted]'))
            raise


if __name__ == '__main__':
    main()

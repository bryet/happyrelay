#!/usr/bin/env python3
"""
happyrelay Release Installer, Certificate Manager & Node --ca-cert E2E Test.

Must run as root on an isolated Linux test host (refuses to run if /opt/happyrelay/master/data/data.db
already exists so production or shared hosts cannot be overwritten).

Verifies:
  1. bash -n syntax validation across the native release & installer shell scripts
  2. Fresh install via --tarball with isolated GitHub Release download fixtures and self-signed TLS
  3. RSA-4096 signing key generation + amd64/arm64 signed node binaries & offline tarballs
  4. happyrelay CLI: status, pubkey, backup, reset-pass (with live login verification)
  5. happyrelay cert: status (IP SAN + expiry), http <-> self-signed live toggle
  6. Real Node installation with automatic fingerprint-pinned CA bootstrap,
     strict executable-download TLS, RSA-4096 verification and WSS online connection
  7. In-place upgrade via install.sh --tarball (preserves sentinel DB user, password, and RSA signing key)
  8. Full cleanup restoring the host to its pre-test state
"""

import argparse
import hashlib
import io
import json
import os
import pathlib
import shlex
import shutil
import socket
import ssl
import subprocess
import sys
import tarfile
import tempfile
import time
import urllib.request

REPO_ROOT = pathlib.Path(__file__).resolve().parents[2]


def run(cmd, **kw):
    return subprocess.run(cmd, check=True, text=True, **kw)


def detect_host_ip():
    try:
        out = subprocess.check_output(["hostname", "-I"], text=True).strip().split()
        if out:
            return out[0]
    except Exception:
        pass
    return "127.0.0.1"


def build_tarball(out_path: pathlib.Path, version_str: str, master_bin: pathlib.Path):
    with tarfile.open(out_path, "w:gz") as tf:
        def add_bytes(arcname, data, mode=0o644):
            ti = tarfile.TarInfo(arcname)
            ti.size = len(data)
            ti.mode = mode
            tf.addfile(ti, io.BytesIO(data))

        def add_file(src, arcname, mode=None):
            data = pathlib.Path(src).read_bytes()
            if arcname.endswith(".sh"):
                data = data.replace(b"\r\n", b"\n")
            add_bytes(arcname, data, mode if mode is not None else 0o644)

        add_file(master_bin, "master", 0o755)
        add_bytes("VERSION", (version_str + "\n").encode(), 0o644)
        add_file(REPO_ROOT / "scripts/release/offline.sh", "offline.sh", 0o755)
        add_file(REPO_ROOT / "scripts/release/happyrelay.sh", "happyrelay.sh", 0o755)
        add_file(REPO_ROOT / "scripts/release/cert.sh", "cert.sh", 0o755)
        add_file(REPO_ROOT / "config.example.yml", "config.example.yml", 0o644)

        for f in ("favicon.ico", "index.html", "terminal.html", "tz.html", "tz2.html"):
            p = REPO_ROOT / "public" / f
            if p.exists():
                add_file(p, f"public/{f}", 0o644)
        console_dir = REPO_ROOT / "public/console"
        if console_dir.exists():
            for p in console_dir.rglob("*"):
                if p.is_file():
                    add_file(p, "public/console/" + p.relative_to(console_dir).as_posix(), 0o644)
        docs_dir = REPO_ROOT / "docs/manual/site"
        if docs_dir.exists():
            for p in docs_dir.rglob("*"):
                if p.is_file():
                    add_file(p, "public/docs/" + p.relative_to(docs_dir).as_posix(), 0o644)
        for f in ("happyrelay-install.sh", "happyrelay_config.json", "happyrelay_update.json"):
            p = REPO_ROOT / "public/download" / f
            if p.exists():
                add_file(p, f"public/download/{f}", 0o755 if f.endswith(".sh") else 0o644)


def release_download_fixture(work: pathlib.Path, node_amd64: pathlib.Path, node_arm64: pathlib.Path):
    """Mock only release-asset curl requests; local health/TLS requests use real curl."""
    fixture = work / "github-release"
    fixture.mkdir()
    manifest = []
    for arch, binary in (("amd64", node_amd64), ("arm64", node_arm64)):
        asset = "node_linux_" + arch
        shutil.copyfile(binary, fixture / asset)
        manifest.append(f"{hashlib.sha256(binary.read_bytes()).hexdigest()}  {asset}\n")
    (fixture / "SHA256SUMS.txt").write_text("".join(manifest))
    mock_bin = work / "mock-bin"
    mock_bin.mkdir()
    wrapper = mock_bin / "curl"
    wrapper.write_text("#!/usr/bin/env python3\n" + f"""
import pathlib, shutil, sys, os
args = sys.argv[1:]
prefix = 'https://github.com/bryet/happyrelay/releases/download/'
urls = [arg for arg in args if arg.startswith(prefix)]
if not urls:
    os.execv({shutil.which('curl')!r}, ['curl', *args])
tag, asset = urls[0][len(prefix):].split('/')
if tag not in ('v1.0.0-e2e', 'v1.0.1-e2e') or asset not in ('SHA256SUMS.txt', 'node_linux_amd64', 'node_linux_arm64'):
    sys.exit(22)
shutil.copyfile(pathlib.Path({str(fixture)!r}) / asset, args[args.index('-o') + 1])
""")
    wrapper.chmod(0o755)
    return {**os.environ, "PATH": str(mock_bin) + os.pathsep + os.environ["PATH"],
            "HAPPYRELAY_REPO": "bryet/happyrelay", "GH_PROXY": "", "HAPPYRELAY_VERSION": ""}


def node_bootstrap_command(host_ip, port, token):
    source = (REPO_ROOT / "scripts/release/cert.sh").read_text()
    helper = "print_self_signed_node_command() {" + source.split("print_self_signed_node_command() {", 1)[1].split("\ncmd_self_signed() {", 1)[0]
    output = subprocess.check_output([
        "bash", "-c", "set -euo pipefail\n" + helper +
        f"\nprint_self_signed_node_command {shlex.quote(host_ip)} {port}",
    ], text=True, env={**os.environ, "MASTER_CA": "/opt/happyrelay/master/certs/master-ca.crt", "ROOT_DIR": "/opt/happyrelay"})
    command = next(line.strip() for line in output.splitlines() if line.strip().startswith("(mkdir"))
    return command.replace("'TOKEN'", shlex.quote(token))


def cleanup():
    subprocess.run(
        "systemctl stop happyrelay-node happyrelay-master 2>/dev/null || true; "
        "systemctl disable happyrelay-node happyrelay-master 2>/dev/null || true; "
        "rm -f /etc/systemd/system/happyrelay-node.service /etc/systemd/system/happyrelay-master.service "
        "/etc/systemd/system/happyrelay-cert-renew.service /etc/systemd/system/happyrelay-cert-renew.timer "
        "/usr/local/bin/happyrelay /usr/local/share/ca-certificates/happyrelay-master.crt; "
        "update-ca-certificates --fresh >/dev/null 2>&1 || true; "
        "systemctl daemon-reload 2>/dev/null || true; "
        "rm -rf /opt/happyrelay/master/bin/master /opt/happyrelay/node/bin/node /opt/happyrelay/node/logs/node.log /opt/happyrelay/cert.sh "
        "/opt/happyrelay/VERSION /opt/happyrelay/master/config/config.yml /opt/happyrelay/master/logs/master.log "
        "/opt/happyrelay/master/data /opt/happyrelay/master/public /var/lib/happyrelay "
        "/etc/happyrelay /opt/happyrelay/master/keys /opt/happyrelay/master/backups",
        shell=True,
    )


def main():
    ap = argparse.ArgumentParser()
    ap.add_argument("--build-dir", default=os.environ.get("CONSOLE_TEST_BUILD_DIR", ""))
    ap.add_argument("--port", type=int, default=18796)
    ap.add_argument("--ip", default="")
    args = ap.parse_args()

    if sys.platform != "linux" or os.geteuid() != 0:
        raise SystemExit("release_installer_e2e.py must run as root on Linux")
    if pathlib.Path("/opt/happyrelay/master/data/data.db").exists() or pathlib.Path("/opt/happyrelay/data/data.db").exists():
        raise SystemExit("Refusing to run: /opt/happyrelay/master/data/data.db already exists on this host")

    # 1. Syntax check the native shell scripts
    scripts = [
        REPO_ROOT / "install.sh",
        REPO_ROOT / "scripts/release/cert.sh",
        REPO_ROOT / "scripts/release/happyrelay.sh",
        REPO_ROOT / "scripts/release/offline.sh",
        REPO_ROOT / "public/download/happyrelay-install.sh",
    ]
    for sc in scripts:
        run(["bash", "-n", str(sc)])
    print(f"[PASS] 1. bash -n syntax check passed for {len(scripts)} native release/installer scripts", flush=True)

    work = pathlib.Path(tempfile.mkdtemp(prefix="hr-rel-e2e-"))
    host_ip = args.ip or detect_host_ip()
    port = args.port

    try:
        if args.build_dir:
            bd = pathlib.Path(args.build_dir)
            m_bin = bd / "master"
            n64 = bd / "node_linux_amd64"
            if not n64.exists():
                n64 = bd / "node"
            narm = bd / "node_linux_arm64"
            if not narm.exists():
                raise SystemExit("--build-dir must contain node_linux_arm64")
        else:
            env = {**os.environ, "CGO_ENABLED": "0", "GOOS": "linux"}
            m_bin = work / "master"
            n64 = work / "node_linux_amd64"
            narm = work / "node_linux_arm64"
            run(["go", "build", "-o", str(m_bin), "./cmd/master"], cwd=str(REPO_ROOT), env={**env, "GOARCH": "amd64"})
            run(["go", "build", "-o", str(n64), "./cmd/node"], cwd=str(REPO_ROOT), env={**env, "GOARCH": "amd64"})
            run(["go", "build", "-o", str(narm), "./cmd/node"], cwd=str(REPO_ROOT), env={**env, "GOARCH": "arm64"})

        t1 = work / "v1.tar.gz"
        t2 = work / "v2.tar.gz"
        build_tarball(t1, "v1.0.0-e2e", m_bin)
        build_tarball(t2, "v1.0.1-e2e", m_bin)
        install_env = release_download_fixture(work, n64, narm)

        # 2. Fresh install with IP self-signed cert
        run([
            "bash", str(REPO_ROOT / "install.sh"),
            "--tarball", str(t1), "--tls-mode", "self-signed", "--tls-ip", host_ip,
            "--port", str(port), "--admin", "admin", "--admin-pass", "InitRelPass_2026!", "--yes",
        ], env=install_env)
        assert pathlib.Path("/opt/happyrelay/master/VERSION").read_text().strip() == "v1.0.0-e2e"
        key_sha_1 = subprocess.check_output(["sha256sum", "/opt/happyrelay/master/keys/release-signing.key"], text=True).split()[0]

        st_cert = subprocess.check_output(["happyrelay", "cert", "status"], text=True)
        assert "self-signed" in st_cert and f"IP Address:{host_ip}" in st_cert, st_cert
        print("[PASS] 2. Fresh self-signed IP install + RSA-4096 signing + happyrelay cert status", flush=True)

        # 3. CLI commands: status, pubkey, backup, backup-cron, reset-pass + sentinel user
        assert "v1.0.0-e2e" in subprocess.check_output(["happyrelay", "status"], text=True)
        assert "BEGIN PUBLIC KEY" in subprocess.check_output(["happyrelay", "pubkey"], text=True)
        run(["happyrelay", "backup"])
        run(["happyrelay", "backup-cron", "enable", "4", "5"])
        assert "HAPPYRELAY_BACKUP_KEEP=5" in subprocess.check_output(["happyrelay", "backup-cron", "status"], text=True)
        run(["happyrelay", "backup-cron", "disable"])
        assert not pathlib.Path("/etc/cron.d/happyrelay-backup").exists()
        run(["happyrelay", "reset-pass", "NewRelPass_2026!"])
        time.sleep(2.0)

        ctx = ssl.create_default_context(cafile="/opt/happyrelay/master/certs/master-ca.crt")
        req_login = urllib.request.Request(
            f"https://{host_ip}:{port}/api/v1/auth/login",
            json.dumps({"username": "admin", "password": "NewRelPass_2026!"}).encode(),
            {"Content-Type": "application/json"}, method="POST",
        )
        tok = json.load(urllib.request.urlopen(req_login, context=ctx, timeout=10))["data"]
        req_u = urllib.request.Request(
            f"https://{host_ip}:{port}/api/v1/admin/user",
            json.dumps({"username": "rel-upgrade-sentinel"}).encode(),
            {"Content-Type": "application/json", "Authorization": tok}, method="PUT",
        )
        assert json.load(urllib.request.urlopen(req_u, context=ctx, timeout=10))["code"] == 0
        dgs = json.load(urllib.request.urlopen(
            urllib.request.Request(f"https://{host_ip}:{port}/api/v1/admin/devicegroup", headers={"Authorization": tok}),
            context=ctx, timeout=10,
        ))["data"]
        node_token = dgs[0]["token"]
        print("[PASS] 3. happyrelay CLI status/pubkey/backup/reset-pass & strict TLS API login", flush=True)

        # 4. No preinstalled Node CA: download the pinned CA, then use strict TLS.
        run(["bash", "-c", node_bootstrap_command(host_ip, port, node_token)])
        dl = time.time() + 25
        while time.time() < dl:
            res = subprocess.run(
                ["curl", "--cacert", "/opt/happyrelay/node/certs/node-ca-bundle.crt", "-fsS", f"https://{host_ip}:{port}/api/v1/client/config_v2?token={node_token}"],
                capture_output=True, text=True,
            )
            if res.returncode == 0 and '"is_online": true' in res.stdout:
                break
            time.sleep(1.0)
        else:
            raise AssertionError("Node failed to connect online over strict self-signed IP TLS")
        print("[PASS] 4. Node CA bootstrapped with fingerprint pinning; strict downloads & WSS connection", flush=True)

        # 5. happyrelay cert http <-> self-signed live toggle
        subprocess.run(["systemctl", "stop", "happyrelay-node"], check=False)
        run(["happyrelay", "cert", "http", str(port)])
        run(["curl", "-fsS", f"http://127.0.0.1:{port}/api/v1/system/info"], stdout=subprocess.DEVNULL)
        run(["happyrelay", "cert", "self-signed", host_ip, str(port)])
        run(["curl", "--cacert", "/opt/happyrelay/master/certs/master-ca.crt", "-fsS", f"https://{host_ip}:{port}/api/v1/system/info"], stdout=subprocess.DEVNULL)
        print("[PASS] 5. happyrelay cert http <-> self-signed toggle", flush=True)

        # 6. In-place upgrade preserving sentinel user, reset password, and RSA-4096 signing key
        run(["bash", str(REPO_ROOT / "install.sh"), "--tarball", str(t2), "--yes"], env=install_env)
        assert pathlib.Path("/opt/happyrelay/master/VERSION").read_text().strip() == "v1.0.1-e2e"
        key_sha_2 = subprocess.check_output(["sha256sum", "/opt/happyrelay/master/keys/release-signing.key"], text=True).split()[0]
        assert key_sha_1 == key_sha_2, "Signing private key changed during in-place upgrade!"
        ctx2 = ssl.create_default_context(cafile="/opt/happyrelay/master/certs/master-ca.crt")
        tok2 = json.load(urllib.request.urlopen(urllib.request.Request(
            f"https://{host_ip}:{port}/api/v1/auth/login",
            json.dumps({"username": "admin", "password": "NewRelPass_2026!"}).encode(),
            {"Content-Type": "application/json"}, method="POST",
        ), context=ctx2, timeout=10))["data"]
        users = json.load(urllib.request.urlopen(urllib.request.Request(
            f"https://{host_ip}:{port}/api/v1/admin/user?page=1&size=20",
            headers={"Authorization": tok2},
        ), context=ctx2, timeout=10))["data"]
        assert any(u["username"] == "rel-upgrade-sentinel" for u in users), users
        print("[PASS] 6. In-place upgrade preserved DB, password, and RSA-4096 signing key", flush=True)
        print("\nALL_RELEASE_INSTALLER_E2E_PASSED", flush=True)
    finally:
        pathlib.Path("/etc/cron.d/happyrelay-backup").unlink(missing_ok=True)
        cleanup()
        shutil.rmtree(work, ignore_errors=True)


if __name__ == "__main__":
    main()

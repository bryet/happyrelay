#!/usr/bin/env python3
"""Exercise installer release downloads in temporary directories, without network or systemd."""

import hashlib
import pathlib
import shlex
import shutil
import subprocess
import tarfile
import tempfile
import unittest


REPO_ROOT = pathlib.Path(__file__).resolve().parents[2]
INSTALLER = (REPO_ROOT / "install.sh").read_text()
FUNCTIONS = INSTALLER.split("proxy_url() {", 1)[1].split("\nmain() {", 1)[0]
FUNCTIONS = "proxy_url() {" + FUNCTIONS
VERSION = "v9.8.7-fixture"


def elf(machine):
    data = bytearray(64)
    data[:6] = bytes.fromhex("7f454c460201")
    data[18:20] = machine.to_bytes(2, "little")
    return bytes(data)


class MasterNodeReleaseTest(unittest.TestCase):
    @classmethod
    def setUpClass(cls):
        cls.keys = tempfile.TemporaryDirectory(prefix="happyrelay-signing-fixture-")
        cls.private_key = pathlib.Path(cls.keys.name) / "key"
        subprocess.run(
            ["openssl", "genpkey", "-algorithm", "RSA", "-pkeyopt", "rsa_keygen_bits:2048",
             "-out", str(cls.private_key)], check=True, capture_output=True,
        )

    @classmethod
    def tearDownClass(cls):
        cls.keys.cleanup()

    def setUp(self):
        self.temp = tempfile.TemporaryDirectory(prefix="happyrelay-release-test-")
        self.addCleanup(self.temp.cleanup)
        self.root = pathlib.Path(self.temp.name)
        self.work = self.root / "work"
        self.stage = self.work / "extract"
        self.download = self.root / "master/public/download"
        self.secrets = self.root / "master/keys"
        self.fixture = self.root / "github"
        for directory in (self.stage, self.download, self.secrets, self.fixture):
            directory.mkdir(parents=True)
        shutil.copyfile(self.private_key, self.secrets / "release-signing.key")
        (self.stage / "master").write_bytes(elf(62))
        for name in ("offline.sh", "happyrelay.sh", "cert.sh",
                     "public/download/happyrelay-install.sh", "public/download/happyrelay_config.json",
                     "public/download/happyrelay_update.json"):
            target = self.stage / name
            target.parent.mkdir(parents=True, exist_ok=True)
            target.write_text("#!/bin/bash\n" if name.endswith(".sh") else "{}\n")
        (self.stage / "VERSION").write_text(VERSION + "\n")
        shutil.copyfile(self.stage / "public/download/happyrelay-install.sh",
                        self.download / "happyrelay-install.sh")
        for arch, machine in (("amd64", 62), ("arm64", 183)):
            (self.fixture / ("node_linux_" + arch)).write_bytes(elf(machine))
        self.write_manifest()

    def write_manifest(self):
        lines = []
        for arch in ("amd64", "arm64"):
            asset = "node_linux_" + arch
            digest = hashlib.sha256((self.fixture / asset).read_bytes()).hexdigest()
            lines.append(f"{digest}  {asset}\n")
        (self.fixture / "SHA256SUMS.txt").write_text("".join(lines))

    def run_functions(self, command, *, repo="bryet/happyrelay", proxy="", version=VERSION):
        variables = {
            "WORK_DIR": self.work, "DOWNLOAD_DIR": self.download,
            "SECRETS_DIR": self.secrets, "PUB_DIR": self.secrets,
            "REPO": repo, "GH_PROXY": proxy, "VERSION": version,
            "FIXTURE": self.fixture, "CALLS": self.root / "curl-calls",
            "EXPECTED_BASE": f"{proxy.rstrip('/') + '/' if proxy else ''}"
                             f"https://github.com/{repo}/releases/download/{VERSION}/",
        }
        script = "set -euo pipefail\n"
        script += "\n".join(f"{key}={shlex.quote(str(value))}" for key, value in variables.items())
        script += "\nlog_info() { :; }; log_ok() { :; }; log_error() { echo \"$*\" >&2; }\n"
        script += FUNCTIONS
        # All release requests must use the configured repository and the pinned tag.
        script += r'''
curl() {
    local url="" output="" arg
    while [ "$#" -gt 0 ]; do
        arg="$1"; shift
        case "$arg" in
            -o) output="$1"; shift ;;
            https://*) url="$arg" ;;
        esac
    done
    printf '%s\n' "$url" >> "$CALLS"
    [[ "$url" == "$EXPECTED_BASE"* ]] || return 99
    cp "$FIXTURE/${url##*/}" "$output"
}
'''
        script += "\n" + command + "\n"
        return subprocess.run(["bash", "-c", script], text=True, capture_output=True)

    def sync(self, **kwargs):
        return self.run_functions(f"sync_node_downloads {shlex.quote(str(self.stage))}", **kwargs)

    def assert_distribution(self):
        public_key = self.download / "release-signing.pub"
        self.assertEqual(
            (self.download / "release-signing.pub.sha256").read_text().strip(),
            hashlib.sha256(public_key.read_bytes()).hexdigest(),
        )
        for arch in ("amd64", "arm64"):
            asset = "node_linux_" + arch
            binary = self.download / asset
            self.assertEqual(binary.read_bytes(), (self.fixture / asset).read_bytes())
            self.assertEqual(binary.stat().st_mode & 0o777, 0o755)
            result = subprocess.run(
                ["openssl", "dgst", "-sha256", "-verify", str(public_key),
                 "-signature", str(self.download / (asset + ".sig")), str(binary)],
                capture_output=True,
            )
            self.assertEqual(result.returncode, 0, result.stderr)
            with tarfile.open(self.download / f"happyrelay-offline-linux-{arch}.tar.gz") as package:
                self.assertEqual(set(package.getnames()),
                                 {"offline.sh", "happyrelay-install.sh", "release-signing.pub", "node", "node.sig"})
                self.assertEqual(package.extractfile("node").read(), binary.read_bytes())
                self.assertEqual(package.extractfile("node.sig").read(),
                                 (self.download / (asset + ".sig")).read_bytes())

    def test_downloads_same_release_and_signs_both_architectures(self):
        result = self.sync()
        self.assertEqual(result.returncode, 0, result.stderr)
        self.assert_distribution()
        self.assertEqual((self.root / "curl-calls").read_text().splitlines(), [
            f"https://github.com/bryet/happyrelay/releases/download/{VERSION}/{asset}"
            for asset in ("SHA256SUMS.txt", "node_linux_amd64", "node_linux_arm64")
        ])

    def test_configured_repository_and_proxy(self):
        result = self.sync(repo="example/custom", proxy="https://proxy.example.test/")
        self.assertEqual(result.returncode, 0, result.stderr)
        self.assert_distribution()

    def test_reuses_master_release_manifest(self):
        shutil.copyfile(self.fixture / "SHA256SUMS.txt", self.work / "SHA256SUMS.txt")
        (self.fixture / "SHA256SUMS.txt").unlink()
        result = self.sync()
        self.assertEqual(result.returncode, 0, result.stderr)
        self.assertEqual(len((self.root / "curl-calls").read_text().splitlines()), 2)

    def test_failed_downloads_preserve_existing_distribution(self):
        original = {}
        for name in ("node_linux_amd64", "node_linux_arm64", "node_linux_amd64.sig",
                     "node_linux_arm64.sig", "release-signing.pub", "release-signing.pub.sha256",
                     "happyrelay-offline-linux-amd64.tar.gz", "happyrelay-offline-linux-arm64.tar.gz"):
            original[name] = ("previous-" + name).encode()
            (self.download / name).write_bytes(original[name])
        fixture_original = {path.name: path.read_bytes() for path in self.fixture.iterdir()}
        for failure in ("missing-manifest", "missing-entry", "bad-checksum", "wrong-arch", "missing-arm64"):
            with self.subTest(failure=failure):
                for name, content in fixture_original.items():
                    (self.fixture / name).write_bytes(content)
                if failure == "missing-manifest":
                    (self.fixture / "SHA256SUMS.txt").unlink()
                elif failure == "missing-entry":
                    (self.fixture / "SHA256SUMS.txt").write_text(fixture_original["SHA256SUMS.txt"].decode().splitlines()[0] + "\n")
                elif failure == "bad-checksum":
                    (self.fixture / "node_linux_arm64").write_bytes(b"corrupt")
                elif failure == "wrong-arch":
                    (self.fixture / "node_linux_arm64").write_bytes(elf(62))
                    self.write_manifest()
                else:
                    (self.fixture / "node_linux_arm64").unlink()
                # Each installation uses a fresh work directory and checksum download.
                (self.work / "SHA256SUMS.txt").unlink(missing_ok=True)
                result = self.sync()
                self.assertNotEqual(result.returncode, 0)
                for name, content in original.items():
                    self.assertEqual((self.download / name).read_bytes(), content)

    def test_master_bundle_does_not_require_node_binaries(self):
        result = self.run_functions(f"validate_release_payload {shlex.quote(str(self.stage))} amd64")
        self.assertEqual(result.returncode, 0, result.stderr)

    def test_master_bundle_rejects_wrong_architecture_and_missing_script(self):
        (self.stage / "master").write_bytes(elf(183))
        command = f"validate_release_payload {shlex.quote(str(self.stage))} amd64"
        self.assertNotEqual(self.run_functions(command).returncode, 0)
        (self.stage / "master").write_bytes(elf(62))
        (self.stage / "offline.sh").unlink()
        self.assertNotEqual(self.run_functions(command).returncode, 0)

    def test_local_bundle_pins_version_or_requires_explicit_tag(self):
        command = f"select_release_version {shlex.quote(str(self.stage))}; printf '%s' \"$VERSION\""
        result = self.run_functions(command, version="")
        self.assertEqual(result.returncode, 0, result.stderr)
        self.assertEqual(result.stdout, VERSION)
        self.assertNotEqual(self.run_functions(command, version="v0.0.1").returncode, 0)
        (self.stage / "VERSION").unlink()
        self.assertNotEqual(self.run_functions(command, version="").returncode, 0)
        self.assertEqual(self.run_functions(command).returncode, 0)

    def test_download_occurs_after_master_health_check(self):
        main = INSTALLER.split("\nmain() {", 1)[1]
        self.assertLess(main.index('systemctl restart "$SERVICE_NAME"'), main.index('if [ "$ok" != "1" ]'))
        self.assertLess(main.index('if [ "$ok" != "1" ]'), main.index('sync_node_downloads "$stage"'))


if __name__ == "__main__":
    unittest.main(verbosity=2)

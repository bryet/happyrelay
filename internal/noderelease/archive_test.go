package noderelease

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"crypto/sha256"
	"fmt"
	"io"
	"testing"

	"happyrelay/pkg/protocol"
)

type member struct {
	name string
	data string
	kind byte
}

func pack(t *testing.T, entries ...member) []byte {
	t.Helper()
	var out bytes.Buffer
	gz := gzip.NewWriter(&out)
	tw := tar.NewWriter(gz)
	for _, e := range entries {
		h := tar.Header{Name: e.name, Typeflag: e.kind, Size: int64(len(e.data)), Mode: 0755}
		if e.kind == tar.TypeSymlink || e.kind == tar.TypeLink {
			h.Linkname = "other"
		}
		if err := tw.WriteHeader(&h); err != nil {
			t.Fatal(err)
		}
		if _, err := io.WriteString(tw, e.data); err != nil {
			t.Fatal(err)
		}
	}
	if err := tw.Close(); err != nil {
		t.Fatal(err)
	}
	if err := gz.Close(); err != nil {
		t.Fatal(err)
	}
	return out.Bytes()
}

func TestNodeArchive(t *testing.T) {
	for _, arch := range []string{"amd64", "arm64"} {
		if got := protocol.NodeReleaseName(arch); got != "happyrelay-node-linux-"+arch+".tar.gz" {
			t.Errorf("unexpected release filename %q", got)
		}
	}
	if protocol.NodeReleaseName("unknown") != "" {
		t.Fatal("accepted unsupported architecture")
	}
	const program = "test node executable"
	archive := pack(t,
		member{"happyrelay/node/config/node.env", "sample config", tar.TypeReg},
		member{"happyrelay/node/bin/node", program, tar.TypeReg},
		member{"happyrelay/node/start-node.sh", "launcher", tar.TypeReg},
	)
	var staged bytes.Buffer
	got, err := Extract(&staged, bytes.NewReader(archive))
	if err != nil {
		t.Fatal(err)
	}
	want := Digests{
		Archive: fmt.Sprintf("%x", sha256.Sum256(archive)),
		Binary:  fmt.Sprintf("%x", sha256.Sum256([]byte(program))),
	}
	if got != want || staged.String() != program {
		t.Fatalf("got %+v, staged %q, want %+v and only the executable", got, staged.String(), want)
	}
}

func TestInvalidNodeArchives(t *testing.T) {
	node := member{executablePath, "node", tar.TypeReg}
	valid := pack(t, node)
	corrupt := bytes.Clone(valid)
	corrupt[len(corrupt)-8] ^= 1 // gzip CRC, after the last tar entry
	for name, data := range map[string][]byte{
		"raw binary": []byte("node"),
		"missing":    pack(t, member{"other/bin/node", "node", tar.TypeReg}),
		"empty":      pack(t, member{executablePath, "", tar.TypeReg}),
		"duplicate":  pack(t, node, node),
		"symlink":    pack(t, member{executablePath, "", tar.TypeSymlink}),
		"hard link":  pack(t, member{executablePath, "", tar.TypeLink}),
		"truncated":  valid[:len(valid)-1],
		"bad CRC":    corrupt,
		"extra gzip": append(bytes.Clone(valid), valid...),
	} {
		t.Run(name, func(t *testing.T) {
			if _, err := Extract(io.Discard, bytes.NewReader(data)); err == nil {
				t.Fatal("accepted invalid node archive")
			}
		})
	}
}

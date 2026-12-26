// Package noderelease reads the same release archive on the master and node.
package noderelease

import (
	"archive/tar"
	"bufio"
	"compress/gzip"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"io"
	"strings"

	"happyrelay/pkg/protocol"
)

const (
	executablePath = "happyrelay/node/bin/node"
	// Allow space for the bundled service files, configuration and tar headers.
	MaxArchiveSize = protocol.MaxNodeRelease + (1 << 20)
)

type Digests struct {
	Archive string
	Binary  string
}

// Extract copies only the executable to a staging writer. No archive path is
// ever opened on disk. The caller must discard staged data on any error.
func Extract(dst io.Writer, src io.Reader) (Digests, error) {
	archiveHash, binaryHash := sha256.New(), sha256.New()
	compressed := &io.LimitedReader{R: src, N: MaxArchiveSize + 1}
	input := bufio.NewReader(io.TeeReader(compressed, archiveHash))
	gz, err := gzip.NewReader(input)
	if err != nil {
		return Digests{}, errors.New("节点压缩包不是有效的 gzip 文件")
	}
	defer gz.Close()
	gz.Multistream(false)
	unpacked := &io.LimitedReader{R: gz, N: MaxArchiveSize + 1}
	tr := tar.NewReader(unpacked)
	found := false
	for {
		header, err := tr.Next()
		if err == io.EOF {
			break
		}
		if err != nil {
			return Digests{}, errors.New("节点压缩包的 tar 内容损坏")
		}
		if strings.TrimPrefix(header.Name, "./") != executablePath {
			continue
		}
		if found || header.Typeflag != tar.TypeReg || header.Size <= 0 || header.Size > protocol.MaxNodeRelease {
			return Digests{}, errors.New("节点压缩包内的程序重复、类型错误或大小无效")
		}
		found = true
		if n, err := io.Copy(io.MultiWriter(dst, binaryHash), tr); err != nil || n != header.Size {
			return Digests{}, errors.New("解压节点程序失败")
		}
	}
	// tar can reach its end markers before gzip has checked the trailer.
	if _, err := io.Copy(io.Discard, unpacked); err != nil || unpacked.N == 0 {
		return Digests{}, errors.New("节点压缩包损坏或解压后大小超限")
	}
	if _, err := input.Peek(1); err != io.EOF || compressed.N == 0 {
		return Digests{}, errors.New("节点压缩包末尾异常或大小超限")
	}
	if !found {
		return Digests{}, errors.New("节点压缩包缺少 " + executablePath)
	}
	return Digests{Archive: hex.EncodeToString(archiveHash.Sum(nil)), Binary: hex.EncodeToString(binaryHash.Sum(nil))}, nil
}

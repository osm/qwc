// Package demo manages Hub downloads and the local recording library.
package demo

import (
	"compress/gzip"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"unicode"

	"github.com/osm/qwc/internal/quake"
)

type Store struct {
	Dir      string
	Download func(context.Context, string, io.Writer) (string, error)
}

type demoNames struct {
	stamp, fallback string
}

type cancelReader struct {
	ctx context.Context
	r   io.Reader
}

// Save reuses a complete, verified demo. Only publish the final filename
// after the transfer and checksum have succeeded.
func (s Store) Save(ctx context.Context, game quake.Game) (string, error) {
	if err := ctx.Err(); err != nil {
		return "", err
	}
	if game.DemoHash == "" {
		return "", fmt.Errorf("no demo for this game")
	}
	if s.Dir == "" {
		return "", fmt.Errorf("demo directory is not configured")
	}

	dir, err := filepath.Abs(s.Dir)
	if err != nil {
		return "", err
	}
	if err := os.MkdirAll(dir, 0700); err != nil {
		return "", err
	}

	names := demoNames{
		stamp:    game.Time.UTC().Format("20060102-1504_"),
		fallback: fmt.Sprintf("hub-%d.mvd.gz", game.ID),
	}
	path, err := names.find(ctx, dir, game.DemoHash)
	if path != "" || err != nil {
		return path, err
	}

	return s.downloadDemo(ctx, dir, game.DemoHash, names)
}

func (s Store) downloadDemo(
	ctx context.Context, dir, hash string, names demoNames,
) (string, error) {
	tmp, err := os.CreateTemp(dir, ".download-*.part")
	if err != nil {
		return "", err
	}
	defer os.Remove(tmp.Name())

	name, err := s.Download(ctx, hash, tmp)
	closeErr := tmp.Close()
	if err != nil {
		return "", err
	}
	if closeErr != nil {
		return "", closeErr
	}

	if err := verify(ctx, tmp.Name(), hash); err != nil {
		return "", err
	}
	if err := ctx.Err(); err != nil {
		return "", err
	}

	return names.publish(tmp.Name(), name)
}

// Only publish names that the next lookup can identify without reading
// every compressed demo in the download directory.
func (n demoNames) recognizes(name string) bool {
	return name == n.fallback ||
		(strings.HasPrefix(name, n.stamp) && safeName(name))
}

// A browser filename can refer to two different matches in the same
// minute. Publish without replacing any pre-existing file.
func (n demoNames) publish(tempPath, name string) (string, error) {
	fallback := n.fallback
	dir := filepath.Dir(tempPath)
	if !n.recognizes(name) {
		name = fallback
	}

	path := filepath.Join(dir, name)
	if err := os.Link(tempPath, path); err != nil {
		if !os.IsExist(err) || name == fallback {
			return "", err
		}

		path = filepath.Join(dir, fallback)
		if err := os.Link(tempPath, path); err != nil {
			return "", err
		}
	}
	return path, nil
}

// Names must be a single safe path component and safe inside playdemo quotes.
func safeName(name string) bool {
	if !strings.HasSuffix(name, ".mvd.gz") || strings.HasPrefix(name, ".") {
		return false
	}
	if len(name) > 255 || strings.ContainsAny(name, "/\\\":;$") {
		return false
	}
	if strings.Contains(name, " +") || strings.Contains(name, " -") {
		return false
	}

	for _, r := range name {
		if !unicode.IsPrint(r) {
			return false
		}
	}
	return true
}

// Hub names begin with the UTC start minute. Check the digest as multiple
// matches can have the same timestamp.
func (n demoNames) find(ctx context.Context, dir, hash string) (string, error) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return "", err
	}

	for _, entry := range entries {
		if err := ctx.Err(); err != nil {
			return "", err
		}
		name := entry.Name()
		if !n.recognizes(name) || !entry.Type().IsRegular() {
			continue
		}

		path := filepath.Join(dir, name)
		if err := verify(ctx, path, hash); err == nil {
			return path, nil
		}
		if name == n.fallback && ctx.Err() == nil {
			return "", fmt.Errorf(
				"%s differs from Hub copy, move it to retry",
				name,
			)
		}
	}

	return "", ctx.Err()
}

// The Hub hashes the uncompressed MVD. Stream it only through the hash so
// the file on disk stays byte-for-byte identical to the .mvd.gz download.
func verify(ctx context.Context, path, expected string) error {
	f, err := os.Open(path)
	if err != nil {
		return err
	}
	defer f.Close()

	gz, err := gzip.NewReader(f)
	if err != nil {
		return fmt.Errorf("invalid compressed demo: %w", err)
	}
	defer gz.Close()

	const maxSize = 512 << 20
	sum := sha256.New()
	n, err := io.Copy(sum, io.LimitReader(cancelReader{ctx, gz}, maxSize+1))
	if err != nil {
		return err
	}

	if n == 0 ||
		n > maxSize ||
		hex.EncodeToString(sum.Sum(nil)) != expected {
		return fmt.Errorf("demo checksum mismatch, try again")
	}
	return nil
}

func (r cancelReader) Read(p []byte) (int, error) {
	if err := r.ctx.Err(); err != nil {
		return 0, err
	}
	return r.r.Read(p)
}

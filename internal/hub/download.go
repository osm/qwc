package hub

import (
	"context"
	"fmt"
	"io"
	"mime"
	"net/http"
	"time"
)

// DownloadDemo preserves the compressed bytes and the suggested filename
// the Hub sends to browsers. The local store validates both before use.
func (c *Client) DownloadDemo(
	ctx context.Context, hash string, dst io.Writer,
) (string, error) {
	if !demoHashPattern.MatchString(hash) {
		return "", fmt.Errorf("invalid demo hash")
	}

	resp, err := c.openDemo(ctx, hash)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return "", httpError(resp.StatusCode)
	}
	if err := copyDemo(dst, resp.Body); err != nil {
		return "", err
	}
	return demoFilename(resp.Header), nil
}

func (c *Client) openDemo(
	ctx context.Context, hash string,
) (*http.Response, error) {
	req, err := http.NewRequestWithContext(
		ctx, http.MethodGet, demoBase(hash)+".gz", nil,
	)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Accept-Encoding", "identity")
	req.Header.Set("User-Agent", "qwc")

	client := *c.http
	client.Timeout = 2 * time.Minute
	return client.Do(req)
}

func copyDemo(dst io.Writer, src io.Reader) error {
	const maxSize = 512 << 20
	n, err := io.Copy(dst, io.LimitReader(src, maxSize+1))
	if err != nil {
		return err
	}
	if n == 0 || n > maxSize {
		return fmt.Errorf("invalid demo size (%d bytes)", n)
	}
	return nil
}

func demoFilename(header http.Header) string {
	value := header.Get("Content-Disposition")
	_, params, err := mime.ParseMediaType(value)
	if err == nil && params["filename"] != "" {
		return params["filename"]
	}
	return header.Get("X-Amz-Meta-Filename")
}

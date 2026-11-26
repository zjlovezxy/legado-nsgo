// Package sync talks to a WebDAV endpoint so a backup can live outside the
// device.
package sync

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"net/http"
	"path"
	"strings"
	"time"

	"legado-nsgo/internal/model"
)

// Client is a minimal WebDAV client: PROPFIND is not needed, backups are
// uploaded and downloaded by name under one directory.
type Client struct {
	URL  string
	User string
	Pass string
	HTTP *http.Client
}

// New builds a client from stored settings.
func New(cfg model.WebDAVConfig) *Client {
	return &Client{
		URL:  strings.TrimRight(cfg.Url, "/") + cfg.NormalizeDir(),
		User: cfg.Account,
		Pass: cfg.Password,
		HTTP: &http.Client{Timeout: 60 * time.Second},
	}
}

func (c *Client) endpoint(name string) string {
	if c.URL == "" {
		return ""
	}
	return strings.TrimRight(c.URL, "/") + "/" + path.Base(name)
}

func (c *Client) request(ctx context.Context, method, url string, body []byte) (*http.Response, error) {
	var rdr io.Reader
	if body != nil {
		rdr = bytes.NewReader(body)
	}
	req, err := http.NewRequestWithContext(ctx, method, url, rdr)
	if err != nil {
		return nil, err
	}
	if c.User != "" {
		req.SetBasicAuth(c.User, c.Pass)
	}
	if method == "PUT" {
		req.Header.Set("Content-Type", "application/json; charset=utf-8")
	}
	return c.HTTP.Do(req)
}

// EnsureDir creates the backup directory, ignoring "already exists".
func (c *Client) EnsureDir(ctx context.Context) error {
	if c.URL == "" {
		return fmt.Errorf("未配置 WebDAV 地址")
	}
	resp, err := c.request(ctx, "MKCOL", c.URL, nil)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode >= 400 && resp.StatusCode != 405 && resp.StatusCode != 301 {
		return fmt.Errorf("创建目录失败: %s", resp.Status)
	}
	return nil
}

// Put uploads data as name.
func (c *Client) Put(ctx context.Context, name string, data []byte) error {
	url := c.endpoint(name)
	if url == "" {
		return fmt.Errorf("未配置 WebDAV 地址")
	}
	resp, err := c.request(ctx, "PUT", url, data)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode >= 400 {
		return fmt.Errorf("上传失败: %s", resp.Status)
	}
	return nil
}

// Get downloads name.
func (c *Client) Get(ctx context.Context, name string) ([]byte, error) {
	url := c.endpoint(name)
	if url == "" {
		return nil, fmt.Errorf("未配置 WebDAV 地址")
	}
	resp, err := c.request(ctx, "GET", url, nil)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode >= 400 {
		return nil, fmt.Errorf("下载失败: %s", resp.Status)
	}
	return io.ReadAll(io.LimitReader(resp.Body, 32<<20))
}

// Latest finds the newest backup name by listing the directory.
func (c *Client) Latest(ctx context.Context) (string, error) {
	url := c.URL
	if url == "" {
		return "", fmt.Errorf("未配置 WebDAV 地址")
	}
	req, err := http.NewRequestWithContext(ctx, "PROPFIND", strings.TrimRight(url, "/")+"/", nil)
	if err != nil {
		return "", err
	}
	req.Header.Set("Depth", "1")
	if c.User != "" {
		req.SetBasicAuth(c.User, c.Pass)
	}
	resp, err := c.HTTP.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	if resp.StatusCode >= 400 {
		return "", fmt.Errorf("列目录失败: %s", resp.Status)
	}
	body, err := io.ReadAll(io.LimitReader(resp.Body, 4<<20))
	if err != nil {
		return "", err
	}
	best := ""
	for _, chunk := range strings.Split(string(body), "href>") {
		href, _, ok := strings.Cut(chunk, "</")
		if !ok {
			continue
		}
		name := path.Base(strings.TrimSuffix(strings.TrimSpace(href), "/"))
		if strings.HasSuffix(name, ".json") && name > best {
			best = name
		}
	}
	if best == "" {
		return "", fmt.Errorf("目录里没有备份文件")
	}
	return best, nil
}

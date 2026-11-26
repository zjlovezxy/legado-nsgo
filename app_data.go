package main

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/nsgo-dev/nsgo/core"

	"legado-nsgo/internal/backup"
	"legado-nsgo/internal/model"
	syncer "legado-nsgo/internal/sync"
)

// setTheme applies an appearance mode and remembers it.
func (a *AppState) setTheme(mode int) {
	switch mode {
	case 1:
		a.cx.SetAppearance(core.AppearanceLight)
	case 2:
		a.cx.SetAppearance(core.AppearanceDark)
	case 3:
		a.cx.SetAppearance(core.AppearanceLight)
	default:
		a.cx.SetAppearance(core.AppearanceSystem)
	}
	a.themeMode.Set(mode)
	s := a.settings.GetUntracked()
	s.ThemeMode = mode
	a.saveSettings(s)
}

// applyStoredTheme restores the saved appearance without re-saving it.
func (a *AppState) applyStoredTheme() {
	mode := a.settings.GetUntracked().ThemeMode
	switch mode {
	case 1, 3:
		a.cx.SetAppearance(core.AppearanceLight)
	case 2:
		a.cx.SetAppearance(core.AppearanceDark)
	default:
		a.cx.SetAppearance(core.AppearanceSystem)
	}
	a.themeMode.Set(mode)
}

// exportBackup writes a Legado-compatible JSON backup next to the database.
func (a *AppState) exportBackup(cx *core.Scope) {
	a.run("正在生成备份…", func() (string, error) {
		data, err := backup.Export(a.store, "legado-nsgo")
		if err != nil {
			return "", err
		}
		dir := a.dataDir(cx)
		name := "backup-" + time.Now().Format("20060102-150405") + ".json"
		path := filepath.Join(dir, name)
		if err := os.WriteFile(path, []byte(data), 0o644); err != nil {
			return "", err
		}
		a.cx.Post(func() {
			a.backupText.Set("已导出 " + path + "\n" + itoa(len(data)) + " 字节")
		})
		return "备份已导出", nil
	})
}

// importBackup restores a backup document from disk.
func (a *AppState) importBackup(path string) {
	a.run("正在导入备份…", func() (string, error) {
		raw, err := os.ReadFile(path)
		if err != nil {
			return "", err
		}
		res, err := backup.Import(a.store, string(raw))
		if err != nil {
			return "", err
		}
		a.cx.Post(func() {
			a.reloadShelf()
			a.reloadSources()
			a.reloadRss()
			a.backupText.Set("已导入 " + itoa(res.Books) + " 本书、" + itoa(res.Sources) + " 个书源、" +
				itoa(res.Rss) + " 个订阅、" + itoa(res.Rules) + " 条规则")
		})
		return "备份已导入", nil
	})
}

func (a *AppState) clearCache() {
	books, err := a.store.Books(-1)
	if err != nil {
		a.notify("清理失败: " + err.Error())
		return
	}
	total := int64(0)
	for _, b := range books {
		if n, err := a.store.ClearChapterCache(b.BookUrl); err == nil {
			total += n
		}
	}
	a.notify("已清除 " + itoa(int(total)) + " 章缓存")
}

func (a *AppState) webdavConfig() model.WebDAVConfig {
	return model.WebDAVConfig{
		Enabled:  trimSpace(a.webdavURLDraft) != "",
		Url:      trimSpace(a.webdavURLDraft),
		Account:  a.webdavUserDraft,
		Password: a.webdavPassDraft,
		Dir:      "/legado/",
	}
}

func (a *AppState) webdavUpload() {
	cfg := a.webdavConfig()
	if cfg.Url == "" {
		a.notify("请先填写 WebDAV 地址")
		return
	}
	a.run("正在上传备份…", func() (string, error) {
		data, err := backup.Export(a.store, "legado-nsgo")
		if err != nil {
			return "", err
		}
		ctx, cancel := context.WithTimeout(context.Background(), 90*time.Second)
		defer cancel()
		c := syncer.New(cfg)
		_ = c.EnsureDir(ctx)
		name := "legado-nsgo-" + time.Now().Format("20060102-150405") + ".json"
		if err := c.Put(ctx, name, []byte(data)); err != nil {
			return "", err
		}
		a.cx.Post(func() { a.backupText.Set("已上传 " + name) })
		return "备份已上传", nil
	})
}

func (a *AppState) webdavDownload() {
	cfg := a.webdavConfig()
	if cfg.Url == "" {
		a.notify("请先填写 WebDAV 地址")
		return
	}
	a.run("正在下载备份…", func() (string, error) {
		ctx, cancel := context.WithTimeout(context.Background(), 90*time.Second)
		defer cancel()
		c := syncer.New(cfg)
		name, err := c.Latest(ctx)
		if err != nil {
			return "", err
		}
		data, err := c.Get(ctx, name)
		if err != nil {
			return "", err
		}
		res, err := backup.Import(a.store, string(data))
		if err != nil {
			return "", err
		}
		a.cx.Post(func() {
			a.reloadShelf()
			a.reloadSources()
			a.reloadRss()
			a.backupText.Set("已从 " + name + " 恢复 " + itoa(res.Books) + " 本书、" + itoa(res.Sources) + " 个书源")
		})
		return "备份已恢复", nil
	})
}

func (a *AppState) dataDir(cx *core.Scope) string {
	if cx != nil {
		if d := cx.DataDir(); d != "" {
			_ = os.MkdirAll(d, 0o755)
			return d
		}
	}
	if d, err := os.UserConfigDir(); err == nil {
		dir := filepath.Join(d, "legado-nsgo")
		_ = os.MkdirAll(dir, 0o755)
		return dir
	}
	return "."
}

func readFileText(path string) (string, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		return "", err
	}
	return string(b), nil
}

func trimSpace(s string) string { return strings.TrimSpace(s) }

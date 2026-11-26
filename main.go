package main

import (
	"log"
	"os"
	"path/filepath"

	"github.com/nsgo-dev/nsgo"
	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/desktop"

	"legado-nsgo/internal/store"
)

func main() {
	var openedStore *store.Store

	nsgo.Run(
		func(appScope *core.Scope) {
			desktop.SetShutdownMode(appScope, desktop.ShutdownOnMainWindowClose)
			st, err := openAppStore(appScope)
			if err != nil {
				log.Fatalf("打开数据库失败: %v", err)
			}
			openedStore = st
			// The state lives as long as the app: the view function may run
			// again whenever what it read changes, so it must not build it.
			app := newApp(appScope, st)
			nsgo.SetMainView(appScope, func(cx *core.Scope) core.Node { return RootView(cx, app) })
		},
		nsgo.WindowSize(1180, 800),
		nsgo.WindowConstraints(core.WindowConstraints{MinWidth: 360, MinHeight: 560}),
	)

	if openedStore != nil {
		_ = openedStore.Close()
	}
}

func openAppStore(cx *core.Scope) (*store.Store, error) {
	dbPath := resolveDBPath(cx)
	st, err := store.Open(dbPath)
	if err != nil && dbPath != ":memory:" {
		log.Printf("打开 %s 失败(%v)，改用内存库", dbPath, err)
		return store.Open(":memory:")
	}
	return st, err
}

func resolveDBPath(cx *core.Scope) string {
	if cx != nil {
		if dataDir := cx.DataDir(); dataDir != "" {
			if err := os.MkdirAll(dataDir, 0o755); err == nil {
				return filepath.Join(dataDir, "legado.db")
			}
		}
	}
	dir, err := os.UserConfigDir()
	if err != nil {
		return "legado-nsgo.db"
	}
	appDir := filepath.Join(dir, "legado-nsgo")
	if err := os.MkdirAll(appDir, 0o755); err != nil {
		return "legado-nsgo.db"
	}
	return filepath.Join(appDir, "legado.db")
}

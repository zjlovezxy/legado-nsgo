// Command seed loads a demo source (and optional sample rows) into a database so
// the UI can be exercised without clicking through the import flow.
package main

import (
	"encoding/json"
	"fmt"
	"os"

	"legado-nsgo/internal/model"
	"legado-nsgo/internal/store"
)

func main() {
	if len(os.Args) < 3 {
		fmt.Fprintln(os.Stderr, "usage: seed <db> <source.json>")
		os.Exit(2)
	}
	dbPath, srcPath := os.Args[1], os.Args[2]

	st, err := store.Open(dbPath)
	if err != nil {
		fmt.Fprintln(os.Stderr, "open:", err)
		os.Exit(1)
	}
	defer st.Close()

	raw, err := os.ReadFile(srcPath)
	if err != nil {
		fmt.Fprintln(os.Stderr, "read:", err)
		os.Exit(1)
	}
	list, err := store.ParseSources(string(raw))
	if err != nil {
		fmt.Fprintln(os.Stderr, "parse:", err)
		os.Exit(1)
	}
	for i := range list {
		list[i].RawJSON = string(raw)
	}
	n, err := st.ImportSources(list)
	if err != nil {
		fmt.Fprintln(os.Stderr, "import:", err)
		os.Exit(1)
	}

	// A subscription source keeps the 订阅 tab populated too.
	if len(os.Args) > 3 {
		rss := model.RssSource{SourceUrl: os.Args[3], SourceName: "演示订阅", Enabled: true}
		if err := st.SaveRssSource(rss); err != nil {
			fmt.Fprintln(os.Stderr, "rss:", err)
		}
	}

	out, _ := json.Marshal(map[string]any{"sources": n})
	fmt.Println(string(out))
}

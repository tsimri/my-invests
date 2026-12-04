package main

import (
	"embed"
	"fmt"
	"log"
	"os"
	"path/filepath"

	"github.com/wailsapp/wails/v3/pkg/application"

	"my-invests/internal/account"
	"my-invests/internal/asset"
	"my-invests/internal/backup"
	"my-invests/internal/gpw"
	"my-invests/internal/holding"
	"my-invests/internal/myfund"
	"my-invests/internal/operation"
	"my-invests/internal/portfolio"
	"my-invests/internal/price"
	"my-invests/internal/settings"
	"my-invests/internal/storage"
)

const appName = "my-invests"

//go:embed all:frontend/dist
var assets embed.FS

func main() {
	dbPath, err := databasePath()
	if err != nil {
		log.Fatal(err)
	}
	db, err := storage.Open(dbPath)
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()

	app := application.New(application.Options{
		Name:        appName,
		Description: "Local-first investment portfolio tracker",
		Services: []application.Service{
			application.NewService(portfolio.NewService(db)),
			application.NewService(account.NewService(db)),
			application.NewService(asset.NewService(db)),
			application.NewService(operation.NewService(db)),
			application.NewService(holding.NewService(db)),
			application.NewService(price.NewService(db)),
			application.NewService(backup.NewService(db, filepath.Dir(dbPath))),
			application.NewService(gpw.NewService(db)),
			application.NewService(myfund.NewService(db)),
			application.NewService(settings.NewService(db)),
		},
		Assets: application.AssetOptions{
			Handler: application.AssetFileServerFS(assets),
		},
		Mac: application.MacOptions{
			ApplicationShouldTerminateAfterLastWindowClosed: true,
		},
	})

	app.Window.NewWithOptions(application.WebviewWindowOptions{
		Title:     appName,
		Width:     1280,
		Height:    800,
		MinWidth:  900,
		MinHeight: 600,
		URL:       "/",
	})

	if err := app.Run(); err != nil {
		log.Fatal(err)
	}
}

// MY_INVESTS_DB lets you run the app against a separate database, e.g. demo data.
func databasePath() (string, error) {
	if path := os.Getenv("MY_INVESTS_DB"); path != "" {
		return path, nil
	}
	configDir, err := os.UserConfigDir()
	if err != nil {
		return "", fmt.Errorf("locate user config dir: %w", err)
	}
	dir := filepath.Join(configDir, appName)
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return "", fmt.Errorf("create data dir %s: %w", dir, err)
	}
	return filepath.Join(dir, appName+".db"), nil
}

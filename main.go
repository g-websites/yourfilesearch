package main

import (
	"embed"
	"os"

	"github.com/wailsapp/wails/v2"
	"github.com/wailsapp/wails/v2/pkg/options"
	"github.com/wailsapp/wails/v2/pkg/options/assetserver"
	"github.com/wailsapp/wails/v2/pkg/options/windows"
)

//go:embed all:frontend/dist
var assets embed.FS

// 以下两个变量在构建时通过 -ldflags -X 注入。
var (
	appVersion = "0.0.1"
	buildTime  = "dev"
)

func main() {
	app := NewApp(appVersion, buildTime)

	err := wails.Run(&options.App{
		Title:         "文件检索工具",
		Width:         1320,
		Height:        840,
		MinWidth:      1080,
		MinHeight:     680,
		DisableResize: false,
		Frameless:     false,
		BackgroundColour: &options.RGBA{
			R: 242, G: 244, B: 248, A: 255,
		},
		AssetServer: &assetserver.Options{
			Assets: assets,
		},
		OnStartup:  app.startup,
		OnShutdown: app.shutdown,
		Bind:       []interface{}{app},
		Windows: &windows.Options{
			WebviewIsTransparent: false,
			WindowIsTranslucent:  false,
			WebviewUserDataPath:  app.webviewDir(),
			IsZoomControlEnabled: false,
			ZoomFactor:           1.0,
			DisablePinchZoom:     true,
		},
	})
	if err != nil {
		if app.logFile != nil {
			_, _ = app.logFile.WriteString("wails.Run error: " + err.Error() + "\n")
		}
		_ = os.WriteFile("yourfilesearch-startup-error.log", []byte(err.Error()), 0o644)
		panic(err)
	}
}

package api

import (
	"encoding/json"
	"net/http"
	"path"

	"github.com/TwiN/logr"
	"hanzo.ai/status/config"
	"hanzo.ai/status/config/ui"
	static "hanzo.ai/status/web"
	"zap-proto.io/zip"
)

// rootIcons are the paths a browser reaches for on its own, without being told:
// /favicon.ico when no <link rel=icon> matched, /apple-touch-icon.png when iOS
// saves a home screen shortcut, the manifest icons when a PWA is installed.
//
// They used to be real files sitting at the web root. One binary serves every
// brand we run, so whichever brand's bytes got copied to the root were handed to
// all the others: status.lux.network's home screen icon was the Hanzo mark, byte
// for byte identical. Artwork has one home now — /brands/<brand>/ — and these are
// views onto it rather than a second copy that drifts.
func rootIcons(icons ui.Icons) map[string]string {
	return map[string]string{
		"/favicon.ico":          icons.ICO,
		"/favicon.svg":          icons.SVG,
		"/favicon-16x16.png":    icons.PNG16,
		"/favicon-32x32.png":    icons.PNG32,
		"/apple-touch-icon.png": icons.Touch180,
		"/logo-192x192.png":     icons.PNG192,
		"/logo-512x512.png":     icons.PNG512,
	}
}

// RegisterBrandIcons serves each bare root path from the configured brand's
// directory. The bytes are read once at startup: ui.Config.ValidateAndSetDefaults
// has already proven every one of them is in the binary, so a brand that cannot
// be served is a boot failure rather than a page wearing nobody's mark.
func RegisterBrandIcons(app *zip.App, uiConfig *ui.Config) {
	RegisterBrandIconsForConfig(app, &config.Config{UI: uiConfig})
}

// RegisterBrandIconsForConfig serves each bare root icon path from the matched
// virtual-host Site's brand directory (or the default UI brand when no site matches).
func RegisterBrandIconsForConfig(app *zip.App, cfg *config.Config) {
	allPaths := []string{
		"/favicon.ico",
		"/favicon.svg",
		"/favicon-16x16.png",
		"/favicon-32x32.png",
		"/apple-touch-icon.png",
		"/logo-192x192.png",
		"/logo-512x512.png",
	}
	assets := make(map[string][]byte)
	loadIcons := func(uiCfg *ui.Config) {
		if uiCfg == nil {
			return
		}
		for _, brandPath := range rootIcons(uiCfg.Icons) {
			if len(brandPath) == 0 {
				continue
			}
			if _, ok := assets[brandPath]; ok {
				continue
			}
			body, err := static.FileSystem.ReadFile(static.RootPath + brandPath)
			if err != nil {
				logr.Errorf("[api.RegisterBrandIcons] %s is missing from the binary: %s", brandPath, err.Error())
				continue
			}
			assets[brandPath] = body
		}
	}
	loadIcons(cfg.UI)
	for _, s := range cfg.Sites {
		if s != nil {
			loadIcons(s.UI)
		}
	}
	if len(assets) == 0 {
		return
	}
	for _, rootPath := range allPaths {
		rp := rootPath
		app.Raw(http.MethodGet, rp, func(c *zip.Ctx) error {
			uiCfg := cfg.UIForHost(requestHost(c))
			if uiCfg == nil {
				return c.String(404, "Not Found")
			}
			brandPath := rootIcons(uiCfg.Icons)[rp]
			body, ok := assets[brandPath]
			if !ok {
				return c.String(404, "Not Found")
			}
			c.SetHeader("Content-Type", iconContentType(brandPath))
			c.SetHeader("Cache-Control", "public, max-age=3600")
			return c.Bytes(200, body)
		})
	}
}

func iconContentType(p string) string {
	switch path.Ext(p) {
	case ".svg":
		return "image/svg+xml"
	case ".ico":
		return "image/x-icon"
	default:
		return "image/png"
	}
}

// manifest is the PWA manifest: what an installed status page calls itself, and
// what it paints before it has painted anything.
type manifest struct {
	ID              string         `json:"id"`
	Name            string         `json:"name"`
	ShortName       string         `json:"short_name"`
	Description     string         `json:"description"`
	Lang            string         `json:"lang"`
	Scope           string         `json:"scope"`
	StartURL        string         `json:"start_url"`
	ThemeColor      string         `json:"theme_color"`
	BackgroundColor string         `json:"background_color"`
	Display         string         `json:"display"`
	Icons           []manifestIcon `json:"icons"`
}

type manifestIcon struct {
	Src   string `json:"src"`
	Sizes string `json:"sizes"`
	Type  string `json:"type"`
}

// Manifest renders the manifest from the same ui.Config that renders the page.
// It was a checked-in static file, which is how an installed "Hanzo Status" came
// to call itself "Status", describe itself in upstream Gatus's words, and splash
// #f7f9fb light grey in front of a page that paints near-black. Three facts that
// the page already knew, kept in a second place, all three wrong.
func Manifest(uiConfig *ui.Config) zip.Handler {
	return ManifestForConfig(&config.Config{UI: uiConfig})
}

func buildManifestBytes(uiConfig *ui.Config) []byte {
	if uiConfig == nil {
		uiConfig = ui.GetDefaultConfig()
	}
	background := uiConfig.BackgroundColor()
	m := manifest{
		ID:              "/",
		Name:            uiConfig.Title,
		ShortName:       uiConfig.Title,
		Description:     uiConfig.Description,
		Lang:            "en",
		Scope:           "/",
		StartURL:        "/",
		ThemeColor:      background,
		BackgroundColor: background,
		Display:         "standalone",
		Icons:           []manifestIcon{},
	}
	if len(uiConfig.Icons.PNG192) > 0 {
		m.Icons = append(m.Icons,
			manifestIcon{Src: uiConfig.Icons.PNG192, Sizes: "192x192", Type: "image/png"},
			manifestIcon{Src: uiConfig.Icons.PNG512, Sizes: "512x512", Type: "image/png"},
		)
	}
	body, err := json.Marshal(m)
	if err != nil {
		// Unreachable: every field is a string or a slice of strings.
		logr.Errorf("[api.Manifest] Failed to marshal manifest: %s", err.Error())
	}
	return body
}

// ManifestForConfig renders /manifest.json for the matched virtual-host Site.
func ManifestForConfig(cfg *config.Config) zip.Handler {
	defaultBody := buildManifestBytes(cfg.UI)
	siteBodies := make(map[string][]byte, len(cfg.Sites))
	for _, s := range cfg.Sites {
		if s != nil && s.UI != nil {
			siteBodies[s.Key()] = buildManifestBytes(s.UI)
		}
	}
	return func(c *zip.Ctx) error {
		body := defaultBody
		if s := cfg.SiteForHost(requestHost(c)); s != nil {
			if b, ok := siteBodies[s.Key()]; ok {
				body = b
			}
		}
		c.SetHeader("Content-Type", "application/manifest+json")
		return c.Bytes(200, body)
	}
}

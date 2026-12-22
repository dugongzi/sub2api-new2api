//go:build embed

package web

import (
	"bytes"
	"context"
	"embed"
	"encoding/json"
	htmlpkg "html"
	"io"
	"io/fs"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/DR-lin-eng/sub2api-no2api/internal/transport/http/server/middleware"
	"github.com/gin-gonic/gin"
)

const (
	// NonceHTMLPlaceholder is the placeholder for nonce in HTML script tags
	NonceHTMLPlaceholder = "__CSP_NONCE_VALUE__"
)

//go:embed all:dist
var frontendFS embed.FS

// PublicSettingsProvider is an interface to fetch public settings
type PublicSettingsProvider interface {
	GetPublicSettingsForInjection(ctx context.Context) (any, error)
}

// FrontendServer serves the embedded frontend with settings injection
type FrontendServer struct {
	distFS      fs.FS
	fileServer  http.Handler
	baseHTML    []byte
	cache       *HTMLCache
	settings    PublicSettingsProvider
	overrideDir string // local file override directory
	renderMu    sync.Mutex
	retryRender time.Time // guarded by renderMu, backs off failed settings reads
	manifest    func() *assetManifest
	delivery    assetReadiness
	localLimit  *localAssetLimit
}

// NewFrontendServer creates a new frontend server with settings injection
func NewFrontendServer(settingsProvider PublicSettingsProvider) (*FrontendServer, error) {
	distFS, err := fs.Sub(frontendFS, "dist")
	if err != nil {
		return nil, err
	}

	// Read base HTML once
	file, err := distFS.Open("index.html")
	if err != nil {
		return nil, err
	}
	defer func() { _ = file.Close() }()

	baseHTML, err := io.ReadAll(file)
	if err != nil {
		return nil, err
	}

	cache := NewHTMLCache()
	cache.SetBaseHTML(baseHTML)

	return &FrontendServer{
		manifest:    sync.OnceValue(func() *assetManifest { return readAssetManifest(distFS) }),
		delivery:    assetReadiness{probe: verifyAssetBuild},
		distFS:      distFS,
		fileServer:  http.FileServer(http.FS(distFS)),
		baseHTML:    baseHTML,
		cache:       cache,
		settings:    settingsProvider,
		overrideDir: filepath.Join("data", "public"),
	}, nil
}

// InvalidateCache invalidates the HTML cache (call when settings change)
func (s *FrontendServer) InvalidateCache() {
	if s != nil && s.cache != nil {
		s.renderMu.Lock()
		s.cache.Invalidate()
		s.retryRender = time.Time{}
		s.renderMu.Unlock()
	}
}

// Middleware returns the Gin middleware handler
func (s *FrontendServer) Middleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		path := c.Request.URL.Path

		// Keep API requests and non-document methods in the API router.
		if (c.Request.Method != http.MethodGet && c.Request.Method != http.MethodHead) ||
			(shouldBypassEmbeddedFrontend(path) && (!isBrowserDocumentRequest(c.Request) || c.FullPath() != "")) {
			c.Next()
			return
		}

		cleanPath := strings.TrimPrefix(path, "/")
		if cleanPath == "" {
			cleanPath = "index.html"
		}

		// For index.html or SPA routes, serve with injected settings
		if cleanPath == "index.html" || cleanPath == "assets" || cleanPath == assetInventory || !s.fileExists(cleanPath) {
			if rejectAssetMiss(c, cleanPath) {
				return
			}
			s.serveIndexHTML(c)
			return
		}

		// Try local override first
		if s.tryServeOverride(c, cleanPath) {
			return
		}

		if s.localLimit != nil && c.Request.Method == http.MethodGet && isFingerprintedEmbeddedAssetPath(cleanPath) {
			if !s.localLimit.acquire(s.distFS, cleanPath) {
				c.Header("Cache-Control", "no-store")
				c.Header("Retry-After", "2")
				c.AbortWithStatus(http.StatusServiceUnavailable)
				return
			}
			defer s.localLimit.release()
		}

		// Serve static files normally (hashed assets get long-lived cache headers)
		applyStaticAssetCacheHeaders(c.Writer.Header(), cleanPath)
		s.fileServer.ServeHTTP(c.Writer, c.Request)
		c.Abort()
	}
}

func (s *FrontendServer) fileExists(path string) bool {
	file, err := s.distFS.Open(path)
	if err != nil {
		return false
	}
	_ = file.Close()
	return true
}

// tryServeOverride checks if a local override file exists and serves it.
// Files in overrideDir take precedence over embedded files.
func (s *FrontendServer) tryServeOverride(c *gin.Context, cleanPath string) bool {
	if s.overrideDir == "" {
		return false
	}
	filePath := filepath.Join(s.overrideDir, filepath.Clean("/"+cleanPath))
	info, err := os.Stat(filePath)
	if err != nil || info.IsDir() {
		return false
	}
	c.File(filePath)
	c.Abort()
	return true
}

func (s *FrontendServer) serveIndexHTML(c *gin.Context) {
	nonce := middleware.GetNonceFromContext(c)
	applyHTMLNoCacheHeaders(c.Writer.Header())
	defer c.Abort()
	cached := s.cache.Get()
	if cached == nil {
		cached = s.renderIndex(c.Request.Context())
		if cached == nil {
			c.Data(http.StatusOK, "text/html; charset=utf-8", s.baseHTML)
			return
		}
	}
	page := s.pageForRequest(c, cached)
	c.Header("ETag", page.ETag)
	// A fresh nonce in the policy cannot authorize a cached document.
	if nonce == "" && c.GetHeader("If-None-Match") == page.ETag {
		c.Status(http.StatusNotModified)
		return
	}
	c.Data(http.StatusOK, "text/html; charset=utf-8", replaceNoncePlaceholder(page.Content, nonce))
}

func (s *FrontendServer) renderIndex(parent context.Context) *CachedHTML {
	s.renderMu.Lock()
	defer s.renderMu.Unlock()
	if cached := s.cache.Get(); cached != nil {
		return cached
	}
	// A burst during a settings outage must not queue N consecutive database
	// timeouts behind this lock. Serve the plain local template between attempts.
	if parent.Err() != nil || time.Now().Before(s.retryRender) {
		return nil
	}
	ctx, cancel := context.WithTimeout(parent, 2*time.Second)
	defer cancel()
	settings, err := s.settings.GetPublicSettingsForInjection(ctx)
	if err != nil {
		if parent.Err() == nil {
			s.retryRender = time.Now().Add(time.Second)
		}
		return nil
	}
	settingsJSON, err := json.Marshal(settings)
	if err != nil {
		s.retryRender = time.Now().Add(time.Second)
		return nil
	}
	return s.cache.put(s.injectSettings(settingsJSON), settingsJSON, s.buildVariants(settings, settingsJSON))
}

func (s *FrontendServer) injectSettings(settingsJSON []byte) []byte {
	return injectSettingsInto(s.baseHTML, settingsJSON)
}

func injectSettingsInto(template, settingsJSON []byte) []byte {
	// Only substitute branding in the HTML template. The serialized settings
	// may themselves contain titles or other HTML fragments.
	result := injectSiteBranding(template, settingsJSON)
	headClose := []byte("</head>")
	i := bytes.Index(result, headClose)
	if i < 0 {
		return bytes.Clone(result)
	}
	const prefix = `<script nonce="` + NonceHTMLPlaceholder + `">window.__APP_CONFIG__=`
	const suffix = `;</script>`
	out := make([]byte, 0, len(result)+len(prefix)+len(settingsJSON)+len(suffix))
	out = append(out, result[:i]...)
	out = append(out, prefix...)
	out = append(out, settingsJSON...)
	out = append(out, suffix...)
	return append(out, result[i:]...)
}

type siteBranding struct {
	SiteName     string `json:"site_name"`
	SiteSubtitle string `json:"site_subtitle"`
	SiteLogo     string `json:"site_logo"`
}

func injectSiteBranding(template, settingsJSON []byte) []byte {
	var cfg siteBranding
	if err := json.Unmarshal(settingsJSON, &cfg); err != nil {
		// A type mismatch for one setting must not suppress independent fields.
		result := injectSiteTitle(template, settingsJSON)
		result = injectSiteFavicon(result, settingsJSON)
		return injectSiteLogoPreload(result, settingsJSON)
	}
	result := cfg.title(template)
	result = cfg.favicon(result)
	result = cfg.logoPreload(result)
	return cfg.seoMeta(result)
}

// injectSiteFavicon replaces the static favicon with a configured, browser-safe image URL.
func injectSiteFavicon(html, settingsJSON []byte) []byte {
	var cfg struct {
		SiteLogo string `json:"site_logo"`
	}
	if err := json.Unmarshal(settingsJSON, &cfg); err != nil {
		return html
	}

	return siteBranding{SiteLogo: cfg.SiteLogo}.favicon(html)
}

func (cfg siteBranding) favicon(html []byte) []byte {
	logoURL := safeImageURL(cfg.SiteLogo)
	if logoURL == "" {
		return html
	}

	linkStart := bytes.Index(html, []byte(`<link rel="icon"`))
	if linkStart == -1 {
		return html
	}
	linkEndOffset := bytes.IndexByte(html[linkStart:], '>')
	if linkEndOffset == -1 {
		return html
	}
	linkEnd := linkStart + linkEndOffset + 1
	replacement := []byte(`<link rel="icon" href="` + htmlpkg.EscapeString(logoURL) + `" />`)

	var buf bytes.Buffer
	buf.Write(html[:linkStart])
	buf.Write(replacement)
	buf.Write(html[linkEnd:])
	return buf.Bytes()
}

// injectSiteLogoPreload keeps the high-priority logo request aligned with the
// configured brand image rendered by the frontend.
func injectSiteLogoPreload(html, settingsJSON []byte) []byte {
	var cfg struct {
		SiteLogo string `json:"site_logo"`
	}
	if err := json.Unmarshal(settingsJSON, &cfg); err != nil {
		return html
	}

	return siteBranding{SiteLogo: cfg.SiteLogo}.logoPreload(html)
}

func (cfg siteBranding) logoPreload(html []byte) []byte {
	logoURL := safeImageURL(cfg.SiteLogo)
	if logoURL == "" {
		return html
	}

	linkStart := bytes.Index(html, []byte(`<link id="app-logo-preload"`))
	if linkStart == -1 {
		return html
	}
	linkEndOffset := bytes.IndexByte(html[linkStart:], '>')
	if linkEndOffset == -1 {
		return html
	}
	linkEnd := linkStart + linkEndOffset + 1
	replacement := []byte(`<link id="app-logo-preload" rel="preload" as="image" href="` + htmlpkg.EscapeString(logoURL) + `" fetchpriority="high" />`)

	var buf bytes.Buffer
	buf.Write(html[:linkStart])
	buf.Write(replacement)
	buf.Write(html[linkEnd:])
	return buf.Bytes()
}

func safeImageURL(value string) string {
	trimmed := strings.TrimSpace(value)
	if trimmed == "" {
		return ""
	}
	if strings.HasPrefix(trimmed, "/") && !strings.HasPrefix(trimmed, "//") {
		return trimmed
	}
	if strings.HasPrefix(strings.ToLower(trimmed), "data:image/") {
		return trimmed
	}

	parsed, err := url.Parse(trimmed)
	if err != nil || (parsed.Scheme != "http" && parsed.Scheme != "https") || parsed.Host == "" {
		return ""
	}
	return trimmed
}

// injectSiteTitle replaces the static <title> in HTML with the configured site name.
// This ensures the browser tab shows the correct title before JS executes.
func injectSiteTitle(html, settingsJSON []byte) []byte {
	var cfg struct {
		SiteName string `json:"site_name"`
	}
	if err := json.Unmarshal(settingsJSON, &cfg); err != nil || cfg.SiteName == "" {
		return html
	}

	return siteBranding{SiteName: cfg.SiteName}.title(html)
}

func (cfg siteBranding) title(html []byte) []byte {
	if cfg.SiteName == "" {
		return html
	}
	// Find and replace the existing <title>...</title>
	titleStart := bytes.Index(html, []byte("<title>"))
	titleEnd := bytes.Index(html, []byte("</title>"))
	if titleStart == -1 || titleEnd == -1 || titleEnd <= titleStart {
		return html
	}

	newTitle := []byte("<title>" + htmlpkg.EscapeString(cfg.SiteName) + " - AI API Gateway</title>")
	var buf bytes.Buffer
	buf.Write(html[:titleStart])
	buf.Write(newTitle)
	buf.Write(html[titleEnd+len("</title>"):])
	return buf.Bytes()
}

// injectSiteSEOMeta updates static description, Open Graph, and Twitter Card metadata
// using the configured site name, subtitle, and safe logo URL.
func injectSiteSEOMeta(html, settingsJSON []byte) []byte {
	var cfg siteBranding
	if err := json.Unmarshal(settingsJSON, &cfg); err != nil {
		return html
	}
	return cfg.seoMeta(html)
}

func (cfg siteBranding) seoMeta(html []byte) []byte {
	siteName := strings.TrimSpace(cfg.SiteName)
	siteSubtitle := strings.TrimSpace(cfg.SiteSubtitle)
	ogImage := safeOGImageURL(cfg.SiteLogo)

	if siteName != "" {
		html = replaceMetaContent(html, `<meta property="og:site_name"`, siteName)
	}

	seoTitle := ""
	if siteName != "" && siteSubtitle != "" {
		seoTitle = siteName + " - " + siteSubtitle
	} else if siteName != "" {
		seoTitle = siteName + " - AI API Gateway"
	}
	if seoTitle != "" {
		html = replaceMetaContent(html, `<meta property="og:title"`, seoTitle)
		html = replaceMetaContent(html, `<meta name="twitter:title"`, seoTitle)
	}

	seoDesc := ""
	if siteSubtitle != "" {
		if siteName != "" && !strings.Contains(siteSubtitle, siteName) {
			seoDesc = siteName + " - " + siteSubtitle
		} else {
			seoDesc = siteSubtitle
		}
	} else if siteName != "" {
		seoDesc = siteName + " - AI API Gateway"
	}
	if seoDesc != "" {
		html = replaceMetaContent(html, `<meta name="description"`, seoDesc)
		html = replaceMetaContent(html, `<meta property="og:description"`, seoDesc)
		html = replaceMetaContent(html, `<meta name="twitter:description"`, seoDesc)
	}

	if ogImage != "" {
		html = replaceMetaContent(html, `<meta property="og:image"`, ogImage)
	}

	return html
}

func safeOGImageURL(value string) string {
	trimmed := strings.TrimSpace(value)
	if trimmed == "" || strings.HasPrefix(strings.ToLower(trimmed), "data:") {
		return ""
	}
	return safeImageURL(trimmed)
}

func replaceMetaContent(html []byte, tagPrefix, newContent string) []byte {
	start := bytes.Index(html, []byte(tagPrefix))
	if start == -1 {
		return html
	}
	endOffset := bytes.IndexByte(html[start:], '>')
	if endOffset == -1 {
		return html
	}
	end := start + endOffset + 1
	replacement := []byte(tagPrefix + ` content="` + htmlpkg.EscapeString(newContent) + `" />`)

	var buf bytes.Buffer
	buf.Write(html[:start])
	buf.Write(replacement)
	buf.Write(html[end:])
	return buf.Bytes()
}

// replaceNoncePlaceholder replaces the nonce placeholder with actual nonce value
func replaceNoncePlaceholder(html []byte, nonce string) []byte {
	return bytes.ReplaceAll(html, []byte(NonceHTMLPlaceholder), []byte(nonce))
}

// ServeEmbeddedFrontend returns a middleware for serving embedded frontend
// This is the legacy function for backward compatibility when no settings provider is available
func ServeEmbeddedFrontend() gin.HandlerFunc {
	distFS, err := fs.Sub(frontendFS, "dist")
	if err != nil {
		panic("failed to get dist subdirectory: " + err.Error())
	}
	fileServer := http.FileServer(http.FS(distFS))
	overrideDir := filepath.Join("data", "public")

	return func(c *gin.Context) {
		path := c.Request.URL.Path

		if (c.Request.Method != http.MethodGet && c.Request.Method != http.MethodHead) ||
			(shouldBypassEmbeddedFrontend(path) && (!isBrowserDocumentRequest(c.Request) || c.FullPath() != "")) {
			c.Next()
			return
		}

		cleanPath := strings.TrimPrefix(path, "/")
		if cleanPath == "" {
			cleanPath = "index.html"
		}

		if cleanPath == "assets" || cleanPath == assetInventory {
			rejectAssetMiss(c, cleanPath)
			return
		}
		if file, err := distFS.Open(cleanPath); err == nil {
			_ = file.Close()
			// Try local override first
			if tryServeOverrideFile(c, overrideDir, cleanPath) {
				return
			}
			applyStaticAssetCacheHeaders(c.Writer.Header(), cleanPath)
			fileServer.ServeHTTP(c.Writer, c.Request)
			c.Abort()
			return
		}

		if rejectAssetMiss(c, cleanPath) {
			return
		}
		serveIndexHTML(c, distFS)
	}
}

// tryServeOverrideFile is a standalone version of tryServeOverride for legacy usage.
func tryServeOverrideFile(c *gin.Context, overrideDir, cleanPath string) bool {
	if overrideDir == "" {
		return false
	}
	filePath := filepath.Join(overrideDir, filepath.Clean("/"+cleanPath))
	info, err := os.Stat(filePath)
	if err != nil || info.IsDir() {
		return false
	}
	c.File(filePath)
	c.Abort()
	return true
}

func shouldBypassEmbeddedFrontend(path string) bool {
	trimmed := strings.TrimSuffix(strings.TrimSpace(path), "/")
	return strings.HasPrefix(trimmed, "/api/") ||
		strings.HasPrefix(trimmed, "/v1/") ||
		trimmed == "/chat/completions" ||
		trimmed == "/embeddings" ||
		trimmed == "/messages/count_tokens" ||
		trimmed == "/x_search" ||
		strings.HasPrefix(trimmed, "/v1beta/") ||
		strings.HasPrefix(trimmed, "/backend-api/") ||
		strings.HasPrefix(trimmed, "/antigravity/") ||
		strings.HasPrefix(trimmed, "/setup/") ||
		trimmed == "/.well-known/oauth-authorization-server" ||
		trimmed == "/.well-known/oauth-authorization-server/api/v1/mcp" ||
		trimmed == "/.well-known/oauth-protected-resource" ||
		trimmed == "/.well-known/oauth-protected-resource/api/v1/mcp" ||
		trimmed == "/oauth/token" ||
		trimmed == "/oauth/userinfo" ||
		trimmed == "/oauth/revoke" ||
		trimmed == "/health" ||
		trimmed == "/ready" ||
		trimmed == "/models" ||
		strings.HasPrefix(trimmed, "/models/") ||
		strings.HasPrefix(trimmed, "/models/") ||
		trimmed == "/responses" ||
		strings.HasPrefix(trimmed, "/responses/") ||
		trimmed == "/chat/completions" ||
		trimmed == "/embeddings" ||
		trimmed == "/messages/count_tokens" ||
		trimmed == "/alpha/search" ||
		trimmed == "/web_search" ||
		trimmed == "/x_search" ||
		trimmed == "/tts" ||
		trimmed == "/stt" ||
		trimmed == "/realtime" ||
		trimmed == "/custom-voices" ||
		strings.HasPrefix(trimmed, "/custom-voices/") ||
		trimmed == "/contents/generations/tasks" ||
		strings.HasPrefix(trimmed, "/contents/generations/tasks/") ||
		trimmed == "/v3/contents/generations/tasks" ||
		strings.HasPrefix(trimmed, "/v3/contents/generations/tasks/") ||
		strings.HasPrefix(trimmed, "/images/") ||
		trimmed == "/videos" ||
		strings.HasPrefix(trimmed, "/generated/") ||
		strings.HasPrefix(trimmed, "/videos/")
}

// isBrowserDocumentRequest reports whether the client is navigating to an HTML
// document. API clients generally send JSON or wildcard Accept headers, while
// browser navigations advertise text/html. The middleware only uses this for
// paths that did not match a registered API route, so gateway handlers retain
// their normal behavior.
func isBrowserDocumentRequest(r *http.Request) bool {
	if r == nil {
		return false
	}
	for _, mediaRange := range strings.Split(r.Header.Get("Accept"), ",") {
		mediaType := strings.TrimSpace(strings.SplitN(mediaRange, ";", 2)[0])
		if mediaType == "text/html" || mediaType == "application/xhtml+xml" {
			return true
		}
	}
	return false
}

func serveIndexHTML(c *gin.Context, fsys fs.FS) {
	file, err := fsys.Open("index.html")
	if err != nil {
		c.String(http.StatusNotFound, "Frontend not found")
		c.Abort()
		return
	}
	defer func() { _ = file.Close() }()

	content, err := io.ReadAll(file)
	if err != nil {
		c.String(http.StatusInternalServerError, "Failed to read index.html")
		c.Abort()
		return
	}

	c.Data(http.StatusOK, "text/html; charset=utf-8", content)
	c.Abort()
}

func HasEmbeddedFrontend() bool {
	_, err := frontendFS.ReadFile("dist/index.html")
	return err == nil
}

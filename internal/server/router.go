// Package server wires the routes.
//
// Route naming: every admin route is  /api/v1/admin/<group>/<action-name>/<params>
// - a STATIC action name that says what the endpoint does (update-section,
// add-item, delete-nav-item ...) followed by the DYNAMIC parts (:section,
// :collection, :id). The name is part of the URL, so a log line, a network tab
// or a stack trace says which API was called without having to match the verb
// and the shape of the path by eye.
//
// When you add or rename an endpoint, keep the pattern: static action first,
// dynamic params after it, a comment above it saying what it does, and update
// the matching call in cms-website (src/components/dashboard/*) in the same
// change - the dashboard builds these URLs by hand.
package server

import (
	"log"
	"net/http"

	"github.com/gin-gonic/gin"

	"cms-backend/internal/apierr"
	"cms-backend/internal/auth"
	"cms-backend/internal/config"
	"cms-backend/internal/db"
	"cms-backend/internal/handlers"
	"cms-backend/internal/media"
)

// New creates and configures a Gin router with all API endpoints and middleware.
// It initializes:
// - Authentication service for session management and token validation
// - Handler with database, media storage, and throttle instances
// - Request/response middleware (recovery, logging, cache headers)
// - All admin, public, and authentication routes with appropriate guards
// Routes are organized by feature (auth, sections, collections, media, navigation, SEO, settings).
// In production mode, Gin runs in release mode; otherwise, in debug mode.
func New(cfg *config.Config, database *db.DB) *gin.Engine {
	if cfg.Production {
		gin.SetMode(gin.ReleaseMode)
	}

	authSvc := auth.NewService(cfg, database)
	h := &handlers.Handler{
		Cfg: cfg, DB: database, Auth: authSvc, Media: media.New(cfg), Throttle: auth.NewThrottle(),
	}

	r := gin.New()
	r.Use(gin.Recovery(), gin.Logger())
	// Engine-level, so a preflight to a path that has no OPTIONS route (and the
	// 404/405 answers) still carries the CORS headers.
	r.Use(securityHeaders(cfg.Production))
	r.Use(corsMiddleware(cfg.CORSOrigins))
	r.Use(originGuard(cfg.CORSOrigins))
	// This service sits behind the Next.js server on loopback. Trust nothing
	// about forwarding headers beyond what auth.ClientIP reads explicitly.
	if err := r.SetTrustedProxies(cfg.TrustedProxies); err != nil {
		log.Fatalf("CMS_TRUSTED_PROXIES: %v", err)
	}
	r.HandleMethodNotAllowed = true
	r.NoRoute(func(c *gin.Context) { apierr.Fail(c, apierr.NotFound("No such route.")) })
	r.NoMethod(func(c *gin.Context) {
		c.AbortWithStatusJSON(http.StatusMethodNotAllowed, gin.H{"ok": false, "error": gin.H{
			"message": "Method not allowed.", "code": "method_not_allowed"}})
	})

	// Never cache an admin read, or two editors see different truths.
	r.Use(func(c *gin.Context) {
		c.Header("Cache-Control", "no-store")
		c.Next()
	})

	r.GET("/healthz", func(c *gin.Context) {
		if !database.Ping(c.Request.Context()) {
			c.JSON(http.StatusServiceUnavailable, gin.H{"ok": false})
			return
		}
		c.JSON(http.StatusOK, gin.H{"ok": true})
	})

	// Every endpoint is versioned under /api/v1. The dashboard's browser code
	// calls this service directly (http://localhost:8080/api/v1/...), not
	// through the Next.js server, so cross-origin calls from the dashboard's
	// origin are allowed (and only that origin) and carry the session cookie.
	api := r.Group("/api/v1")

	// ===== AUTHENTICATION ENDPOINTS =====
	// POST /api/v1/auth/login - Authenticate user with username and password
	// Request: {username: string, password: string}
	// Response: {id, username, fullName, role}
	// Rate limited by IP address and username combination
	api.POST("/auth/login", handlersWrap(h.Login))

	// POST /api/v1/auth/logout - Destroy user session and sign out
	// Response: {signedOut: true}
	api.POST("/auth/logout", handlersWrap(h.Logout))

	// GET /api/v1/auth/me - Get current authenticated user info or null if not signed in
	// Response: {user: {id, username, fullName, role} | null, bypassed: boolean}
	// Used by Next.js server-rendered pages to determine authentication status
	api.GET("/auth/me", handlersWrap(h.Me))

	// ===== PUBLIC API ENDPOINTS (Bearer Token Protected) =====
	// These endpoints are protected by a public bearer token for external clients
	// Requires: Authorization header with bearer token
	pub := api.Group("/public", authSvc.RequirePublicToken())

	// GET /api/v1/public/get-page/:slug - Get a published page by slug
	// Response: {slug, title, content, sections, metadata}
	// Used by public-facing websites to retrieve published content
	pub.GET("/get-page/:slug", handlersWrap(h.PublicPage))

	// GET /api/v1/public/get-site - Get overall site configuration and metadata
	// Response: {siteName, siteDescription, logo, settings, navigation}
	// Used by public-facing websites to get site-wide settings
	pub.GET("/get-site", handlersWrap(h.PublicSite))

	// GET /api/v1/public/get-sitemap - Active CMS pages for the site's generated sitemap
	// Response: {pages: [{slug, route, robots}]}
	pub.GET("/get-sitemap", handlersWrap(h.PublicSitemapPages))

	// GET /api/v1/public/get-seo-file/:name - An uploaded XML file, served by the site
	// Response: {id, file_name, content, size_bytes, updated_at}
	pub.GET("/get-seo-file/:name", handlersWrap(h.SEOFileGet))

	// ===== ADMIN OVERVIEW ENDPOINT =====
	// All admin endpoints require authenticated user (see authSvc.RequireUser())
	// Admin endpoints manage the CMS dashboard content and settings
	admin := api.Group("/admin", authSvc.RequireUser())

	// GET /api/v1/admin/overview - Get dashboard overview with statistics
	// Response: {user: {fullName, username, role}, database: {healthy}, counts: [{label, total, inactive}]}
	// Shows admin dashboard with database health and content counts
	admin.GET("/overview", handlersWrap(h.Overview))

	// ===== SECTIONS MANAGEMENT =====
	// Sections are primary content containers like "Hero", "About", "Services"
	// GET /api/v1/admin/list-sections - List all sections with their active status
	// Response: [{id, slug, label, is_active, display_order}]
	admin.GET("/list-sections", handlersWrap(h.Sections))

	// POST /api/v1/admin/reorder-sections - Reorder sections display order
	// Request: {ids: [id1, id2, ...]} - Array of section IDs in desired order
	// Response: [{id, display_order}]
	admin.POST("/reorder-sections", handlersWrap(h.SectionsReorder))

	// PATCH /api/v1/admin/set-section-active/:id - Toggle section active/inactive status
	// Request: {is_active: boolean}
	// Response: {id, is_active}
	admin.PATCH("/set-section-active/:id", handlersWrap(h.SectionSetActive))

	// ===== CONTENT MANAGEMENT (SECTIONS & COLLECTIONS) =====
	// Two-level hierarchy: Sections contain Collections which contain Items
	// Routes are mounted twice:
	//   1. /admin/home/<action>/...        - For home page content
	//   2. /admin/pages/:page/<action>/... - For other pages (About, Leadership, Sector, etc)
	//
	// Collection items can have sub-items (parent_id parameter required for nested items)
	//
	mountSections := func(g *gin.RouterGroup) {
		// GET /get-section/:section - Get section details and available collections
		// Response: {key, label, hasBlock, blockFields: [], collections, block: {}}
		// block contains section-level data if section has its own fields
		g.GET("/get-section/:section", handlersWrap(h.SectionGet))

		// PUT /update-section/:section - Update section-level block data (if applicable)
		// Request: {field1: value1, field2: value2, ...}
		// Response: {id, data, updated_at}
		g.PUT("/update-section/:section", handlersWrap(h.SectionPut))

		// GET /list-items/:section/:collection - List all items in a collection
		// Query params: ?active=true (optional - filter by active status)
		// Response: {collection: {info}, parentId, items: [{id, fields, is_active, display_order}]}
		g.GET("/list-items/:section/:collection", handlersWrap(h.CollectionList))

		// POST /add-item/:section/:collection - Create new item in collection
		// Request: {field1: value1, field2: value2, ...}
		// Response: {id, field1, field2, ..., is_active, display_order} (201 Created)
		g.POST("/add-item/:section/:collection", handlersWrap(h.CollectionCreate))

		// POST /reorder-items/:section/:collection - Reorder items in collection
		// Request: {ids: [id1, id2, ...]} - Array of item IDs in desired order
		// Query params: ?parent=<parentId> (required for nested collections)
		// Response: [{id, display_order}]
		g.POST("/reorder-items/:section/:collection", handlersWrap(h.CollectionReorder))

		// GET /get-item/:section/:collection/:id - Get single collection item details
		// Response: {id, field1, field2, ..., is_active, created_at, updated_at}
		g.GET("/get-item/:section/:collection/:id", handlersWrap(h.CollectionGet))

		// PUT /update-item/:section/:collection/:id - Update collection item
		// Request: {field1: newValue1, field2: newValue2, ...}
		// Response: {id, field1, field2, ..., updated_at}
		g.PUT("/update-item/:section/:collection/:id", handlersWrap(h.CollectionUpdate))

		// DELETE /delete-item/:section/:collection/:id - Delete collection item
		// Response: {deleted: true, id}
		g.DELETE("/delete-item/:section/:collection/:id", handlersWrap(h.CollectionDelete))

		// PATCH /set-item-active/:section/:collection/:id - Toggle item active/inactive
		// Request: {is_active: boolean}
		// Response: {id, is_active}
		g.PATCH("/set-item-active/:section/:collection/:id", handlersWrap(h.CollectionSetActive))

		// POST /set-item-lead/:section/:collection/:id - Mark item as "lead" (featured)
		// Request: {} (empty body)
		// Response: {id, is_lead}
		g.POST("/set-item-lead/:section/:collection/:id", handlersWrap(h.CollectionSetLead))
	}

	// Mount section/collection routes on home page
	mountSections(admin.Group("/home"))

	// Mount section/collection routes on other pages (About, Leadership, Sector)
	mountSections(admin.Group("/pages/:page"))

	// ===== MEDIA MANAGEMENT =====
	// Handle file uploads, storage, and media library management
	media := admin.Group("/media")

	// GET /api/v1/admin/media/list-media - List media files with pagination and search
	// Query params: ?search=<query>, ?folder=<folder>, ?active=true, ?limit=50, ?offset=0
	// Response: {items: [{id, name, url, folder, is_active, size, ...}], total, limit, offset}
	media.GET("/list-media", handlersWrap(h.MediaList))

	// POST /api/v1/admin/media/upload-media - Upload new media file
	// Request: multipart/form-data with file
	// Response: {id, name, url, size, mime_type, created_at} (201 Created)
	media.POST("/upload-media", handlersWrap(h.MediaUpload))

	// GET /api/v1/admin/media/get-media/:id - Get media file details and usage information
	// Response: {asset: {id, name, url, ...}, usage: [{where_used}]}
	media.GET("/get-media/:id", handlersWrap(h.MediaGet))

	// PUT /api/v1/admin/media/update-media/:id - Update media metadata (name, folder, etc)
	// Request: {name: string, folder: string, description: string}
	// Response: {id, name, folder, updated_at}
	media.PUT("/update-media/:id", handlersWrap(h.MediaUpdate))

	// DELETE /api/v1/admin/media/delete-media/:id - Delete media file (checks usage first)
	// Response: {deleted: true, id}
	media.DELETE("/delete-media/:id", handlersWrap(h.MediaDelete))

	// ===== NAVIGATION MANAGEMENT =====
	// Manage hierarchical site navigation menus with support for nested items
	nav := admin.Group("/navigation")

	// GET /api/v1/admin/navigation/list-menus - Get list of all available navigation menus
	// Response: [{id, key, label, description}]
	nav.GET("/list-menus", handlersWrap(h.NavMenus))

	// GET /api/v1/admin/navigation/get-nav-item/:id - Get single navigation item details
	// Response: {id, label, href, parent_id, icon_media_id, opens_in_new_tab, is_active}
	nav.GET("/get-nav-item/:id", handlersWrap(h.NavGet))

	// PUT /api/v1/admin/navigation/update-nav-item/:id - Update navigation item
	// Request: {label, href, parent_id, icon_media_id, opens_in_new_tab}
	// Response: {id, label, href, parent_id, ...}
	nav.PUT("/update-nav-item/:id", handlersWrap(h.NavUpdate))

	// DELETE /api/v1/admin/navigation/delete-nav-item/:id - Delete navigation item
	// Response: {deleted: true, id}
	nav.DELETE("/delete-nav-item/:id", handlersWrap(h.NavDelete))

	// PATCH /api/v1/admin/navigation/set-nav-item-active/:id - Toggle nav item active/inactive
	// Request: {is_active: boolean}
	// Response: {id, is_active}
	nav.PATCH("/set-nav-item-active/:id", handlersWrap(h.NavSetActive))

	// PATCH /api/v1/admin/navigation/move-nav-item/:id - Move item to different parent (change hierarchy)
	// Request: {parent_id: id | null}
	// Response: {id, parent_id, display_order}
	nav.PATCH("/move-nav-item/:id", handlersWrap(h.NavMove))

	// GET /api/v1/admin/navigation/list-nav-items/:menuKey - List all items in a navigation menu
	// Query params: ?active=true (optional - filter by active status)
	// Response: {items: [{id, label, href, parent_id, display_order, is_active}]}
	// Flat list with parent_id on each for client-side tree building
	nav.GET("/list-nav-items/:menuKey", handlersWrap(h.NavList))

	// POST /api/v1/admin/navigation/add-nav-item/:menuKey - Create new navigation item
	// Request: {label, href, parent_id (optional), icon_media_id (optional), opens_in_new_tab}
	// Response: {id, label, href, parent_id, display_order} (201 Created)
	nav.POST("/add-nav-item/:menuKey", handlersWrap(h.NavCreate))

	// POST /api/v1/admin/navigation/reorder-nav-items/:menuKey - Reorder nav items in hierarchy
	// Request: {ids: [id1, id2, ...]} - Array of IDs in desired order
	// Query params: ?parent=<parentId> (optional - reorder at specific level)
	// Response: [{id, display_order}]
	nav.POST("/reorder-nav-items/:menuKey", handlersWrap(h.NavReorder))

	// ===== SEO MANAGEMENT =====
	// Manage page-level SEO metadata like titles, descriptions, keywords

	// GET /api/v1/admin/get-seo/:slug - Get SEO metadata for a page slug
	// Response: {slug, page_title, meta_description, keywords, og_image, canonical_url}
	admin.GET("/get-seo/:slug", handlersWrap(h.SEOGet))

	// PUT /api/v1/admin/update-seo/:slug - Update SEO metadata for a page
	// Request: {page_title, meta_description, keywords, og_image, canonical_url}
	// Response: {slug, page_title, meta_description, ...}
	admin.PUT("/update-seo/:slug", handlersWrap(h.SEOPut))

	// ===== XML FILES FOR SEARCH ENGINES =====
	// Up to 3 files, served from the public site root under their own names

	// GET /api/v1/admin/list-seo-files - List the files without their content
	// Response: {items: [{id, file_name, size_bytes, created_at, updated_at}]}
	admin.GET("/list-seo-files", handlersWrap(h.SEOFileList))

	// GET /api/v1/admin/get-seo-file/:name - One file with its content
	admin.GET("/get-seo-file/:name", handlersWrap(h.SEOFileGet))

	// PUT /api/v1/admin/upload-seo-file/:name - Upload or replace a file
	// Request: {content: string} - well-formed XML, at most 10 MB
	admin.PUT("/upload-seo-file/:name", handlersWrap(h.SEOFilePut))

	// DELETE /api/v1/admin/delete-seo-file/:name - Remove a file from the site
	admin.DELETE("/delete-seo-file/:name", handlersWrap(h.SEOFileDelete))

	// ===== SITE SETTINGS =====
	// Global site-wide settings and configuration

	// GET /api/v1/admin/get-settings - Get all site settings
	// Response: {site_name, logo, favicon, footer_text, social_links, ...}
	admin.GET("/get-settings", handlersWrap(h.SettingsGet))

	// PUT /api/v1/admin/update-settings - Update site settings (admin-only)
	// Requires: Admin role (checked by RequireAdmin middleware)
	// Request: {site_name, logo, favicon, footer_text, social_links, ...}
	// Response: {site_name, logo, ...}
	admin.PUT("/update-settings", authSvc.RequireAdmin(), handlersWrap(h.SettingsPut))

	if cfg.DevBypassAuth {
		log.Println("WARNING: CMS_DEV_BYPASS_AUTH is on; every request is treated as an administrator.")
	}
	return r
}

// handlersWrap is a middleware adapter that converts error-returning handler functions
// into Gin-compatible handlers. It catches any error returned by the handler and
// responds with an appropriate error response via apierr.Fail, ensuring consistent
// error handling across all endpoints.
func handlersWrap(fn func(c *gin.Context) error) gin.HandlerFunc {
	return func(c *gin.Context) {
		if err := fn(c); err != nil {
			apierr.Fail(c, err)
		}
	}
}

// corsMiddleware lets the dashboard's origin call this API straight from the
// browser. Only the listed origins are echoed back (never "*", which browsers
// refuse together with credentials), and an unlisted origin simply gets no CORS
// headers, so its browser blocks the response. Preflight (OPTIONS) requests are
// answered here, before authentication, because a preflight carries no cookie.
func corsMiddleware(allowed []string) gin.HandlerFunc {
	ok := make(map[string]bool, len(allowed))
	for _, o := range allowed {
		ok[o] = true
	}
	return func(c *gin.Context) {
		origin := c.GetHeader("Origin")
		if origin != "" && ok[origin] {
			h := c.Writer.Header()
			h.Set("Access-Control-Allow-Origin", origin)
			h.Set("Access-Control-Allow-Credentials", "true")
			h.Add("Vary", "Origin")
			if c.Request.Method == http.MethodOptions {
				h.Set("Access-Control-Allow-Methods", "GET, POST, PUT, PATCH, DELETE, OPTIONS")
				h.Set("Access-Control-Allow-Headers", "Content-Type, Authorization")
				h.Set("Access-Control-Max-Age", "600")
				c.AbortWithStatus(http.StatusNoContent)
				return
			}
		}
		c.Next()
	}
}

// securityHeaders adds the response headers an API (which never serves a page)
// should always send. The CSP forbids everything, so even a response that were
// somehow rendered as HTML could load and run nothing.
func securityHeaders(production bool) gin.HandlerFunc {
	return func(c *gin.Context) {
		h := c.Writer.Header()
		h.Set("X-Content-Type-Options", "nosniff")
		h.Set("X-Frame-Options", "DENY")
		h.Set("Referrer-Policy", "no-referrer")
		h.Set("Content-Security-Policy", "default-src 'none'; frame-ancestors 'none'")
		h.Set("Cross-Origin-Resource-Policy", "same-site")
		if production {
			h.Set("Strict-Transport-Security", "max-age=31536000; includeSubDomains")
		}
		c.Next()
	}
}

// originGuard is the CSRF defence for the cookie session. The browser calls
// this API directly, so a request carrying the cookie can come from any page
// the editor has open. A state-changing request that names an Origin which is
// not on the allow-list is refused outright (a browser always sends Origin on
// these). Requests with no Origin are not browsers, and have no ambient cookie
// to ride on.
func originGuard(allowed []string) gin.HandlerFunc {
	ok := make(map[string]bool, len(allowed))
	for _, o := range allowed {
		ok[o] = true
	}
	return func(c *gin.Context) {
		switch c.Request.Method {
		case http.MethodGet, http.MethodHead, http.MethodOptions:
			c.Next()
			return
		}
		if origin := c.GetHeader("Origin"); origin != "" && !ok[origin] {
			apierr.Fail(c, apierr.Forbidden("This origin may not change content."))
			c.Abort()
			return
		}
		c.Next()
	}
}

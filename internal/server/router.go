// Package server wires the routes. The URL space is the one the Next.js app
// exposed under /api, so the dashboard's client code does not change.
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
	// This service sits behind the Next.js server on loopback. Trust nothing
	// about forwarding headers beyond what auth.ClientIP reads explicitly.
	_ = r.SetTrustedProxies(nil)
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

	api := r.Group("/api")

	// ===== AUTHENTICATION ENDPOINTS =====
	// POST /api/auth/login - Authenticate user with username and password
	// Request: {username: string, password: string}
	// Response: {id, username, fullName, role}
	// Rate limited by IP address and username combination
	api.POST("/auth/login", handlersWrap(h.Login))

	// POST /api/auth/logout - Destroy user session and sign out
	// Response: {signedOut: true}
	api.POST("/auth/logout", handlersWrap(h.Logout))

	// GET /api/auth/me - Get current authenticated user info or null if not signed in
	// Response: {user: {id, username, fullName, role} | null, bypassed: boolean}
	// Used by Next.js server-rendered pages to determine authentication status
	api.GET("/auth/me", handlersWrap(h.Me))

	// ===== PUBLIC API ENDPOINTS (Bearer Token Protected) =====
	// These endpoints are protected by a public bearer token for external clients
	// Requires: Authorization header with bearer token
	pub := api.Group("/public", authSvc.RequirePublicToken())

	// GET /api/public/pages/:slug - Get a published page by slug
	// Response: {slug, title, content, sections, metadata}
	// Used by public-facing websites to retrieve published content
	pub.GET("/pages/:slug", handlersWrap(h.PublicPage))

	// GET /api/public/site - Get overall site configuration and metadata
	// Response: {siteName, siteDescription, logo, settings, navigation}
	// Used by public-facing websites to get site-wide settings
	pub.GET("/site", handlersWrap(h.PublicSite))

	// GET /api/public/sitemap - Active CMS pages for the site's generated sitemap
	// Response: {pages: [{slug, route, robots}]}
	pub.GET("/sitemap", handlersWrap(h.PublicSitemapPages))

	// GET /api/public/seo-files/:name - An uploaded XML file, served by the site
	// Response: {id, file_name, content, size_bytes, updated_at}
	pub.GET("/seo-files/:name", handlersWrap(h.SEOFileGet))

	// ===== ADMIN OVERVIEW ENDPOINT =====
	// All admin endpoints require authenticated user (see authSvc.RequireUser())
	// Admin endpoints manage the CMS dashboard content and settings
	admin := api.Group("/admin", authSvc.RequireUser())

	// GET /api/admin/overview - Get dashboard overview with statistics
	// Response: {user: {fullName, username, role}, database: {healthy}, counts: [{label, total, inactive}]}
	// Shows admin dashboard with database health and content counts
	admin.GET("/overview", handlersWrap(h.Overview))

	// ===== SECTIONS MANAGEMENT =====
	// Sections are primary content containers like "Hero", "About", "Services"
	// GET /api/admin/sections - List all sections with their active status
	// Response: [{id, slug, label, is_active, display_order}]
	admin.GET("/sections", handlersWrap(h.Sections))

	// POST /api/admin/sections/reorder - Reorder sections display order
	// Request: {ids: [id1, id2, ...]} - Array of section IDs in desired order
	// Response: [{id, display_order}]
	admin.POST("/sections/reorder", handlersWrap(h.SectionsReorder))

	// PATCH /api/admin/sections/:id - Toggle section active/inactive status
	// Request: {is_active: boolean}
	// Response: {id, is_active}
	admin.PATCH("/sections/:id", handlersWrap(h.SectionSetActive))

	// ===== CONTENT MANAGEMENT (SECTIONS & COLLECTIONS) =====
	// Two-level hierarchy: Sections contain Collections which contain Items
	// Routes are mounted twice:
	//   1. /admin/home/* - For home page content
	//   2. /admin/pages/:page/* - For other pages (About, Leadership, Sector, etc)
	//
	// Collection items can have sub-items (parent_id parameter required for nested items)
	//
	mountSections := func(g *gin.RouterGroup) {
		// GET /:section - Get section details and available collections
		// Response: {key, label, hasBlock, blockFields: [], collections, block: {}}
		// block contains section-level data if section has its own fields
		g.GET("/:section", handlersWrap(h.SectionGet))

		// PUT /:section - Update section-level block data (if applicable)
		// Request: {field1: value1, field2: value2, ...}
		// Response: {id, data, updated_at}
		g.PUT("/:section", handlersWrap(h.SectionPut))

		// GET /:section/:collection - List all items in a collection
		// Query params: ?active=true (optional - filter by active status)
		// Response: {collection: {info}, parentId, items: [{id, fields, is_active, display_order}]}
		g.GET("/:section/:collection", handlersWrap(h.CollectionList))

		// POST /:section/:collection - Create new item in collection
		// Request: {field1: value1, field2: value2, ...}
		// Response: {id, field1, field2, ..., is_active, display_order} (201 Created)
		g.POST("/:section/:collection", handlersWrap(h.CollectionCreate))

		// POST /:section/:collection/reorder - Reorder items in collection
		// Request: {ids: [id1, id2, ...]} - Array of item IDs in desired order
		// Query params: ?parent=<parentId> (required for nested collections)
		// Response: [{id, display_order}]
		g.POST("/:section/:collection/reorder", handlersWrap(h.CollectionReorder))

		// GET /:section/:collection/:id - Get single collection item details
		// Response: {id, field1, field2, ..., is_active, created_at, updated_at}
		g.GET("/:section/:collection/:id", handlersWrap(h.CollectionGet))

		// PUT /:section/:collection/:id - Update collection item
		// Request: {field1: newValue1, field2: newValue2, ...}
		// Response: {id, field1, field2, ..., updated_at}
		g.PUT("/:section/:collection/:id", handlersWrap(h.CollectionUpdate))

		// DELETE /:section/:collection/:id - Delete collection item
		// Response: {deleted: true, id}
		g.DELETE("/:section/:collection/:id", handlersWrap(h.CollectionDelete))

		// PATCH /:section/:collection/:id/active - Toggle item active/inactive
		// Request: {is_active: boolean}
		// Response: {id, is_active}
		g.PATCH("/:section/:collection/:id/active", handlersWrap(h.CollectionSetActive))

		// POST /:section/:collection/:id/lead - Mark item as "lead" (featured)
		// Request: {} (empty body)
		// Response: {id, is_lead}
		g.POST("/:section/:collection/:id/lead", handlersWrap(h.CollectionSetLead))
	}

	// Mount section/collection routes on home page
	mountSections(admin.Group("/home"))

	// Mount section/collection routes on other pages (About, Leadership, Sector)
	mountSections(admin.Group("/pages/:page"))

	// ===== MEDIA MANAGEMENT =====
	// Handle file uploads, storage, and media library management
	media := admin.Group("/media")

	// GET /api/admin/media - List media files with pagination and search
	// Query params: ?search=<query>, ?folder=<folder>, ?active=true, ?limit=50, ?offset=0
	// Response: {items: [{id, name, url, folder, is_active, size, ...}], total, limit, offset}
	media.GET("", handlersWrap(h.MediaList))

	// POST /api/admin/media - Upload new media file
	// Request: multipart/form-data with file
	// Response: {id, name, url, size, mime_type, created_at} (201 Created)
	media.POST("", handlersWrap(h.MediaUpload))

	// GET /api/admin/media/:id - Get media file details and usage information
	// Response: {asset: {id, name, url, ...}, usage: [{where_used}]}
	media.GET("/:id", handlersWrap(h.MediaGet))

	// PUT /api/admin/media/:id - Update media metadata (name, folder, etc)
	// Request: {name: string, folder: string, description: string}
	// Response: {id, name, folder, updated_at}
	media.PUT("/:id", handlersWrap(h.MediaUpdate))

	// DELETE /api/admin/media/:id - Delete media file (checks usage first)
	// Response: {deleted: true, id}
	media.DELETE("/:id", handlersWrap(h.MediaDelete))

	// ===== NAVIGATION MANAGEMENT =====
	// Manage hierarchical site navigation menus with support for nested items
	nav := admin.Group("/navigation")

	// GET /api/admin/navigation/menus - Get list of all available navigation menus
	// Response: [{id, key, label, description}]
	nav.GET("/menus", handlersWrap(h.NavMenus))

	// GET /api/admin/navigation/items/:id - Get single navigation item details
	// Response: {id, label, href, parent_id, icon_media_id, opens_in_new_tab, is_active}
	nav.GET("/items/:id", handlersWrap(h.NavGet))

	// PUT /api/admin/navigation/items/:id - Update navigation item
	// Request: {label, href, parent_id, icon_media_id, opens_in_new_tab}
	// Response: {id, label, href, parent_id, ...}
	nav.PUT("/items/:id", handlersWrap(h.NavUpdate))

	// DELETE /api/admin/navigation/items/:id - Delete navigation item
	// Response: {deleted: true, id}
	nav.DELETE("/items/:id", handlersWrap(h.NavDelete))

	// PATCH /api/admin/navigation/items/:id/active - Toggle nav item active/inactive
	// Request: {is_active: boolean}
	// Response: {id, is_active}
	nav.PATCH("/items/:id/active", handlersWrap(h.NavSetActive))

	// PATCH /api/admin/navigation/items/:id/parent - Move item to different parent (change hierarchy)
	// Request: {parent_id: id | null}
	// Response: {id, parent_id, display_order}
	nav.PATCH("/items/:id/parent", handlersWrap(h.NavMove))

	// GET /api/admin/navigation/:menuKey - List all items in a navigation menu
	// Query params: ?active=true (optional - filter by active status)
	// Response: {items: [{id, label, href, parent_id, display_order, is_active}]}
	// Flat list with parent_id on each for client-side tree building
	nav.GET("/:menuKey", handlersWrap(h.NavList))

	// POST /api/admin/navigation/:menuKey - Create new navigation item
	// Request: {label, href, parent_id (optional), icon_media_id (optional), opens_in_new_tab}
	// Response: {id, label, href, parent_id, display_order} (201 Created)
	nav.POST("/:menuKey", handlersWrap(h.NavCreate))

	// POST /api/admin/navigation/:menuKey/reorder - Reorder nav items in hierarchy
	// Request: {ids: [id1, id2, ...]} - Array of IDs in desired order
	// Query params: ?parent=<parentId> (optional - reorder at specific level)
	// Response: [{id, display_order}]
	nav.POST("/:menuKey/reorder", handlersWrap(h.NavReorder))

	// ===== SEO MANAGEMENT =====
	// Manage page-level SEO metadata like titles, descriptions, keywords

	// GET /api/admin/seo/:slug - Get SEO metadata for a page slug
	// Response: {slug, page_title, meta_description, keywords, og_image, canonical_url}
	admin.GET("/seo/:slug", handlersWrap(h.SEOGet))

	// PUT /api/admin/seo/:slug - Update SEO metadata for a page
	// Request: {page_title, meta_description, keywords, og_image, canonical_url}
	// Response: {slug, page_title, meta_description, ...}
	admin.PUT("/seo/:slug", handlersWrap(h.SEOPut))

	// ===== XML FILES FOR SEARCH ENGINES =====
	// Up to 3 files, served from the public site root under their own names

	// GET /api/admin/seo-files - List the files without their content
	// Response: {items: [{id, file_name, size_bytes, created_at, updated_at}]}
	admin.GET("/seo-files", handlersWrap(h.SEOFileList))

	// GET /api/admin/seo-files/:name - One file with its content
	admin.GET("/seo-files/:name", handlersWrap(h.SEOFileGet))

	// PUT /api/admin/seo-files/:name - Upload or replace a file
	// Request: {content: string} - well-formed XML, at most 10 MB
	admin.PUT("/seo-files/:name", handlersWrap(h.SEOFilePut))

	// DELETE /api/admin/seo-files/:name - Remove a file from the site
	admin.DELETE("/seo-files/:name", handlersWrap(h.SEOFileDelete))

	// ===== SITE SETTINGS =====
	// Global site-wide settings and configuration

	// GET /api/admin/settings - Get all site settings
	// Response: {site_name, logo, favicon, footer_text, social_links, ...}
	admin.GET("/settings", handlersWrap(h.SettingsGet))

	// PUT /api/admin/settings - Update site settings (admin-only)
	// Requires: Admin role (checked by RequireAdmin middleware)
	// Request: {site_name, logo, favicon, footer_text, social_links, ...}
	// Response: {site_name, logo, ...}
	admin.PUT("/settings", authSvc.RequireAdmin(), handlersWrap(h.SettingsPut))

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

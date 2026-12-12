# CMS Backend API Documentation

**Base URL:** `http://localhost:3001` (or configured server)

---

## Table of Contents
1. [Authentication](#authentication)
2. [Public API](#public-api)
3. [Admin Dashboard Overview](#admin-dashboard-overview)
4. [Sections Management](#sections-management)
5. [Content Management (Sections & Collections)](#content-management)
6. [Media Management](#media-management)
7. [Navigation Management](#navigation-management)
8. [SEO Management](#seo-management)
9. [Site Settings](#site-settings)
10. [Error Handling](#error-handling)

---

## Authentication

### POST /api/auth/login
Authenticate user with username and password.

**Request:**
```json
{
  "username": "1234",
  "password": "mypassword"
}
```

**Response:** (200 OK)
```json
{
  "ok": true,
  "data": {
    "id": "123",
    "username": "1234",
    "fullName": "John Doe",
    "role": "admin"
  }
}
```

**cURL Example:**
```bash
curl -X POST http://localhost:3001/api/auth/login \
  -H "Content-Type: application/json" \
  -d '{
    "username": "1234",
    "password": "mypassword"
  }'
```

**Notes:**
- Username must be 4-20 digits only
- Password must be at most 200 characters
- Rate limited by IP address and username combination
- Sets authentication cookie on successful login

---

### POST /api/auth/logout
Destroy user session and sign out.

**Response:** (200 OK)
```json
{
  "ok": true,
  "data": {
    "signedOut": true
  }
}
```

**cURL Example:**
```bash
curl -X POST http://localhost:3001/api/auth/logout \
  -H "Cookie: session=<your-session-cookie>"
```

**Notes:**
- Clears authentication session
- No request body required

---

### GET /api/auth/me
Get current authenticated user info or null if not signed in.

**Response:** (200 OK - Authenticated)
```json
{
  "ok": true,
  "data": {
    "user": {
      "id": "123",
      "username": "1234",
      "fullName": "John Doe",
      "role": "admin"
    },
    "bypassed": false
  }
}
```

**Response:** (200 OK - Not Authenticated)
```json
{
  "ok": true,
  "data": {
    "user": null,
    "bypassed": false
  }
}
```

**cURL Example:**
```bash
# Check authentication status
curl -X GET http://localhost:3001/api/auth/me \
  -H "Cookie: session=<your-session-cookie>"
```

**Notes:**
- Returns null for user if not authenticated (not an error)
- Used by Next.js server-rendered pages for auth status
- `bypassed` indicates development auth bypass mode

---

## Public API

All public endpoints require a bearer token in the Authorization header.

### GET /api/public/pages/:slug
Get a published page by slug.

**Headers:**
```
Authorization: Bearer <public-token>
```

**Response:** (200 OK)
```json
{
  "ok": true,
  "data": {
    "slug": "about",
    "title": "About Us",
    "content": "...",
    "sections": [...],
    "metadata": {
      "published": true,
      "created_at": "2024-01-15T10:30:00Z"
    }
  }
}
```

**cURL Example:**
```bash
curl -X GET http://localhost:3001/api/public/pages/about \
  -H "Authorization: Bearer your_public_token"
```

---

### GET /api/public/site
Get overall site configuration and metadata.

**Headers:**
```
Authorization: Bearer <public-token>
```

**Response:** (200 OK)
```json
{
  "ok": true,
  "data": {
    "siteName": "SBI CMS",
    "siteDescription": "Company website",
    "logo": "https://cdn.example.com/logo.png",
    "settings": {
      "theme": "light",
      "language": "en"
    },
    "navigation": [...]
  }
}
```

**cURL Example:**
```bash
curl -X GET http://localhost:3001/api/public/site \
  -H "Authorization: Bearer your_public_token"
```

---

## Admin Dashboard Overview

### GET /api/admin/overview
Get dashboard overview with statistics. Requires authentication.

**Response:** (200 OK)
```json
{
  "ok": true,
  "data": {
    "user": {
      "fullName": "John Doe",
      "username": "1234",
      "role": "admin"
    },
    "database": {
      "healthy": true
    },
    "counts": [
      {
        "label": "Published Pages",
        "total": 15,
        "inactive": 2
      },
      {
        "label": "Media Files",
        "total": 142,
        "inactive": 5
      }
    ]
  }
}
```

**cURL Example:**
```bash
curl -X GET http://localhost:3001/api/admin/overview \
  -H "Cookie: session=<your-session-cookie>"
```

---

## Sections Management

### GET /api/admin/sections
List all sections with their active status.

**Response:** (200 OK)
```json
{
  "ok": true,
  "data": [
    {
      "id": "1",
      "slug": "hero",
      "label": "Hero Section",
      "is_active": true,
      "display_order": 1
    },
    {
      "id": "2",
      "slug": "features",
      "label": "Features",
      "is_active": true,
      "display_order": 2
    }
  ]
}
```

**cURL Example:**
```bash
curl -X GET http://localhost:3001/api/admin/sections \
  -H "Cookie: session=<your-session-cookie>"
```

---

### POST /api/admin/sections/reorder
Reorder sections display order.

**Request:**
```json
{
  "ids": ["2", "1", "3"]
}
```

**Response:** (200 OK)
```json
{
  "ok": true,
  "data": [
    {
      "id": "2",
      "display_order": 1
    },
    {
      "id": "1",
      "display_order": 2
    },
    {
      "id": "3",
      "display_order": 3
    }
  ]
}
```

**cURL Example:**
```bash
curl -X POST http://localhost:3001/api/admin/sections/reorder \
  -H "Cookie: session=<your-session-cookie>" \
  -H "Content-Type: application/json" \
  -d '{
    "ids": ["2", "1", "3"]
  }'
```

---

### PATCH /api/admin/sections/:id
Toggle section active/inactive status.

**Request:**
```json
{
  "is_active": false
}
```

**Response:** (200 OK)
```json
{
  "ok": true,
  "data": {
    "id": "1",
    "is_active": false
  }
}
```

**cURL Example:**
```bash
curl -X PATCH http://localhost:3001/api/admin/sections/1 \
  -H "Cookie: session=<your-session-cookie>" \
  -H "Content-Type: application/json" \
  -d '{
    "is_active": false
  }'
```

---

## Content Management

### GET /api/admin/home/:section
Get section details and available collections on home page.

**Response:** (200 OK)
```json
{
  "ok": true,
  "data": {
    "key": "hero",
    "label": "Hero Section",
    "kind": "content",
    "hasBlock": true,
    "blockFields": [
      {
        "key": "title",
        "label": "Title",
        "type": "text"
      }
    ],
    "collections": [
      {
        "key": "slides",
        "label": "Slides"
      }
    ],
    "block": {
      "title": "Welcome to our site"
    }
  }
}
```

**cURL Example:**
```bash
curl -X GET http://localhost:3001/api/admin/home/hero \
  -H "Cookie: session=<your-session-cookie>"
```

---

### GET /api/admin/pages/:page/:section
Get section details on a specific page (About, Leadership, etc).

**cURL Example:**
```bash
curl -X GET http://localhost:3001/api/admin/pages/about/hero \
  -H "Cookie: session=<your-session-cookie>"
```

---

### PUT /api/admin/home/:section
Update section-level block data.

**Request:**
```json
{
  "title": "New Hero Title",
  "subtitle": "New subtitle"
}
```

**Response:** (200 OK)
```json
{
  "ok": true,
  "data": {
    "id": "1",
    "data": {
      "title": "New Hero Title",
      "subtitle": "New subtitle"
    },
    "updated_at": "2024-01-15T10:30:00Z"
  }
}
```

**cURL Example:**
```bash
curl -X PUT http://localhost:3001/api/admin/home/hero \
  -H "Cookie: session=<your-session-cookie>" \
  -H "Content-Type: application/json" \
  -d '{
    "title": "New Hero Title",
    "subtitle": "New subtitle"
  }'
```

---

### GET /api/admin/home/:section/:collection
List all items in a collection.

**Query Parameters:**
- `active=true` - Filter by active status (optional)

**Response:** (200 OK)
```json
{
  "ok": true,
  "data": {
    "collection": {
      "key": "slides",
      "label": "Slides"
    },
    "parentId": "1",
    "items": [
      {
        "id": "10",
        "title": "Slide 1",
        "description": "First slide",
        "is_active": true,
        "display_order": 1
      },
      {
        "id": "11",
        "title": "Slide 2",
        "description": "Second slide",
        "is_active": true,
        "display_order": 2
      }
    ]
  }
}
```

**cURL Example:**
```bash
curl -X GET "http://localhost:3001/api/admin/home/hero/slides?active=true" \
  -H "Cookie: session=<your-session-cookie>"
```

---

### POST /api/admin/home/:section/:collection
Create new item in collection.

**Request:**
```json
{
  "title": "New Slide",
  "description": "Description here",
  "image_url": "https://example.com/image.jpg"
}
```

**Response:** (201 Created)
```json
{
  "ok": true,
  "data": {
    "id": "12",
    "title": "New Slide",
    "description": "Description here",
    "image_url": "https://example.com/image.jpg",
    "is_active": true,
    "display_order": 3
  }
}
```

**cURL Example:**
```bash
curl -X POST http://localhost:3001/api/admin/home/hero/slides \
  -H "Cookie: session=<your-session-cookie>" \
  -H "Content-Type: application/json" \
  -d '{
    "title": "New Slide",
    "description": "Description here",
    "image_url": "https://example.com/image.jpg"
  }'
```

---

### POST /api/admin/home/:section/:collection/reorder
Reorder items in collection.

**Request:**
```json
{
  "ids": ["11", "10", "12"]
}
```

**Response:** (200 OK)
```json
{
  "ok": true,
  "data": [
    {"id": "11", "display_order": 1},
    {"id": "10", "display_order": 2},
    {"id": "12", "display_order": 3}
  ]
}
```

**cURL Example:**
```bash
curl -X POST http://localhost:3001/api/admin/home/hero/slides/reorder \
  -H "Cookie: session=<your-session-cookie>" \
  -H "Content-Type: application/json" \
  -d '{
    "ids": ["11", "10", "12"]
  }'
```

---

### GET /api/admin/home/:section/:collection/:id
Get single collection item details.

**Response:** (200 OK)
```json
{
  "ok": true,
  "data": {
    "id": "10",
    "title": "Slide 1",
    "description": "First slide",
    "image_url": "https://example.com/image.jpg",
    "is_active": true,
    "display_order": 1,
    "created_at": "2024-01-15T10:30:00Z",
    "updated_at": "2024-01-15T11:00:00Z"
  }
}
```

**cURL Example:**
```bash
curl -X GET http://localhost:3001/api/admin/home/hero/slides/10 \
  -H "Cookie: session=<your-session-cookie>"
```

---

### PUT /api/admin/home/:section/:collection/:id
Update collection item.

**Request:**
```json
{
  "title": "Updated Slide Title",
  "description": "Updated description"
}
```

**Response:** (200 OK)
```json
{
  "ok": true,
  "data": {
    "id": "10",
    "title": "Updated Slide Title",
    "description": "Updated description",
    "image_url": "https://example.com/image.jpg",
    "updated_at": "2024-01-15T11:30:00Z"
  }
}
```

**cURL Example:**
```bash
curl -X PUT http://localhost:3001/api/admin/home/hero/slides/10 \
  -H "Cookie: session=<your-session-cookie>" \
  -H "Content-Type: application/json" \
  -d '{
    "title": "Updated Slide Title",
    "description": "Updated description"
  }'
```

---

### DELETE /api/admin/home/:section/:collection/:id
Delete collection item.

**Response:** (200 OK)
```json
{
  "ok": true,
  "data": {
    "deleted": true,
    "id": "10"
  }
}
```

**cURL Example:**
```bash
curl -X DELETE http://localhost:3001/api/admin/home/hero/slides/10 \
  -H "Cookie: session=<your-session-cookie>"
```

---

### PATCH /api/admin/home/:section/:collection/:id/active
Toggle item active/inactive.

**Request:**
```json
{
  "is_active": false
}
```

**Response:** (200 OK)
```json
{
  "ok": true,
  "data": {
    "id": "10",
    "is_active": false
  }
}
```

**cURL Example:**
```bash
curl -X PATCH http://localhost:3001/api/admin/home/hero/slides/10/active \
  -H "Cookie: session=<your-session-cookie>" \
  -H "Content-Type: application/json" \
  -d '{
    "is_active": false
  }'
```

---

### POST /api/admin/home/:section/:collection/:id/lead
Mark item as "lead" (featured).

**Response:** (200 OK)
```json
{
  "ok": true,
  "data": {
    "id": "10",
    "is_lead": true
  }
}
```

**cURL Example:**
```bash
curl -X POST http://localhost:3001/api/admin/home/hero/slides/10/lead \
  -H "Cookie: session=<your-session-cookie>"
```

---

## Media Management

### GET /api/admin/media
List media files with pagination and search.

**Query Parameters:**
- `search=<query>` - Search in filename (optional)
- `folder=<folder>` - Filter by folder (optional)
- `active=true` - Filter by active status (optional)
- `limit=50` - Items per page (1-200, default 50)
- `offset=0` - Pagination offset (default 0)

**Response:** (200 OK)
```json
{
  "ok": true,
  "data": {
    "items": [
      {
        "id": "1",
        "name": "banner.jpg",
        "url": "https://cdn.example.com/banner.jpg",
        "folder": "hero",
        "is_active": true,
        "size": 245678,
        "mime_type": "image/jpeg",
        "created_at": "2024-01-15T10:30:00Z"
      }
    ],
    "total": 1,
    "limit": 50,
    "offset": 0
  }
}
```

**cURL Example:**
```bash
curl -X GET "http://localhost:3001/api/admin/media?search=banner&limit=20&offset=0" \
  -H "Cookie: session=<your-session-cookie>"
```

---

### POST /api/admin/media
Upload new media file.

**Request:** `multipart/form-data`
- `file` - File to upload

**Response:** (201 Created)
```json
{
  "ok": true,
  "data": {
    "id": "2",
    "name": "new-image.png",
    "url": "https://cdn.example.com/new-image.png",
    "size": 123456,
    "mime_type": "image/png",
    "created_at": "2024-01-15T11:00:00Z"
  }
}
```

**cURL Example:**
```bash
curl -X POST http://localhost:3001/api/admin/media \
  -H "Cookie: session=<your-session-cookie>" \
  -F "file=@/path/to/image.png"
```

---

### GET /api/admin/media/:id
Get media file details and usage information.

**Response:** (200 OK)
```json
{
  "ok": true,
  "data": {
    "asset": {
      "id": "1",
      "name": "banner.jpg",
      "url": "https://cdn.example.com/banner.jpg",
      "size": 245678,
      "mime_type": "image/jpeg"
    },
    "usage": [
      {
        "section": "hero",
        "collection": "slides",
        "count": 2
      }
    ]
  }
}
```

**cURL Example:**
```bash
curl -X GET http://localhost:3001/api/admin/media/1 \
  -H "Cookie: session=<your-session-cookie>"
```

---

### PUT /api/admin/media/:id
Update media metadata.

**Request:**
```json
{
  "name": "updated-name.jpg",
  "folder": "hero",
  "description": "Banner image for hero section"
}
```

**Response:** (200 OK)
```json
{
  "ok": true,
  "data": {
    "id": "1",
    "name": "updated-name.jpg",
    "folder": "hero",
    "description": "Banner image for hero section",
    "updated_at": "2024-01-15T11:30:00Z"
  }
}
```

**cURL Example:**
```bash
curl -X PUT http://localhost:3001/api/admin/media/1 \
  -H "Cookie: session=<your-session-cookie>" \
  -H "Content-Type: application/json" \
  -d '{
    "name": "updated-name.jpg",
    "folder": "hero"
  }'
```

---

### DELETE /api/admin/media/:id
Delete media file (checks usage first).

**Response:** (200 OK)
```json
{
  "ok": true,
  "data": {
    "deleted": true,
    "id": "1"
  }
}
```

**Error Response:** (409 Conflict - If media is in use)
```json
{
  "ok": false,
  "error": {
    "message": "Cannot delete: media is used in 2 places",
    "code": "in_use"
  }
}
```

**cURL Example:**
```bash
curl -X DELETE http://localhost:3001/api/admin/media/1 \
  -H "Cookie: session=<your-session-cookie>"
```

---

## Navigation Management

### GET /api/admin/navigation/menus
Get list of all available navigation menus.

**Response:** (200 OK)
```json
{
  "ok": true,
  "data": [
    {
      "id": "1",
      "key": "main",
      "label": "Main Navigation",
      "description": "Primary site navigation"
    },
    {
      "id": "2",
      "key": "footer",
      "label": "Footer Navigation",
      "description": "Footer links"
    }
  ]
}
```

**cURL Example:**
```bash
curl -X GET http://localhost:3001/api/admin/navigation/menus \
  -H "Cookie: session=<your-session-cookie>"
```

---

### GET /api/admin/navigation/:menuKey
List all items in a navigation menu.

**Query Parameters:**
- `active=true` - Filter by active status (optional)

**Response:** (200 OK)
```json
{
  "ok": true,
  "data": {
    "items": [
      {
        "id": "1",
        "label": "Home",
        "href": "/",
        "parent_id": null,
        "display_order": 1,
        "is_active": true
      },
      {
        "id": "2",
        "label": "About",
        "href": "/about",
        "parent_id": null,
        "display_order": 2,
        "is_active": true
      },
      {
        "id": "3",
        "label": "Contact",
        "href": "/contact",
        "parent_id": null,
        "display_order": 3,
        "is_active": true
      }
    ]
  }
}
```

**cURL Example:**
```bash
curl -X GET "http://localhost:3001/api/admin/navigation/main?active=true" \
  -H "Cookie: session=<your-session-cookie>"
```

---

### POST /api/admin/navigation/:menuKey
Create new navigation item.

**Request:**
```json
{
  "label": "Services",
  "href": "/services",
  "parent_id": null,
  "icon_media_id": null,
  "opens_in_new_tab": false
}
```

**Response:** (201 Created)
```json
{
  "ok": true,
  "data": {
    "id": "4",
    "label": "Services",
    "href": "/services",
    "parent_id": null,
    "display_order": 4
  }
}
```

**cURL Example:**
```bash
curl -X POST http://localhost:3001/api/admin/navigation/main \
  -H "Cookie: session=<your-session-cookie>" \
  -H "Content-Type: application/json" \
  -d '{
    "label": "Services",
    "href": "/services",
    "opens_in_new_tab": false
  }'
```

---

### GET /api/admin/navigation/items/:id
Get single navigation item details.

**Response:** (200 OK)
```json
{
  "ok": true,
  "data": {
    "id": "1",
    "label": "Home",
    "href": "/",
    "parent_id": null,
    "icon_media_id": null,
    "opens_in_new_tab": false,
    "is_active": true
  }
}
```

**cURL Example:**
```bash
curl -X GET http://localhost:3001/api/admin/navigation/items/1 \
  -H "Cookie: session=<your-session-cookie>"
```

---

### PUT /api/admin/navigation/items/:id
Update navigation item.

**Request:**
```json
{
  "label": "Home Page",
  "href": "/home",
  "opens_in_new_tab": false
}
```

**Response:** (200 OK)
```json
{
  "ok": true,
  "data": {
    "id": "1",
    "label": "Home Page",
    "href": "/home",
    "parent_id": null,
    "opens_in_new_tab": false
  }
}
```

**cURL Example:**
```bash
curl -X PUT http://localhost:3001/api/admin/navigation/items/1 \
  -H "Cookie: session=<your-session-cookie>" \
  -H "Content-Type: application/json" \
  -d '{
    "label": "Home Page",
    "href": "/home"
  }'
```

---

### DELETE /api/admin/navigation/items/:id
Delete navigation item.

**Response:** (200 OK)
```json
{
  "ok": true,
  "data": {
    "deleted": true,
    "id": "1"
  }
}
```

**cURL Example:**
```bash
curl -X DELETE http://localhost:3001/api/admin/navigation/items/1 \
  -H "Cookie: session=<your-session-cookie>"
```

---

### PATCH /api/admin/navigation/items/:id/active
Toggle navigation item active/inactive.

**Request:**
```json
{
  "is_active": false
}
```

**Response:** (200 OK)
```json
{
  "ok": true,
  "data": {
    "id": "1",
    "is_active": false
  }
}
```

**cURL Example:**
```bash
curl -X PATCH http://localhost:3001/api/admin/navigation/items/1/active \
  -H "Cookie: session=<your-session-cookie>" \
  -H "Content-Type: application/json" \
  -d '{
    "is_active": false
  }'
```

---

### PATCH /api/admin/navigation/items/:id/parent
Move item to different parent (change hierarchy).

**Request:**
```json
{
  "parent_id": "2"
}
```

**Response:** (200 OK)
```json
{
  "ok": true,
  "data": {
    "id": "3",
    "parent_id": "2",
    "display_order": 1
  }
}
```

**cURL Example:**
```bash
curl -X PATCH http://localhost:3001/api/admin/navigation/items/3/parent \
  -H "Cookie: session=<your-session-cookie>" \
  -H "Content-Type: application/json" \
  -d '{
    "parent_id": "2"
  }'
```

---

### POST /api/admin/navigation/:menuKey/reorder
Reorder navigation items in hierarchy.

**Request:**
```json
{
  "ids": ["2", "1", "3", "4"]
}
```

**Query Parameters:**
- `parent=<parentId>` - Reorder at specific level (optional)

**Response:** (200 OK)
```json
{
  "ok": true,
  "data": [
    {"id": "2", "display_order": 1},
    {"id": "1", "display_order": 2},
    {"id": "3", "display_order": 3},
    {"id": "4", "display_order": 4}
  ]
}
```

**cURL Example:**
```bash
curl -X POST http://localhost:3001/api/admin/navigation/main/reorder \
  -H "Cookie: session=<your-session-cookie>" \
  -H "Content-Type: application/json" \
  -d '{
    "ids": ["2", "1", "3", "4"]
  }'
```

---

## SEO Management

### GET /api/admin/seo/:slug
Get SEO metadata for a page slug.

**Response:** (200 OK)
```json
{
  "ok": true,
  "data": {
    "slug": "about",
    "page_title": "About Us - SBI",
    "meta_description": "Learn more about State Bank of India",
    "keywords": "bank, india, finance",
    "og_image": "https://cdn.example.com/og-image.jpg",
    "canonical_url": "https://example.com/about"
  }
}
```

**cURL Example:**
```bash
curl -X GET http://localhost:3001/api/admin/seo/about \
  -H "Cookie: session=<your-session-cookie>"
```

---

### PUT /api/admin/seo/:slug
Update SEO metadata for a page.

**Request:**
```json
{
  "page_title": "About Our Company - SBI",
  "meta_description": "Discover State Bank of India's history and mission",
  "keywords": "bank, finance, india, services",
  "og_image": "https://cdn.example.com/about-og.jpg",
  "canonical_url": "https://example.com/about-us"
}
```

**Response:** (200 OK)
```json
{
  "ok": true,
  "data": {
    "slug": "about",
    "page_title": "About Our Company - SBI",
    "meta_description": "Discover State Bank of India's history and mission",
    "keywords": "bank, finance, india, services",
    "og_image": "https://cdn.example.com/about-og.jpg",
    "canonical_url": "https://example.com/about-us",
    "updated_at": "2024-01-15T11:30:00Z"
  }
}
```

**cURL Example:**
```bash
curl -X PUT http://localhost:3001/api/admin/seo/about \
  -H "Cookie: session=<your-session-cookie>" \
  -H "Content-Type: application/json" \
  -d '{
    "page_title": "About Our Company - SBI",
    "meta_description": "Discover State Bank of India'\''s history and mission",
    "keywords": "bank, finance, india, services"
  }'
```

---

## Site Settings

### GET /api/admin/settings
Get all site settings.

**Response:** (200 OK)
```json
{
  "ok": true,
  "data": {
    "site_name": "State Bank of India",
    "logo": "https://cdn.example.com/logo.png",
    "favicon": "https://cdn.example.com/favicon.ico",
    "footer_text": "Copyright © 2024 State Bank of India",
    "social_links": {
      "facebook": "https://facebook.com/sbi",
      "twitter": "https://twitter.com/sbi",
      "instagram": "https://instagram.com/sbi"
    },
    "analytics_code": "UA-123456-1",
    "theme": "light"
  }
}
```

**cURL Example:**
```bash
curl -X GET http://localhost:3001/api/admin/settings \
  -H "Cookie: session=<your-session-cookie>"
```

---

### PUT /api/admin/settings
Update site settings (admin-only).

**Request:**
```json
{
  "site_name": "State Bank of India - Updated",
  "footer_text": "Copyright © 2024 State Bank of India. All rights reserved.",
  "social_links": {
    "facebook": "https://facebook.com/statebankofIndia",
    "twitter": "https://twitter.com/statebankofIndia"
  }
}
```

**Response:** (200 OK)
```json
{
  "ok": true,
  "data": {
    "site_name": "State Bank of India - Updated",
    "logo": "https://cdn.example.com/logo.png",
    "footer_text": "Copyright © 2024 State Bank of India. All rights reserved.",
    "social_links": {
      "facebook": "https://facebook.com/statebankofIndia",
      "twitter": "https://twitter.com/statebankofIndia"
    },
    "updated_at": "2024-01-15T11:30:00Z"
  }
}
```

**cURL Example:**
```bash
curl -X PUT http://localhost:3001/api/admin/settings \
  -H "Cookie: session=<your-session-cookie>" \
  -H "Content-Type: application/json" \
  -d '{
    "site_name": "State Bank of India - Updated",
    "footer_text": "Copyright © 2024 State Bank of India. All rights reserved."
  }'
```

**Notes:**
- Requires admin role
- Only admins can modify global site settings

---

## Error Handling

All errors follow a consistent format:

**Error Response Format:**
```json
{
  "ok": false,
  "error": {
    "message": "Human-readable error message",
    "code": "error_code",
    "fields": {
      "field_name": "Field-specific error message"
    }
  }
}
```

**Common Error Codes:**
- `validation` - Input validation failed
- `not_found` - Resource not found
- `unauthorized` - User not authenticated
- `forbidden` - User lacks permission
- `in_use` - Resource is in use and cannot be deleted
- `conflict` - Operation conflicts with existing data
- `server_error` - Internal server error

**Example Error Response:**
```json
{
  "ok": false,
  "error": {
    "message": "Validation failed",
    "code": "validation",
    "fields": {
      "title": "Title is required",
      "description": "Description must be less than 500 characters"
    }
  }
}
```

---

## HTTP Status Codes

- `200 OK` - Successful GET, PUT, PATCH
- `201 Created` - Successful POST (resource created)
- `400 Bad Request` - Invalid input
- `401 Unauthorized` - Not authenticated
- `403 Forbidden` - Authenticated but lacks permission
- `404 Not Found` - Resource not found
- `409 Conflict` - Conflict (e.g., resource in use)
- `500 Internal Server Error` - Server error

---

## Authentication

### Cookie-Based Sessions
- Login creates an HTTP-only session cookie
- Include cookie with subsequent requests
- Logout destroys the session

### Bearer Token (Public API)
- Obtained from admin and provided to public clients
- Include in `Authorization: Bearer <token>` header
- Used for public page and site data access

---

## Rate Limiting

- Login endpoint: Rate limited by IP + username
- Other endpoints: No rate limit (session-based)
- Exceeding rate limit returns 429 status with rate limit reset time

---

## Base Response Wrapper

All responses are wrapped in this format:
```json
{
  "ok": boolean,
  "data": any | null,
  "error": {
    "message": string,
    "code": string,
    "fields": {field: message}
  } | null
}
```

---

## Development Notes

- Base URL typically: `http://localhost:3001`
- Production URL: Configure via environment variables
- All times are in UTC ISO-8601 format
- Database health check: GET /healthz (no auth required)
- Timestamps include milliseconds in ISO format

---

**Last Updated:** 2024-01-15
**API Version:** 1.0

# CMS Backend - Quick Reference Guide

## 🚀 Quick Start Curl Examples

### 1. Authentication

**Login:**
```bash
curl -X POST http://localhost:3001/api/auth/login \
  -H "Content-Type: application/json" \
  -c cookies.txt \
  -d '{
    "username": "1234",
    "password": "mypassword"
  }'
```

**Check Who's Logged In:**
```bash
curl -X GET http://localhost:3001/api/auth/me \
  -b cookies.txt
```

**Logout:**
```bash
curl -X POST http://localhost:3001/api/auth/logout \
  -b cookies.txt
```

---

### 2. Dashboard Overview

```bash
curl -X GET http://localhost:3001/api/admin/overview \
  -b cookies.txt
```

---

### 3. Sections Management

**List All Sections:**
```bash
curl -X GET http://localhost:3001/api/admin/sections \
  -b cookies.txt
```

**Reorder Sections:**
```bash
curl -X POST http://localhost:3001/api/admin/sections/reorder \
  -b cookies.txt \
  -H "Content-Type: application/json" \
  -d '{"ids": ["2", "1", "3"]}'
```

**Toggle Section Active/Inactive:**
```bash
curl -X PATCH http://localhost:3001/api/admin/sections/1 \
  -b cookies.txt \
  -H "Content-Type: application/json" \
  -d '{"is_active": false}'
```

---

### 4. Content Management (Home Page)

**Get Hero Section Details:**
```bash
curl -X GET http://localhost:3001/api/admin/home/hero \
  -b cookies.txt
```

**List Hero Slides:**
```bash
curl -X GET http://localhost:3001/api/admin/home/hero/slides \
  -b cookies.txt
```

**Create New Slide:**
```bash
curl -X POST http://localhost:3001/api/admin/home/hero/slides \
  -b cookies.txt \
  -H "Content-Type: application/json" \
  -d '{
    "title": "Welcome to Our Site",
    "description": "Discover our services",
    "image_id": "123"
  }'
```

**Update Slide:**
```bash
curl -X PUT http://localhost:3001/api/admin/home/hero/slides/10 \
  -b cookies.txt \
  -H "Content-Type: application/json" \
  -d '{
    "title": "Updated Title",
    "description": "Updated description"
  }'
```

**Delete Slide:**
```bash
curl -X DELETE http://localhost:3001/api/admin/home/hero/slides/10 \
  -b cookies.txt
```

**Reorder Slides:**
```bash
curl -X POST http://localhost:3001/api/admin/home/hero/slides/reorder \
  -b cookies.txt \
  -H "Content-Type: application/json" \
  -d '{"ids": ["11", "10", "12"]}'
```

**Toggle Slide Active/Inactive:**
```bash
curl -X PATCH http://localhost:3001/api/admin/home/hero/slides/10/active \
  -b cookies.txt \
  -H "Content-Type: application/json" \
  -d '{"is_active": false}'
```

**Mark Slide as Featured:**
```bash
curl -X POST http://localhost:3001/api/admin/home/hero/slides/10/lead \
  -b cookies.txt
```

---

### 5. Other Pages Content

**Get About Page Section:**
```bash
curl -X GET http://localhost:3001/api/admin/pages/about/hero \
  -b cookies.txt
```

**Create Item in About Page:**
```bash
curl -X POST http://localhost:3001/api/admin/pages/about/hero/slides \
  -b cookies.txt \
  -H "Content-Type: application/json" \
  -d '{"title": "About Item", "description": "Description"}'
```

---

### 6. Media Management

**List Media Files:**
```bash
curl -X GET "http://localhost:3001/api/admin/media?limit=20&offset=0" \
  -b cookies.txt
```

**Search Media:**
```bash
curl -X GET "http://localhost:3001/api/admin/media?search=banner&folder=hero" \
  -b cookies.txt
```

**Upload File:**
```bash
curl -X POST http://localhost:3001/api/admin/media \
  -b cookies.txt \
  -F "file=@/path/to/image.jpg"
```

**Get File Details:**
```bash
curl -X GET http://localhost:3001/api/admin/media/123 \
  -b cookies.txt
```

**Update File Metadata:**
```bash
curl -X PUT http://localhost:3001/api/admin/media/123 \
  -b cookies.txt \
  -H "Content-Type: application/json" \
  -d '{
    "name": "hero-banner.jpg",
    "folder": "hero",
    "description": "Main hero banner image"
  }'
```

**Delete File (if not in use):**
```bash
curl -X DELETE http://localhost:3001/api/admin/media/123 \
  -b cookies.txt
```

---

### 7. Navigation Management

**List All Menus:**
```bash
curl -X GET http://localhost:3001/api/admin/navigation/menus \
  -b cookies.txt
```

**List Main Menu Items:**
```bash
curl -X GET http://localhost:3001/api/admin/navigation/main \
  -b cookies.txt
```

**Create Menu Item:**
```bash
curl -X POST http://localhost:3001/api/admin/navigation/main \
  -b cookies.txt \
  -H "Content-Type: application/json" \
  -d '{
    "label": "Services",
    "href": "/services",
    "opens_in_new_tab": false
  }'
```

**Update Menu Item:**
```bash
curl -X PUT http://localhost:3001/api/admin/navigation/items/5 \
  -b cookies.txt \
  -H "Content-Type: application/json" \
  -d '{
    "label": "Our Services",
    "href": "/our-services"
  }'
```

**Delete Menu Item:**
```bash
curl -X DELETE http://localhost:3001/api/admin/navigation/items/5 \
  -b cookies.txt
```

**Toggle Menu Item Active/Inactive:**
```bash
curl -X PATCH http://localhost:3001/api/admin/navigation/items/5/active \
  -b cookies.txt \
  -H "Content-Type: application/json" \
  -d '{"is_active": false}'
```

**Reorder Menu Items:**
```bash
curl -X POST http://localhost:3001/api/admin/navigation/main/reorder \
  -b cookies.txt \
  -H "Content-Type: application/json" \
  -d '{"ids": ["2", "1", "3", "4"]}'
```

**Move Item to Submenu (nest under item 2):**
```bash
curl -X PATCH http://localhost:3001/api/admin/navigation/items/3/parent \
  -b cookies.txt \
  -H "Content-Type: application/json" \
  -d '{"parent_id": "2"}'
```

---

### 8. SEO Management

**Get Page SEO Metadata:**
```bash
curl -X GET http://localhost:3001/api/admin/seo/about \
  -b cookies.txt
```

**Update Page SEO:**
```bash
curl -X PUT http://localhost:3001/api/admin/seo/about \
  -b cookies.txt \
  -H "Content-Type: application/json" \
  -d '{
    "page_title": "About Us - State Bank of India",
    "meta_description": "Learn about State Bank of India'"'"'s history and mission",
    "keywords": "bank, finance, india",
    "og_image": "https://cdn.example.com/about-og.jpg"
  }'
```

---

### 9. Site Settings

**Get Settings:**
```bash
curl -X GET http://localhost:3001/api/admin/settings \
  -b cookies.txt
```

**Update Settings (Admin Only):**
```bash
curl -X PUT http://localhost:3001/api/admin/settings \
  -b cookies.txt \
  -H "Content-Type: application/json" \
  -d '{
    "site_name": "State Bank of India",
    "footer_text": "Copyright © 2024"
  }'
```

---

## 📊 Database Tables Quick Reference

| Table | Purpose | Key Fields |
|-------|---------|-----------|
| admin_users | User accounts | id, username, password_hash, role |
| admin_sessions | Active sessions | id (token), admin_user_id, expires_at |
| pages | Published pages | id, slug, title, is_published |
| sections | Content sections | id, page_id, key, label, is_active |
| collection_items | Items in collections | id, section_id, collection_key, data, is_active |
| media_files | Uploaded files | id, filename, storage_path, mime_type |
| nav_menus | Navigation menus | id, key, label |
| nav_items | Menu items | id, menu_id, parent_id, label, href |
| seo_pages | SEO metadata | id, slug, page_title, meta_description |
| content_pages | Flexible pages | id, slug, title, is_published |
| content_sections | Sections in content pages | id, page_id, key, data |
| content_items | Items in content sections | id, section_id, collection_key, data |

---

## 🔄 Common Workflows

### Workflow 1: Add a New Team Member to Leadership Page

```bash
# 1. Get Leadership page team section
curl -X GET http://localhost:3001/api/admin/pages/leadership/team \
  -b cookies.txt

# 2. Create new team member item
curl -X POST http://localhost:3001/api/admin/pages/leadership/team/members \
  -b cookies.txt \
  -H "Content-Type: application/json" \
  -d '{
    "name": "John Smith",
    "title": "VP Operations",
    "bio": "John has 20 years of experience...",
    "image_id": "456"
  }'

# 3. Response includes new item id
# Item is automatically added to end of list
```

### Workflow 2: Update Main Navigation

```bash
# 1. Get current menu items
curl -X GET http://localhost:3001/api/admin/navigation/main \
  -b cookies.txt

# 2. Add new item
curl -X POST http://localhost:3001/api/admin/navigation/main \
  -b cookies.txt \
  -H "Content-Type: application/json" \
  -d '{"label": "Products", "href": "/products"}'

# 3. Create subitems
curl -X POST http://localhost:3001/api/admin/navigation/main \
  -b cookies.txt \
  -H "Content-Type: application/json" \
  -d '{"label": "Software", "href": "/products/software", "parent_id": "5"}'

# 4. Reorder items
curl -X POST http://localhost:3001/api/admin/navigation/main/reorder \
  -b cookies.txt \
  -H "Content-Type: application/json" \
  -d '{"ids": ["1", "5", "2", "3", "4"]}'
```

### Workflow 3: Upload and Use Image in Slide

```bash
# 1. Upload image
curl -X POST http://localhost:3001/api/admin/media \
  -b cookies.txt \
  -F "file=@banner.jpg"
# Response includes image id: "789"

# 2. Create slide with image
curl -X POST http://localhost:3001/api/admin/home/hero/slides \
  -b cookies.txt \
  -H "Content-Type: application/json" \
  -d '{
    "title": "Welcome",
    "description": "Welcome to our site",
    "image_id": "789"
  }'

# 3. Image is now linked in collection_items table
```

---

## 🛠️ Helpful Tips

### Cookie Management in Curl
```bash
# Save cookie from login
curl -X POST ... -c cookies.txt

# Use saved cookie in requests
curl -X GET ... -b cookies.txt

# Or manually set:
curl -X GET ... -H "Cookie: session=your-token-here"
```

### Pretty Print JSON Responses
```bash
curl -X GET http://localhost:3001/api/admin/overview -b cookies.txt | jq
```

### Save Response to File
```bash
curl -X GET http://localhost:3001/api/admin/sections \
  -b cookies.txt > sections.json
```

### Filter JSON Response
```bash
curl ... -b cookies.txt | jq '.data[].label'
```

---

## 🔐 Authentication Notes

- **Login creates HTTP-only cookie** - Automatically sent with subsequent requests
- **Cookie expires after** - Set by server (typically 24 hours)
- **Public API uses Bearer token** - Obtained from admin and provided to public clients
- **Rate limiting** - Login attempts are throttled by IP + username

---

## 📱 Response Format

All endpoints return this format:

**Success:**
```json
{
  "ok": true,
  "data": { /* actual data */ }
}
```

**Error:**
```json
{
  "ok": false,
  "error": {
    "message": "Human readable error",
    "code": "error_code",
    "fields": {
      "field_name": "Field-specific error"
    }
  }
}
```

---

## 📚 Documentation Files

1. **router.go** - Commented code showing all endpoints
2. **API_DOCUMENTATION.md** - Complete reference with all curl examples
3. **DATABASE_SCHEMA.html** - Database design and relationships
4. **DOCUMENTATION_SUMMARY.md** - Overview of all documentation
5. **QUICK_REFERENCE.md** - This file

---

**Last Updated:** January 15, 2024
**API Version:** 1.0
**Status:** Production Ready

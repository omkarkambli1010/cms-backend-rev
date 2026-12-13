// Code generated from the former cms.* stored routines; the SQL below now lives in Go.
// Each entry is the body of one routine with its parameters turned into $1, $2, ...

package db

// queries maps a routine name to the plain SQL that replaces it.
var queries = map[string]query{
	"cms.admin_user_get": {
		N:   1,
		SQL: `SELECT * FROM cms.admin_users WHERE id = $1::BIGINT`,
	},
	"cms.admin_user_get_by_email": {
		N:   1,
		SQL: `SELECT * FROM cms.admin_users WHERE lower(email) = lower(btrim($1::TEXT))`,
	},
	"cms.admin_user_get_by_username": {
		N:   1,
		SQL: `SELECT * FROM cms.admin_users WHERE username = btrim($1::TEXT)`,
	},
	"cms.admin_user_list": {
		N:   0,
		SQL: `SELECT * FROM cms.admin_users ORDER BY created_at`,
	},
	"cms.admin_user_touch_login": {
		N:   1,
		SQL: `UPDATE cms.admin_users SET last_login_at = now() WHERE id = $1::BIGINT`,
	},
	"cms.admin_user_update": {
		N: 3,
		SQL: `UPDATE cms.admin_users
     SET full_name = btrim($2::TEXT),
         role      = $3::TEXT
   WHERE id = $1::BIGINT RETURNING *`,
		Missing: "Admin user %v not found", MissingArgs: []int{0},
	},
	"cms.banner_create": {
		N: 10,
		SQL: `INSERT INTO cms.promo_banners (
    section_id, title, description, cta_label, cta_href,
    image_media_id, image_mobile_media_id, starts_at, ends_at, display_order
  )
  VALUES ($1::BIGINT, btrim($2::TEXT), coalesce($3::TEXT, ''),
          coalesce($4::TEXT, ''), nullif(btrim(coalesce($5::TEXT, '')), ''),
          $6::BIGINT, $7::BIGINT, $8::TIMESTAMPTZ, $9::TIMESTAMPTZ,
          coalesce($10::INTEGER,
                   (SELECT coalesce(max(display_order), 0) + 1
                      FROM cms.promo_banners WHERE section_id = $1::BIGINT))) RETURNING *`,
		Defaults: []any{nil, nil, "", "", nil, nil, nil, nil, nil, nil},
	},
	"cms.banner_delete": {
		N:   1,
		SQL: `WITH d AS (DELETE FROM cms.promo_banners WHERE id = $1::BIGINT RETURNING 1) SELECT EXISTS (SELECT 1 FROM d) AS deleted`,
	},
	"cms.banner_get": {
		N:   1,
		SQL: `SELECT * FROM cms.promo_banners WHERE id = $1::BIGINT`,
	},
	"cms.banner_list": {
		N: 2,
		SQL: `SELECT * FROM cms.promo_banners
   WHERE section_id = $1::BIGINT AND (NOT $2::BOOLEAN OR is_active)
   ORDER BY display_order, id`,
		Defaults: []any{nil, false},
	},
	"cms.banner_list_live": {
		N: 1,
		SQL: `SELECT * FROM cms.promo_banners
   WHERE section_id = $1::BIGINT
     AND is_active
     AND (starts_at IS NULL OR starts_at <= now())
     AND (ends_at   IS NULL OR ends_at   >  now())
   ORDER BY display_order, id`,
	},
	"cms.banner_schedule_state": {
		N: 3,
		SQL: `SELECT CASE
           WHEN NOT $1::BOOLEAN                              THEN 'disabled'
           WHEN $2::TIMESTAMPTZ IS NOT NULL AND $2::TIMESTAMPTZ > now() THEN 'scheduled'
           WHEN $3::TIMESTAMPTZ   IS NOT NULL AND $3::TIMESTAMPTZ  <= now() THEN 'expired'
           ELSE 'live'
         END`,
	},
	"cms.banner_set_active": {
		N:       2,
		SQL:     `UPDATE cms.promo_banners SET is_active = $2::BOOLEAN WHERE id = $1::BIGINT RETURNING *`,
		Missing: "Banner %v not found", MissingArgs: []int{0},
	},
	"cms.banner_update": {
		N: 9,
		SQL: `UPDATE cms.promo_banners
     SET title = btrim($2::TEXT), description = coalesce($3::TEXT, ''),
         cta_label = coalesce($4::TEXT, ''),
         cta_href = nullif(btrim(coalesce($5::TEXT, '')), ''),
         image_media_id = $6::BIGINT,
         image_mobile_media_id = $7::BIGINT,
         starts_at = $8::TIMESTAMPTZ, ends_at = $9::TIMESTAMPTZ
   WHERE id = $1::BIGINT RETURNING *`,
		Defaults: []any{nil, nil, "", "", nil, nil, nil, nil, nil},
		Missing:  "Banner %v not found", MissingArgs: []int{0},
	},
	"cms.bento_card_create": {
		N: 10,
		SQL: `INSERT INTO cms.bento_cards (
    section_id, card_key, title_lines, href,
    leverage_upto, leverage_value, leverage_label,
    art_media_id, art_secondary_media_id, display_order
  )
  VALUES (
    $1::BIGINT, btrim($2::TEXT), coalesce($3::TEXT[], '{}'),
    nullif(btrim(coalesce($4::TEXT, '')), ''),
    nullif(btrim(coalesce($5::TEXT, '')), ''),
    nullif(btrim(coalesce($6::TEXT, '')), ''),
    nullif(btrim(coalesce($7::TEXT, '')), ''),
    $8::BIGINT, $9::BIGINT,
    coalesce($10::INTEGER,
             (SELECT coalesce(max(display_order), 0) + 1
                FROM cms.bento_cards WHERE section_id = $1::BIGINT))
  ) RETURNING *`,
		Defaults: []any{nil, nil, []string{}, nil, nil, nil, nil, nil, nil, nil},
	},
	"cms.bento_card_get": {
		N:   1,
		SQL: `SELECT * FROM cms.bento_cards WHERE id = $1::BIGINT`,
	},
	"cms.bento_card_list": {
		N: 2,
		SQL: `SELECT * FROM cms.bento_cards
   WHERE section_id = $1::BIGINT AND (NOT $2::BOOLEAN OR is_active)
   ORDER BY display_order, id`,
		Defaults: []any{nil, false},
	},
	"cms.bento_card_update": {
		N: 8,
		SQL: `UPDATE cms.bento_cards
     SET title_lines            = coalesce($2::TEXT[], '{}'),
         href                   = nullif(btrim(coalesce($3::TEXT, '')), ''),
         leverage_upto          = nullif(btrim(coalesce($4::TEXT, '')), ''),
         leverage_value         = nullif(btrim(coalesce($5::TEXT, '')), ''),
         leverage_label         = nullif(btrim(coalesce($6::TEXT, '')), ''),
         art_media_id           = $7::BIGINT,
         art_secondary_media_id = $8::BIGINT
   WHERE id = $1::BIGINT RETURNING *`,
		Defaults: []any{nil, []string{}, nil, nil, nil, nil, nil, nil},
		Missing:  "Bento card %v not found", MissingArgs: []int{0},
	},
	"cms.content_block_get": {
		N: 2,
		SQL: `SELECT * FROM (SELECT s.id, coalesce(b.data, '{}'::jsonb)
    FROM cms.page_sections s
    JOIN cms.pages p ON p.id = s.page_id
    LEFT JOIN cms.content_blocks b ON b.section_id = s.id
   WHERE p.slug = btrim($1::TEXT) AND s.section_key = btrim($2::TEXT)) AS t(section_id, data)`,
	},
	"cms.content_item_delete": {
		N:   1,
		SQL: `WITH d AS (DELETE FROM cms.content_items WHERE id = $1::BIGINT RETURNING 1) SELECT EXISTS (SELECT 1 FROM d) AS deleted`,
	},
	"cms.content_item_get": {
		N:   1,
		SQL: `SELECT * FROM cms.content_items WHERE id = $1::BIGINT`,
	},
	"cms.content_item_list": {
		N: 3,
		SQL: `SELECT *
    FROM cms.content_items
   WHERE section_id = $1::BIGINT
     AND collection = $2::TEXT
     AND (NOT $3::BOOLEAN OR is_active)
   ORDER BY display_order, id`,
		Defaults: []any{nil, nil, false},
	},
	"cms.content_item_set_active": {
		N: 2,
		SQL: `UPDATE cms.content_items SET is_active = coalesce($2::BOOLEAN, FALSE)
   WHERE id = $1::BIGINT RETURNING *`,
		Missing: "Content item %v does not exist", MissingArgs: []int{0},
	},
	"cms.content_item_update": {
		N: 3,
		SQL: `UPDATE cms.content_items
     SET item_key = nullif(btrim(coalesce($2::TEXT, '')), ''),
         data     = $3::JSONB
   WHERE id = $1::BIGINT RETURNING *`,
		Missing: "Content item %v does not exist", MissingArgs: []int{0},
		CheckJSON: 3,
	},
	"cms.faq_create": {
		N: 4,
		SQL: `INSERT INTO cms.faq_items (section_id, question, answer, display_order)
  VALUES ($1::BIGINT, btrim($2::TEXT), coalesce($3::TEXT, ''),
          coalesce($4::INTEGER,
                   (SELECT coalesce(max(display_order), 0) + 1
                      FROM cms.faq_items WHERE section_id = $1::BIGINT))) RETURNING *`,
		Defaults: []any{nil, nil, "", nil},
	},
	"cms.faq_delete": {
		N:   1,
		SQL: `WITH d AS (DELETE FROM cms.faq_items WHERE id = $1::BIGINT RETURNING 1) SELECT EXISTS (SELECT 1 FROM d) AS deleted`,
	},
	"cms.faq_get": {
		N:   1,
		SQL: `SELECT * FROM cms.faq_items WHERE id = $1::BIGINT`,
	},
	"cms.faq_list": {
		N: 2,
		SQL: `SELECT * FROM cms.faq_items
   WHERE section_id = $1::BIGINT AND (NOT $2::BOOLEAN OR is_active)
   ORDER BY display_order, id`,
		Defaults: []any{nil, false},
	},
	"cms.faq_set_active": {
		N:       2,
		SQL:     `UPDATE cms.faq_items SET is_active = $2::BOOLEAN WHERE id = $1::BIGINT RETURNING *`,
		Missing: "FAQ %v not found", MissingArgs: []int{0},
	},
	"cms.faq_update": {
		N: 3,
		SQL: `UPDATE cms.faq_items SET question = btrim($2::TEXT), answer = coalesce($3::TEXT, '')
   WHERE id = $1::BIGINT RETURNING *`,
		Defaults: []any{nil, nil, ""},
		Missing:  "FAQ %v not found", MissingArgs: []int{0},
	},
	"cms.hero_get": {
		N: 1,
		SQL: `SELECT * FROM (SELECT h.id, h.section_id, h.title_lead, h.subtext_line_1, h.subtext_line_2,
         h.watermark_left, h.watermark_right, h.mockup_media_id, m.url, m.alt_text,
         h.form_name_label, h.form_name_placeholder, h.form_mobile_label,
         h.form_mobile_placeholder, h.form_mobile_help, h.form_consent_label,
         h.form_submit_label, h.form_name_label_mobile, h.form_name_placeholder_mobile,
         h.form_mobile_label_mobile, h.form_mobile_placeholder_mobile, h.updated_at
    FROM cms.hero_sections h
    JOIN cms.page_sections s ON s.id = h.section_id
    JOIN cms.pages p ON p.id = s.page_id
    LEFT JOIN cms.media_assets m ON m.id = h.mockup_media_id
   WHERE p.slug = btrim($1::TEXT)) AS t(id, section_id, title_lead, subtext_line_1, subtext_line_2, watermark_left, watermark_right, mockup_media_id, mockup_url, mockup_alt, form_name_label, form_name_placeholder, form_mobile_label, form_mobile_placeholder, form_mobile_help, form_consent_label, form_submit_label, form_name_label_mobile, form_name_placeholder_mobile, form_mobile_label_mobile, form_mobile_placeholder_mobile, updated_at)`,
	},
	"cms.hero_kpi_delete": {
		N:   1,
		SQL: `WITH d AS (DELETE FROM cms.hero_kpis WHERE id = $1::BIGINT RETURNING 1) SELECT EXISTS (SELECT 1 FROM d) AS deleted`,
	},
	"cms.hero_kpi_get": {
		N: 1,
		SQL: `SELECT * FROM (SELECT k.id, k.kpi_key, k.kind, k.value, k.label, k.icon_media_id, m.url,
         k.display_order, k.is_active
    FROM cms.hero_kpis k
    LEFT JOIN cms.media_assets m ON m.id = k.icon_media_id
   WHERE k.id = $1::BIGINT) AS t(id, kpi_key, kind, value, label, icon_media_id, icon_url, display_order, is_active)`,
	},
	"cms.hero_kpi_list": {
		N: 2,
		SQL: `SELECT * FROM (SELECT k.id, k.kpi_key, k.kind, k.value, k.label, k.icon_media_id, m.url,
         k.display_order, k.is_active
    FROM cms.hero_kpis k
    LEFT JOIN cms.media_assets m ON m.id = k.icon_media_id
   WHERE k.hero_id = $1::BIGINT AND (NOT $2::BOOLEAN OR k.is_active)
   ORDER BY k.display_order, k.id) AS t(id, kpi_key, kind, value, label, icon_media_id, icon_url, display_order, is_active)`,
		Defaults: []any{nil, false},
	},
	"cms.hero_kpi_set_active": {
		N:       2,
		SQL:     `UPDATE cms.hero_kpis SET is_active = $2::BOOLEAN WHERE id = $1::BIGINT RETURNING *`,
		Missing: "Hero KPI %v not found", MissingArgs: []int{0},
	},
	"cms.hero_kpi_update": {
		N: 4,
		SQL: `UPDATE cms.hero_kpis
     SET value         = nullif(btrim(coalesce($2::TEXT, '')), ''),
         label         = btrim($3::TEXT),
         icon_media_id = $4::BIGINT
   WHERE id = $1::BIGINT RETURNING *`,
		Missing: "Hero KPI %v not found", MissingArgs: []int{0},
	},
	"cms.hero_line_delete": {
		N:   1,
		SQL: `WITH d AS (DELETE FROM cms.hero_rotating_lines WHERE id = $1::BIGINT RETURNING 1) SELECT EXISTS (SELECT 1 FROM d) AS deleted`,
	},
	"cms.hero_line_get": {
		N:   1,
		SQL: `SELECT * FROM cms.hero_rotating_lines WHERE id = $1::BIGINT`,
	},
	"cms.hero_line_list": {
		N: 2,
		SQL: `SELECT * FROM cms.hero_rotating_lines
   WHERE hero_id = $1::BIGINT AND (NOT $2::BOOLEAN OR is_active)
   ORDER BY display_order, id`,
		Defaults: []any{nil, false},
	},
	"cms.hero_line_set_active": {
		N:       2,
		SQL:     `UPDATE cms.hero_rotating_lines SET is_active = $2::BOOLEAN WHERE id = $1::BIGINT RETURNING *`,
		Missing: "Hero line %v not found", MissingArgs: []int{0},
	},
	"cms.hero_line_update": {
		N: 3,
		SQL: `UPDATE cms.hero_rotating_lines
     SET line_1 = btrim($2::TEXT), line_2 = coalesce($3::TEXT, '')
   WHERE id = $1::BIGINT RETURNING *`,
		Missing: "Hero line %v not found", MissingArgs: []int{0},
	},
	"cms.hero_update": {
		N: 18,
		SQL: `UPDATE cms.hero_sections
     SET title_lead                     = coalesce($2::TEXT, ''),
         subtext_line_1                 = coalesce($3::TEXT, ''),
         subtext_line_2                 = coalesce($4::TEXT, ''),
         watermark_left                 = coalesce($5::TEXT, ''),
         watermark_right                = coalesce($6::TEXT, ''),
         mockup_media_id                = $7::BIGINT,
         form_name_label                = coalesce($8::TEXT, ''),
         form_name_placeholder          = coalesce($9::TEXT, ''),
         form_mobile_label              = coalesce($10::TEXT, ''),
         form_mobile_placeholder        = coalesce($11::TEXT, ''),
         form_mobile_help               = coalesce($12::TEXT, ''),
         form_consent_label             = coalesce($13::TEXT, ''),
         form_submit_label              = coalesce($14::TEXT, ''),
         form_name_label_mobile         = coalesce($15::TEXT, ''),
         form_name_placeholder_mobile   = coalesce($16::TEXT, ''),
         form_mobile_label_mobile       = coalesce($17::TEXT, ''),
         form_mobile_placeholder_mobile = coalesce($18::TEXT, '')
   WHERE id = $1::BIGINT RETURNING *`,
		Missing: "Hero %v not found", MissingArgs: []int{0},
	},
	"cms.ipo_create": {
		N: 17,
		SQL: `INSERT INTO cms.ipo_items (
    tab_id, name, status, date_range, price_band, issue_size,
    min_investment, min_investment_unit, listing_note, listing_date,
    closing_note, closing_date, apply_label, know_more_label,
    apply_href, know_more_href, display_order
  )
  VALUES (
    $1::BIGINT, btrim($2::TEXT), coalesce($3::TEXT, ''), coalesce($4::TEXT, ''),
    coalesce($5::TEXT, ''), coalesce($6::TEXT, ''),
    coalesce($7::TEXT, ''), coalesce($8::TEXT, ''),
    coalesce($9::TEXT, ''), coalesce($10::TEXT, ''),
    coalesce($11::TEXT, ''), coalesce($12::TEXT, ''),
    coalesce(nullif(btrim($13::TEXT), ''), 'Apply'),
    coalesce(nullif(btrim($14::TEXT), ''), 'Know More'),
    nullif(btrim(coalesce($15::TEXT, '')), ''),
    nullif(btrim(coalesce($16::TEXT, '')), ''),
    coalesce($17::INTEGER,
             (SELECT coalesce(max(display_order), 0) + 1
                FROM cms.ipo_items WHERE tab_id = $1::BIGINT))
  ) RETURNING *`,
		Defaults: []any{nil, nil, "", "", "", "", "", "", "", "", "", "", "Apply", "Know More", nil, nil, nil},
	},
	"cms.ipo_delete": {
		N:   1,
		SQL: `WITH d AS (DELETE FROM cms.ipo_items WHERE id = $1::BIGINT RETURNING 1) SELECT EXISTS (SELECT 1 FROM d) AS deleted`,
	},
	"cms.ipo_get": {
		N:   1,
		SQL: `SELECT * FROM cms.ipo_items WHERE id = $1::BIGINT`,
	},
	"cms.ipo_list": {
		N: 2,
		SQL: `SELECT * FROM cms.ipo_items
   WHERE tab_id = $1::BIGINT AND (NOT $2::BOOLEAN OR is_active)
   ORDER BY display_order, id`,
		Defaults: []any{nil, false},
	},
	"cms.ipo_set_active": {
		N:       2,
		SQL:     `UPDATE cms.ipo_items SET is_active = $2::BOOLEAN WHERE id = $1::BIGINT RETURNING *`,
		Missing: "IPO %v not found", MissingArgs: []int{0},
	},
	"cms.ipo_update": {
		N: 16,
		SQL: `UPDATE cms.ipo_items
     SET name = btrim($2::TEXT), status = coalesce($3::TEXT, ''),
         date_range = coalesce($4::TEXT, ''), price_band = coalesce($5::TEXT, ''),
         issue_size = coalesce($6::TEXT, ''),
         min_investment = coalesce($7::TEXT, ''),
         min_investment_unit = coalesce($8::TEXT, ''),
         listing_note = coalesce($9::TEXT, ''),
         listing_date = coalesce($10::TEXT, ''),
         closing_note = coalesce($11::TEXT, ''),
         closing_date = coalesce($12::TEXT, ''),
         apply_label = coalesce(nullif(btrim($13::TEXT), ''), 'Apply'),
         know_more_label = coalesce(nullif(btrim($14::TEXT), ''), 'Know More'),
         apply_href = nullif(btrim(coalesce($15::TEXT, '')), ''),
         know_more_href = nullif(btrim(coalesce($16::TEXT, '')), '')
   WHERE id = $1::BIGINT RETURNING *`,
		Defaults: []any{nil, nil, "", "", "", "", "", "", "", "", "", "", "Apply", "Know More", nil, nil},
		Missing:  "IPO %v not found", MissingArgs: []int{0},
	},
	"cms.legal_create": {
		N: 4,
		SQL: `INSERT INTO cms.legal_content (content_key, name, body, display_order)
  VALUES (btrim($1::TEXT), btrim($2::TEXT), coalesce($3::TEXT, ''),
          coalesce($4::INTEGER, (SELECT coalesce(max(display_order), 0) + 1 FROM cms.legal_content)))
  ON CONFLICT (content_key) DO UPDATE
     SET name = EXCLUDED.name, body = EXCLUDED.body, display_order = EXCLUDED.display_order RETURNING *`,
		Defaults: []any{nil, nil, "", nil},
	},
	"cms.legal_delete": {
		N:   1,
		SQL: `WITH d AS (DELETE FROM cms.legal_content WHERE id = $1::BIGINT RETURNING 1) SELECT EXISTS (SELECT 1 FROM d) AS deleted`,
	},
	"cms.legal_get": {
		N:   1,
		SQL: `SELECT * FROM cms.legal_content WHERE id = $1::BIGINT`,
	},
	"cms.legal_list": {
		N: 1,
		SQL: `SELECT * FROM cms.legal_content
   WHERE (NOT $1::BOOLEAN OR is_active) ORDER BY display_order, id`,
		Defaults: []any{false},
	},
	"cms.legal_set_active": {
		N:       2,
		SQL:     `UPDATE cms.legal_content SET is_active = $2::BOOLEAN WHERE id = $1::BIGINT RETURNING *`,
		Missing: "Legal block %v not found", MissingArgs: []int{0},
	},
	"cms.legal_update": {
		N: 3,
		SQL: `UPDATE cms.legal_content SET name = btrim($2::TEXT), body = coalesce($3::TEXT, '')
   WHERE id = $1::BIGINT RETURNING *`,
		Defaults: []any{nil, nil, ""},
		Missing:  "Legal block %v not found", MissingArgs: []int{0},
	},
	"cms.lesson_create": {
		N: 7,
		SQL: `INSERT INTO cms.lessons (tab_id, title, duration, published_on, href, thumbnail_media_id, display_order)
  VALUES ($1::BIGINT, btrim($2::TEXT), coalesce($3::TEXT, ''), $4::DATE,
          nullif(btrim(coalesce($5::TEXT, '')), ''), $6::BIGINT,
          coalesce($7::INTEGER,
                   (SELECT coalesce(max(display_order), 0) + 1
                      FROM cms.lessons WHERE tab_id = $1::BIGINT))) RETURNING *`,
		Defaults: []any{nil, nil, "", nil, nil, nil, nil},
	},
	"cms.lesson_delete": {
		N:   1,
		SQL: `WITH d AS (DELETE FROM cms.lessons WHERE id = $1::BIGINT RETURNING 1) SELECT EXISTS (SELECT 1 FROM d) AS deleted`,
	},
	"cms.lesson_get": {
		N:   1,
		SQL: `SELECT * FROM cms.lessons WHERE id = $1::BIGINT`,
	},
	"cms.lesson_list": {
		N: 2,
		SQL: `SELECT * FROM cms.lessons
   WHERE tab_id = $1::BIGINT AND (NOT $2::BOOLEAN OR is_active)
   ORDER BY display_order, id`,
		Defaults: []any{nil, false},
	},
	"cms.lesson_set_active": {
		N:       2,
		SQL:     `UPDATE cms.lessons SET is_active = $2::BOOLEAN WHERE id = $1::BIGINT RETURNING *`,
		Missing: "Lesson %v not found", MissingArgs: []int{0},
	},
	"cms.lesson_update": {
		N: 6,
		SQL: `UPDATE cms.lessons
     SET title = btrim($2::TEXT), duration = coalesce($3::TEXT, ''),
         published_on = $4::DATE, href = nullif(btrim(coalesce($5::TEXT, '')), ''),
         thumbnail_media_id = $6::BIGINT
   WHERE id = $1::BIGINT RETURNING *`,
		Defaults: []any{nil, nil, "", nil, nil, nil},
		Missing:  "Lesson %v not found", MissingArgs: []int{0},
	},
	"cms.media_create": {
		N: 10,
		SQL: `INSERT INTO cms.media_assets (
    url, file_name, mime_type, alt_text, title, byte_size, width, height, folder, uploaded_by
  )
  VALUES (
    btrim($1::TEXT), btrim($2::TEXT), btrim($3::TEXT), coalesce($4::TEXT, ''),
    $5::TEXT, $6::BIGINT, $7::INTEGER, $8::INTEGER, coalesce(nullif(btrim($9::TEXT), ''), 'general'),
    $10::BIGINT
  )
  
  
  ON CONFLICT (url) DO UPDATE
     SET file_name = EXCLUDED.file_name,
         mime_type = EXCLUDED.mime_type,
         alt_text  = EXCLUDED.alt_text,
         title     = EXCLUDED.title,
         byte_size = EXCLUDED.byte_size,
         width     = EXCLUDED.width,
         height    = EXCLUDED.height,
         folder    = EXCLUDED.folder RETURNING *`,
		Defaults: []any{nil, nil, nil, "", nil, nil, nil, nil, "general", nil},
	},
	"cms.media_get": {
		N:   1,
		SQL: `SELECT * FROM cms.media_assets WHERE id = $1::BIGINT`,
	},
	"cms.media_list": {
		N: 5,
		SQL: `SELECT * FROM (WITH filtered AS (
    SELECT m.*
      FROM cms.media_assets m
     WHERE ($1::TEXT IS NULL OR btrim($1::TEXT) = ''
            OR m.file_name ILIKE '%' || btrim($1::TEXT) || '%'
            OR m.alt_text  ILIKE '%' || btrim($1::TEXT) || '%'
            OR m.url       ILIKE '%' || btrim($1::TEXT) || '%')
       AND ($2::TEXT IS NULL OR btrim($2::TEXT) = '' OR m.folder = $2::TEXT)
       AND (NOT $3::BOOLEAN OR m.is_active)
  )
  SELECT f.id, f.url, f.file_name, f.alt_text, f.title, f.mime_type, f.byte_size,
         f.width, f.height, f.folder, f.is_active, f.created_at, f.updated_at,
         count(*) OVER () AS total_count
    FROM filtered f
   ORDER BY f.created_at DESC
   LIMIT greatest($4::INTEGER, 1) OFFSET greatest($5::INTEGER, 0)) AS t(id, url, file_name, alt_text, title, mime_type, byte_size, width, height, folder, is_active, created_at, updated_at, total_count)`,
		Defaults: []any{nil, nil, false, 50, 0},
	},
	"cms.media_set_active": {
		N:       2,
		SQL:     `UPDATE cms.media_assets SET is_active = $2::BOOLEAN WHERE id = $1::BIGINT RETURNING *`,
		Missing: "Media asset %v not found", MissingArgs: []int{0},
	},
	"cms.media_update": {
		N: 4,
		SQL: `UPDATE cms.media_assets
     SET alt_text = coalesce($2::TEXT, ''),
         title    = $3::TEXT,
         folder   = coalesce(nullif(btrim($4::TEXT), ''), 'general')
   WHERE id = $1::BIGINT RETURNING *`,
		Missing: "Media asset %v not found", MissingArgs: []int{0},
	},
	"cms.media_usage": {
		N: 1,
		SQL: `SELECT * FROM (SELECT * FROM (
    SELECT 'Site settings'::TEXT, count(*) FROM cms.site_settings
     WHERE logo_media_id = $1::BIGINT OR footer_logo_media_id = $1::BIGINT
    UNION ALL
    SELECT 'SEO — Open Graph image', count(*) FROM cms.seo_metadata
     WHERE og_image_media_id = $1::BIGINT
    UNION ALL
    SELECT 'Navigation icons', count(*) FROM cms.navigation_items
     WHERE icon_media_id = $1::BIGINT
    UNION ALL
    SELECT 'Hero mockup', count(*) FROM cms.hero_sections WHERE mockup_media_id = $1::BIGINT
    UNION ALL
    SELECT 'Hero KPI icons', count(*) FROM cms.hero_kpis WHERE icon_media_id = $1::BIGINT
    UNION ALL
    SELECT 'Section images and backgrounds', count(*) FROM cms.section_blocks
     WHERE image_media_id = $1::BIGINT OR image_mobile_media_id = $1::BIGINT
        OR background_media_id = $1::BIGINT OR background_mobile_media_id = $1::BIGINT
    UNION ALL
    SELECT 'Statistics icons', count(*) FROM cms.stat_items WHERE icon_media_id = $1::BIGINT
    UNION ALL
    SELECT 'Bento card artwork', count(*) FROM cms.bento_cards
     WHERE art_media_id = $1::BIGINT OR art_secondary_media_id = $1::BIGINT
    UNION ALL
    SELECT 'Offering card artwork', count(*) FROM cms.offering_cards
     WHERE art_media_id = $1::BIGINT OR art_mobile_media_id = $1::BIGINT
    UNION ALL
    SELECT 'Purpose card artwork', count(*) FROM cms.purpose_cards WHERE art_media_id = $1::BIGINT
    UNION ALL
    SELECT 'Platform panels', count(*) FROM cms.platform_panels WHERE media_id = $1::BIGINT
    UNION ALL
    SELECT 'Research covers', count(*) FROM cms.research_reports WHERE cover_media_id = $1::BIGINT
    UNION ALL
    SELECT 'News images', count(*) FROM cms.news_items WHERE image_media_id = $1::BIGINT
    UNION ALL
    SELECT 'Lesson thumbnails', count(*) FROM cms.lessons WHERE thumbnail_media_id = $1::BIGINT
    UNION ALL
    SELECT 'Pricing plan icons', count(*) FROM cms.pricing_plans WHERE icon_media_id = $1::BIGINT
    UNION ALL
    SELECT 'Promotional banners', count(*) FROM cms.promo_banners
     WHERE image_media_id = $1::BIGINT OR image_mobile_media_id = $1::BIGINT
    UNION ALL
    SELECT 'Inner-page content images', count(*)
      FROM (
        SELECT data FROM cms.content_blocks
        UNION ALL
        SELECT data FROM cms.content_items
      ) AS c
     WHERE EXISTS (
       SELECT 1 FROM jsonb_each(c.data) AS e
        WHERE right(e.key, 6) = '_media' AND (e.value #>> '{}') = $1::BIGINT::TEXT
     )
  ) AS usage(location, uses)
   WHERE usage.uses > 0
   ORDER BY usage.uses DESC, usage.location) AS t(location, uses)`,
	},
	"cms.nav_item_delete": {
		N:   1,
		SQL: `WITH d AS (DELETE FROM cms.navigation_items WHERE id = $1::BIGINT RETURNING 1) SELECT EXISTS (SELECT 1 FROM d) AS deleted`,
	},
	"cms.nav_item_get": {
		N:   1,
		SQL: `SELECT * FROM cms.navigation_items WHERE id = $1::BIGINT`,
	},
	"cms.nav_item_list": {
		N: 2,
		SQL: `SELECT * FROM (SELECT i.id, mn.menu_key, i.parent_id, i.label, i.href, i.icon_media_id, md.url,
         i.opens_in_new_tab, i.display_order, i.is_active, i.updated_at
    FROM cms.navigation_items i
    JOIN cms.navigation_menus mn ON mn.id = i.menu_id
    LEFT JOIN cms.media_assets md ON md.id = i.icon_media_id
   WHERE mn.menu_key = btrim($1::TEXT)
     AND (NOT $2::BOOLEAN OR i.is_active)
   ORDER BY i.display_order, i.id) AS t(id, menu_key, parent_id, label, href, icon_media_id, icon_url, opens_in_new_tab, display_order, is_active, updated_at)`,
		Defaults: []any{nil, false},
	},
	"cms.nav_item_set_active": {
		N:       2,
		SQL:     `UPDATE cms.navigation_items SET is_active = $2::BOOLEAN WHERE id = $1::BIGINT RETURNING *`,
		Missing: "Navigation item %v not found", MissingArgs: []int{0},
	},
	"cms.nav_item_update": {
		N: 5,
		SQL: `UPDATE cms.navigation_items
     SET label            = btrim($2::TEXT),
         href             = coalesce(nullif(btrim($3::TEXT), ''), '#'),
         icon_media_id    = $4::BIGINT,
         opens_in_new_tab = $5::BOOLEAN
   WHERE id = $1::BIGINT RETURNING *`,
		Defaults: []any{nil, nil, nil, nil, false},
		Missing:  "Navigation item %v not found", MissingArgs: []int{0},
	},
	"cms.nav_menu_list": {
		N:   0,
		SQL: `SELECT * FROM cms.navigation_menus ORDER BY location, id`,
	},
	"cms.news_delete": {
		N:   1,
		SQL: `WITH d AS (DELETE FROM cms.news_items WHERE id = $1::BIGINT RETURNING 1) SELECT EXISTS (SELECT 1 FROM d) AS deleted`,
	},
	"cms.news_get": {
		N:   1,
		SQL: `SELECT * FROM cms.news_items WHERE id = $1::BIGINT`,
	},
	"cms.news_list": {
		N: 2,
		SQL: `SELECT * FROM cms.news_items
   WHERE section_id = $1::BIGINT AND (NOT $2::BOOLEAN OR is_active)
   ORDER BY display_order, id`,
		Defaults: []any{nil, false},
	},
	"cms.news_set_active": {
		N:       2,
		SQL:     `UPDATE cms.news_items SET is_active = $2::BOOLEAN WHERE id = $1::BIGINT RETURNING *`,
		Missing: "News item %v not found", MissingArgs: []int{0},
	},
	"cms.news_update": {
		N: 5,
		SQL: `UPDATE cms.news_items
     SET title = btrim($2::TEXT), published_label = coalesce($3::TEXT, ''),
         href = nullif(btrim(coalesce($4::TEXT, '')), ''), image_media_id = $5::BIGINT
   WHERE id = $1::BIGINT RETURNING *`,
		Defaults: []any{nil, nil, "", nil, nil},
		Missing:  "News item %v not found", MissingArgs: []int{0},
	},
	"cms.offering_create": {
		N: 14,
		SQL: `INSERT INTO cms.offering_cards (
    tab_id, slug, title, lede, highlight_lead, highlight,
    cta_label, cta_label_mobile, cta_href, mobile_order,
    art_media_id, art_mobile_media_id, display_order, cta_new_tab
  )
  VALUES (
    $1::BIGINT, btrim($2::TEXT), btrim($3::TEXT), coalesce($4::TEXT, ''),
    coalesce($5::TEXT, ''), coalesce($6::TEXT, ''),
    coalesce($7::TEXT, ''), coalesce($8::TEXT, ''),
    nullif(btrim(coalesce($9::TEXT, '')), ''), coalesce($10::INTEGER, 0),
    $11::BIGINT, $12::BIGINT,
    coalesce($13::INTEGER,
             (SELECT coalesce(max(display_order), 0) + 1
                FROM cms.offering_cards WHERE tab_id = $1::BIGINT)),
    coalesce($14::BOOLEAN, FALSE)
  ) RETURNING *`,
		Defaults: []any{nil, nil, nil, "", "", "", "", "", nil, 0, nil, nil, nil, false},
	},
	"cms.offering_delete": {
		N:   1,
		SQL: `WITH d AS (DELETE FROM cms.offering_cards WHERE id = $1::BIGINT RETURNING 1) SELECT EXISTS (SELECT 1 FROM d) AS deleted`,
	},
	"cms.offering_get": {
		N:   1,
		SQL: `SELECT * FROM cms.offering_cards WHERE id = $1::BIGINT`,
	},
	"cms.offering_list": {
		N: 2,
		SQL: `SELECT * FROM cms.offering_cards
   WHERE tab_id = $1::BIGINT AND (NOT $2::BOOLEAN OR is_active)
   ORDER BY display_order, id`,
		Defaults: []any{nil, false},
	},
	"cms.offering_set_active": {
		N:       2,
		SQL:     `UPDATE cms.offering_cards SET is_active = $2::BOOLEAN WHERE id = $1::BIGINT RETURNING *`,
		Missing: "Offering card %v not found", MissingArgs: []int{0},
	},
	"cms.offering_update": {
		N: 12,
		SQL: `UPDATE cms.offering_cards
     SET title = btrim($2::TEXT), lede = coalesce($3::TEXT, ''),
         highlight_lead = coalesce($4::TEXT, ''),
         highlight = coalesce($5::TEXT, ''),
         cta_label = coalesce($6::TEXT, ''),
         cta_label_mobile = coalesce($7::TEXT, ''),
         cta_href = nullif(btrim(coalesce($8::TEXT, '')), ''),
         mobile_order = coalesce($9::INTEGER, 0),
         art_media_id = $10::BIGINT,
         art_mobile_media_id = $11::BIGINT,
         cta_new_tab = coalesce($12::BOOLEAN, FALSE)
   WHERE id = $1::BIGINT RETURNING *`,
		Defaults: []any{nil, nil, "", "", "", "", "", nil, 0, nil, nil, false},
		Missing:  "Offering card %v not found", MissingArgs: []int{0},
	},
	"cms.overview_counts": {
		N: 0,
		SQL: `SELECT * FROM (SELECT 'Sections'::TEXT, count(*), count(*) FILTER (WHERE NOT is_active)
    FROM cms.page_sections WHERE id IN (SELECT s.id FROM cms.page_sections s JOIN cms.pages p ON p.id = s.page_id WHERE btrim(p.slug) <> 'sector' AND s.section_key NOT IN ('market-pulse', 'ipos', 'pricing', 'sticky-nudge'))
  UNION ALL
  SELECT 'Media assets', count(*), count(*) FILTER (WHERE NOT is_active)
    FROM cms.media_assets
  UNION ALL
  SELECT 'Navigation links', count(*), count(*) FILTER (WHERE NOT is_active)
    FROM cms.navigation_items
  UNION ALL
  SELECT 'Administrators', count(*), count(*) FILTER (WHERE NOT is_active)
    FROM cms.admin_users
  UNION ALL
  
  
  
  SELECT 'Offering cards', count(*), count(*) FILTER (WHERE NOT is_active)
    FROM cms.offering_cards
  UNION ALL
  SELECT 'Research reports', count(*), count(*) FILTER (WHERE NOT r.is_active)
    FROM cms.research_reports r
    JOIN cms.section_tabs t ON t.id = r.tab_id
   WHERE t.section_id IN (SELECT s.id FROM cms.page_sections s JOIN cms.pages p ON p.id = s.page_id WHERE btrim(p.slug) <> 'sector' AND s.section_key NOT IN ('market-pulse', 'ipos', 'pricing', 'sticky-nudge'))
  UNION ALL
  SELECT 'Lessons', count(*), count(*) FILTER (WHERE NOT is_active) FROM cms.lessons
  UNION ALL
  SELECT 'News stories', count(*), count(*) FILTER (WHERE NOT is_active) FROM cms.news_items
  UNION ALL
  SELECT 'Testimonials', count(*), count(*) FILTER (WHERE NOT is_active) FROM cms.testimonials
  UNION ALL
  SELECT 'Pricing plans', count(*), count(*) FILTER (WHERE NOT is_active) FROM cms.pricing_plans
  UNION ALL
  SELECT 'FAQs', count(*), count(*) FILTER (WHERE NOT is_active)
    FROM cms.faq_items WHERE section_id IN (SELECT s.id FROM cms.page_sections s JOIN cms.pages p ON p.id = s.page_id WHERE btrim(p.slug) <> 'sector' AND s.section_key NOT IN ('market-pulse', 'ipos', 'pricing', 'sticky-nudge'))
  UNION ALL
  SELECT 'Promotional banners', count(*), count(*) FILTER (WHERE NOT is_active)
    FROM cms.promo_banners WHERE section_id IN (SELECT s.id FROM cms.page_sections s JOIN cms.pages p ON p.id = s.page_id WHERE btrim(p.slug) <> 'sector' AND s.section_key NOT IN ('market-pulse', 'ipos', 'pricing', 'sticky-nudge'))) AS t(label, total, inactive)`,
	},
	"cms.page_get_by_slug": {
		N:   1,
		SQL: `SELECT * FROM cms.pages WHERE slug = btrim($1::TEXT)`,
	},
	"cms.page_list": {
		N:   0,
		SQL: `SELECT * FROM cms.pages ORDER BY id`,
	},
	"cms.plan_create": {
		N: 9,
		SQL: `INSERT INTO cms.pricing_plans (section_id, name, price, price_note, accent, cta_label, cta_href, icon_media_id, display_order)
  VALUES ($1::BIGINT, btrim($2::TEXT), coalesce($3::TEXT, ''), coalesce($4::TEXT, ''),
          coalesce(nullif(btrim($5::TEXT), ''), 'suvidha'), coalesce($6::TEXT, ''),
          nullif(btrim(coalesce($7::TEXT, '')), ''), $8::BIGINT,
          coalesce($9::INTEGER,
                   (SELECT coalesce(max(display_order), 0) + 1
                      FROM cms.pricing_plans WHERE section_id = $1::BIGINT))) RETURNING *`,
		Defaults: []any{nil, nil, "", "", "suvidha", "", nil, nil, nil},
	},
	"cms.plan_delete": {
		N:   1,
		SQL: `WITH d AS (DELETE FROM cms.pricing_plans WHERE id = $1::BIGINT RETURNING 1) SELECT EXISTS (SELECT 1 FROM d) AS deleted`,
	},
	"cms.plan_feature_create": {
		N: 3,
		SQL: `INSERT INTO cms.pricing_plan_features (plan_id, text, display_order)
  VALUES ($1::BIGINT, btrim($2::TEXT),
          coalesce($3::INTEGER,
                   (SELECT coalesce(max(display_order), 0) + 1
                      FROM cms.pricing_plan_features WHERE plan_id = $1::BIGINT))) RETURNING *`,
	},
	"cms.plan_feature_delete": {
		N:   1,
		SQL: `WITH d AS (DELETE FROM cms.pricing_plan_features WHERE id = $1::BIGINT RETURNING 1) SELECT EXISTS (SELECT 1 FROM d) AS deleted`,
	},
	"cms.plan_feature_get": {
		N:   1,
		SQL: `SELECT * FROM cms.pricing_plan_features WHERE id = $1::BIGINT`,
	},
	"cms.plan_feature_list": {
		N: 2,
		SQL: `SELECT * FROM cms.pricing_plan_features
   WHERE plan_id = $1::BIGINT AND (NOT $2::BOOLEAN OR is_active)
   ORDER BY display_order, id`,
		Defaults: []any{nil, false},
	},
	"cms.plan_feature_set_active": {
		N:       2,
		SQL:     `UPDATE cms.pricing_plan_features SET is_active = $2::BOOLEAN WHERE id = $1::BIGINT RETURNING *`,
		Missing: "Plan feature %v not found", MissingArgs: []int{0},
	},
	"cms.plan_feature_update": {
		N:       2,
		SQL:     `UPDATE cms.pricing_plan_features SET text = btrim($2::TEXT) WHERE id = $1::BIGINT RETURNING *`,
		Missing: "Plan feature %v not found", MissingArgs: []int{0},
	},
	"cms.plan_get": {
		N:   1,
		SQL: `SELECT * FROM cms.pricing_plans WHERE id = $1::BIGINT`,
	},
	"cms.plan_list": {
		N: 2,
		SQL: `SELECT * FROM cms.pricing_plans
   WHERE section_id = $1::BIGINT AND (NOT $2::BOOLEAN OR is_active)
   ORDER BY display_order, id`,
		Defaults: []any{nil, false},
	},
	"cms.plan_set_active": {
		N:       2,
		SQL:     `UPDATE cms.pricing_plans SET is_active = $2::BOOLEAN WHERE id = $1::BIGINT RETURNING *`,
		Missing: "Plan %v not found", MissingArgs: []int{0},
	},
	"cms.plan_update": {
		N: 8,
		SQL: `UPDATE cms.pricing_plans
     SET name = btrim($2::TEXT), price = coalesce($3::TEXT, ''),
         price_note = coalesce($4::TEXT, ''),
         accent = coalesce(nullif(btrim($5::TEXT), ''), 'suvidha'),
         cta_label = coalesce($6::TEXT, ''),
         cta_href = nullif(btrim(coalesce($7::TEXT, '')), ''),
         icon_media_id = $8::BIGINT
   WHERE id = $1::BIGINT RETURNING *`,
		Defaults: []any{nil, nil, "", "", "suvidha", "", nil, nil},
		Missing:  "Plan %v not found", MissingArgs: []int{0},
	},
	"cms.platform_panel_create": {
		N: 4,
		SQL: `INSERT INTO cms.platform_panels (tab_id, media_id, step_index, display_order)
  VALUES ($1::BIGINT, $2::BIGINT, coalesce($3::INTEGER, 0),
          coalesce($4::INTEGER, coalesce($3::INTEGER, 0) + 1))
  ON CONFLICT (tab_id, step_index) DO UPDATE
     SET media_id = EXCLUDED.media_id, display_order = EXCLUDED.display_order RETURNING *`,
		Defaults: []any{nil, nil, 0, nil},
	},
	"cms.platform_panel_delete": {
		N:   1,
		SQL: `WITH d AS (DELETE FROM cms.platform_panels WHERE id = $1::BIGINT RETURNING 1) SELECT EXISTS (SELECT 1 FROM d) AS deleted`,
	},
	"cms.platform_panel_get": {
		N:   1,
		SQL: `SELECT * FROM cms.platform_panels WHERE id = $1::BIGINT`,
	},
	"cms.platform_panel_list": {
		N: 2,
		SQL: `SELECT * FROM cms.platform_panels
   WHERE tab_id = $1::BIGINT AND (NOT $2::BOOLEAN OR is_active)
   ORDER BY display_order, step_index, id`,
		Defaults: []any{nil, false},
	},
	"cms.platform_panel_set_active": {
		N:       2,
		SQL:     `UPDATE cms.platform_panels SET is_active = $2::BOOLEAN WHERE id = $1::BIGINT RETURNING *`,
		Missing: "Platform panel %v not found", MissingArgs: []int{0},
	},
	"cms.platform_panel_update": {
		N: 3,
		SQL: `UPDATE cms.platform_panels
     SET media_id = $2::BIGINT, step_index = coalesce($3::INTEGER, step_index)
   WHERE id = $1::BIGINT RETURNING *`,
		Missing: "Platform panel %v not found", MissingArgs: []int{0},
	},
	"cms.platform_step_create": {
		N: 4,
		SQL: `INSERT INTO cms.platform_steps (tab_id, title, body, display_order)
  VALUES ($1::BIGINT, btrim($2::TEXT), coalesce($3::TEXT, ''),
          coalesce($4::INTEGER,
                   (SELECT coalesce(max(display_order), 0) + 1
                      FROM cms.platform_steps WHERE tab_id = $1::BIGINT))) RETURNING *`,
		Defaults: []any{nil, nil, "", nil},
	},
	"cms.platform_step_delete": {
		N:   1,
		SQL: `WITH d AS (DELETE FROM cms.platform_steps WHERE id = $1::BIGINT RETURNING 1) SELECT EXISTS (SELECT 1 FROM d) AS deleted`,
	},
	"cms.platform_step_get": {
		N:   1,
		SQL: `SELECT * FROM cms.platform_steps WHERE id = $1::BIGINT`,
	},
	"cms.platform_step_list": {
		N: 2,
		SQL: `SELECT * FROM cms.platform_steps
   WHERE tab_id = $1::BIGINT AND (NOT $2::BOOLEAN OR is_active)
   ORDER BY display_order, id`,
		Defaults: []any{nil, false},
	},
	"cms.platform_step_set_active": {
		N:       2,
		SQL:     `UPDATE cms.platform_steps SET is_active = $2::BOOLEAN WHERE id = $1::BIGINT RETURNING *`,
		Missing: "Platform step %v not found", MissingArgs: []int{0},
	},
	"cms.platform_step_update": {
		N: 3,
		SQL: `UPDATE cms.platform_steps SET title = btrim($2::TEXT), body = coalesce($3::TEXT, '')
   WHERE id = $1::BIGINT RETURNING *`,
		Defaults: []any{nil, nil, ""},
		Missing:  "Platform step %v not found", MissingArgs: []int{0},
	},
	"cms.purpose_card_create": {
		N: 9,
		SQL: `INSERT INTO cms.purpose_cards (section_id, slug, title, lede, cta_label, cta_href, art_media_id, display_order, cta_new_tab)
  VALUES (
    $1::BIGINT, btrim($2::TEXT), btrim($3::TEXT), coalesce($4::TEXT, ''),
    coalesce($5::TEXT, ''), nullif(btrim(coalesce($6::TEXT, '')), ''), $7::BIGINT,
    coalesce($8::INTEGER,
             (SELECT coalesce(max(display_order), 0) + 1
                FROM cms.purpose_cards WHERE section_id = $1::BIGINT)),
    coalesce($9::BOOLEAN, FALSE)
  ) RETURNING *`,
		Defaults: []any{nil, nil, nil, "", "", nil, nil, nil, false},
	},
	"cms.purpose_card_delete": {
		N:   1,
		SQL: `WITH d AS (DELETE FROM cms.purpose_cards WHERE id = $1::BIGINT RETURNING 1) SELECT EXISTS (SELECT 1 FROM d) AS deleted`,
	},
	"cms.purpose_card_get": {
		N:   1,
		SQL: `SELECT * FROM cms.purpose_cards WHERE id = $1::BIGINT`,
	},
	"cms.purpose_card_list": {
		N: 2,
		SQL: `SELECT * FROM cms.purpose_cards
   WHERE section_id = $1::BIGINT AND (NOT $2::BOOLEAN OR is_active)
   ORDER BY display_order, id`,
		Defaults: []any{nil, false},
	},
	"cms.purpose_card_set_active": {
		N:       2,
		SQL:     `UPDATE cms.purpose_cards SET is_active = $2::BOOLEAN WHERE id = $1::BIGINT RETURNING *`,
		Missing: "Purpose card %v not found", MissingArgs: []int{0},
	},
	"cms.purpose_card_update": {
		N: 7,
		SQL: `UPDATE cms.purpose_cards
     SET title = btrim($2::TEXT), lede = coalesce($3::TEXT, ''),
         cta_label = coalesce($4::TEXT, ''),
         cta_href = nullif(btrim(coalesce($5::TEXT, '')), ''),
         art_media_id = $6::BIGINT,
         cta_new_tab = coalesce($7::BOOLEAN, FALSE)
   WHERE id = $1::BIGINT RETURNING *`,
		Defaults: []any{nil, nil, "", "", nil, nil, false},
		Missing:  "Purpose card %v not found", MissingArgs: []int{0},
	},
	"cms.purpose_point_create": {
		N: 3,
		SQL: `INSERT INTO cms.purpose_card_points (card_id, text, display_order)
  VALUES ($1::BIGINT, btrim($2::TEXT),
          coalesce($3::INTEGER,
                   (SELECT coalesce(max(display_order), 0) + 1
                      FROM cms.purpose_card_points WHERE card_id = $1::BIGINT))) RETURNING *`,
	},
	"cms.purpose_point_delete": {
		N:   1,
		SQL: `WITH d AS (DELETE FROM cms.purpose_card_points WHERE id = $1::BIGINT RETURNING 1) SELECT EXISTS (SELECT 1 FROM d) AS deleted`,
	},
	"cms.purpose_point_get": {
		N:   1,
		SQL: `SELECT * FROM cms.purpose_card_points WHERE id = $1::BIGINT`,
	},
	"cms.purpose_point_list": {
		N: 2,
		SQL: `SELECT * FROM cms.purpose_card_points
   WHERE card_id = $1::BIGINT AND (NOT $2::BOOLEAN OR is_active)
   ORDER BY display_order, id`,
		Defaults: []any{nil, false},
	},
	"cms.purpose_point_set_active": {
		N:       2,
		SQL:     `UPDATE cms.purpose_card_points SET is_active = $2::BOOLEAN WHERE id = $1::BIGINT RETURNING *`,
		Missing: "Purpose point %v not found", MissingArgs: []int{0},
	},
	"cms.purpose_point_update": {
		N:       2,
		SQL:     `UPDATE cms.purpose_card_points SET text = btrim($2::TEXT) WHERE id = $1::BIGINT RETURNING *`,
		Missing: "Purpose point %v not found", MissingArgs: []int{0},
	},
	"cms.research_create": {
		N: 7,
		SQL: `INSERT INTO cms.research_reports (tab_id, title, kind, published_on, href, cover_media_id, display_order)
  VALUES ($1::BIGINT, btrim($2::TEXT), coalesce($3::TEXT, ''),
          coalesce($4::DATE, (now() AT TIME ZONE 'Asia/Kolkata')::DATE),
          nullif(btrim(coalesce($5::TEXT, '')), ''), $6::BIGINT,
          coalesce($7::INTEGER,
                   (SELECT coalesce(max(display_order), 0) + 1
                      FROM cms.research_reports WHERE tab_id = $1::BIGINT))) RETURNING *`,
		Defaults: []any{nil, nil, "", nil, nil, nil, nil},
	},
	"cms.research_delete": {
		N:   1,
		SQL: `WITH d AS (DELETE FROM cms.research_reports WHERE id = $1::BIGINT RETURNING 1) SELECT EXISTS (SELECT 1 FROM d) AS deleted`,
	},
	"cms.research_get": {
		N:   1,
		SQL: `SELECT * FROM cms.research_reports WHERE id = $1::BIGINT`,
	},
	"cms.research_list": {
		N: 2,
		SQL: `SELECT * FROM cms.research_reports
   WHERE tab_id = $1::BIGINT AND (NOT $2::BOOLEAN OR is_active)
   ORDER BY display_order, id`,
		Defaults: []any{nil, false},
	},
	"cms.research_set_active": {
		N:       2,
		SQL:     `UPDATE cms.research_reports SET is_active = $2::BOOLEAN WHERE id = $1::BIGINT RETURNING *`,
		Missing: "Research report %v not found", MissingArgs: []int{0},
	},
	"cms.research_update": {
		N: 6,
		SQL: `UPDATE cms.research_reports
     SET title = btrim($2::TEXT), kind = coalesce($3::TEXT, ''),
         published_on = coalesce($4::DATE, published_on),
         href = nullif(btrim(coalesce($5::TEXT, '')), ''), cover_media_id = $6::BIGINT
   WHERE id = $1::BIGINT RETURNING *`,
		Defaults: []any{nil, nil, "", nil, nil, nil},
		Missing:  "Research report %v not found", MissingArgs: []int{0},
	},
	"cms.section_block_get": {
		N: 2,
		SQL: `SELECT b.*
    FROM cms.section_blocks b
   WHERE b.section_id = (SELECT s.id FROM cms.page_sections s JOIN cms.pages p ON p.id = s.page_id WHERE p.slug = btrim($1::TEXT) AND s.section_key = btrim($2::TEXT))`,
	},
	"cms.section_block_update": {
		N: 26,
		SQL: `INSERT INTO cms.section_blocks (
    section_id, eyebrow, title, title_lines, subtitle, subtitle_mobile, description,
    title_break_after, subtitle_break_after, align, tone,
    cta_label, cta_label_mobile, cta_href, cta_visible,
    secondary_cta_label, secondary_cta_href, secondary_cta_visible,
    arrow_href, arrow_label,
    image_media_id, image_mobile_media_id,
    background_media_id, background_mobile_media_id, background_color
  )
  VALUES (
    $27::BIGINT, coalesce($3::TEXT, ''), coalesce($4::TEXT, ''),
    coalesce($5::TEXT[], '{}'), coalesce($6::TEXT, ''),
    coalesce($7::TEXT, ''), coalesce($8::TEXT, ''),
    $9::INTEGER, $10::INTEGER,
    coalesce(nullif(btrim($11::TEXT), ''), 'start'),
    coalesce(nullif(btrim($12::TEXT), ''), 'light'),
    coalesce($13::TEXT, ''), coalesce($14::TEXT, ''),
    nullif(btrim(coalesce($15::TEXT, '')), ''), coalesce($16::BOOLEAN, TRUE),
    coalesce($17::TEXT, ''),
    nullif(btrim(coalesce($18::TEXT, '')), ''),
    coalesce($19::BOOLEAN, FALSE),
    nullif(btrim(coalesce($20::TEXT, '')), ''), coalesce($21::TEXT, ''),
    $22::BIGINT, $23::BIGINT,
    $24::BIGINT, $25::BIGINT,
    coalesce(btrim($26::TEXT), '')
  )
  ON CONFLICT (section_id) DO UPDATE SET
    eyebrow                    = EXCLUDED.eyebrow,
    title                      = EXCLUDED.title,
    title_lines                = EXCLUDED.title_lines,
    subtitle                   = EXCLUDED.subtitle,
    subtitle_mobile            = EXCLUDED.subtitle_mobile,
    description                = EXCLUDED.description,
    title_break_after          = EXCLUDED.title_break_after,
    subtitle_break_after       = EXCLUDED.subtitle_break_after,
    align                      = EXCLUDED.align,
    tone                       = EXCLUDED.tone,
    cta_label                  = EXCLUDED.cta_label,
    cta_label_mobile           = EXCLUDED.cta_label_mobile,
    cta_href                   = EXCLUDED.cta_href,
    cta_visible                = EXCLUDED.cta_visible,
    secondary_cta_label        = EXCLUDED.secondary_cta_label,
    secondary_cta_href         = EXCLUDED.secondary_cta_href,
    secondary_cta_visible      = EXCLUDED.secondary_cta_visible,
    arrow_href                 = EXCLUDED.arrow_href,
    arrow_label                = EXCLUDED.arrow_label,
    image_media_id             = EXCLUDED.image_media_id,
    image_mobile_media_id      = EXCLUDED.image_mobile_media_id,
    background_media_id        = EXCLUDED.background_media_id,
    background_mobile_media_id = EXCLUDED.background_mobile_media_id,
    background_color           = EXCLUDED.background_color RETURNING *`,
		Defaults: []any{nil, nil, "", "", []string{}, "", "", "", nil, nil, "start", "light", "", "", nil, true, "", nil, false, nil, "", nil, nil, nil, nil, ""},
		Pre:      `SELECT (SELECT s.id FROM cms.page_sections s JOIN cms.pages p ON p.id = s.page_id WHERE p.slug = btrim($1::TEXT) AND s.section_key = btrim($2::TEXT))`, PreArgs: []int{0, 1},
		PreMissing: "Section %v/%v not found", PreMissingArgs: []int{0, 1},
	},
	"cms.section_id_for": {
		N: 2,
		SQL: `SELECT s.id
    FROM cms.page_sections s
    JOIN cms.pages p ON p.id = s.page_id
   WHERE p.slug = btrim($1::TEXT)
     AND s.section_key = btrim($2::TEXT)`,
	},
	"cms.section_list_by_page": {
		N: 1,
		SQL: `SELECT * FROM (SELECT s.id, s.section_key, s.name, s.display_order, s.is_active, s.updated_at
    FROM cms.page_sections s
    JOIN cms.pages p ON p.id = s.page_id
   WHERE p.slug = btrim($1::TEXT)
     AND (btrim(p.slug) <> 'sector')
     AND (s.section_key NOT IN ('market-pulse', 'ipos', 'pricing', 'sticky-nudge'))
   ORDER BY s.display_order, s.id) AS t(id, section_key, name, display_order, is_active, updated_at)`,
	},
	"cms.section_set_active": {
		N:       2,
		SQL:     `UPDATE cms.page_sections SET is_active = $2::BOOLEAN WHERE id = $1::BIGINT RETURNING *`,
		Missing: "Section %v not found", MissingArgs: []int{0},
	},
	"cms.seo_file_delete": {
		N: 1,
		SQL: `WITH d AS (DELETE FROM cms.seo_files WHERE file_name = $1::TEXT RETURNING 1)
  SELECT EXISTS (SELECT 1 FROM d) AS deleted`,
	},
	"cms.seo_file_get": {
		N: 1,
		SQL: `SELECT * FROM (SELECT f.id, f.file_name, f.content, f.size_bytes, f.updated_at
    FROM cms.seo_files f
   WHERE f.file_name = $1::TEXT) AS t(id, file_name, content, size_bytes, updated_at)`,
	},
	"cms.seo_file_list": {
		N: 0,
		SQL: `SELECT * FROM (SELECT f.id, f.file_name, f.size_bytes, f.created_at, f.updated_at
    FROM cms.seo_files f
   ORDER BY f.file_name) AS t(id, file_name, size_bytes, created_at, updated_at)`,
	},
	"cms.sitemap_page_list": {
		N: 0,
		SQL: `SELECT * FROM (SELECT p.slug, p.route, s.robots
    FROM cms.pages p
    LEFT JOIN cms.seo_metadata s ON s.page_id = p.id
   WHERE p.is_active
   ORDER BY p.route) AS t(slug, route, robots)`,
	},
	"cms.seo_get_by_page": {
		N: 1,
		SQL: `SELECT * FROM (SELECT s.id, p.slug, s.meta_title, s.meta_description, s.meta_keywords,
         s.canonical_url, s.og_title, s.og_description, m.url, s.og_image_media_id,
         s.robots, s.updated_at
    FROM cms.seo_metadata s
    JOIN cms.pages p ON p.id = s.page_id
    LEFT JOIN cms.media_assets m ON m.id = s.og_image_media_id
   WHERE p.slug = btrim($1::TEXT)) AS t(id, page_slug, meta_title, meta_description, meta_keywords, canonical_url, og_title, og_description, og_image_url, og_image_media_id, robots, updated_at)`,
	},
	"cms.seo_upsert": {
		N: 9,
		SQL: `INSERT INTO cms.seo_metadata (
    page_id, meta_title, meta_description, meta_keywords, canonical_url,
    og_title, og_description, og_image_media_id, robots
  )
  VALUES (
    $10::BIGINT, coalesce($2::TEXT, ''), coalesce($3::TEXT, ''),
    coalesce($4::TEXT[], '{}'), $5::TEXT, $6::TEXT, $7::TEXT,
    $8::BIGINT, coalesce(nullif(btrim($9::TEXT), ''), 'index,follow')
  )
  ON CONFLICT (page_id) DO UPDATE
     SET meta_title        = EXCLUDED.meta_title,
         meta_description  = EXCLUDED.meta_description,
         meta_keywords     = EXCLUDED.meta_keywords,
         canonical_url     = EXCLUDED.canonical_url,
         og_title          = EXCLUDED.og_title,
         og_description    = EXCLUDED.og_description,
         og_image_media_id = EXCLUDED.og_image_media_id,
         robots            = EXCLUDED.robots RETURNING *`,
		Defaults: []any{nil, nil, nil, nil, nil, nil, nil, nil, "index,follow"},
		Pre:      `SELECT id FROM cms.pages WHERE slug = btrim($1::TEXT)`, PreArgs: []int{0},
		PreMissing: "Page %v not found", PreMissingArgs: []int{0},
	},
	"cms.session_create": {
		N: 5,
		SQL: `INSERT INTO cms.admin_sessions (user_id, token_hash, expires_at, user_agent, ip_address)
  VALUES (
    $1::BIGINT,
    $2::TEXT,
    $3::TIMESTAMPTZ,
    $4::TEXT,
    
    CASE WHEN $5::TEXT IS NULL OR btrim($5::TEXT) = '' THEN NULL
         ELSE $5::TEXT::INET END
  ) RETURNING *`,
	},
	"cms.session_resolve": {
		N: 1,
		SQL: `SELECT * FROM (SELECT s.id, u.id, u.username, u.email, u.full_name, u.role, s.expires_at
    FROM cms.admin_sessions s
    JOIN cms.admin_users u ON u.id = s.user_id
   WHERE s.token_hash = $1::TEXT
     AND s.revoked_at IS NULL
     AND s.expires_at > now()
     AND u.is_active) AS t(session_id, user_id, username, email, full_name, role, expires_at)`,
	},
	"cms.session_revoke": {
		N: 1,
		SQL: `WITH u AS (UPDATE cms.admin_sessions
     SET revoked_at = now()
   WHERE token_hash = $1::TEXT AND revoked_at IS NULL RETURNING 1) SELECT EXISTS (SELECT 1 FROM u) AS updated`,
	},
	"cms.site_settings_get": {
		N:   0,
		SQL: `SELECT * FROM cms.site_settings WHERE id`,
	},
	"cms.site_settings_update": {
		N: 10,
		SQL: `INSERT INTO cms.site_settings (
    id, brand_name, legal_name, address, phone, email, search_placeholder,
    logo_media_id, footer_logo_media_id, connect_label, stocks_heading
  )
  VALUES (
    TRUE, btrim($1::TEXT), btrim($2::TEXT), coalesce($3::TEXT, ''),
    coalesce($4::TEXT, ''), coalesce($5::TEXT, ''), coalesce($6::TEXT, ''),
    $7::BIGINT, $8::BIGINT,
    coalesce($9::TEXT, ''), coalesce($10::TEXT, '')
  )
  ON CONFLICT (id) DO UPDATE
     SET brand_name           = EXCLUDED.brand_name,
         legal_name           = EXCLUDED.legal_name,
         address              = EXCLUDED.address,
         phone                = EXCLUDED.phone,
         email                = EXCLUDED.email,
         search_placeholder   = EXCLUDED.search_placeholder,
         logo_media_id        = EXCLUDED.logo_media_id,
         footer_logo_media_id = EXCLUDED.footer_logo_media_id,
         connect_label        = EXCLUDED.connect_label,
         stocks_heading       = EXCLUDED.stocks_heading RETURNING *`,
	},
	"cms.stat_create": {
		N: 8,
		SQL: `INSERT INTO cms.stat_items (
    section_id, owner_key, value, label, label_lines, description, icon_media_id, display_order
  )
  VALUES (
    $1::BIGINT, coalesce(nullif(btrim($7::TEXT), ''), 'default'),
    btrim($2::TEXT), coalesce($3::TEXT, ''), coalesce($4::TEXT[], '{}'),
    coalesce($5::TEXT, ''), $6::BIGINT,
    coalesce($8::INTEGER,
             (SELECT coalesce(max(display_order), 0) + 1
                FROM cms.stat_items WHERE section_id = $1::BIGINT))
  ) RETURNING *`,
		Defaults: []any{nil, nil, "", []string{}, "", nil, "default", nil},
	},
	"cms.stat_delete": {
		N:   1,
		SQL: `WITH d AS (DELETE FROM cms.stat_items WHERE id = $1::BIGINT RETURNING 1) SELECT EXISTS (SELECT 1 FROM d) AS deleted`,
	},
	"cms.stat_get": {
		N:   1,
		SQL: `SELECT * FROM cms.stat_items WHERE id = $1::BIGINT`,
	},
	"cms.stat_list": {
		N: 2,
		SQL: `SELECT * FROM cms.stat_items
   WHERE section_id = $1::BIGINT AND (NOT $2::BOOLEAN OR is_active)
   ORDER BY owner_key, display_order, id`,
		Defaults: []any{nil, false},
	},
	"cms.stat_set_active": {
		N:       2,
		SQL:     `UPDATE cms.stat_items SET is_active = $2::BOOLEAN WHERE id = $1::BIGINT RETURNING *`,
		Missing: "Stat %v not found", MissingArgs: []int{0},
	},
	"cms.stat_update": {
		N: 6,
		SQL: `UPDATE cms.stat_items
     SET value = btrim($2::TEXT), label = coalesce($3::TEXT, ''),
         label_lines = coalesce($4::TEXT[], '{}'),
         description = coalesce($5::TEXT, ''), icon_media_id = $6::BIGINT
   WHERE id = $1::BIGINT RETURNING *`,
		Defaults: []any{nil, nil, "", []string{}, "", nil},
		Missing:  "Stat %v not found", MissingArgs: []int{0},
	},
	"cms.sticky_nudge_get": {
		N: 2,
		SQL: `SELECT n.* FROM cms.sticky_nudge n
   WHERE n.section_id = (SELECT s.id FROM cms.page_sections s JOIN cms.pages p ON p.id = s.page_id WHERE p.slug = btrim($1::TEXT) AND s.section_key = btrim($2::TEXT))`,
		Defaults: []any{nil, "sticky-nudge"},
	},
	"cms.sticky_nudge_update": {
		N: 7,
		SQL: `INSERT INTO cms.sticky_nudge (section_id, title, mobile_placeholder, name_placeholder, cta_label, cta_href)
  VALUES ($8::BIGINT, coalesce($2::TEXT, ''), coalesce($3::TEXT, ''),
          coalesce($4::TEXT, ''), coalesce($5::TEXT, ''),
          nullif(btrim(coalesce($6::TEXT, '')), ''))
  ON CONFLICT (section_id) DO UPDATE SET
    title              = EXCLUDED.title,
    mobile_placeholder = EXCLUDED.mobile_placeholder,
    name_placeholder   = EXCLUDED.name_placeholder,
    cta_label          = EXCLUDED.cta_label,
    cta_href           = EXCLUDED.cta_href RETURNING *`,
		Defaults: []any{nil, "", "", "", "", nil, "sticky-nudge"},
		Pre:      `SELECT (SELECT s.id FROM cms.page_sections s JOIN cms.pages p ON p.id = s.page_id WHERE p.slug = btrim($1::TEXT) AND s.section_key = btrim($2::TEXT))`, PreArgs: []int{0, 6},
		PreMissing: "Section %v/%v not found", PreMissingArgs: []int{0, 6},
	},
	"cms.stock_letter_create": {
		N: 3,
		SQL: `INSERT INTO cms.stock_index_letters (letter, href, display_order)
  VALUES (btrim($1::TEXT), coalesce($2::TEXT, ''),
          coalesce($3::INTEGER, (SELECT coalesce(max(display_order), 0) + 1 FROM cms.stock_index_letters)))
  ON CONFLICT (letter) DO UPDATE
     SET href = EXCLUDED.href, display_order = EXCLUDED.display_order RETURNING *`,
		Defaults: []any{nil, "", nil},
	},
	"cms.stock_letter_delete": {
		N:   1,
		SQL: `WITH d AS (DELETE FROM cms.stock_index_letters WHERE id = $1::BIGINT RETURNING 1) SELECT EXISTS (SELECT 1 FROM d) AS deleted`,
	},
	"cms.stock_letter_get": {
		N:   1,
		SQL: `SELECT * FROM cms.stock_index_letters WHERE id = $1::BIGINT`,
	},
	"cms.stock_letter_list": {
		N: 1,
		SQL: `SELECT * FROM cms.stock_index_letters
   WHERE (NOT $1::BOOLEAN OR is_active) ORDER BY display_order, id`,
		Defaults: []any{false},
	},
	"cms.stock_letter_set_active": {
		N:       2,
		SQL:     `UPDATE cms.stock_index_letters SET is_active = $2::BOOLEAN WHERE id = $1::BIGINT RETURNING *`,
		Missing: "Stock letter %v not found", MissingArgs: []int{0},
	},
	"cms.stock_letter_update": {
		N: 3,
		SQL: `UPDATE cms.stock_index_letters SET letter = btrim($2::TEXT), href = coalesce($3::TEXT, '')
   WHERE id = $1::BIGINT RETURNING *`,
		Defaults: []any{nil, nil, ""},
		Missing:  "Stock letter %v not found", MissingArgs: []int{0},
	},
	"cms.stock_link_create": {
		N: 3,
		SQL: `INSERT INTO cms.stock_links (label, href, display_order)
  VALUES (btrim($1::TEXT), coalesce($2::TEXT, ''),
          coalesce($3::INTEGER, (SELECT coalesce(max(display_order), 0) + 1 FROM cms.stock_links))) RETURNING *`,
		Defaults: []any{nil, "", nil},
	},
	"cms.stock_link_delete": {
		N:   1,
		SQL: `WITH d AS (DELETE FROM cms.stock_links WHERE id = $1::BIGINT RETURNING 1) SELECT EXISTS (SELECT 1 FROM d) AS deleted`,
	},
	"cms.stock_link_get": {
		N:   1,
		SQL: `SELECT * FROM cms.stock_links WHERE id = $1::BIGINT`,
	},
	"cms.stock_link_list": {
		N: 1,
		SQL: `SELECT * FROM cms.stock_links
   WHERE (NOT $1::BOOLEAN OR is_active) ORDER BY display_order, id`,
		Defaults: []any{false},
	},
	"cms.stock_link_set_active": {
		N:       2,
		SQL:     `UPDATE cms.stock_links SET is_active = $2::BOOLEAN WHERE id = $1::BIGINT RETURNING *`,
		Missing: "Stock link %v not found", MissingArgs: []int{0},
	},
	"cms.stock_link_update": {
		N: 3,
		SQL: `UPDATE cms.stock_links SET label = btrim($2::TEXT), href = coalesce($3::TEXT, '')
   WHERE id = $1::BIGINT RETURNING *`,
		Defaults: []any{nil, nil, ""},
		Missing:  "Stock link %v not found", MissingArgs: []int{0},
	},
	"cms.tab_create": {
		N: 6,
		SQL: `INSERT INTO cms.section_tabs (
    section_id, tab_key, label, transition_duration_ms, transition_easing, display_order
  )
  VALUES (
    $1::BIGINT, btrim($2::TEXT), btrim($3::TEXT),
    $4::INTEGER, nullif(btrim(coalesce($5::TEXT, '')), ''),
    
    
    coalesce($6::INTEGER,
             (SELECT coalesce(max(display_order), 0) + 1
                FROM cms.section_tabs WHERE section_id = $1::BIGINT))
  ) RETURNING *`,
	},
	"cms.tab_delete": {
		N:   1,
		SQL: `WITH d AS (DELETE FROM cms.section_tabs WHERE id = $1::BIGINT RETURNING 1) SELECT EXISTS (SELECT 1 FROM d) AS deleted`,
	},
	"cms.tab_get": {
		N:   1,
		SQL: `SELECT * FROM cms.section_tabs WHERE id = $1::BIGINT`,
	},
	"cms.tab_list": {
		N: 2,
		SQL: `SELECT * FROM cms.section_tabs
   WHERE section_id = $1::BIGINT
     AND (NOT $2::BOOLEAN OR is_active)
   ORDER BY display_order, id`,
		Defaults: []any{nil, false},
	},
	"cms.tab_set_active": {
		N:       2,
		SQL:     `UPDATE cms.section_tabs SET is_active = $2::BOOLEAN WHERE id = $1::BIGINT RETURNING *`,
		Missing: "Tab %v not found", MissingArgs: []int{0},
	},
	"cms.tab_update": {
		N: 4,
		SQL: `UPDATE cms.section_tabs
     SET label                  = btrim($2::TEXT),
         transition_duration_ms = $3::INTEGER,
         transition_easing      = nullif(btrim(coalesce($4::TEXT, '')), '')
   WHERE id = $1::BIGINT RETURNING *`,
		Missing: "Tab %v not found", MissingArgs: []int{0},
	},
	"cms.testimonial_create": {
		N: 4,
		SQL: `INSERT INTO cms.testimonials (section_id, quote, author, display_order)
  VALUES ($1::BIGINT, btrim($2::TEXT), coalesce($3::TEXT, ''),
          coalesce($4::INTEGER,
                   (SELECT coalesce(max(display_order), 0) + 1
                      FROM cms.testimonials WHERE section_id = $1::BIGINT))) RETURNING *`,
		Defaults: []any{nil, nil, "", nil},
	},
	"cms.testimonial_delete": {
		N:   1,
		SQL: `WITH d AS (DELETE FROM cms.testimonials WHERE id = $1::BIGINT RETURNING 1) SELECT EXISTS (SELECT 1 FROM d) AS deleted`,
	},
	"cms.testimonial_get": {
		N:   1,
		SQL: `SELECT * FROM cms.testimonials WHERE id = $1::BIGINT`,
	},
	"cms.testimonial_list": {
		N: 2,
		SQL: `SELECT * FROM cms.testimonials
   WHERE section_id = $1::BIGINT AND (NOT $2::BOOLEAN OR is_active)
   ORDER BY display_order, id`,
		Defaults: []any{nil, false},
	},
	"cms.testimonial_set_active": {
		N:       2,
		SQL:     `UPDATE cms.testimonials SET is_active = $2::BOOLEAN WHERE id = $1::BIGINT RETURNING *`,
		Missing: "Testimonial %v not found", MissingArgs: []int{0},
	},
	"cms.testimonial_update": {
		N: 3,
		SQL: `UPDATE cms.testimonials SET quote = btrim($2::TEXT), author = coalesce($3::TEXT, '')
   WHERE id = $1::BIGINT RETURNING *`,
		Defaults: []any{nil, nil, ""},
		Missing:  "Testimonial %v not found", MissingArgs: []int{0},
	},
	"cms.ticker_create": {
		N: 6,
		SQL: `INSERT INTO cms.ticker_items (section_id, name, price, change, direction, display_order)
  VALUES (
    $1::BIGINT, btrim($2::TEXT), coalesce($3::TEXT, ''), coalesce($4::TEXT, ''),
    coalesce(nullif(btrim($5::TEXT), ''), 'up'),
    coalesce($6::INTEGER,
             (SELECT coalesce(max(display_order), 0) + 1
                FROM cms.ticker_items WHERE section_id = $1::BIGINT))
  ) RETURNING *`,
		Defaults: []any{nil, nil, "", "", "up", nil},
	},
	"cms.ticker_delete": {
		N:   1,
		SQL: `WITH d AS (DELETE FROM cms.ticker_items WHERE id = $1::BIGINT RETURNING 1) SELECT EXISTS (SELECT 1 FROM d) AS deleted`,
	},
	"cms.ticker_get": {
		N:   1,
		SQL: `SELECT * FROM cms.ticker_items WHERE id = $1::BIGINT`,
	},
	"cms.ticker_list": {
		N: 2,
		SQL: `SELECT * FROM cms.ticker_items
   WHERE section_id = $1::BIGINT AND (NOT $2::BOOLEAN OR is_active)
   ORDER BY display_order, id`,
		Defaults: []any{nil, false},
	},
	"cms.ticker_set_active": {
		N:       2,
		SQL:     `UPDATE cms.ticker_items SET is_active = $2::BOOLEAN WHERE id = $1::BIGINT RETURNING *`,
		Missing: "Ticker item %v not found", MissingArgs: []int{0},
	},
	"cms.ticker_update": {
		N: 5,
		SQL: `UPDATE cms.ticker_items
     SET name = btrim($2::TEXT), price = coalesce($3::TEXT, ''),
         change = coalesce($4::TEXT, ''),
         direction = coalesce(nullif(btrim($5::TEXT), ''), 'up')
   WHERE id = $1::BIGINT RETURNING *`,
		Defaults: []any{nil, nil, "", "", "up"},
		Missing:  "Ticker item %v not found", MissingArgs: []int{0},
	},
}

// reorders lists the routines that renumber display_order from an id list.
// Col is the column that scopes the list; empty means the whole table.
var reorders = map[string]reorder{
	"cms.banner_reorder":         {Table: "cms.promo_banners", Col: "section_id"},
	"cms.bento_card_reorder":     {Table: "cms.bento_cards", Col: "section_id"},
	"cms.faq_reorder":            {Table: "cms.faq_items", Col: "section_id"},
	"cms.hero_kpi_reorder":       {Table: "cms.hero_kpis", Col: "hero_id", Lenient: true},
	"cms.hero_line_reorder":      {Table: "cms.hero_rotating_lines", Col: "hero_id", Lenient: true},
	"cms.ipo_reorder":            {Table: "cms.ipo_items", Col: "tab_id"},
	"cms.legal_reorder":          {Table: "cms.legal_content"},
	"cms.lesson_reorder":         {Table: "cms.lessons", Col: "tab_id"},
	"cms.news_reorder":           {Table: "cms.news_items", Col: "section_id"},
	"cms.offering_reorder":       {Table: "cms.offering_cards", Col: "tab_id"},
	"cms.plan_feature_reorder":   {Table: "cms.pricing_plan_features", Col: "plan_id"},
	"cms.plan_reorder":           {Table: "cms.pricing_plans", Col: "section_id"},
	"cms.platform_panel_reorder": {Table: "cms.platform_panels", Col: "tab_id"},
	"cms.platform_step_reorder":  {Table: "cms.platform_steps", Col: "tab_id"},
	"cms.purpose_card_reorder":   {Table: "cms.purpose_cards", Col: "section_id"},
	"cms.purpose_point_reorder":  {Table: "cms.purpose_card_points", Col: "card_id"},
	"cms.research_reorder":       {Table: "cms.research_reports", Col: "tab_id"},
	"cms.stat_reorder":           {Table: "cms.stat_items", Col: "section_id"},
	"cms.stock_letter_reorder":   {Table: "cms.stock_index_letters"},
	"cms.stock_link_reorder":     {Table: "cms.stock_links"},
	"cms.tab_reorder":            {Table: "cms.section_tabs", Col: "section_id"},
	"cms.testimonial_reorder":    {Table: "cms.testimonials", Col: "section_id"},
	"cms.ticker_reorder":         {Table: "cms.ticker_items", Col: "section_id"},
}

package db

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"regexp"
	"sort"
	"strconv"
	"strings"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
)

// query is one plain parameterised SQL statement.
//
//   - N is how many arguments the statement takes; missing trailing arguments
//     are filled from Defaults (nil when a parameter has no default).
//   - Pre, when set, is a lookup run first. Its single id result becomes the
//     extra argument $N+1, and an empty result is reported as "not found".
//   - Missing is the "not found" message used when the statement matches no row.
//   - CheckJSON is the 1-based position of a JSON argument that must be an object.
type query struct {
	N              int
	SQL            string
	Defaults       []any
	Pre            string
	PreArgs        []int
	PreMissing     string
	PreMissingArgs []int
	Missing        string
	MissingArgs    []int
	CheckJSON      int
	used           []int // 0-based argument positions the SQL really references
}

// Postgres error codes, so apierr maps them to the same HTTP statuses as before.
const (
	codeNotFound    = "P0002" // no_data_found -> 404
	codeForeignKey  = "23503" // -> 409
	codeRestrict    = "23001" // -> 409
	codeUnique      = "23505" // -> 409
	codeCheck       = "23514" // -> 400
	codeCardinality = "21000"
)

func fail(code, format string, a ...any) error {
	return &pgconn.PgError{Code: code, Message: fmt.Sprintf(format, a...)}
}

func pick(args []any, idx []int) []any {
	out := make([]any, len(idx))
	for i, j := range idx {
		out[i] = args[j]
	}
	return out
}

func (qr query) run(ctx context.Context, q Querier, args []any) ([]Row, error) {
	for len(args) < qr.N {
		var d any
		if len(qr.Defaults) > len(args) {
			d = qr.Defaults[len(args)]
		}
		args = append(args[:len(args):len(args)], d)
	}
	if qr.CheckJSON > 0 {
		if err := checkObject(args[qr.CheckJSON-1]); err != nil {
			return nil, err
		}
	}
	if qr.Pre != "" {
		id, err := lookupID(ctx, q, qr.Pre, pick(args, qr.PreArgs)...)
		if err != nil {
			return nil, err
		}
		if id == nil {
			return nil, fail(codeNotFound, qr.PreMissing, pick(args, qr.PreMissingArgs)...)
		}
		args = append(args[:len(args):len(args)], *id)
	}
	rows, err := run(ctx, q, qr.SQL, qr.sqlArgs(args)...)
	if err != nil {
		return nil, err
	}
	if len(rows) == 0 && qr.Missing != "" {
		return nil, fail(codeNotFound, qr.Missing, pick(args, qr.MissingArgs)...)
	}
	return rows, nil
}

// sqlArgs drops arguments the SQL does not reference (for example ones only
// the Pre lookup needed), since Postgres cannot type a parameter that is never used.
func (qr query) sqlArgs(args []any) []any {
	if qr.used == nil {
		return args
	}
	out := make([]any, len(qr.used))
	for i, j := range qr.used {
		out[i] = args[j]
	}
	return out
}

var placeholder = regexp.MustCompile(`\$(\d+)`)

// compact renumbers $n placeholders to be contiguous when some are unused.
func (qr query) compact() query {
	seen := map[int]bool{}
	for _, m := range placeholder.FindAllStringSubmatch(qr.SQL, -1) {
		n, _ := strconv.Atoi(m[1])
		seen[n] = true
	}
	var used []int
	for n := range seen {
		used = append(used, n-1)
	}
	sort.Ints(used)
	if len(used) == 0 || used[len(used)-1] == len(used)-1 {
		return qr // already $1..$k with none skipped
	}
	pos := map[int]int{}
	for i, j := range used {
		pos[j+1] = i + 1
	}
	qr.SQL = placeholder.ReplaceAllStringFunc(qr.SQL, func(s string) string {
		n, _ := strconv.Atoi(s[1:])
		return fmt.Sprintf("$%d", pos[n])
	})
	qr.used = used
	return qr
}

// lookupID runs a query returning one bigint (or nothing) and returns it.
func lookupID(ctx context.Context, q Querier, sql string, args ...any) (*int64, error) {
	rows, err := q.Query(ctx, sql, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var id *int64
	if rows.Next() {
		if err := rows.Scan(&id); err != nil {
			return nil, err
		}
	}
	return id, rows.Err()
}

// checkObject requires content data to be a JSON object of a sane size.
func checkObject(v any) error {
	var b []byte
	switch x := v.(type) {
	case []byte:
		b = x
	case json.RawMessage:
		b = x
	case string:
		b = []byte(x)
	default:
		var err error
		if b, err = json.Marshal(v); err != nil {
			return fail("22023", "Content data must be a JSON object")
		}
	}
	if t := bytes.TrimSpace(b); len(t) == 0 || t[0] != '{' {
		return fail("22023", "Content data must be a JSON object")
	}
	if len(b) > 204800 {
		return fail("54000", "Content data is too large")
	}
	return nil
}

// inTx runs fn inside a transaction when given a pool, or directly when the
// caller already holds one.
func inTx(ctx context.Context, q Querier, fn func(Querier) ([]Row, error)) ([]Row, error) {
	b, ok := q.(interface {
		Begin(context.Context) (pgx.Tx, error)
	})
	if !ok {
		return fn(q)
	}
	tx, err := b.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback(ctx) //nolint:errcheck // no-op after Commit
	rows, err := fn(tx)
	if err != nil {
		return nil, err
	}
	return rows, tx.Commit(ctx)
}

// ---------------------------------------------------------------------------
// Reordering
// ---------------------------------------------------------------------------

// reorder renumbers display_order from an ordered id list. Col scopes the list
// to one parent (the first argument); empty means the whole table. A list that
// repeats an id, names a row of another parent, or (unless Lenient) leaves a
// row out is rejected whole, so a stale dashboard fails loudly.
type reorder struct {
	Table   string
	Col     string
	Lenient bool
}

func (r reorder) run(ctx context.Context, q Querier, args []any) ([]Row, error) {
	where, scope, ids := "TRUE", []any{}, any(nil)
	if r.Col != "" {
		where, scope = r.Col+" = $1::BIGINT", args[:1]
		ids = args[1]
	} else {
		ids = args[0]
	}
	return renumber(ctx, q, r.Table, where, scope, ids, r.Lenient)
}

// renumber does the work for reorder and for the few routines whose scope is
// more than one column. where uses $1..$n for scope; the id list is $n+1.
func renumber(ctx context.Context, q Querier, table, where string, scope []any, ids any, lenient bool) ([]Row, error) {
	n := len(scope)
	idParam := fmt.Sprintf("$%d::BIGINT[]", n+1)

	// Ensure ids is passed as a slice so pgx recognizes it as an array type
	var idSlice []int64
	switch v := ids.(type) {
	case []int64:
		idSlice = v
	case []any:
		// Convert []any to []int64
		idSlice = make([]int64, len(v))
		for i, item := range v {
			if val, ok := item.(int64); ok {
				idSlice[i] = val
			}
		}
	}

	args := append(append([]any{}, scope...), idSlice)
	list := "SELECT * FROM " + table + " WHERE " + where + " ORDER BY display_order, id"

	counts, err := run(ctx, q, fmt.Sprintf(`SELECT coalesce(cardinality(%[1]s), 0) AS given,
		(SELECT count(DISTINCT x) FROM unnest(%[1]s) AS x) AS distinct_ids,
		(SELECT count(*) FROM %[2]s WHERE %[3]s AND id = ANY(%[1]s)) AS in_scope,
		(SELECT count(*) FROM %[2]s WHERE %[3]s) AS total`, idParam, table, where), args...)
	if err != nil {
		return nil, err
	}
	// bigint counts arrive as strings (the dashboard wire format), so compare as text.
	count := func(k string) string { return fmt.Sprint(counts[0][k]) }
	given := count("given")
	if given == "0" {
		return run(ctx, q, list, scope...) // nothing to order
	}
	if count("distinct_ids") != given {
		return nil, fail(codeUnique, "Reorder list contains the same id twice")
	}
	if count("in_scope") != given {
		return nil, fail(codeForeignKey, "Reorder list contains a row that does not belong here")
	}
	if !lenient && count("total") != given {
		return nil, fail(codeCardinality, "Reorder list is incomplete: %s rows exist, %s were given", count("total"), given)
	}
	// WHERE repeats the scope filter (r.`+where+`) even though r.id = t.id
	// already pins each row uniquely. Without it, the scope parameter(s)
	// bound into args (e.g. $1) would never appear in this statement's SQL
	// text, and Postgres cannot infer an unused parameter's type: that is
	// exactly 42P18, "could not determine data type of parameter $1".
	if _, err := run(ctx, q, `UPDATE `+table+` AS r SET display_order = t.position
		FROM (SELECT id, ordinality::INTEGER AS position
		        FROM unnest(`+idParam+`) WITH ORDINALITY AS u(id, ordinality)) AS t
		WHERE r.id = t.id AND `+where, args...); err != nil {
		return nil, err
	}
	return run(ctx, q, list, scope...)
}

// ---------------------------------------------------------------------------
// Operations that need more than one statement
// ---------------------------------------------------------------------------

type step func(ctx context.Context, q Querier, args []any) ([]Row, error)

var steps = map[string]step{
	"cms.section_reorder":       sectionReorder,
	"cms.content_item_reorder":  contentItemReorder,
	"cms.nav_item_reorder":      navItemReorder,
	"cms.nav_item_move":         navItemMove,
	"cms.news_create":           newsCreate,
	"cms.news_set_lead":         newsSetLead,
	"cms.media_delete":          mediaDelete,
	"cms.bento_card_delete":     bentoCardDelete,
	"cms.bento_card_set_active": bentoCardSetActive,
	"cms.seo_file_upsert":       seoFileUpsert,
}

func sectionReorder(ctx context.Context, q Querier, args []any) ([]Row, error) {
	slug, ids := args[0], args[1]
	page, err := lookupID(ctx, q, `SELECT id FROM cms.pages WHERE slug = btrim($1::TEXT)`, slug)
	if err != nil {
		return nil, err
	}
	if page == nil {
		return nil, fail(codeNotFound, "Page %v not found", slug)
	}
	return renumber(ctx, q, "cms.page_sections", "page_id = $1::BIGINT", []any{*page}, ids, true)
}

func contentItemReorder(ctx context.Context, q Querier, args []any) ([]Row, error) {
	return renumber(ctx, q, "cms.content_items", "section_id = $1::BIGINT AND collection = $2::TEXT",
		args[:2], args[2], false)
}

// navItemReorder renumbers one level of a menu; the ids must be exactly that level.
func navItemReorder(ctx context.Context, q Querier, args []any) ([]Row, error) {
	menuKey, ids := args[0], args[1]
	var parent any
	if len(args) > 2 {
		parent = args[2]
	}
	menu, err := lookupID(ctx, q, `SELECT id FROM cms.navigation_menus WHERE menu_key = btrim($1::TEXT)`, menuKey)
	if err != nil {
		return nil, err
	}
	if menu == nil {
		return nil, fail(codeNotFound, "Menu %v not found", menuKey)
	}
	const level = `menu_id = $1::BIGINT AND parent_id IS NOT DISTINCT FROM $2::BIGINT`
	return renumber(ctx, q, "cms.navigation_items", level, []any{*menu, parent}, ids, false)
}

// navItemMove puts a link under another parent (or at the top level), at the end of that level.
func navItemMove(ctx context.Context, q Querier, args []any) ([]Row, error) {
	id, parent := args[0], args[1]
	menu, err := lookupID(ctx, q, `SELECT menu_id FROM cms.navigation_items WHERE id = $1::BIGINT`, id)
	if err != nil {
		return nil, err
	}
	if menu == nil {
		return nil, fail(codeNotFound, "Navigation item %v not found", id)
	}
	problem, err := run(ctx, q, `SELECT CASE
		WHEN $2::BIGINT IS NULL THEN NULL
		WHEN $2::BIGINT = $1::BIGINT THEN 'A link cannot be inside itself'
		WHEN NOT EXISTS (SELECT 1 FROM cms.navigation_items WHERE id = $2::BIGINT AND menu_id = $3::BIGINT)
		  THEN 'The chosen parent is not in the same menu'
		WHEN EXISTS (
		  WITH RECURSIVE up(id, parent_id, depth) AS (
		    SELECT id, parent_id, 1 FROM cms.navigation_items WHERE id = $2::BIGINT
		    UNION ALL
		    SELECT i.id, i.parent_id, up.depth + 1 FROM cms.navigation_items i
		      JOIN up ON i.id = up.parent_id WHERE up.depth < 100)
		  SELECT 1 FROM up WHERE id = $1::BIGINT)
		  THEN 'That would put a link inside one of its own children'
		END AS problem`, id, parent, *menu)
	if err != nil {
		return nil, err
	}
	if msg, ok := problem[0]["problem"].(string); ok {
		return nil, fail(codeCheck, "%s", msg)
	}
	return run(ctx, q, `UPDATE cms.navigation_items
		   SET parent_id = $2::BIGINT,
		       display_order = (SELECT coalesce(max(display_order), 0) + 1 FROM cms.navigation_items
		                         WHERE menu_id = $3::BIGINT AND parent_id IS NOT DISTINCT FROM $2::BIGINT AND id <> $1::BIGINT)
		 WHERE id = $1::BIGINT RETURNING *`, id, parent, *menu)
}

// newsCreate adds a story; a new lead story replaces the section's current lead.
func newsCreate(ctx context.Context, q Querier, args []any) ([]Row, error) {
	return inTx(ctx, q, func(q Querier) ([]Row, error) {
		for len(args) < 7 {
			args = append(args, nil)
		}
		if lead, _ := args[4].(bool); lead {
			if _, err := run(ctx, q, `UPDATE cms.news_items SET is_lead = FALSE WHERE section_id = $1::BIGINT AND is_lead`, args[0]); err != nil {
				return nil, err
			}
		}
		return run(ctx, q, `INSERT INTO cms.news_items (section_id, title, published_label, href, is_lead, image_media_id, display_order)
			VALUES ($1::BIGINT, btrim($2::TEXT), coalesce($3::TEXT, ''), nullif(btrim(coalesce($4::TEXT, '')), ''),
			        coalesce($5::BOOLEAN, FALSE), $6::BIGINT,
			        coalesce($7::INTEGER, (SELECT coalesce(max(display_order), 0) + 1 FROM cms.news_items WHERE section_id = $1::BIGINT)))
			RETURNING *`, args[:7]...)
	})
}

func newsSetLead(ctx context.Context, q Querier, args []any) ([]Row, error) {
	id := args[0]
	section, err := lookupID(ctx, q, `SELECT section_id FROM cms.news_items WHERE id = $1::BIGINT`, id)
	if err != nil {
		return nil, err
	}
	if section == nil {
		return nil, fail(codeNotFound, "News item %v not found", id)
	}
	if _, err := run(ctx, q, `UPDATE cms.news_items SET is_lead = FALSE WHERE section_id = $1::BIGINT AND is_lead`, *section); err != nil {
		return nil, err
	}
	return run(ctx, q, `UPDATE cms.news_items SET is_lead = TRUE WHERE id = $1::BIGINT RETURNING *`, id)
}

// mediaDelete refuses to delete an asset that is still in use, naming where.
func mediaDelete(ctx context.Context, q Querier, args []any) ([]Row, error) {
	id := args[0]
	usage, err := queries["cms.media_usage"].run(ctx, q, []any{id})
	if err != nil {
		return nil, err
	}
	var places []string
	for _, u := range usage {
		places = append(places, fmt.Sprint(u["location"]))
	}
	if len(places) > 0 {
		return nil, fail(codeRestrict, "Media asset %v is still used in: %s", id, strings.Join(places, ", "))
	}
	return run(ctx, q, `WITH d AS (DELETE FROM cms.media_assets WHERE id = $1::BIGINT RETURNING 1)
		SELECT EXISTS (SELECT 1 FROM d) AS deleted`, id)
}

// keepFourBento stops the last four visible bento cards from being hidden or deleted.
func keepFourBento(ctx context.Context, q Querier, id any) error {
	card, err := run(ctx, q, `SELECT section_id, is_active FROM cms.bento_cards WHERE id = $1::BIGINT`, id)
	if err != nil || len(card) == 0 || card[0]["is_active"] != true {
		return err
	}
	// Serialises two editors hiding different cards at the same moment.
	if _, err := run(ctx, q, `SELECT 1 FROM cms.page_sections WHERE id = $1::BIGINT FOR UPDATE`, card[0]["section_id"]); err != nil {
		return err
	}
	n, err := run(ctx, q, `SELECT count(*) AS n FROM cms.bento_cards WHERE section_id = $1::BIGINT AND is_active`, card[0]["section_id"])
	if err != nil {
		return err
	}
	if v, _ := strconv.Atoi(fmt.Sprint(n[0]["n"])); v <= 4 {
		return fail(codeRestrict, "The page always shows 4 cards. Show another card first, then hide or delete this one.")
	}
	return nil
}

func bentoCardDelete(ctx context.Context, q Querier, args []any) ([]Row, error) {
	return inTx(ctx, q, func(q Querier) ([]Row, error) {
		if err := keepFourBento(ctx, q, args[0]); err != nil {
			return nil, err
		}
		return run(ctx, q, `WITH d AS (DELETE FROM cms.bento_cards WHERE id = $1::BIGINT RETURNING 1)
			SELECT EXISTS (SELECT 1 FROM d) AS deleted`, args[0])
	})
}

func bentoCardSetActive(ctx context.Context, q Querier, args []any) ([]Row, error) {
	return inTx(ctx, q, func(q Querier) ([]Row, error) {
		if active, _ := args[1].(bool); !active {
			if err := keepFourBento(ctx, q, args[0]); err != nil {
				return nil, err
			}
		}
		rows, err := run(ctx, q, `UPDATE cms.bento_cards SET is_active = $2::BOOLEAN WHERE id = $1::BIGINT RETURNING *`, args[0], args[1])
		if err == nil && len(rows) == 0 {
			err = fail(codeNotFound, "Bento card %v not found", args[0])
		}
		return rows, err
	})
}

// seoFileUpsert keeps at most 3 XML files; uploading an existing name replaces it.
func seoFileUpsert(ctx context.Context, q Querier, args []any) ([]Row, error) {
	return inTx(ctx, q, func(q Querier) ([]Row, error) {
		// One uploader at a time, or two could each count 2 and both add a third.
		if _, err := run(ctx, q, `SELECT pg_advisory_xact_lock(hashtext('cms.seo_files'))`); err != nil {
			return nil, err
		}
		full, err := run(ctx, q, `SELECT NOT EXISTS (SELECT 1 FROM cms.seo_files WHERE file_name = $1::TEXT)
			AND (SELECT count(*) FROM cms.seo_files) >= 3 AS full`, args[0])
		if err != nil {
			return nil, err
		}
		if full[0]["full"] == true {
			return nil, fail(codeRestrict, "You can keep up to 3 XML files. Delete one first, or upload with an existing name to replace it.")
		}
		return run(ctx, q, `INSERT INTO cms.seo_files AS f (file_name, content, size_bytes)
			VALUES ($1::TEXT, $2::TEXT, octet_length($2::TEXT))
			ON CONFLICT (file_name) DO UPDATE
			   SET content = EXCLUDED.content, size_bytes = EXCLUDED.size_bytes, updated_at = now()
			RETURNING f.id, f.file_name, f.size_bytes, f.created_at, f.updated_at`, args[0], args[1])
	})
}

// ---------------------------------------------------------------------------
// Single statements that were written by hand rather than carried over
// ---------------------------------------------------------------------------

func init() {
	// Creates that append to the end of their list.
	queries["cms.hero_kpi_create"] = query{N: 6, Defaults: []any{nil, nil, nil, nil, nil, nil}, SQL: `
		INSERT INTO cms.hero_kpis (hero_id, kpi_key, kind, value, label, icon_media_id, display_order)
		VALUES ($1::BIGINT, btrim(lower($2::TEXT)), coalesce(nullif(btrim($3::TEXT), ''), 'value'),
		        nullif(btrim(coalesce($4::TEXT, '')), ''), btrim($5::TEXT), $6::BIGINT,
		        (SELECT coalesce(max(display_order), 0) + 1 FROM cms.hero_kpis WHERE hero_id = $1::BIGINT))
		RETURNING *`}
	queries["cms.hero_line_create"] = query{N: 3, Defaults: []any{nil, nil, ""}, SQL: `
		INSERT INTO cms.hero_rotating_lines (hero_id, line_1, line_2, display_order)
		VALUES ($1::BIGINT, btrim($2::TEXT), coalesce($3::TEXT, ''),
		        (SELECT coalesce(max(display_order), 0) + 1 FROM cms.hero_rotating_lines WHERE hero_id = $1::BIGINT))
		RETURNING *`}
	queries["cms.nav_item_create"] = query{N: 6, Defaults: []any{nil, nil, "#", nil, nil, false},
		Pre: `SELECT id FROM cms.navigation_menus WHERE menu_key = btrim($1::TEXT)`, PreArgs: []int{0},
		PreMissing: "Menu %v not found", PreMissingArgs: []int{0},
		SQL: `INSERT INTO cms.navigation_items (menu_id, parent_id, label, href, icon_media_id, opens_in_new_tab, display_order)
		VALUES ($7::BIGINT, $4::BIGINT, btrim($2::TEXT), coalesce(nullif(btrim($3::TEXT), ''), '#'), $5::BIGINT, coalesce($6::BOOLEAN, FALSE),
		        (SELECT coalesce(max(display_order), 0) + 1 FROM cms.navigation_items
		          WHERE menu_id = $7::BIGINT AND parent_id IS NOT DISTINCT FROM $4::BIGINT))
		RETURNING *`}

	// Free-form content (About, Leadership, Sector pages).
	queries["cms.content_block_update"] = query{N: 3, CheckJSON: 3,
		Pre: `SELECT s.id FROM cms.page_sections s JOIN cms.pages p ON p.id = s.page_id
		       WHERE p.slug = btrim($1::TEXT) AND s.section_key = btrim($2::TEXT)`, PreArgs: []int{0, 1},
		PreMissing: "Section %v does not exist on page %v", PreMissingArgs: []int{1, 0},
		SQL: `INSERT INTO cms.content_blocks (section_id, data) SELECT $4::BIGINT, $3::JSONB
		 WHERE $1::TEXT IS NOT NULL AND $2::TEXT IS NOT NULL
		ON CONFLICT (section_id) DO UPDATE SET data = EXCLUDED.data
		RETURNING section_id, data`}
	queries["cms.content_item_create"] = query{N: 5, CheckJSON: 4, Defaults: []any{nil, nil, nil, nil, nil}, SQL: `
		INSERT INTO cms.content_items (section_id, collection, item_key, data, display_order)
		VALUES ($1::BIGINT, btrim($2::TEXT), nullif(btrim(coalesce($3::TEXT, '')), ''), $4::JSONB,
		        coalesce($5::INTEGER, (SELECT coalesce(max(display_order), 0) + 1 FROM cms.content_items
		                                WHERE section_id = $1::BIGINT AND collection = btrim($2::TEXT))))
		RETURNING *`}

	for name, qr := range queries {
		queries[name] = qr.compact()
	}
}

// statement builds the call for a routine that is still stored in the database
// (the public page and site payloads). The name must match a strict pattern.
var routineName = regexp.MustCompile(`^cms\.[a-z_]+$`)

func statement(fn string, n int) (string, error) {
	if !routineName.MatchString(fn) {
		return "", fmt.Errorf("refusing to call a routine with an unexpected name: %q", fn)
	}
	ph := make([]string, n)
	for i := range ph {
		ph[i] = fmt.Sprintf("$%d", i+1)
	}
	return fmt.Sprintf("SELECT * FROM %s(%s)", fn, strings.Join(ph, ", ")), nil
}

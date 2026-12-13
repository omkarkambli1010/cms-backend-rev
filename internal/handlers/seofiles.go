package handlers

import (
	"encoding/xml"
	"errors"
	"io"
	"regexp"
	"strings"

	"github.com/gin-gonic/gin"

	"cms-backend/internal/apierr"
	"cms-backend/internal/db"
)

/* --- XML files for search engines ----------------------------------------- */

// maxSEOFileBytes is the largest XML file that can be stored. The dashboard
// checks the same figure before uploading.
const maxSEOFileBytes = 10 << 20

// maxSEOBodyBytes bounds the request carrying such a file. It is larger than
// the file because JSON escapes quotes and line breaks.
const maxSEOBodyBytes = 2*maxSEOFileBytes + 1024

// seoFileName mirrors the database constraint on cms.seo_files.file_name.
var seoFileName = regexp.MustCompile(`^[a-z0-9][a-z0-9._-]{0,98}\.xml$`)

// checkXML returns why content cannot be published as an XML file, or "" if it
// can. The public site serves it as stored, so a broken file would reach search
// engines as it is.
func checkXML(content string) string {
	if len(content) > maxSEOFileBytes {
		return "The file is larger than 10 MB."
	}
	dec := xml.NewDecoder(strings.NewReader(strings.TrimPrefix(content, string(rune(0xFEFF)))))
	depth, roots := 0, 0
	for {
		token, err := dec.Token()
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			// Also reached for an encoding other than UTF-8.
			return "This is not well-formed UTF-8 XML: " + err.Error()
		}
		switch t := token.(type) {
		case xml.StartElement:
			if depth == 0 {
				roots++
			}
			depth++
		case xml.EndElement:
			depth--
		case xml.CharData:
			if depth == 0 && strings.TrimSpace(string(t)) != "" {
				return "This is not well-formed XML: there is text outside the root element."
			}
		}
	}
	if roots != 1 {
		return "An XML file needs exactly one root element."
	}
	return ""
}

func seoNameParam(c *gin.Context) (string, error) {
	name := c.Param("name")
	if !seoFileName.MatchString(name) {
		const msg = "Use a lowercase file name ending in .xml, e.g. sitemap.xml."
		return "", apierr.Validation(map[string]string{"name": msg}, msg)
	}
	return name, nil
}

// SEOFileList returns the stored files without their content.
func (h *Handler) SEOFileList(c *gin.Context) error {
	rows, err := h.DB.Call(c.Request.Context(), "cms.seo_file_list")
	if err != nil {
		return err
	}
	apierr.OK(c, gin.H{"items": rows})
	return nil
}

// SEOFileGet returns one file with its content. It serves both the dashboard
// preview and the public site.
func (h *Handler) SEOFileGet(c *gin.Context) error {
	name, err := seoNameParam(c)
	if err != nil {
		return err
	}
	row, err := h.DB.One(c.Request.Context(), "cms.seo_file_get", name)
	if err != nil {
		return err
	}
	if row == nil {
		return apierr.NotFound("There is no file called " + name + ".")
	}
	apierr.OK(c, row)
	return nil
}

// SEOFilePut stores a file, replacing any file of the same name.
func (h *Handler) SEOFilePut(c *gin.Context) error {
	name, err := seoNameParam(c)
	if err != nil {
		return err
	}
	body, err := readJSONWithin(c, maxSEOBodyBytes)
	if err != nil {
		return err
	}
	// Read as sent: the usual field reader trims, and the file is kept as is.
	content, ok := body["content"].(string)
	if !ok {
		const msg = "Choose an XML file."
		return apierr.Validation(map[string]string{"content": msg}, msg)
	}
	if msg := checkXML(content); msg != "" {
		return apierr.Validation(map[string]string{"content": msg}, msg)
	}
	row, err := h.DB.One(c.Request.Context(), "cms.seo_file_upsert", name, content)
	if err != nil {
		return err
	}
	apierr.OK(c, row)
	return nil
}

// SEOFileDelete removes a file from the site.
func (h *Handler) SEOFileDelete(c *gin.Context) error {
	name, err := seoNameParam(c)
	if err != nil {
		return err
	}
	row, err := h.DB.One(c.Request.Context(), "cms.seo_file_delete", name)
	if err != nil {
		return err
	}
	if deleted, _ := db.Scalar(row).(bool); !deleted {
		return apierr.NotFound("That file no longer exists.")
	}
	apierr.OK(c, gin.H{"deleted": true})
	return nil
}

/* --- sitemap -------------------------------------------------------------- */

// PublicSitemapPages lists the CMS's active pages for the site's generated
// sitemap, with the robots rule that decides whether each belongs in it.
func (h *Handler) PublicSitemapPages(c *gin.Context) error {
	rows, err := h.DB.Call(c.Request.Context(), "cms.sitemap_page_list")
	if err != nil {
		return err
	}
	apierr.OK(c, gin.H{"pages": rows})
	return nil
}

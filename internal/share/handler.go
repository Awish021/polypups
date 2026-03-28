package share

import (
	"fmt"
	"html/template"
	"log"
	"net/http"
	"regexp"

	"github.com/gin-gonic/gin"
	"github.com/polypups/polypups/internal/db"
)

var slugRegex = regexp.MustCompile(`^[a-z0-9]+(?:-[a-z0-9]+)*$`)

var shareTemplate = template.Must(template.New("share").Parse(`<!doctype html>
<html lang="en">
  <head>
    <meta charset="utf-8" />
    <meta property="og:title" content="{{.Title}}" />
    <meta property="og:description" content="{{.Description}}" />
    <meta property="og:image" content="https://static.lovable.app/og-share.png" />
    <meta property="og:url" content="{{.URL}}" />
    <meta name="twitter:card" content="summary_large_image" />
    <meta http-equiv="X-UA-Compatible" content="IE=edge" />
    <title>{{.Title}}</title>
  </head>
  <body>
    <p>Redirecting...</p>
    <script>location.replace({{printf "%q" .Redirect}})</script>
  </body>
</html>`))

type cardData struct {
	Title       string
	Description string
	URL         string
	Redirect    string
}

func Handler(queries *db.Queries, uiOrigin string) gin.HandlerFunc {
	return func(c *gin.Context) {
		slug := c.Param("slug")
		if !slugRegex.MatchString(slug) {
			c.String(http.StatusBadRequest, "invalid question slug")
			return
		}
		question, err := queries.GetMarket(c.Request.Context(), slug)
		if err != nil {
			c.String(http.StatusNotFound, "question not found")
			return
		}
		shareURL := fmt.Sprintf("%s/questions/%s", uiOrigin, slug)
		share := cardData{
			Title:       question.Title,
			Description: question.Description,
			URL:         shareURL,
			Redirect:    shareURL,
		}
		c.Header("Content-Type", "text/html; charset=utf-8")
		if err := shareTemplate.Execute(c.Writer, share); err != nil {
			log.Printf("share template: %v", err)
		}
	}
}

// Package boards reads the public job boards that employers publish on
// Greenhouse, Ashby and Lever. These are the vendors' own public data
// endpoints, so nothing here scrapes a web page or touches a job site.
package boards

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"html"
	"io"
	"net/http"
	"net/url"
	"regexp"
	"strings"
	"time"
)

// Posting is one open job, the same shape for every system.
type Posting struct {
	System      string `json:"system"`
	Company     string `json:"company"` // the board name the user listed
	ID          string `json:"id"`      // the vendor's job-post id
	Title       string `json:"title"`
	Location    string `json:"location,omitempty"`
	Workplace   string `json:"workplace,omitempty"` // remote, hybrid, onsite, when published
	Commitment  string `json:"commitment,omitempty"`
	Pay         string `json:"pay,omitempty"`
	URL         string `json:"url"`       // the employer's posting page
	ApplyURL    string `json:"apply_url"` // where to apply, when the vendor gives one
	Posted      string `json:"posted,omitempty"`
	Description string `json:"description,omitempty"` // plain text
}

// Client reads boards. The base addresses are fields so tests can point them
// at a local server; they default to each vendor's public endpoint.
type Client struct {
	HTTP       *http.Client
	Greenhouse string
	Ashby      string
	Lever      string
}

func New() *Client {
	return &Client{
		HTTP: &http.Client{
			Timeout: 30 * time.Second,
			// A public data endpoint never needs to send us elsewhere.
			CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
		},
		Greenhouse: "https://boards-api.greenhouse.io",
		Ashby:      "https://api.ashbyhq.com",
		Lever:      "https://api.lever.co",
	}
}

var token = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9_.-]{0,62}$`)

const maxBody = 128 << 20

// Read returns every open posting on one company's board.
func (c *Client) Read(ctx context.Context, system, company string) ([]Posting, error) {
	if !token.MatchString(company) {
		return nil, fmt.Errorf("%q is not a valid board name.", company)
	}
	switch system {
	case "greenhouse":
		return c.greenhouse(ctx, company)
	case "ashby":
		return c.ashby(ctx, company)
	case "lever":
		return c.lever(ctx, company)
	}
	return nil, fmt.Errorf("Unknown system %q. Use greenhouse, ashby or lever.", system)
}

func (c *Client) get(ctx context.Context, u string, out any) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u, nil)
	if err != nil {
		return err
	}
	req.Header.Set("Accept", "application/json")
	res, err := c.HTTP.Do(req)
	if err != nil {
		return fmt.Errorf("could not reach the board: %w", err)
	}
	defer res.Body.Close()
	switch {
	case res.StatusCode == http.StatusNotFound:
		return errors.New("No board with that name on that system.")
	case res.StatusCode != http.StatusOK:
		return fmt.Errorf("The board returned HTTP %d.", res.StatusCode)
	}
	b, err := io.ReadAll(io.LimitReader(res.Body, maxBody+1))
	if err != nil {
		return err
	}
	if len(b) > maxBody {
		return fmt.Errorf("That board is larger than %d MB, which is too big to read.", maxBody>>20)
	}
	return json.Unmarshal(b, out)
}

func (c *Client) greenhouse(ctx context.Context, co string) ([]Posting, error) {
	var r struct {
		Jobs []struct {
			ID       int64  `json:"id"`
			Title    string `json:"title"`
			URL      string `json:"absolute_url"`
			Updated  string `json:"updated_at"`
			Content  string `json:"content"`
			Location struct {
				Name string `json:"name"`
			} `json:"location"`
		} `json:"jobs"`
	}
	if err := c.get(ctx, c.Greenhouse+"/v1/boards/"+url.PathEscape(co)+"/jobs?content=true", &r); err != nil {
		return nil, err
	}
	out := make([]Posting, 0, len(r.Jobs))
	for _, j := range r.Jobs {
		out = append(out, Posting{System: "greenhouse", Company: co, ID: fmt.Sprint(j.ID), Title: j.Title,
			Location: j.Location.Name, URL: j.URL, ApplyURL: j.URL, Posted: j.Updated,
			Description: Text(html.UnescapeString(j.Content))}) // Greenhouse sends its HTML entity-escaped
	}
	return out, nil
}

func (c *Client) ashby(ctx context.Context, co string) ([]Posting, error) {
	var r struct {
		Jobs []struct {
			ID            string `json:"id"`
			Title         string `json:"title"`
			Location      string `json:"location"`
			WorkplaceType string `json:"workplaceType"`
			Employment    string `json:"employmentType"`
			JobURL        string `json:"jobUrl"`
			ApplyURL      string `json:"applyUrl"`
			Published     string `json:"publishedAt"`
			Plain         string `json:"descriptionPlain"`
			HTML          string `json:"descriptionHtml"`
			Compensation  struct {
				Summary string `json:"compensationTierSummary"`
			} `json:"compensation"`
		} `json:"jobs"`
	}
	if err := c.get(ctx, c.Ashby+"/posting-api/job-board/"+url.PathEscape(co)+"?includeCompensation=true", &r); err != nil {
		return nil, err
	}
	out := make([]Posting, 0, len(r.Jobs))
	for _, j := range r.Jobs {
		d := j.Plain
		if d == "" {
			d = Text(j.HTML)
		}
		out = append(out, Posting{System: "ashby", Company: co, ID: j.ID, Title: j.Title, Location: j.Location,
			Workplace: strings.ToLower(j.WorkplaceType), Commitment: j.Employment, Pay: j.Compensation.Summary,
			URL: j.JobURL, ApplyURL: j.ApplyURL, Posted: j.Published, Description: d})
	}
	return out, nil
}

func (c *Client) lever(ctx context.Context, co string) ([]Posting, error) {
	var r []struct {
		ID         string `json:"id"`
		Text       string `json:"text"`
		HostedURL  string `json:"hostedUrl"`
		ApplyURL   string `json:"applyUrl"`
		Workplace  string `json:"workplaceType"`
		CreatedAt  int64  `json:"createdAt"`
		Plain      string `json:"descriptionPlain"`
		Categories struct {
			Location   string `json:"location"`
			Commitment string `json:"commitment"`
		} `json:"categories"`
		Salary struct {
			Min      float64 `json:"min"`
			Max      float64 `json:"max"`
			Currency string  `json:"currency"`
			Interval string  `json:"interval"`
		} `json:"salaryRange"`
	}
	if err := c.get(ctx, c.Lever+"/v0/postings/"+url.PathEscape(co)+"?mode=json", &r); err != nil {
		return nil, err
	}
	out := make([]Posting, 0, len(r))
	for _, j := range r {
		pay := ""
		if j.Salary.Max > 0 {
			pay = fmt.Sprintf("%.0f-%.0f %s %s", j.Salary.Min, j.Salary.Max, j.Salary.Currency, j.Salary.Interval)
		}
		posted := ""
		if j.CreatedAt > 0 {
			posted = time.UnixMilli(j.CreatedAt).UTC().Format("2006-01-02")
		}
		out = append(out, Posting{System: "lever", Company: co, ID: j.ID, Title: j.Text, Location: j.Categories.Location,
			Workplace: j.Workplace, Commitment: j.Categories.Commitment, Pay: pay, URL: j.HostedURL,
			ApplyURL: j.ApplyURL, Posted: posted, Description: j.Plain})
	}
	return out, nil
}

var (
	breaks = regexp.MustCompile(`(?i)</?(p|div|br|li|ul|ol|h[1-6]|tr)[^>]*>`)
	tags   = regexp.MustCompile(`<[^>]*>`)
	spaces = regexp.MustCompile(`[ \t\r\f\v]+`)
	lines  = regexp.MustCompile(`\n\s*\n+`)
)

// Text turns posting HTML into plain text. The result is data about a job; it
// is never run or followed.
func Text(s string) string {
	s = breaks.ReplaceAllString(s, "\n")
	s = tags.ReplaceAllString(s, "")
	s = html.UnescapeString(s)
	s = spaces.ReplaceAllString(s, " ")
	s = lines.ReplaceAllString(s, "\n")
	return strings.TrimSpace(s)
}

package boards

import (
	"context"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"sync"
	"time"

	"gopkg.in/yaml.v3"
)

// Board is one employer board the tool has learned about. There is no built-in
// list: boards come from search results, pasted links and Indeed companies,
// and are remembered here in the user's private folder.
type Board struct {
	System string `yaml:"system" json:"system"`
	Name   string `yaml:"name" json:"name"`
	Source string `yaml:"source" json:"source"` // how it was found: search, pasted link, indeed, ...
	Added  string `yaml:"added" json:"added"`
}

const RegistryFile = "boards.yaml"

type registry struct {
	Boards []Board `yaml:"boards"`
}

func LoadRegistry(dir string) ([]Board, error) {
	b, err := os.ReadFile(filepath.Join(dir, RegistryFile))
	if os.IsNotExist(err) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	var r registry
	return r.Boards, yaml.Unmarshal(b, &r)
}

// Remember adds boards not already known and reports how many were new.
func Remember(dir string, add []Board) (int, error) {
	have, err := LoadRegistry(dir)
	if err != nil {
		return 0, err
	}
	seen := map[string]bool{}
	for _, b := range have {
		seen[b.System+"/"+strings.ToLower(b.Name)] = true
	}
	n := 0
	for _, b := range add {
		k := b.System + "/" + strings.ToLower(b.Name)
		if seen[k] || !token.MatchString(b.Name) {
			continue
		}
		seen[k] = true
		b.Added = time.Now().UTC().Format("2006-01-02")
		have = append(have, b)
		n++
	}
	if n == 0 {
		return 0, nil
	}
	out, err := yaml.Marshal(registry{have})
	if err != nil {
		return 0, err
	}
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return 0, err
	}
	tmp, err := os.CreateTemp(dir, RegistryFile+".*.tmp")
	if err != nil {
		return 0, err
	}
	defer os.Remove(tmp.Name())
	tmp.Chmod(0o600)
	if _, err := tmp.Write(out); err != nil {
		tmp.Close()
		return 0, err
	}
	if err := tmp.Close(); err != nil {
		return 0, err
	}
	return n, os.Rename(tmp.Name(), filepath.Join(dir, RegistryFile))
}

// ParseURL recognises a job or board address on one of the three systems and
// returns the system, the board name and the job id (empty for a board page).
// The host must be exactly one of the vendors' hosts; nothing else qualifies.
func ParseURL(raw string) (system, board, jobID string, ok bool) {
	u, err := url.Parse(strings.TrimSpace(raw))
	if err != nil || u.Scheme != "https" || u.User != nil {
		return "", "", "", false
	}
	host := strings.ToLower(strings.TrimSuffix(u.Hostname(), "."))
	parts := strings.Split(strings.Trim(u.Path, "/"), "/")
	switch host {
	case "boards.greenhouse.io", "job-boards.greenhouse.io", "job-boards.eu.greenhouse.io", "boards.eu.greenhouse.io":
		system = "greenhouse"
		if parts[0] == "embed" { // boards.greenhouse.io/embed/job_app?for=acme&token=123
			board, jobID = u.Query().Get("for"), u.Query().Get("token")
		} else {
			board = parts[0]
			if len(parts) >= 3 && parts[1] == "jobs" {
				jobID = parts[2]
			}
		}
	case "jobs.lever.co", "jobs.eu.lever.co":
		system, board = "lever", parts[0]
		if len(parts) >= 2 {
			jobID = parts[1]
		}
	case "jobs.ashbyhq.com":
		system, board = "ashby", parts[0]
		if len(parts) >= 2 {
			jobID = parts[1]
		}
	case "jobs.smartrecruiters.com", "careers.smartrecruiters.com":
		system = "smartrecruiters"
		if len(parts) >= 4 && parts[0] == "oneclick-ui" && parts[1] == "company" { // oneclick-ui/company/<Co>/publication/<uuid>
			board = parts[2]
		} else {
			board = parts[0]
			if len(parts) >= 2 {
				jobID = strings.SplitN(parts[1], "-", 2)[0]
			}
		}
	default:
		return "", "", "", false
	}
	if !token.MatchString(board) {
		return "", "", "", false
	}
	return system, board, jobID, true
}

var (
	suffix  = regexp.MustCompile(`(?i)[\s,]+(inc|llc|ltd|corp|corporation|co|company|gmbh|plc|limited)\.?$`)
	nonAlnu = regexp.MustCompile(`[^a-z0-9]+`)
)

// Slugs guesses the board names a company might use, from its display name.
func Slugs(company string) []string {
	c := strings.TrimSpace(suffix.ReplaceAllString(strings.TrimSpace(company), ""))
	words := strings.Fields(nonAlnu.ReplaceAllString(strings.ToLower(c), " "))
	if len(words) == 0 {
		return nil
	}
	var out []string
	add := func(s string) {
		for _, e := range out {
			if e == s {
				return
			}
		}
		if token.MatchString(s) {
			out = append(out, s)
		}
	}
	add(strings.Join(words, ""))
	add(strings.Join(words, "-"))
	if len(words) > 1 {
		add(words[0])
	}
	return out
}

// Find looks for a company's boards by trying its likely names on each
// system. A name that exists on a system returns jobs; others return nothing.
// It cannot tell two companies that share a name apart, so the caller shows
// the user what it found.
func (c *Client) Find(ctx context.Context, company string) []Board {
	var found []Board
	var mu sync.Mutex
	var wg sync.WaitGroup
	for _, slug := range Slugs(company) {
		for _, sys := range []string{"greenhouse", "ashby", "lever", "smartrecruiters"} {
			wg.Add(1)
			go func(sys, slug string) {
				defer wg.Done()
				if jobs, err := c.Read(ctx, sys, slug); err == nil && len(jobs) > 0 {
					mu.Lock()
					found = append(found, Board{System: sys, Name: slug, Source: "found by company name"})
					mu.Unlock()
				}
			}(sys, slug)
		}
	}
	wg.Wait()
	sort.Slice(found, func(i, j int) bool { return found[i].System+found[i].Name < found[j].System+found[j].Name })
	return found
}

// Match reports whether a posting's title or location contains any of the
// whole words. No words means everything matches.
func Match(p Posting, words []string) bool {
	if len(words) == 0 {
		return true
	}
	hay := strings.ToLower(p.Title + " " + p.Location)
	for _, w := range words {
		if regexp.MustCompile(`(^|[^a-z0-9])` + regexp.QuoteMeta(w) + `($|[^a-z0-9])`).MatchString(hay) {
			return true
		}
	}
	return false
}

// inDescription is true if the description has any of the whole words, or no
// words were asked for.
func inDescription(p Posting, words []string) bool {
	if len(words) == 0 {
		return true
	}
	return Match(Posting{Title: p.Description}, words)
}

// SearchResult is what reading every remembered board produced.
type SearchResult struct {
	BoardsRead   int       `json:"boards_read"`
	BoardsFailed []string  `json:"boards_failed"`
	OnBoards     int       `json:"on_boards"`
	Matched      int       `json:"matched"`
	Jobs         []Posting `json:"jobs"`
}

// Search reads every board in the list (a few at a time), keeps the postings
// whose title or location has a word in words and whose description has a word in inText (when given), drops duplicates, and puts the newest first.
func (c *Client) Search(ctx context.Context, bs []Board, words, inText []string) SearchResult {
	var mu sync.Mutex
	var wg sync.WaitGroup
	sem := make(chan struct{}, 6)
	res := SearchResult{BoardsFailed: []string{}, Jobs: []Posting{}}
	seen := map[string]bool{}
	for _, b := range bs {
		wg.Add(1)
		go func(b Board) {
			defer wg.Done()
			sem <- struct{}{}
			defer func() { <-sem }()
			ps, err := c.Read(ctx, b.System, b.Name)
			mu.Lock()
			defer mu.Unlock()
			if err != nil {
				res.BoardsFailed = append(res.BoardsFailed, b.System+"/"+b.Name)
				return
			}
			res.BoardsRead++
			res.OnBoards += len(ps)
			for _, p := range ps {
				k := p.System + "/" + p.Company + "/" + p.ID
				if seen[k] || !Match(p, words) || !inDescription(p, inText) {
					continue
				}
				seen[k] = true
				if r := []rune(p.Description); len(r) > 6000 {
					p.Description = string(r[:6000])
				}
				res.Jobs = append(res.Jobs, p)
			}
		}(b)
	}
	wg.Wait()
	sort.Strings(res.BoardsFailed)
	sort.SliceStable(res.Jobs, func(i, j int) bool {
		if res.Jobs[i].Posted != res.Jobs[j].Posted {
			return res.Jobs[i].Posted > res.Jobs[j].Posted
		}
		return res.Jobs[i].System+res.Jobs[i].Company+res.Jobs[i].ID < res.Jobs[j].System+res.Jobs[j].Company+res.Jobs[j].ID
	})
	res.Matched = len(res.Jobs)
	return res
}

package boards

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func serve(t *testing.T, routes map[string]string) *Client {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if body, ok := routes[r.URL.Path]; ok {
			w.Write([]byte(body))
			return
		}
		http.NotFound(w, r)
	}))
	t.Cleanup(srv.Close)
	c := New()
	c.Greenhouse, c.Ashby, c.Lever = srv.URL, srv.URL, srv.URL
	return c
}

func TestReadAllThree(t *testing.T) {
	c := serve(t, map[string]string{
		"/v1/boards/acme/jobs":        `{"jobs":[{"id":42,"title":"Go Engineer","absolute_url":"https://boards.greenhouse.io/acme/jobs/42","location":{"name":"Remote"},"updated_at":"2026-12-01","content":"&lt;p&gt;Build &lt;b&gt;Go&lt;/b&gt; services&lt;/p&gt;&lt;ul&gt;&lt;li&gt;Kubernetes&lt;/li&gt;&lt;/ul&gt;"}]}`,
		"/posting-api/job-board/acme": `{"jobs":[{"id":"a1","title":"Backend","location":"NYC","workplaceType":"Hybrid","employmentType":"FullTime","jobUrl":"https://jobs.ashbyhq.com/acme/a1","applyUrl":"https://jobs.ashbyhq.com/acme/a1/application","descriptionPlain":"Plain text","compensation":{"compensationTierSummary":"$150K - $180K"}}]}`,
		"/v0/postings/acme":           `[{"id":"l1","text":"SRE","hostedUrl":"https://jobs.lever.co/acme/l1","applyUrl":"https://jobs.lever.co/acme/l1/apply","workplaceType":"remote","createdAt":1764547200000,"descriptionPlain":"Run things","categories":{"location":"Austin","commitment":"Full-time"},"salaryRange":{"min":120000,"max":150000,"currency":"USD","interval":"per-year-salary"}}]`,
	})
	ctx := context.Background()
	gh, err := c.Read(ctx, "greenhouse", "acme")
	if err != nil || len(gh) != 1 || gh[0].ID != "42" || gh[0].Location != "Remote" ||
		!strings.Contains(gh[0].Description, "Build Go services") || !strings.Contains(gh[0].Description, "Kubernetes") || strings.Contains(gh[0].Description, "<") {
		t.Fatalf("greenhouse: %+v %v", gh, err)
	}
	ab, err := c.Read(ctx, "ashby", "acme")
	if err != nil || ab[0].Workplace != "hybrid" || ab[0].Pay != "$150K - $180K" || ab[0].ApplyURL == "" {
		t.Fatalf("ashby: %+v %v", ab, err)
	}
	lv, err := c.Read(ctx, "lever", "acme")
	if err != nil || lv[0].Posted != "2025-12-01" || !strings.Contains(lv[0].Pay, "120000-150000 USD") {
		t.Fatalf("lever: %+v %v", lv, err)
	}
}

func TestReadRefusals(t *testing.T) {
	c := serve(t, nil)
	ctx := context.Background()
	for _, name := range []string{"", "../etc", "a/b", "a b", "a?x=1", strings.Repeat("a", 80)} {
		if _, err := c.Read(ctx, "greenhouse", name); err == nil {
			t.Errorf("%q accepted", name)
		}
	}
	if _, err := c.Read(ctx, "workday", "acme"); err == nil {
		t.Error("unknown system accepted")
	}
	if _, err := c.Read(ctx, "lever", "nobody"); err == nil || !strings.Contains(err.Error(), "No board") {
		t.Errorf("missing board: %v", err)
	}
}

func TestRedirectIsNotFollowed(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, "https://www.linkedin.com/", http.StatusFound)
	}))
	defer srv.Close()
	c := New()
	c.Lever = srv.URL
	if _, err := c.Read(context.Background(), "lever", "acme"); err == nil {
		t.Fatal("a redirect off the board was followed")
	}
}

func TestParseURL(t *testing.T) {
	cases := []struct {
		in, sys, board, id string
		ok                 bool
	}{
		{"https://boards.greenhouse.io/acme/jobs/123?gh_src=x", "greenhouse", "acme", "123", true},
		{"https://job-boards.greenhouse.io/acme", "greenhouse", "acme", "", true},
		{"https://boards.greenhouse.io/embed/job_app?for=acme&token=9", "greenhouse", "acme", "9", true},
		{"https://jobs.lever.co/acme/abc-def/apply", "lever", "acme", "abc-def", true},
		{"https://jobs.ashbyhq.com/acme/uuid-1", "ashby", "acme", "uuid-1", true},
		{"https://evil.example.com/boards.greenhouse.io/acme", "", "", "", false},
		{"https://boards.greenhouse.io.evil.com/acme", "", "", "", false},
		{"http://jobs.lever.co/acme", "", "", "", false},
		{"https://www.linkedin.com/jobs/view/1", "", "", "", false},
	}
	for _, c := range cases {
		s, b, id, ok := ParseURL(c.in)
		if s != c.sys || b != c.board || id != c.id || ok != c.ok {
			t.Errorf("%s: got %s %s %s %v", c.in, s, b, id, ok)
		}
	}
}

func TestSlugs(t *testing.T) {
	got := strings.Join(Slugs("Jack Henry & Associates, Inc."), ",")
	if got != "jackhenryassociates,jack-henry-associates,jack" {
		t.Fatal(got)
	}
	if len(Slugs("  ")) != 0 {
		t.Fatal("empty name produced guesses")
	}
}

func TestSearchDedupesAndFilters(t *testing.T) {
	c := serve(t, map[string]string{
		"/v1/boards/one/jobs": `{"jobs":[{"id":1,"title":"Go Engineer","location":{"name":"Chicago"},"updated_at":"2026-12-02"},{"id":2,"title":"Sales Lead","location":{"name":"Chicago"},"updated_at":"2026-12-03"}]}`,
		"/v0/postings/two":    `[{"id":"x","text":"Senior Go Developer","createdAt":1764547200000,"categories":{}}]`,
	})
	res := c.Search(context.Background(), []Board{{System: "greenhouse", Name: "one"}, {System: "greenhouse", Name: "one"}, {System: "lever", Name: "two"}, {System: "lever", Name: "gone"}}, []string{"go"}, nil)
	if res.BoardsRead != 3 || len(res.BoardsFailed) != 1 || res.Matched != 2 || res.OnBoards != 5 {
		t.Fatalf("%+v", res)
	}
	if res.Jobs[0].Title != "Go Engineer" {
		t.Fatalf("not newest first: %+v", res.Jobs)
	}
}

func TestRegistryRemembersOnce(t *testing.T) {
	dir := t.TempDir()
	n, err := Remember(dir, []Board{{System: "lever", Name: "acme"}, {System: "lever", Name: "ACME"}, {System: "ashby", Name: "bad name"}})
	if err != nil || n != 1 {
		t.Fatal(n, err)
	}
	if n, _ := Remember(dir, []Board{{System: "lever", Name: "acme"}}); n != 0 {
		t.Fatal("added twice")
	}
	if bs, _ := LoadRegistry(dir); len(bs) != 1 {
		t.Fatal(bs)
	}
}

func TestOversizedBoardGivesAClearError(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte("["))
		chunk := []byte(strings.Repeat(" ", 1<<20))
		for i := 0; i < 130; i++ {
			w.Write(chunk)
		}
	}))
	defer srv.Close()
	c := New()
	c.Lever = srv.URL
	if _, err := c.Read(context.Background(), "lever", "big"); err == nil || !strings.Contains(err.Error(), "too big") {
		t.Fatalf("%v", err)
	}
}

func TestSmartRecruitersPagingAndDetail(t *testing.T) {
	page1 := `{"totalFound":101,"content":[` + strings.Repeat(`{"id":"1","name":"Go Dev","releasedDate":"2026-12-01","location":{"fullLocation":"Remote, US","remote":true},"typeOfEmployment":{"label":"Full-time"}},`, 99) + `{"id":"2","name":"Ops","location":{"fullLocation":"NYC"},"typeOfEmployment":{"label":"Full-time"}}]}`
	page2 := `{"totalFound":101,"content":[{"id":"3","name":"Last","location":{"fullLocation":"LA"},"typeOfEmployment":{}}]}`
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case r.URL.Path == "/v1/companies/acme/postings" && r.URL.Query().Get("offset") == "0":
			w.Write([]byte(page1))
		case r.URL.Path == "/v1/companies/acme/postings":
			w.Write([]byte(page2))
		case r.URL.Path == "/v1/companies/acme/postings/3":
			w.Write([]byte(`{"id":"3","name":"Last","postingUrl":"https://jobs.smartrecruiters.com/acme/3-last","applyUrl":"https://jobs.smartrecruiters.com/acme/3-last?oga=true","jobAd":{"sections":{"jobDescription":{"title":"Job","text":"<p>Build <b>Go</b></p>"}}}}`))
		default:
			http.NotFound(w, r)
		}
	}))
	defer srv.Close()
	c := New()
	c.Smart = srv.URL
	ps, err := c.Read(context.Background(), "smartrecruiters", "acme")
	if err != nil || len(ps) != 101 || ps[0].Workplace != "remote" || ps[100].ID != "3" {
		t.Fatalf("%d %v", len(ps), err)
	}
	d, err := c.SmartDetail(context.Background(), "acme", "3")
	if err != nil || !strings.Contains(d.Description, "Build Go") || !strings.Contains(d.ApplyURL, "oga=true") {
		t.Fatalf("%+v %v", d, err)
	}
	for _, in := range []struct{ u, b, id string }{
		{"https://jobs.smartrecruiters.com/Mirantis/744000139652839-full-stack-software-engineer", "Mirantis", "744000139652839"},
		{"https://jobs.smartrecruiters.com/oneclick-ui/company/Mirantis/publication/08e6e1b0-195f", "Mirantis", ""},
	} {
		s, b, id, ok := ParseURL(in.u)
		if !ok || s != "smartrecruiters" || b != in.b || id != in.id {
			t.Errorf("%s: %s %s %s %v", in.u, s, b, id, ok)
		}
	}
}

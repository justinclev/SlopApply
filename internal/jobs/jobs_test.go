package jobs

import (
	"net/netip"
	"strings"
	"testing"
)

func fake(ip string) Resolver {
	return func(string) ([]netip.Addr, error) { return []netip.Addr{netip.MustParseAddr(ip)}, nil }
}

func TestCheckURLRefusals(t *testing.T) {
	for _, u := range []string{
		"https://www.linkedin.com/jobs/view/123", "https://linkedin.com/x", "https://lnkd.in/abc",
		"https://www.glassdoor.com/job", "https://www.glassdoor.co.uk/job", "https://indeed.com/viewjob",
		"https://de.indeed.com/x", "https://uk.linkedin.com/x", "https://WWW.LINKEDIN.COM./x",
		"http://boards.greenhouse.io/acme/jobs/1", "ftp://example.com/x", "https://user:pw@example.com/x",
		"https://localhost/x", "https://foo.localhost/x", "https://127.0.0.1/x", "https://[::1]/x",
		"https://10.0.0.5/x", "https://169.254.169.254/latest", "https://[::ffff:192.168.1.1]/x", "not a url", "",
	} {
		if _, err := CheckURL(u, fake("93.184.216.34")); err == nil {
			t.Errorf("%q should be refused", u)
		}
	}
	// a host that resolves to a private address is refused
	if _, err := CheckURL("https://careers.example.com/job/1", fake("10.1.2.3")); err == nil {
		t.Error("a host resolving to a private address should be refused")
	}
}

func TestCheckURLAccepts(t *testing.T) {
	got, err := CheckURL("https://boards.greenhouse.io/Acme/jobs/1#apply", fake("93.184.216.34"))
	if err != nil || got != "https://boards.greenhouse.io/Acme/jobs/1" {
		t.Fatalf("%q %v", got, err)
	}
	if _, err := CheckURL("https://jackhenry.avature.net/careers/JobDetail?jobId=17487", fake("93.184.216.34")); err != nil {
		t.Fatal(err)
	}
	// an unrelated host that merely contains a blocked word is fine
	if _, err := CheckURL("https://indeedcorp.example.com/x", fake("93.184.216.34")); err != nil {
		t.Fatal(err)
	}
}

func TestAddJob(t *testing.T) {
	dir := t.TempDir()
	if _, _, err := Add(dir, Job{URL: "https://a.example.com/1", FoundVia: "somewhere"}); err == nil {
		t.Error("bad found_via accepted")
	}
	if _, _, err := Add(dir, Job{FoundVia: "referral", Title: "Eng"}); err == nil {
		t.Error("a job with no address and no company accepted")
	}
	j, dup, err := Add(dir, Job{URL: "https://a.example.com/1", FoundVia: "LinkedIn"})
	if err != nil || dup || j.Status != "new" || !strings.HasPrefix(j.ID, "job-") {
		t.Fatalf("%+v %v %v", j, dup, err)
	}
	j2, dup, _ := Add(dir, Job{URL: "https://a.example.com/1", FoundVia: "referral"})
	if !dup || j2.ID != j.ID {
		t.Fatal("the same address was added twice")
	}
	if all, _ := Load(dir); len(all) != 1 {
		t.Fatalf("%d jobs", len(all))
	}
}

func TestJobStates(t *testing.T) {
	dir := t.TempDir()
	j, _, _ := Add(dir, Job{URL: "https://a.example.com/1", FoundVia: "board search"})
	if _, err := SetStatus(dir, j.ID, "flying"); err == nil {
		t.Fatal("unknown state accepted")
	}
	if _, err := SetStatus(dir, "job-nope", "picked"); err == nil {
		t.Fatal("unknown job accepted")
	}
	if got, err := SetStatus(dir, j.ID, "applied"); err != nil || got.Status != "applied" {
		t.Fatal(got, err)
	}
	if k, ok := Known(dir, "https://a.example.com/1"); !ok || k.Status != "applied" {
		t.Fatal("status not kept")
	}
	// adding the same job again does not reset its state
	if again, dup, _ := Add(dir, Job{URL: "https://a.example.com/1", FoundVia: "referral"}); !dup || again.Status != "applied" {
		t.Fatalf("re-add reset the state: %+v", again)
	}
}

// Package profile holds the user's search answers and settings (profile.yaml).
// It has no Claude dependency, so it can move into Callback later.
package profile

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"gopkg.in/yaml.v3"
)

// FileName is the profile's name inside the private data folder.
const FileName = "profile.yaml"

type Pay struct {
	SalaryMin   *int    `yaml:"salary_min" json:"salary_min"`
	HourlyMin   *int    `yaml:"hourly_min" json:"hourly_min"`
	Expectation *string `yaml:"expectation" json:"expectation"` // what to enter on forms; never invented
}

type Search struct {
	Titles        []string `yaml:"titles" json:"titles"`
	Pay           Pay      `yaml:"pay" json:"pay"`
	Employment    []string `yaml:"employment" json:"employment"`         // full_time, part_time, contract, contract_to_hire, direct_hire
	Workplace     []string `yaml:"workplace" json:"workplace"`           // remote, hybrid, office
	RemoteRegions []string `yaml:"remote_regions" json:"remote_regions"` // countries or time zones
	Locations     []string `yaml:"locations" json:"locations"`           // city and commute distance
	Stack         []string `yaml:"stack" json:"stack"`
	DealBreakers  []string `yaml:"deal_breakers" json:"deal_breakers"`
	Companies     []string `yaml:"companies" json:"companies"` // the company registry
	Exclude       []string `yaml:"exclude" json:"exclude"`
	Required      []string `yaml:"required" json:"required"` // the rest are preferred
}

type Results struct {
	Retrieve int    `yaml:"retrieve" json:"retrieve"`
	Details  int    `yaml:"details" json:"details"`
	Show     string `yaml:"show" json:"show"` // a number, or "all"
}

type Links struct {
	Glassdoor string `yaml:"glassdoor" json:"glassdoor"` // home; search only once Glassdoor's permission is confirmed
}

type Documents struct {
	CoverLetter string `yaml:"cover_letter" json:"cover_letter"` // always or when_asked
}

type Review struct {
	MaxRounds int `yaml:"max_rounds" json:"max_rounds"`
}

type Approval struct {
	Documents string `yaml:"documents" json:"documents"` // need or auto
	Submit    string `yaml:"submit" json:"submit"`       // need, or auto on validated form types only
}

type Queue struct {
	LookAhead     int  `yaml:"look_ahead" json:"look_ahead"`
	BatchApproval bool `yaml:"batch_approval" json:"batch_approval"`
	MaxParked     int  `yaml:"max_parked" json:"max_parked"`
}

type Pace struct {
	DailyCap     int  `yaml:"daily_cap" json:"daily_cap"`
	PauseMinutes int  `yaml:"pause_minutes" json:"pause_minutes"`
	PerCompany   bool `yaml:"per_company" json:"per_company"`
}

type Profile struct {
	Search    Search    `yaml:"search" json:"search"`
	Results   Results   `yaml:"results" json:"results"`
	Links     Links     `yaml:"links" json:"links"`
	Documents Documents `yaml:"documents" json:"documents"`
	Review    Review    `yaml:"review" json:"review"`
	Approval  Approval  `yaml:"approval" json:"approval"`
	Queue     Queue     `yaml:"queue" json:"queue"`
	Pace      Pace      `yaml:"pace" json:"pace"`
}

var (
	EmploymentOptions = []string{"full_time", "part_time", "contract", "contract_to_hire", "direct_hire"}
	WorkplaceOptions  = []string{"remote", "hybrid", "office"}
)

// Default returns the starting settings from the design doc. The search
// answers are empty: only the user supplies them.
func Default() Profile {
	return Profile{
		Search:    Search{Required: []string{"titles", "pay", "employment", "workplace"}},
		Results:   Results{Retrieve: 100, Details: 20, Show: "10"},
		Links:     Links{Glassdoor: "home"},
		Documents: Documents{CoverLetter: "always"},
		Review:    Review{MaxRounds: 4},
		Approval:  Approval{Documents: "need", Submit: "need"},
		Queue:     Queue{LookAhead: 1, MaxParked: 3},
		Pace:      Pace{DailyCap: 10, PauseMinutes: 10},
	}
}

// DataDir is the private folder for personal data, outside the repo.
// SLOPAPPLY_DATA overrides it (used by tests).
func DataDir() (string, error) {
	if d := os.Getenv("SLOPAPPLY_DATA"); d != "" {
		return d, nil
	}
	cfg, err := os.UserConfigDir() // ~/Library/Application Support on macOS
	if err != nil {
		return "", err
	}
	return filepath.Join(cfg, "SlopApply"), nil
}

// Load reads the profile. A missing file returns the defaults and ok=false.
func Load(dir string) (p Profile, ok bool, err error) {
	b, err := os.ReadFile(filepath.Join(dir, FileName))
	if errors.Is(err, os.ErrNotExist) {
		return Default(), false, nil
	}
	if err != nil {
		return Profile{}, false, err
	}
	p = Default()
	if err := yaml.Unmarshal(b, &p); err != nil {
		return Profile{}, false, fmt.Errorf("reading %s: %w", FileName, err)
	}
	return p, true, nil
}

// Save writes the profile atomically with owner-only permissions.
func Save(dir string, p Profile) error {
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return err
	}
	b, err := yaml.Marshal(p)
	if err != nil {
		return err
	}
	tmp, err := os.CreateTemp(dir, FileName+".*.tmp")
	if err != nil {
		return err
	}
	defer os.Remove(tmp.Name())
	if err := tmp.Chmod(0o600); err != nil {
		tmp.Close()
		return err
	}
	if _, err := tmp.Write(b); err != nil {
		tmp.Close()
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	return os.Rename(tmp.Name(), filepath.Join(dir, FileName))
}

// Validate checks the answers search cannot start without, and that every
// choice is a known value. It returns one message per problem.
func (p Profile) Validate() []string {
	var errs []string
	s := p.Search
	if len(s.Titles) == 0 {
		errs = append(errs, "Add at least one job title.")
	}
	if s.Pay.SalaryMin == nil && s.Pay.HourlyMin == nil {
		errs = append(errs, "Add a minimum salary, a minimum hourly rate, or both.")
	}
	for _, v := range []*int{s.Pay.SalaryMin, s.Pay.HourlyMin} {
		if v != nil && *v <= 0 {
			errs = append(errs, "Pay minimums must be positive numbers.")
			break
		}
	}
	if len(s.Employment) == 0 {
		errs = append(errs, "Choose at least one employment term.")
	}
	if bad := unknown(s.Employment, EmploymentOptions); bad != "" {
		errs = append(errs, "Unknown employment term: "+bad+".")
	}
	if len(s.Workplace) == 0 {
		errs = append(errs, "Choose remote, hybrid, office, or a mix.")
	}
	if bad := unknown(s.Workplace, WorkplaceOptions); bad != "" {
		errs = append(errs, "Unknown workplace: "+bad+".")
	}
	if (contains(s.Workplace, "hybrid") || contains(s.Workplace, "office")) && len(s.Locations) == 0 {
		errs = append(errs, "Hybrid or office work needs at least one city.")
	}
	return errs
}

func contains(list []string, v string) bool { return slices.Contains(list, v) }

func unknown(got, allowed []string) string {
	var bad []string
	for _, g := range got {
		if !contains(allowed, g) {
			bad = append(bad, g)
		}
	}
	return strings.Join(bad, ", ")
}

// Package jobs holds the jobs the user adds and the check that decides which
// addresses the tool may ever fetch.
package jobs

import (
	"errors"
	"fmt"
	"net"
	"net/netip"
	"net/url"
	"strings"

	"golang.org/x/net/idna"
)

// Job sites the tool never opens, reads or scrapes. A pasted link to one of
// them is refused, and the user is asked for the employer's own address.
var blockedSites = []string{"linkedin.com", "lnkd.in", "glassdoor.com", "indeed.com"}

// A site's country domains (glassdoor.co.uk, indeed.de, ...) are blocked by
// their registrable name.
var blockedNames = []string{"linkedin", "glassdoor", "indeed"}

var ErrJobSite = errors.New("That is a job site, and SlopApply never opens it. Open the job there yourself, then paste the employer's own posting or apply address.")

// Resolver looks up a host's addresses. It is a parameter so tests need no network.
type Resolver func(host string) ([]netip.Addr, error)

// SystemResolver uses the operating system's DNS.
func SystemResolver(host string) ([]netip.Addr, error) {
	ips, err := net.LookupIP(host)
	if err != nil {
		return nil, err
	}
	var out []netip.Addr
	for _, ip := range ips {
		if a, ok := netip.AddrFromSlice(ip); ok {
			out = append(out, a.Unmap())
		}
	}
	return out, nil
}

// CheckURL parses a pasted address and says whether it may be fetched. It
// returns the cleaned address. The same check must run again on every
// redirect, and CheckAddr on the address actually connected to.
func CheckURL(raw string, resolve Resolver) (string, error) {
	u, err := url.Parse(strings.TrimSpace(raw))
	if err != nil || u.Host == "" {
		return "", errors.New("That is not a web address.")
	}
	if u.Scheme != "https" {
		return "", errors.New("Only https addresses are accepted.")
	}
	if u.User != nil {
		return "", errors.New("Addresses with a user name or password in them are refused.")
	}
	host := strings.TrimSuffix(strings.ToLower(u.Hostname()), ".")
	if host == "" {
		return "", errors.New("That is not a web address.")
	}
	if ascii, err := idna.Lookup.ToASCII(host); err == nil {
		host = ascii
	} else {
		return "", errors.New("That host name is not valid.")
	}
	if host == "localhost" || strings.HasSuffix(host, ".localhost") || strings.HasSuffix(host, ".local") || strings.HasSuffix(host, ".internal") {
		return "", errors.New("Local addresses are refused.")
	}
	if ip, err := netip.ParseAddr(host); err == nil {
		if err := CheckAddr(ip); err != nil {
			return "", err
		}
	} else {
		if isJobSite(host) {
			return "", ErrJobSite
		}
		if resolve != nil {
			ips, err := resolve(host)
			if err != nil {
				return "", fmt.Errorf("Could not look up %s.", host)
			}
			for _, ip := range ips {
				if err := CheckAddr(ip); err != nil {
					return "", err
				}
			}
		}
	}
	u.Host = host
	if p := u.Port(); p != "" {
		u.Host = net.JoinHostPort(host, p)
	}
	u.Fragment = ""
	return u.String(), nil
}

// CheckAddr refuses private, loopback, link-local and other non-public addresses.
func CheckAddr(ip netip.Addr) error {
	ip = ip.Unmap()
	if ip.IsLoopback() || ip.IsPrivate() || ip.IsLinkLocalUnicast() || ip.IsLinkLocalMulticast() ||
		ip.IsMulticast() || ip.IsUnspecified() || !ip.IsGlobalUnicast() {
		return errors.New("That address points at a private or local network and is refused.")
	}
	return nil
}

func isJobSite(host string) bool {
	for _, s := range blockedSites {
		if host == s || strings.HasSuffix(host, "."+s) {
			return true
		}
	}
	labels := strings.Split(host, ".")
	for _, l := range labels[:len(labels)-1] { // any label except the final TLD
		for _, n := range blockedNames {
			if l == n {
				return true
			}
		}
	}
	return false
}

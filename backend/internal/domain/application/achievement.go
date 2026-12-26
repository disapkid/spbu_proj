package application

import (
	"net/netip"
	"net/url"
	"regexp"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"

	"golang.org/x/net/idna"

	domainerrors "spbu_proj/internal/domain/errors"
)

type Achievement struct {
	CategoryCode string
	Description  string
	Links        []string
	Documents    []Document
}

func (a Achievement) Category() (AchievementCategory, bool) {
	for _, category := range AchievementCategories() {
		if category.Code == a.CategoryCode {
			return category, true
		}
	}
	return AchievementCategory{}, false
}

func (a Achievement) Validate() error {
	if _, ok := a.Category(); !ok {
		return domainerrors.ErrUnknownCategory
	}
	if strings.TrimSpace(a.Description) == "" {
		return domainerrors.ErrMissingDescription
	}
	links, err := evidenceLinks(a.Links)
	if err != nil {
		return err
	}
	if len(links) > 0 {
		return nil
	}
	for _, doc := range a.Documents {
		if strings.TrimSpace(doc.Name) != "" && doc.Size > 0 {
			return nil
		}
	}
	return domainerrors.ErrMissingEvidence
}

func (a *Achievement) PrepareDraft() error {
	if a.CategoryCode != "" {
		if _, ok := a.Category(); !ok {
			return domainerrors.ErrUnknownCategory
		}
	}
	links, err := evidenceLinks(a.Links)
	if err != nil {
		return err
	}
	a.Links = links
	return nil
}

func evidenceLinks(values []string) ([]string, error) {
	var links []string
	for _, value := range values {
		link := strings.TrimSpace(value)
		if link == "" {
			continue
		}
		if !validEvidenceLink(link) {
			return nil, domainerrors.ErrInvalidEvidenceLink
		}
		links = append(links, link)
	}
	return links, nil
}

var (
	// Apply browser-style IDNA mapping before checking host characters and IPv4.
	webDomain          = idna.New(idna.MapForLookup(), idna.StrictDomainName(false), idna.CheckHyphens(false), idna.BidiRule())
	registrationNumber = regexp.MustCompile(`^[0-9.-]{3,}$`)
	numericHostSuffix  = regexp.MustCompile(`(?i)(^|\.)([0-9]+|0x[0-9a-f]*)\.?$`)
)

func validEvidenceLink(link string) bool {
	if registrationNumber.MatchString(link) {
		return strings.ContainsAny(link, "0123456789")
	}
	if strings.Contains(link, `\`) || strings.ContainsFunc(link, func(r rune) bool {
		return r < 0x20 || r == 0x7f || unicode.IsSpace(r)
	}) {
		return false
	}
	u, err := url.Parse(link)
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") {
		return false
	}
	if !validWebHost(u) {
		return false
	}
	// Parse checks escapes in the path and fragment but leaves RawQuery untouched.
	if _, err := url.QueryUnescape(u.RawQuery); err != nil {
		return false
	}
	if port := u.Port(); port != "" {
		if _, err := strconv.ParseUint(port, 10, 16); err != nil {
			return false
		}
	}
	return true
}

func validWebHost(u *url.URL) bool {
	host := u.Hostname()
	if !utf8.ValidString(host) {
		return false
	}
	if strings.HasPrefix(u.Host, "[") {
		addr, err := netip.ParseAddr(host)
		return err == nil && addr.Is6() && addr.Zone() == ""
	}
	ascii, err := webDomain.ToASCII(host)
	if err != nil || ascii == "" || strings.ContainsAny(ascii, " #/:<>?@[\\]^|%") {
		return false
	}
	if numericHostSuffix.MatchString(ascii) {
		addr, err := netip.ParseAddr(strings.TrimSuffix(host, "."))
		return err == nil && addr.Is4()
	}
	return true
}

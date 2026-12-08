// Package erd models the Earth as a set of entities (Climate, Oceans, Core and
// so on) that interface with each other across boundaries.
//
// The entities, their domains and sub-domains come from docs/domain-map.md,
// which is embedded and parsed at load time so the document stays the single
// source of truth.
package erd

import (
	"bufio"
	_ "embed"
	"fmt"
	"regexp"
	"strings"
)

//go:embed docs/domain-map.md
var domainMap string

// Status says how settled a domain or sub-domain is.
type Status string

const (
	Established Status = "established"
	Speculative Status = "speculative"
	Theoretical Status = "theoretical"
	// Overturned marks a link or item shown to be wrong. It is kept, not
	// deleted, with the reason recorded in provenance.
	Overturned Status = "overturned"
)

// SubDomain is one topic inside a domain. It may hold finer items of its own.
type SubDomain struct {
	ID     string      `json:"id"`
	Name   string      `json:"name"`
	Status Status      `json:"status"`
	Items  []SubDomain `json:"items,omitempty"`
}

// Domain groups related sub-domains within an entity.
type Domain struct {
	ID         string      `json:"id"`
	Name       string      `json:"name"`
	Status     Status      `json:"status"`
	SubDomains []SubDomain `json:"subDomains"`
}

// Entity is one top-level part of Erd, such as Climate or Mantle.
type Entity struct {
	ID          string   `json:"id"`
	Name        string   `json:"name"`
	Description string   `json:"description,omitempty"`
	Domains     []Domain `json:"domains"`
}

// Domain returns the entity's domain with the given ID.
func (e *Entity) Domain(id string) (*Domain, bool) {
	for i := range e.Domains {
		if e.Domains[i].ID == id {
			return &e.Domains[i], true
		}
	}
	return nil, false
}

// Catalog is the ordered set of all entities.
type Catalog struct {
	Entities []Entity `json:"entities"`
	byID     map[string]int
}

// Entity returns the entity with the given ID.
func (c *Catalog) Entity(id string) (*Entity, bool) {
	i, ok := c.byID[id]
	if !ok {
		return nil, false
	}
	return &c.Entities[i], true
}

// LoadCatalog parses the embedded domain map.
func LoadCatalog() (*Catalog, error) {
	return ParseDomainMap(domainMap)
}

var (
	reEntity    = regexp.MustCompile(`^## (.+)$`)
	reDomain    = regexp.MustCompile(`^\d+\. \*\*(.+?)\*\*(.*?):\s*(.*)$`)
	reNestedSub = regexp.MustCompile(`^\s{2,}- \*\*(.+?)\*\*(.*?):\s*(.*)$`)
	reNested    = regexp.MustCompile(`^\s{2,}- (.+)$`)
	reTag       = regexp.MustCompile(`\s*\*\((speculative|theoretical)\)\*`)
	reNonSlug   = regexp.MustCompile(`[^a-z0-9]+`)
)

// ParseDomainMap builds a catalog from a domain-map document.
func ParseDomainMap(doc string) (*Catalog, error) {
	c := &Catalog{byID: map[string]int{}}
	var ent *Entity
	var dom *Domain

	sc := bufio.NewScanner(strings.NewReader(doc))
	for n := 1; sc.Scan(); n++ {
		line := strings.TrimRight(sc.Text(), " ")
		switch {
		case reEntity.MatchString(line):
			name := reEntity.FindStringSubmatch(line)[1]
			id := Slug(name)
			if _, dup := c.byID[id]; dup {
				return nil, fmt.Errorf("line %d: duplicate entity %q", n, name)
			}
			c.Entities = append(c.Entities, Entity{ID: id, Name: name})
			c.byID[id] = len(c.Entities) - 1
			ent, dom = &c.Entities[len(c.Entities)-1], nil

		case ent == nil:
			// Preamble before the first entity.

		case reDomain.MatchString(line):
			m := reDomain.FindStringSubmatch(line)
			st := statusOf(m[2])
			ent.Domains = append(ent.Domains, Domain{
				ID:         Slug(m[1]),
				Name:       m[1],
				Status:     st,
				SubDomains: inherit(splitItems(m[3]), st),
			})
			dom = &ent.Domains[len(ent.Domains)-1]

		case dom != nil && reNestedSub.MatchString(line):
			m := reNestedSub.FindStringSubmatch(line)
			st := statusOf(m[2])
			if st == Established {
				st = dom.Status
			}
			dom.SubDomains = append(dom.SubDomains, SubDomain{
				ID: Slug(m[1]), Name: m[1], Status: st, Items: inherit(splitItems(m[3]), st),
			})

		case dom != nil && reNested.MatchString(line):
			dom.SubDomains = append(dom.SubDomains, inherit([]SubDomain{item(reNested.FindStringSubmatch(line)[1])}, dom.Status)...)

		case dom == nil && line != "" && !strings.HasPrefix(line, "---"):
			// First prose line under an entity heading is its description.
			if ent.Description == "" {
				ent.Description = strings.TrimSpace(line)
			}
		}
	}
	if err := sc.Err(); err != nil {
		return nil, err
	}
	if len(c.Entities) == 0 {
		return nil, fmt.Errorf("domain map has no entities")
	}
	return c, nil
}

// Slug turns a display name into a stable lowercase ID.
func Slug(s string) string {
	s = strings.ToLower(s)
	s = strings.NewReplacer("–", "-", "″", "", "'", "").Replace(s)
	return strings.Trim(reNonSlug.ReplaceAllString(s, "-"), "-")
}

func statusOf(s string) Status {
	if m := reTag.FindStringSubmatch(s); m != nil {
		return Status(m[1])
	}
	return Established
}

// inherit marks items speculative or theoretical when their parent is, unless
// they carry a tag of their own.
func inherit(items []SubDomain, parent Status) []SubDomain {
	if parent == Established {
		return items
	}
	for i := range items {
		if items[i].Status == Established {
			items[i].Status = parent
		}
	}
	return items
}

func item(raw string) SubDomain {
	st := statusOf(raw)
	name := strings.TrimSpace(reTag.ReplaceAllString(raw, ""))
	return SubDomain{ID: Slug(name), Name: name, Status: st}
}

// splitItems splits a comma-separated list, ignoring commas inside
// parentheses so "salinity (fresh, brackish, saline)" stays one item.
func splitItems(s string) []SubDomain {
	var out []SubDomain
	depth, start := 0, 0
	flush := func(end int) {
		if part := strings.TrimSpace(s[start:end]); part != "" {
			out = append(out, item(part))
		}
	}
	for i, r := range s {
		switch r {
		case '(':
			depth++
		case ')':
			if depth > 0 {
				depth--
			}
		case ',':
			if depth == 0 {
				flush(i)
				start = i + 1
			}
		}
	}
	flush(len(s))
	return out
}

// Package histdate validates historical interpretations and derives day-axis
// projections. Original wording belongs to the caller's historical value.
package histdate

import (
	"errors"
	"strings"
)

const Version = 1

var ErrInvalid = errors.New("ungültige historische Datumsangabe")

type Point struct {
	Calendar string
	Era      *string
	Year     *int
	Month    *int
	Day      *int
}

type Projection struct {
	Lower, Upper, Sort *int64
}

type span struct {
	first, next int64
}

func Project(form, qualifier string, start, end *Point) (Projection, error) {
	switch qualifier {
	case "unqualified", "approximate", "calculated", "estimated":
	default:
		return Projection{}, ErrInvalid
	}
	switch form {
	case "single", "after":
		if start == nil || end != nil {
			return Projection{}, ErrInvalid
		}
	case "before":
		if start != nil || end == nil {
			return Projection{}, ErrInvalid
		}
	case "between":
		if start == nil || end == nil {
			return Projection{}, ErrInvalid
		}
	case "period":
		if start == nil && end == nil {
			return Projection{}, ErrInvalid
		}
	case "text", "unknown":
		if start != nil || end != nil {
			return Projection{}, ErrInvalid
		}
	default:
		return Projection{}, ErrInvalid
	}
	a, err := interpret(start)
	if err != nil {
		return Projection{}, err
	}
	b, err := interpret(end)
	if err != nil {
		return Projection{}, err
	}
	if a != nil && b != nil && a.first >= b.next {
		return Projection{}, ErrInvalid
	}
	// A present yet uninterpretable boundary cannot become an open boundary.
	if start != nil && a == nil || end != nil && b == nil {
		return Projection{}, nil
	}
	var p Projection
	switch form {
	case "single":
		p.Lower, p.Upper = &a.first, &a.next
	case "after":
		p.Lower = &a.next
	case "before":
		p.Upper = &b.first
	case "period", "between":
		if a != nil {
			p.Lower = &a.first
		}
		if b != nil {
			p.Upper = &b.next
		}
	}
	switch {
	case p.Lower != nil && p.Upper != nil:
		midpoint := *p.Lower + (*p.Upper-*p.Lower-1)/2
		p.Sort = &midpoint
	case p.Lower != nil:
		p.Sort = p.Lower
	case p.Upper != nil:
		p.Sort = p.Upper
	}
	if qualifier != "unqualified" {
		p.Lower, p.Upper = nil, nil
	}
	return p, nil
}

func interpret(p *Point) (*span, error) {
	if p == nil {
		return nil, nil
	}
	if p.Calendar == "" || p.Year == nil && p.Month == nil ||
		p.Era != nil && (p.Year == nil || strings.TrimSpace(*p.Era) == "") ||
		p.Year != nil && (*p.Year < 1 || *p.Year > 999999) ||
		p.Month != nil && (*p.Month < 1 || *p.Month > 13) ||
		p.Day != nil && (p.Month == nil || *p.Day < 1 || *p.Day > 31) {
		return nil, ErrInvalid
	}
	era := ""
	if p.Era != nil {
		era = strings.ToLower(strings.TrimSpace(*p.Era))
	}
	switch p.Calendar {
	case "gregorian", "julian":
		return solar(p, era)
	case "hebrew":
		return nil, validateHebrew(p, era)
	case "french_republican":
		return republican(p, era)
	default:
		return nil, nil
	}
}

package histdate

import (
	"testing"
	"time"
)

func ptr[T any](value T) *T { return &value }

func civil(year, month, day int) *Point {
	return &Point{Calendar: "gregorian", Year: ptr(year), Month: ptr(month), Day: ptr(day)}
}

func TestCalendarReferenceDays(t *testing.T) {
	// USNO Julian Date Converter: October 1582 transition, and Explanatory
	// Supplement §15: Gregorian epoch JDN 1721426. French Senate concordance:
	// 7 Ventôse V and the end of civil use on 31 December 1805.
	for _, tt := range []struct {
		name, calendar   string
		year, month, day int
		era              string
		want             time.Time
	}{
		{"Julian transition", "julian", 1582, 10, 4, "", time.Date(1582, 10, 14, 0, 0, 0, 0, time.UTC)},
		{"Gregorian transition", "gregorian", 1582, 10, 15, "", time.Date(1582, 10, 15, 0, 0, 0, 0, time.UTC)},
		{"Julian century leap", "julian", 1700, 2, 29, "", time.Date(1700, 3, 11, 0, 0, 0, 0, time.UTC)},
		{"Gregorian epoch", "julian", 1, 1, 3, "", time.Date(1, 1, 1, 0, 0, 0, 0, time.UTC)},
		{"Unix epoch", "gregorian", 1970, 1, 1, "", time.Unix(0, 0)},
		{"Gregorian BCE", "gregorian", 1, 12, 31, "BCE", time.Date(0, 12, 31, 0, 0, 0, 0, time.UTC)},
		{"Republican epoch", "french_republican", 1, 1, 1, "", time.Date(1792, 9, 22, 0, 0, 0, 0, time.UTC)},
		{"Senate concordance", "french_republican", 5, 6, 7, "", time.Date(1797, 2, 25, 0, 0, 0, 0, time.UTC)},
		{"Sixth complementary day", "french_republican", 3, 13, 6, "", time.Date(1795, 9, 22, 0, 0, 0, 0, time.UTC)},
		{"Last Republican civil day", "french_republican", 14, 4, 10, "An", time.Date(1805, 12, 31, 0, 0, 0, 0, time.UTC)},
	} {
		t.Run(tt.name, func(t *testing.T) {
			p := &Point{Calendar: tt.calendar, Year: ptr(tt.year), Month: ptr(tt.month), Day: ptr(tt.day)}
			if tt.era != "" {
				p.Era = ptr(tt.era)
			}
			got, err := Project("single", "unqualified", p, nil)
			want := tt.want.Unix() / 86400
			if err != nil || got.Lower == nil || got.Upper == nil || got.Sort == nil ||
				*got.Lower != want || *got.Upper != want+1 || *got.Sort != want {
				t.Fatalf("want day %d, got %+v: %v", want, got, err)
			}
		})
	}
}

func TestValidationAndPreservation(t *testing.T) {
	point := func(cal string, year, month, day int) *Point {
		return &Point{Calendar: cal, Year: ptr(year), Month: ptr(month), Day: ptr(day)}
	}
	for _, tt := range []struct {
		name  string
		point *Point
		valid bool
	}{
		{"Gregorian 1600", civil(1600, 2, 29), true},
		{"Gregorian 1700", civil(1700, 2, 29), false},
		{"Gregorian 1900", civil(1900, 2, 29), false},
		{"Gregorian 2000", civil(2000, 2, 29), true},
		{"Julian 1900", point("julian", 1900, 2, 29), true},
		{"Julian April 31", point("julian", 1900, 4, 31), false},
		{"Gregorian month 13", civil(1900, 13, 1), false},
		{"Gregorian day zero", civil(1900, 1, 0), false},
		{"day without month", &Point{Calendar: "julian", Year: ptr(1900), Day: ptr(1)}, false},
		{"blank era", &Point{Calendar: "gregorian", Year: ptr(1900), Era: ptr("  ")}, false},
		{"no year or month", &Point{Calendar: "julian"}, false},
		// 5784 was a deficient leap year (383 days). 5785 was a complete
		// common year (355 days), derived from successive published New Years.
		{"Hebrew Adar I", point("hebrew", 5784, 6, 30), true},
		{"Hebrew Adar II", point("hebrew", 5784, 7, 29), true},
		{"Hebrew Adar II 30", point("hebrew", 5784, 7, 30), false},
		{"Hebrew common Adar", point("hebrew", 5785, 6, 29), true},
		{"Hebrew common Adar II", point("hebrew", 5785, 7, 1), false},
		{"Hebrew deficient Cheshvan", point("hebrew", 5784, 2, 30), false},
		{"Hebrew deficient Kislev", point("hebrew", 5784, 3, 30), false},
		{"Hebrew complete Kislev", point("hebrew", 5785, 3, 30), true},
		{"Republican ordinary complement", point("french_republican", 2, 13, 6), false},
		{"Republican abolished date", point("french_republican", 14, 4, 11), false},
		{"Republican later notation", point("french_republican", 79, 1, 1), true},
		{"Unknown custom calendar", point("extension_x", 1950, 13, 31), true},
	} {
		t.Run(tt.name, func(t *testing.T) {
			out, err := Project("single", "unqualified", tt.point, nil)
			if (err == nil) != tt.valid {
				t.Fatalf("valid=%t, error=%v", tt.valid, err)
			}
			if tt.valid && (tt.point.Calendar == "hebrew" || tt.point.Calendar == "extension_x" ||
				tt.point.Calendar == "french_republican" && *tt.point.Year > 14) && out != (Projection{}) {
				t.Fatalf("unexpected absolute projection: %+v", out)
			}
		})
	}
}

func TestDateFormsAndPrecision(t *testing.T) {
	march := &Point{Calendar: "gregorian", Year: ptr(1970), Month: ptr(3)}
	year := &Point{Calendar: "gregorian", Year: ptr(1970)}
	for _, tt := range []struct {
		form, qualifier    string
		start, end         *Point
		lower, upper, sort *int64
	}{
		{"single", "unqualified", year, nil, ptr(int64(0)), ptr(int64(365)), ptr(int64(182))},
		{"single", "unqualified", march, nil, ptr(int64(59)), ptr(int64(90)), ptr(int64(74))},
		{"single", "approximate", year, nil, nil, nil, ptr(int64(182))},
		{"single", "estimated", year, nil, nil, nil, ptr(int64(182))},
		{"single", "calculated", year, nil, nil, nil, ptr(int64(182))},
		{"before", "unqualified", nil, march, nil, ptr(int64(59)), ptr(int64(59))},
		{"after", "unqualified", march, nil, ptr(int64(90)), nil, ptr(int64(90))},
		{"between", "unqualified", civil(1970, 1, 12), march, ptr(int64(11)), ptr(int64(90)), ptr(int64(50))},
		{"period", "unqualified", nil, march, nil, ptr(int64(90)), ptr(int64(90))},
		{"period", "unqualified", march, nil, ptr(int64(59)), nil, ptr(int64(59))},
		{"period", "unqualified", year, march, ptr(int64(0)), ptr(int64(90)), ptr(int64(44))},
		{"text", "unqualified", nil, nil, nil, nil, nil},
		{"unknown", "unqualified", nil, nil, nil, nil, nil},
		{"single", "unqualified", &Point{Calendar: "gregorian", Month: ptr(2), Day: ptr(29)}, nil, nil, nil, nil},
		{"between", "unqualified", march, &Point{Calendar: "unknown", Year: ptr(1971)}, nil, nil, nil},
	} {
		t.Run(tt.form+"/"+tt.qualifier, func(t *testing.T) {
			out, err := Project(tt.form, tt.qualifier, tt.start, tt.end)
			equal := func(a, b *int64) bool { return a == nil && b == nil || a != nil && b != nil && *a == *b }
			if err != nil || !equal(out.Lower, tt.lower) || !equal(out.Upper, tt.upper) || !equal(out.Sort, tt.sort) {
				t.Fatalf("unexpected projection %+v, %v", out, err)
			}
		})
	}
	if _, err := Project("between", "unqualified", march, civil(1970, 2, 28)); err == nil {
		t.Fatal("reversed disjoint boundaries accepted")
	}
	if _, err := Project("before", "unqualified", march, nil); err == nil {
		t.Fatal("wrong bound for before accepted")
	}
	if _, err := Project("single", "exact_day", march, nil); err == nil {
		t.Fatal("unsupported qualifier accepted")
	}
}

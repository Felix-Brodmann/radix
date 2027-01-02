package histdate

import "time"

func unixDay(year, month, day int) int64 {
	return time.Date(year, time.Month(month), day, 0, 0, 0, 0, time.UTC).Unix() / 86400
}

func solar(p *Point, era string) (*span, error) {
	year := 0
	knownYear := p.Year != nil
	if knownYear {
		year = *p.Year
		switch era {
		case "bc", "bce", "b.c.", "b.c.e.", "b.c":
			year = 1 - year
		case "", "ad", "ce", "a.d.", "c.e.":
		default:
			knownYear = false
		}
	}
	julian := p.Calendar == "julian"
	toDay := func(year, month, day int) int64 {
		if month == 13 {
			year++
			month = 1
		}
		dayNumber := unixDay(year, month, 1) + int64(day-1)
		if julian {
			// Until March this year's leap day has not yet changed the offset.
			if month <= 2 {
				year--
			}
			dayNumber += int64(floorDiv(year, 100) - floorDiv(year, 400) - 2)
		}
		return dayNumber
	}
	if p.Month == nil {
		if !knownYear {
			return nil, nil
		}
		return &span{toDay(year, 1, 1), toDay(year+1, 1, 1)}, nil
	}
	month := *p.Month
	lengths := [...]int{31, 29, 31, 30, 31, 30, 31, 31, 30, 31, 30, 31}
	if month > len(lengths) {
		return nil, ErrInvalid
	}
	length := lengths[month-1]
	if month == 2 && knownYear && (year%4 != 0 || !julian && year%100 == 0 && year%400 != 0) {
		length--
	}
	if p.Day != nil && *p.Day > length {
		return nil, ErrInvalid
	}
	if !knownYear {
		return nil, nil
	}
	if p.Day == nil {
		return &span{toDay(year, month, 1), toDay(year, month+1, 1)}, nil
	}
	day := toDay(year, month, *p.Day)
	return &span{day, day + 1}, nil
}

func floorDiv(n, divisor int) int {
	if n < 0 {
		return (n + 1 - divisor) / divisor
	}
	return n / divisor
}

// The starts are the September concordance published by the French Senate.
// Year XIV ends at the civil return to the Gregorian calendar, 1806-01-01.
var republicanSeptember = [...]int{22, 22, 22, 23, 22, 22, 22, 23, 23, 23, 23, 24, 23, 23}

func republican(p *Point, era string) (*span, error) {
	year := 0
	if p.Year != nil {
		year = *p.Year
	}
	knownYear := year >= 1 && year <= len(republicanSeptember) && (era == "" || era == "an")
	var start, next int64
	if knownYear {
		start = unixDay(1791+year, 9, republicanSeptember[year-1])
		next = unixDay(1806, 1, 1)
		if year < len(republicanSeptember) {
			next = unixDay(1792+year, 9, republicanSeptember[year])
		}
	}
	if p.Month == nil {
		if !knownYear {
			return nil, nil
		}
		return &span{start, next}, nil
	}
	month := *p.Month
	length := int64(30)
	if month == 13 {
		length = 6
	}
	if knownYear {
		start += int64(month-1) * 30
		length = min(length, next-start)
	}
	if length <= 0 || p.Day != nil && int64(*p.Day) > length {
		return nil, ErrInvalid
	}
	if !knownYear {
		return nil, nil
	}
	if p.Day == nil {
		return &span{start, start + length}, nil
	}
	day := start + int64(*p.Day-1)
	return &span{day, day + 1}, nil
}

func validateHebrew(p *Point, era string) error {
	if p.Month == nil {
		return nil
	}
	month := *p.Month
	lengths := [...]int{30, 30, 30, 29, 30, 30, 29, 30, 29, 30, 29, 30, 29}
	length := lengths[month-1]
	// Calendar 1..13 follows the audit's civil ordering. In a common
	// year slot 6 is Adar and slot 7 is absent.
	if p.Year != nil && *p.Year >= 4600 && (era == "" || era == "am" || era == "a.m.") {
		year := int64(*p.Year)
		if !hebrewLeap(year) {
			if month == 7 {
				return ErrInvalid
			}
			if month == 6 {
				length = 29
			}
		}
		if month == 2 || month == 3 {
			days := hebrewYearStart(year+1) - hebrewYearStart(year)
			if month == 2 && days%10 != 5 || month == 3 && days%10 == 3 {
				length = 29
			}
		}
	}
	if p.Day != nil && *p.Day > length {
		return ErrInvalid
	}
	return nil
}

func hebrewLeap(year int64) bool {
	return (7*year+1)%19 < 7
}

// Molad Tishrei plus the USNO calendar's four postponement rules.
// Time is counted in parts (1080 per hour) from 6 p.m.; weekday 0 is Sunday.
func hebrewYearStart(year int64) int64 {
	months := (235*year - 234) / 19
	parts := 5*1080 + 204 + months*(12*1080+793)
	day := 1 + months*29 + parts/25920
	parts %= 25920
	weekday := day % 7
	if parts >= 18*1080 || weekday == 2 && parts >= 9*1080+204 && !hebrewLeap(year) ||
		weekday == 1 && parts >= 15*1080+589 && hebrewLeap(year-1) {
		day++
	}
	switch day % 7 {
	case 0, 3, 5:
		day++
	}
	return day
}

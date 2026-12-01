package ruleset

import "fmt"

// MonthDay is a day of the year that recurs every year, such as a season
// window bound (issue #17 In scope 1). Its text form is exactly "MM-DD", a
// month and day of a non-leap year ("02-29" is rejected, like an impossible
// Date): what the schema's $defs/MonthDay pattern accepts. The zero
// MonthDay stands for a missing value, and a Go-built MonthDay that is not
// such a day is invalid; Validate reports both. Added in S6.
type MonthDay struct {
	Month, Day int
}

// ParseMonthDay parses the text form of a MonthDay: five ASCII characters,
// no sign, no surrounding space.
func ParseMonthDay(s string) (MonthDay, error) {
	if len(s) != 5 || s[2] != '-' {
		return MonthDay{}, fmt.Errorf("invalid month-day %q: want MM-DD", s)
	}
	digit := func(c byte) (int, bool) { return int(c - '0'), c >= '0' && c <= '9' }
	m1, ok1 := digit(s[0])
	m2, ok2 := digit(s[1])
	d1, ok3 := digit(s[3])
	d2, ok4 := digit(s[4])
	if !ok1 || !ok2 || !ok3 || !ok4 {
		return MonthDay{}, fmt.Errorf("invalid month-day %q: want MM-DD", s)
	}
	md := MonthDay{Month: m1*10 + m2, Day: d1*10 + d2}
	if !md.valid() {
		return MonthDay{}, fmt.Errorf("invalid month-day %q: no such day", s)
	}
	return md, nil
}

// valid reports whether md is a day of a non-leap year.
func (md MonthDay) valid() bool {
	return md.Month >= 1 && md.Month <= 12 && md.Day >= 1 && md.Day <= daysIn(1, md.Month)
}

// String returns the text form, or a diagnostic form for an invalid
// MonthDay.
func (md MonthDay) String() string {
	if !md.valid() {
		return fmt.Sprintf("MonthDay{Month:%d, Day:%d}", md.Month, md.Day)
	}
	return fmt.Sprintf("%02d-%02d", md.Month, md.Day)
}

// MarshalText implements encoding.TextMarshaler. An invalid MonthDay
// (including the zero value) is an error, so a bug never emits a malformed
// value.
func (md MonthDay) MarshalText() ([]byte, error) {
	if !md.valid() {
		return nil, fmt.Errorf("invalid month-day %s", md)
	}
	return []byte(md.String()), nil
}

// UnmarshalText implements encoding.TextUnmarshaler.
func (md *MonthDay) UnmarshalText(b []byte) error {
	p, err := ParseMonthDay(string(b))
	if err != nil {
		return err
	}
	*md = p
	return nil
}

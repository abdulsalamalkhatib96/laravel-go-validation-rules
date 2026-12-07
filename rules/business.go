package rules

import (
	"context"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/hex"
	"io"
	"slices"
	"time"

	"github.com/abdulsalamalkhatib96/laravel-go-validation-rules/internal/registry"
	"go.laravel.com/validation"
)

func DateRange(min, max time.Time) Rule {
	return newRule("date_range", func(_ context.Context, f validation.Field) (bool, error) {
		if min.After(max) {
			return false, ErrConfiguration
		}
		d, ok := dateValue(f)
		return ok && !d.Before(min) && !d.After(max), nil
	})
}
func dateValue(f validation.Field) (time.Time, bool) {
	return dateValueIn(f, time.UTC)
}

func dateValueIn(f validation.Field, loc *time.Location) (time.Time, bool) {
	if d, ok := f.Value.(time.Time); ok {
		return d, true
	}
	s := f.String()
	if len(s) > 64 {
		return time.Time{}, false
	}
	d, e := time.ParseInLocation(time.DateOnly, s, loc)
	if e != nil {
		d, e = time.Parse(time.RFC3339, s)
	}
	return d, e == nil
}
func Age(min, max int, now func() time.Time) Rule {
	if now == nil {
		now = time.Now
	}
	return newRule("age", func(_ context.Context, f validation.Field) (bool, error) {
		if min < 0 || max < min || max > 150 {
			return false, ErrConfiguration
		}
		n := now()
		d, ok := dateValueIn(f, n.Location())
		if !ok {
			return false, nil
		}
		d = d.In(n.Location())
		if d.After(n) {
			return false, nil
		}
		age := n.Year() - d.Year()
		if n.Month() < d.Month() || n.Month() == d.Month() && n.Day() < d.Day() {
			age--
		}
		return age >= min && age <= max, nil
	})
}
func WorkingDay(location *time.Location, days ...time.Weekday) Rule {
	days = slices.Clone(days)
	return newRule("working_day", func(_ context.Context, f validation.Field) (bool, error) {
		if location == nil || len(days) == 0 {
			return false, ErrConfiguration
		}
		d, ok := dateValueIn(f, location)
		return ok && slices.Contains(days, d.In(location).Weekday()), nil
	})
}

// BusinessHours accepts instants; start inclusive and end exclusive in local minutes.
func BusinessHours(location *time.Location, start, end int) Rule {
	return newRule("business_hours", func(_ context.Context, f validation.Field) (bool, error) {
		if location == nil || start < 0 || end > 1440 || start >= end {
			return false, ErrConfiguration
		}
		d, ok := f.Value.(time.Time)
		if !ok {
			s := f.String()
			if len(s) > 64 {
				return false, nil
			}
			var err error
			d, err = time.Parse(time.RFC3339, s)
			if err != nil {
				return false, nil
			}
		}
		d = d.In(location)
		m := d.Hour()*60 + d.Minute()
		return m >= start && m < end, nil
	})
}

// CountryCurrencyMatch uses an explicit business mapping instead of assuming
// that a country's single default currency is the only permitted currency.
func CountryCurrencyMatch(countryField string, allowed map[string][]string) Rule {
	copyMap := make(map[string][]string, len(allowed))
	for k, v := range allowed {
		copyMap[k] = slices.Clone(v)
	}
	return newRule("country_currency_match", func(_ context.Context, f validation.Field) (bool, error) {
		if countryField == "" || len(copyMap) == 0 {
			return false, ErrConfiguration
		}
		c, ok := text(f.Other(countryField))
		if !ok || !registry.Country(c) {
			return false, nil
		}
		cur, ok := text(f)
		return ok && registry.Currency(cur) && slices.Contains(copyMap[c], cur), nil
	})
}
func GeoCoordinates(longitudeField string) Rule {
	return newRule("geo_coordinates", func(ctx context.Context, f validation.Field) (bool, error) {
		if longitudeField == "" {
			return false, ErrConfiguration
		}
		for _, pair := range []struct {
			r DecimalRule
			f validation.Field
		}{{Latitude(), f}, {Longitude(), f.Other(longitudeField)}} {
			if e := pair.r.Validate(ctx, pair.f); e != nil {
				return false, e
			}
		}
		return true, nil
	})
}

// FileChecksum validates SHA-256 with bounded streaming and cancellation.
func FileChecksum(expected string, maxBytes int64) Rule {
	want, e := hex.DecodeString(expected)
	return newRule("file_checksum", func(ctx context.Context, f validation.Field) (bool, error) {
		if e != nil || len(want) != sha256.Size || maxBytes < 1 || maxBytes > 1<<30 {
			return false, ErrConfiguration
		}
		file, ok := f.File()
		if !ok || file.Size() < 0 || file.Size() > maxBytes {
			return false, nil
		}
		reader, err := file.Open()
		if err != nil {
			return false, err
		}
		defer reader.Close()
		h := sha256.New()
		buf := make([]byte, 32*1024)
		var total int64
		for {
			if err := ctx.Err(); err != nil {
				return false, err
			}
			n, err := reader.Read(buf)
			total += int64(n)
			if total > maxBytes {
				return false, nil
			}
			if n > 0 {
				_, _ = h.Write(buf[:n])
			}
			if err == io.EOF {
				break
			}
			if err != nil {
				return false, err
			}
			if n == 0 {
				return false, io.ErrNoProgress
			}
		}
		return subtle.ConstantTimeCompare(h.Sum(nil), want) == 1, nil
	})
}

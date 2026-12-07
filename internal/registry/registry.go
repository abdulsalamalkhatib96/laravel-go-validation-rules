// Package registry adapts versioned upstream code tables.
package registry

import (
	"slices"
	"strconv"
	"strings"

	"github.com/biter777/countries"
	"github.com/nyaruka/phonenumbers/v2"
)

// Assigned ISO 3166-1 alpha-2 codes (excludes user-assigned XK and reserved codes).
const Alpha2 = "AD AE AF AG AI AL AM AO AQ AR AS AT AU AW AX AZ BA BB BD BE BF BG BH BI BJ BL BM BN BO BQ BR BS BT BV BW BY BZ CA CC CD CF CG CH CI CK CL CM CN CO CR CU CV CW CX CY CZ DE DJ DK DM DO DZ EC EE EG EH ER ES ET FI FJ FK FM FO FR GA GB GD GE GF GG GH GI GL GM GN GP GQ GR GS GT GU GW GY HK HM HN HR HT HU ID IE IL IM IN IO IQ IR IS IT JE JM JO JP KE KG KH KI KM KN KP KR KW KY KZ LA LB LC LI LK LR LS LT LU LV LY MA MC MD ME MF MG MH MK ML MM MN MO MP MQ MR MS MT MU MV MW MX MY MZ NA NC NE NF NG NI NL NO NP NR NU NZ OM PA PE PF PG PH PK PL PM PN PR PS PT PW PY QA RE RO RS RU RW SA SB SC SD SE SG SH SI SJ SK SL SM SN SO SR SS ST SV SX SY SZ TC TD TF TG TH TJ TK TL TM TN TO TR TT TV TW TZ UA UG UM US UY UZ VA VC VE VG VI VN VU WF WS YE YT ZA ZM ZW"

func Country(s string) bool { return len(s) == 2 && strings.Contains(" "+Alpha2+" ", " "+s+" ") }
func Country3(s string) bool {
	if len(s) != 3 {
		return false
	}
	c := countries.ByName(s)
	return Country(c.Alpha2()) && c.Alpha3() == s
}
func CountryNumeric(s string) bool {
	if len(s) != 3 || !Digits(s) {
		return false
	}
	n, _ := strconv.Atoi(s)
	c := countries.ByNumeric(n)
	return Country(c.Alpha2()) && int(c) == n
}
func Currency(s string) bool {
	_, ok := currencyTable[s]
	return ok
}
func CurrencyNumeric(s string) bool {
	if len(s) != 3 || !Digits(s) {
		return false
	}
	for _, record := range currencyTable {
		if record.numeric == s {
			return true
		}
	}
	return false
}
func Subdivision(s string) bool {
	if len(s) < 4 || len(s) > 6 || s[2] != '-' || !Country(s[:2]) {
		return false
	}
	_, ok := slices.BinarySearch(subdivisions, s)
	return ok
}
func Dial(s string) bool {
	s = strings.TrimPrefix(s, "+")
	if len(s) < 1 || len(s) > 3 || s[0] == '0' || !Digits(s) {
		return false
	}
	n, _ := strconv.Atoi(s)
	return len(phonenumbers.GetRegionCodesForCountryCode(n)) > 0
}
func Digits(s string) bool {
	if s == "" {
		return false
	}
	for i := range len(s) {
		if s[i] < '0' || s[i] > '9' {
			return false
		}
	}
	return true
}

// CurrencyMinorUnits returns false for an unknown code or a code whose
// minor unit is not applicable (e.g. precious-metal units).
func CurrencyMinorUnits(code string) (int, bool) {
	record, ok := currencyTable[code]
	return record.units, ok && record.units >= 0
}

// These ISO-style assignments are deprecated as CLDR locale subdivisions,
// but remain in the independently checked Debian iso-codes v4.20.1 dataset.
// They refer to territories also represented by region codes. Do not import
// every CLDR deprecated code: most are historical assignments.
const subdivisionISOOverlay = "FI-01 FR-BL FR-CP FR-MF FR-NC FR-PF FR-PM FR-TF FR-WF NL-AW NL-CW NL-SX SH-TA US-AS US-GU US-MP US-PR US-UM US-VI"

var subdivisions = func() []string {
	codes := append(strings.Fields(subdivisionCodes), strings.Fields(subdivisionISOOverlay)...)
	slices.Sort(codes)
	return codes
}()

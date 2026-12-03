package unifi

import (
	"encoding/json"
	"fmt"
	"reflect"
	"strconv"
	"strings"
	"time"
)

// IntPtr returns a pointer to the given int value.
// Useful for setting optional config fields like MaxRetries.
func IntPtr(i int) *int { return &i }

// BoolPtr returns a pointer to the given bool value.
// Useful for setting optional model fields like Enabled.
func BoolPtr(b bool) *bool { return &b }

// StringPtr returns a pointer to the given string value.
// Useful for setting optional model fields.
func StringPtr(s string) *string { return &s }

// FlexInt is an int that can be unmarshaled from either a JSON number or a
// JSON string containing a number. The UniFi controller is inconsistent about
// which representation it uses for certain fields across different API
// endpoints (e.g., ListNetworks returns strings, GetNetwork returns ints).
type FlexInt int

func (fi *FlexInt) UnmarshalJSON(data []byte) error {
	// Try number first
	var n int
	if err := json.Unmarshal(data, &n); err == nil {
		*fi = FlexInt(n)
		return nil
	}

	// Try string
	var s string
	if err := json.Unmarshal(data, &s); err == nil {
		n, err := strconv.Atoi(s)
		if err != nil {
			return fmt.Errorf("FlexInt: cannot convert string %q to int: %w", s, err)
		}
		*fi = FlexInt(n)
		return nil
	}

	return fmt.Errorf("FlexInt: cannot unmarshal %s", string(data))
}

func (fi FlexInt) MarshalJSON() ([]byte, error) {
	return json.Marshal(int(fi))
}

// FlexIntPtr returns a pointer to a FlexInt with the given value.
func FlexIntPtr(i int) *FlexInt {
	fi := FlexInt(i)
	return &fi
}

// jsonFieldNames returns the JSON keys of v's struct fields, skipping "-".
func jsonFieldNames(v any) []string {
	t := reflect.TypeOf(v)
	names := make([]string, 0, t.NumField())
	for i := 0; i < t.NumField(); i++ {
		name, _, _ := strings.Cut(t.Field(i).Tag.Get("json"), ",")
		if name != "" && name != "-" {
			names = append(names, name)
		}
	}
	return names
}

// EpochMillis is a Unix time in milliseconds. The controller returns it as a
// JSON number from GET, but as an RFC 3339 string (second precision) in some
// PUT responses, such as setting/mgmt's x_ssh_keys.
type EpochMillis int64

func (e *EpochMillis) UnmarshalJSON(data []byte) error {
	var n int64
	if err := json.Unmarshal(data, &n); err == nil {
		*e = EpochMillis(n)
		return nil
	}

	var s string
	if err := json.Unmarshal(data, &s); err == nil {
		t, err := time.Parse(time.RFC3339, s)
		if err != nil {
			return fmt.Errorf("EpochMillis: cannot parse %q as RFC 3339: %w", s, err)
		}
		*e = EpochMillis(t.UnixMilli())
		return nil
	}

	return fmt.Errorf("EpochMillis: cannot unmarshal %s", string(data))
}

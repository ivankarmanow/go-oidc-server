package domain

import (
	"database/sql/driver"
	"fmt"
	"strings"
	"time"
)

type StringSlice []string

func (s *StringSlice) String() string {
	return strings.Join(*s, ";")
}

func (s *StringSlice) Scan(src any) error {
	str, ok := src.(string)
	if !ok {
		return fmt.Errorf("expected string, got %T", str)
	}
	if str == "" {
		*s = StringSlice{}
	} else {
		*s = strings.Split(str, ";")
	}
	return nil
}

type SQLiteTime struct {
	time.Time
}

const sqliteTimeFormat = "2006-01-02 15:04:05"

func (t *SQLiteTime) Scan(value interface{}) error {
	if value == nil {
		t.Time = time.Time{}
		return nil
	}

	switch v := value.(type) {
	case string:
		parsed, err := time.Parse(sqliteTimeFormat, v)
		if err != nil {
			return fmt.Errorf("cannot parse time %q: %w", v, err)
		}
		t.Time = parsed
		return nil
	case time.Time:
		t.Time = v
		return nil
	default:
		return fmt.Errorf("unsupported type: %T", value)
	}
}

func (t SQLiteTime) Value() (driver.Value, error) {
	return t.Time.Format(sqliteTimeFormat), nil
}

func (t SQLiteTime) MarshalJSON() ([]byte, error) {
	return t.Time.MarshalJSON()
}

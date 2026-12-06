package models

import (
	"database/sql/driver"
	"encoding/json"
	"fmt"
	"maps"
	"slices"
	"time"
)

type OrganisationSecret struct {
	ID            string  `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	OrgID         *string `gorm:"type:uuid"`
	Name          string
	Description   string
	EncryptedData []byte
	Keys          SecretKeys `gorm:"type:jsonb"`
	Internal      bool
	CreatedAt     time.Time
	UpdatedAt     time.Time
}

type SecretData map[string]string

func (data SecretData) Keys() SecretKeys {
	return slices.Sorted(maps.Keys(data))
}

type SecretKeys []string

func (keys SecretKeys) Value() (driver.Value, error) {
	return json.Marshal(keys)
}

func (keys *SecretKeys) Scan(value any) error {
	var raw []byte
	switch value := value.(type) {
	case []byte:
		raw = value
	case string:
		raw = []byte(value)
	default:
		return fmt.Errorf("unsupported secret keys database value %T", value)
	}
	return json.Unmarshal(raw, keys)
}

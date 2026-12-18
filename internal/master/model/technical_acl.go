package model

import (
	"errors"
	"strconv"
	"strings"
)

// Empty restricted lists deny every ordinary user. Empty mode is invalid.
func ValidateTechnicalACL(mode, ids string) error {
	if mode != "shared" && mode != "restricted" {
		return errors.New("access_mode must be shared or restricted")
	}
	for _, raw := range strings.Split(ids, ",") {
		if strings.TrimSpace(raw) == "" {
			continue
		}
		id, err := strconv.ParseUint(strings.TrimSpace(raw), 10, 32)
		if err != nil || id == 0 {
			return errors.New("allowed_user_ids must contain positive UIDs")
		}
	}
	return nil
}

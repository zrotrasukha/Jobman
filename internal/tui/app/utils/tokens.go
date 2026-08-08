package utils

import (
	"encoding/json"
	"os"
)

type StoredToken struct {
	Token  string `json:"token"`
	Expiry string `json:"expiry"`
}

func SaveToken(token, expiry string) error {
	d, err := os.UserConfigDir()
	if err != nil {
		return err
	}

	// create token dot file
	err = os.MkdirAll(d+"/jobman", 0700)
	if err != nil {
		return err
	}

	b, err := json.Marshal(StoredToken{Token: token, Expiry: expiry})
	if err != nil {
		return err
	}

	err = os.WriteFile(d+"/jobman/token.json", b, 0600)
	if err != nil {
		return err
	}

	return nil
}

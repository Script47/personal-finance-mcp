package credentials

import (
	"fmt"
	"unicode/utf16"

	"github.com/danieljoos/wincred"
)

type Credential struct {
	Username string
	Password string
}

func Get(name string) (*Credential, error) {
	creds, err := wincred.GetGenericCredential(name)

	if err != nil {
		return nil, fmt.Errorf(
			"failed to get credentials: %w",
			err,
		)
	}

	var uint16Creds []uint16

	for i, cb := range creds.CredentialBlob {
		if (i % 2) == 0 {
			uint16Creds = append(uint16Creds, uint16(cb))
		}
	}

	runes := utf16.Decode(uint16Creds)
	secret := string(runes)

	return &Credential{
		Username: creds.UserName,
		Password: secret,
	}, nil
}

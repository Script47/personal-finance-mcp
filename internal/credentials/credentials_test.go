package credentials

import (
	"log"
	"testing"
	"unicode/utf16"

	"github.com/danieljoos/wincred"
)

func TestGet(t *testing.T) {
	// create dummy cred
	tmp := wincred.NewGenericCredential("portfolio-mcp")

	var pass []byte
	encPass := utf16.Encode([]rune("password"))

	for _, u := range encPass {
		pass = append(pass, byte(u))
		pass = append(pass, byte(u/256))
	}

	log.Println(pass)

	tmp.UserName = "portfolio-mcp-test"
	tmp.CredentialBlob = pass

	err := tmp.Write()

	if err != nil {
		t.Fatalf("failed to write creds: %v", err)
	}

	defer tmp.Delete()

	expect := Credential{
		Username: "portfolio-mcp-test",
		Password: "password",
	}

	got, err := Get(tmp.TargetName)

	if err != nil {
		t.Fatalf("failed to get creds: %v", err)
	}

	log.Println(got.Password, expect.Password)

	if expect.Password != got.Password {
		t.Errorf("got %q, want %q", got.Password, expect.Password)
	}
}

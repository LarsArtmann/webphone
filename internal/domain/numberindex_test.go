package domain

import (
	"strings"
	"testing"

	"github.com/larsartmann/go-error-family"
)

func TestIndexIdentitiesResolvesNumbersByDialableForm(t *testing.T) {
	identities := map[Extension]string{
		MustParseExtension("1001"): "+49 30 1234 5678",
		MustParseExtension("1002"): "1002",
	}
	index, err := IndexIdentities(identities)
	if err != nil {
		t.Fatalf("IndexIdentities: %v", err)
	}
	for _, typed := range []string{"+49 30 1234 5678", "+493012345678", "+49-30-12345678"} {
		ext, ok := index.ExtensionForNumber(typed)
		if !ok || ext.String() != "1001" {
			t.Errorf("ExtensionForNumber(%q) = %v, %v; want 1001, true", typed, ext, ok)
		}
	}
	if ext, ok := index.ExtensionForNumber("1002"); !ok || ext.String() != "1002" {
		t.Errorf("an extension-shaped identity still resolves: %v, %v", ext, ok)
	}
	if _, ok := index.ExtensionForNumber("+499999999"); ok {
		t.Error("an unknown number must not resolve")
	}
	if _, ok := index.ExtensionForNumber("   "); ok {
		t.Error("a blank number must not resolve")
	}
}

func TestIndexIdentitiesRefusesOneNumberOnTwoExtensions(t *testing.T) {
	_, err := IndexIdentities(map[Extension]string{
		MustParseExtension("1002"): "+493012345678",
		MustParseExtension("1001"): "+49 30 12345678",
	})
	if err == nil {
		t.Fatal("one number on two extensions must refuse")
	}
	if errorfamily.Classify(err) != errorfamily.Rejection {
		t.Errorf("class = %v, want Rejection", errorfamily.Classify(err))
	}
	for _, want := range []string{"+49", `"1001"`, `"1002"`} {
		if !strings.Contains(err.Error(), want) {
			t.Errorf("error %q does not name %s", err, want)
		}
	}
}

func TestIndexIdentitiesRefusesUndialableDID(t *testing.T) {
	_, err := IndexIdentities(map[Extension]string{MustParseExtension("1001"): "  "})
	if err == nil {
		t.Fatal("a DID without dialable characters must refuse")
	}
	if errorfamily.Classify(err) != errorfamily.Rejection {
		t.Errorf("class = %v, want Rejection", errorfamily.Classify(err))
	}
}

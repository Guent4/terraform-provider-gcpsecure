package provider

import (
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/types"
)

func TestParseServiceAccountKeyImportID(t *testing.T) {
	const (
		keyName     = "projects/my-project/serviceAccounts/sa@my-project.iam.gserviceaccount.com/keys/abc123"
		versionName = "projects/123456789/secrets/my_secret/versions/2"
	)

	t.Run("key only", func(t *testing.T) {
		got, err := parseServiceAccountKeyImportID(keyName)
		if err != nil {
			t.Fatal(err)
		}
		want := ServiceAccountKeyResourceModel{
			ID:                             types.StringValue(keyName),
			Name:                           types.StringValue(keyName),
			KeyID:                          types.StringValue("abc123"),
			Project:                        types.StringValue("my-project"),
			ServiceAccountID:               types.StringValue("sa@my-project.iam.gserviceaccount.com"),
			SecretManagerSecret:            types.StringNull(),
			SecretManagerSecretVersionName: types.StringNull(),
			Alias:                          types.StringNull(),
			AliasPresent:                   types.BoolValue(false),
			Enabled:                        types.BoolValue(true),
		}
		if got != want {
			t.Errorf("got %+v, want %+v", got, want)
		}
	})

	t.Run("key, version and alias", func(t *testing.T) {
		got, err := parseServiceAccountKeyImportID(keyName + "," + versionName + ",key1")
		if err != nil {
			t.Fatal(err)
		}
		if got.SecretManagerSecretVersionName != types.StringValue(versionName) {
			t.Errorf("version name = %v", got.SecretManagerSecretVersionName)
		}
		if got.SecretManagerSecret != types.StringValue("my_secret") {
			t.Errorf("secret id = %v", got.SecretManagerSecret)
		}
		if got.Alias != types.StringValue("key1") {
			t.Errorf("alias = %v", got.Alias)
		}
	})

	for name, id := range map[string]string{
		"empty":           "",
		"not a key name":  "projects/my-project/serviceAccounts/sa@my-project.iam.gserviceaccount.com",
		"bad version":     keyName + ",projects/p/secrets/s",
		"empty alias":     keyName + "," + versionName + ",",
		"too many fields": keyName + "," + versionName + ",key1,extra",
	} {
		t.Run("invalid: "+name, func(t *testing.T) {
			if _, err := parseServiceAccountKeyImportID(id); err == nil {
				t.Errorf("expected error for %q", id)
			}
		})
	}
}

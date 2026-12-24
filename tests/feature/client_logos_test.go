package feature_test

import (
	"bytes"
	"image"
	"image/png"
	"testing"

	"go.laravel.com/httpclienttest"
	"go.laravel.com/laraveltest"
	"go.laravel.com/webtest"

	"app/models"
	"app/tests"
)

func tinyPNG(t *testing.T) []byte {
	t.Helper()

	var encoded bytes.Buffer
	if err := png.Encode(&encoded, image.NewRGBA(image.Rect(0, 0, 4, 4))); err != nil {
		t.Fatal(err)
	}

	return encoded.Bytes()
}

// iconCollection fakes the selfh.st collection with a Grafana icon in it.
func iconCollection(t *testing.T, client *laraveltest.Client) *httpclienttest.Fake {
	t.Helper()

	return httpclienttest.New(client).
		Respond("raw.githubusercontent.com/selfhst/icons/main/index.json", httpclienttest.JSON([]map[string]string{
			{"Name": "Grafana", "Reference": "grafana", "PNG": "Yes"},
			{"Name": "Grafana Loki", "Reference": "grafana-loki", "PNG": "Yes"},
			{"Name": "Vector Only", "Reference": "vector-only", "PNG": "No"},
		})).
		Respond("raw.githubusercontent.com/selfhst/icons/main/png/grafana.png", httpclienttest.Text(string(tinyPNG(t)))).
		Respond("*", httpclienttest.Status(404))
}

func TestAdministratorsCanUploadAClientsLogo(t *testing.T) {
	client := actingAsAdmin(t)
	created := createClient(t, client, clientForm())

	client.GetRoute("clients.logo", &created).AssertNotFound()

	client.Upload(client.Route("clients.logo.store", &created), nil, webtest.FakeImage("logo", "logo.png", 64, 64)).
		AssertRedirectToRoute("clients.edit", &created).
		AssertProp("client.logo_type", "image/png").
		AssertPropMissing("client.logo")

	client.GetRoute("clients.logo", &created).AssertOK().AssertHeader("Content-Type", "image/png")

	client.Delete(client.Route("clients.logo.destroy", &created))
	if stored := client.Find[models.Client](created.ID); len(stored.Logo) != 0 || stored.LogoType != "" {
		t.Errorf("the logo wasn't removed: %d bytes of %q", len(stored.Logo), stored.LogoType)
	}
}

func TestALogoMustBeASmallImage(t *testing.T) {
	client := actingAsAdmin(t)
	created := createClient(t, client, clientForm())
	store := client.Route("clients.logo.store", &created)

	client.Upload(store, nil, webtest.FakeFile("logo", "logo.png", 10)).AssertInvalid("logo")
	client.Upload(store, nil, webtest.File{Field: "logo", Name: "logo.svg", Content: []byte(`<svg xmlns="http://www.w3.org/2000/svg"><script>alert(1)</script></svg>`)}).AssertInvalid("logo")
	client.Post(store, nil).AssertInvalid("logo")
}

func TestAdministratorsCanSearchTheIconCollection(t *testing.T) {
	client := actingAsAdmin(t)
	collection := iconCollection(t, client)

	client.GetJSON("/icons?q=graf").AssertOK().AssertJSONPath("icons.0.reference", "grafana").AssertJSONCount("icons", 2)
	client.GetJSON("/icons?q=loki").AssertJSONPath("icons.0.reference", "grafana-loki")
	client.GetJSON("/icons?q=vector").AssertJSONCount("icons", 0)

	collection.AssertSentCount(1)
}

func TestALogoCanComeFromTheIconCollection(t *testing.T) {
	client := actingAsAdmin(t)
	created := createClient(t, client, clientForm())
	iconCollection(t, client)
	store := client.Route("clients.logo.store", &created)

	client.PostJSON(store, map[string]string{"icon": "grafana"})
	if stored := client.Find[models.Client](created.ID); !bytes.Equal(stored.Logo, tinyPNG(t)) || stored.LogoType != "image/png" {
		t.Errorf("stored %d bytes of %q", len(stored.Logo), stored.LogoType)
	}

	client.PostJSON(store, map[string]string{"icon": "no-such-app"}).AssertInvalid("icon")
	client.PostJSON(store, map[string]string{"icon": "../../etc/passwd"}).AssertInvalid("icon")
}

func TestIconLookupCanBeTurnedOff(t *testing.T) {
	client, admin := tests.NewInstalled(t, laraveltest.Env(map[string]string{"ICON_LOOKUP": "false"}))
	client = client.ActingAs(&models.Admin{Username: admin.Username, Password: admin.Password})
	outbound := httpclienttest.New(client)
	created := createClient(t, client, clientForm())

	client.GetJSON("/icons?q=grafana").AssertNotFound()
	client.PostJSON(client.Route("clients.logo.store", &created), map[string]string{"icon": "grafana"}).AssertInvalid("icon")
	client.GetRoute("clients.edit", &created).AssertProp("iconLookup", false)

	outbound.AssertNothingSent()
}

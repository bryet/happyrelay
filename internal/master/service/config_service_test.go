package service

import (
	"context"
	"hyperrelay/internal/master/config"
	"hyperrelay/internal/master/model"
	"testing"
)

func TestDeploymentConfigIsAuthoritative(t *testing.T) {
	db := trafficTestDB(t)
	original := config.GlobalConfig
	t.Cleanup(func() { config.GlobalConfig = original })
	config.GlobalConfig.Operations = nil
	db.Create(&model.KV{Key: "site_info", Value: `{"allow_register":true}`})
	site, err := DefaultConfigService.GetSiteInfo(context.Background())
	if err != nil || site.AllowRegister {
		t.Fatal("legacy KV changed deployment policy", err)
	}
	config.GlobalConfig.Operations = map[string]interface{}{"site_info": map[string]interface{}{"title": "Local", "allow_register": true, "secret": "private"}}
	raw, err := DefaultConfigService.GetKV(context.Background(), "site_info")
	if err != nil || raw == "" {
		t.Fatal(err)
	}
	site, err = DefaultConfigService.GetSiteInfo(context.Background())
	if err != nil || !site.AllowRegister || site.Title != "Local" {
		t.Fatal(site, err)
	}
	if _, err = DefaultConfigService.GetKV(context.Background(), "payment_info"); err == nil {
		t.Fatal("commercial configuration exposed")
	}
	if err = DefaultConfigService.PutKV(context.Background(), "site_info", []byte(`{}`)); err == nil {
		t.Fatal("deployment config overwritten")
	}
}

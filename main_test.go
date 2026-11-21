package main

import (
	"reflect"
	"testing"
)

func TestLoadConfig(t *testing.T) {
	t.Setenv("PERMITIDOS", " user1, user2 ,,")
	t.Setenv("SERVERS_PERMITIDOS", "server1, server2")
	t.Setenv("WEBHOOKS_BRIDGE", "webhook1, webhook2")
	t.Setenv("PALAVRA_MONITORADA", "termo monitorado")
	t.Setenv("TONGA", "tonga-id")

	if err := loadConfig(); err != nil {
		t.Fatalf("loadConfig() error = %v", err)
	}

	if want := []string{"user1", "user2"}; !reflect.DeepEqual(permitidos, want) {
		t.Errorf("permitidos = %v, want %v", permitidos, want)
	}
	if want := map[string]bool{"server1": true, "server2": true}; !reflect.DeepEqual(Servers_permitidos, want) {
		t.Errorf("Servers_permitidos = %v, want %v", Servers_permitidos, want)
	}
	if want := []string{"webhook1", "webhook2"}; !reflect.DeepEqual(webhooks_bridge, want) {
		t.Errorf("webhooks_bridge = %v, want %v", webhooks_bridge, want)
	}
	if PALAVRA_MONITORADA != "termo monitorado" {
		t.Errorf("PALAVRA_MONITORADA = %q, want %q", PALAVRA_MONITORADA, "termo monitorado")
	}
	if Tonga != "tonga-id" {
		t.Errorf("Tonga = %q, want %q", Tonga, "tonga-id")
	}
}

func TestLoadConfigRejectsMissingRequiredValues(t *testing.T) {
	t.Setenv("PERMITIDOS", "")
	if err := loadConfig(); err == nil {
		t.Fatal("loadConfig() error = nil, want missing PERMITIDOS error")
	}
}

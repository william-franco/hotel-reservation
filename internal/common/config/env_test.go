package config

import "testing"

func TestIsDevelopment(t *testing.T) {
	tests := []struct {
		env  string
		want bool
	}{
		{"development", true},
		{"Development", true},
		{" production", false},
		{"", false},
	}
	for _, tt := range tests {
		t.Setenv("APP_ENV", tt.env)
		if got := IsDevelopment(); got != tt.want {
			t.Fatalf("APP_ENV=%q: got %v want %v", tt.env, got, tt.want)
		}
	}
}

func TestDBPath_Default(t *testing.T) {
	t.Setenv("DB_PATH", "")
	if got := DBPath(); got != "./data/hotel-reservation.db" {
		t.Fatalf("got %q", got)
	}
}

func TestAdminCredentials_Dev(t *testing.T) {
	t.Setenv("APP_ENV", "development")
	if AdminEmail() == "" || AdminPassword() == "" {
		t.Fatal("expected dev admin defaults")
	}
}

func TestJWTSecret_DevelopmentDefault(t *testing.T) {
	t.Setenv("APP_ENV", "development")
	t.Setenv("JWT_SECRET", "")
	if got := JWTSecret(); got == "" {
		t.Fatal("expected dev default")
	}
}

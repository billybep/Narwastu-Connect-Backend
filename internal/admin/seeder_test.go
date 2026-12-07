package admin

import "testing"

func TestSeedConfigFromEnv(t *testing.T) {
	tests := []struct {
		name        string
		enabled     string
		email       string
		password    string
		seedName    string
		phone       string
		wantEnabled bool
		wantErr     bool
		wantName    string
	}{
		{
			name:        "disabled by default",
			enabled:     "",
			wantEnabled: false,
			wantErr:     false,
		},
		{
			name:        "disabled explicitly",
			enabled:     "false",
			wantEnabled: false,
			wantErr:     false,
		},
		{
			name:        "enabled without email fails",
			enabled:     "true",
			email:       "",
			password:    "VeryStrongPassword#2026",
			wantEnabled: true,
			wantErr:     true,
		},
		{
			name:        "enabled with short password fails",
			enabled:     "true",
			email:       "sysadmin@example.com",
			password:    "short123",
			wantEnabled: true,
			wantErr:     true,
		},
		{
			name:        "enabled with valid env and default name",
			enabled:     "true",
			email:       "sysadmin@example.com",
			password:    "VeryStrongPassword#2026",
			wantEnabled: true,
			wantErr:     false,
			wantName:    "System Administrator",
		},
		{
			name:        "enabled with custom name and phone",
			enabled:     "TRUE",
			email:       "sysadmin@example.com",
			password:    "VeryStrongPassword#2026",
			seedName:    "Root Admin",
			phone:       "081234567890",
			wantEnabled: true,
			wantErr:     false,
			wantName:    "Root Admin",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Setenv("ADMIN_SEED_ENABLED", tc.enabled)
			t.Setenv("ADMIN_SEED_EMAIL", tc.email)
			t.Setenv("ADMIN_SEED_PASSWORD", tc.password)
			t.Setenv("ADMIN_SEED_NAME", tc.seedName)
			t.Setenv("ADMIN_SEED_PHONE", tc.phone)

			name, phone, email, pass, enabled, err := seedConfigFromEnv()
			if enabled != tc.wantEnabled {
				t.Fatalf("enabled = %v, want %v", enabled, tc.wantEnabled)
			}
			if (err != nil) != tc.wantErr {
				t.Fatalf("err = %v, wantErr %v", err, tc.wantErr)
			}
			if tc.wantEnabled && !tc.wantErr {
				if name != tc.wantName || email != tc.email || pass != tc.password || phone != tc.phone {
					t.Fatalf("unexpected config: name=%q phone=%q email=%q", name, phone, email)
				}
			}
		})
	}
}

func TestSeedNoOpsWhenDisabled(t *testing.T) {
	t.Setenv("ADMIN_SEED_ENABLED", "")
	Seed(nil)
}

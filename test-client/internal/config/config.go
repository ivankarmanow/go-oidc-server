package config

type Config struct {
	Port        string
	OIDCIssuer  string
	ClientId    string
	RedirectURI string
	Scopes      string

	SeedUserEmail    string
	SeedUserPassword string
	SeedUserName     string

	ClientSecret string
}

func New() *Config {
	return &Config{
		Port:             "3000",
		OIDCIssuer:       "http://localhost:1342",
		ClientId:         "test-client",
		RedirectURI:      "http://localhost:3000/callback",
		Scopes:           "openid email profile",
		SeedUserEmail:    "test@test.com",
		SeedUserPassword: "password123",
		SeedUserName:     "Test User",
	}
}

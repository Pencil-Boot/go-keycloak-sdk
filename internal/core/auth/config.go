package auth

type Config struct {
	serverURL    string
	port         int
	realm        string
	clientID     string
	clientSecret string
}

func NewConfig(
	serverURL string,
	port int,
	realm string,
	clientID string,
	clientSecret string,
) *Config {
	return &Config{
		serverURL:    serverURL,
		port:         port,
		realm:        realm,
		clientID:     clientID,
		clientSecret: clientSecret,
	}
}

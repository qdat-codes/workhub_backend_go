package config

import "errors"

func (c *Config) Validate() error {
	if c.Server.Port == "" {
		return errors.New("server port is required")
	}

	if c.MongoDB.URI == "" {
		return errors.New("mongodb uri is required")
	}

	if c.MongoDB.Database == "" {
		return errors.New("mongodb database is required")
	}

	if c.JWT.AccessSecret == "" {
		return errors.New("jwt access secret is required")
	}

	if c.JWT.RefreshSecret == "" {
		return errors.New("jwt refresh secret is required")
	}

	return nil
}

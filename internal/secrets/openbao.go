package secrets

import (
	"context"
	"fmt"

	openbao "github.com/openbao/openbao/api/v2"
)

type OpenBaoStore struct {
	client *openbao.Client
	mount  string
}

func NewOpenBaoStore(
	ctx context.Context,
	address string,
	roleID string,
	secretID string,
	mount string,
) (*OpenBaoStore, error) {
	config := openbao.DefaultConfig()
	config.Address = address

	client, err := openbao.NewClient(config)
	if err != nil {
		return nil, fmt.Errorf("create OpenBao client: %w", err)
	}

	// Start with the configured AppRole identity even if the SDK inherited a token from the environment.
	client.ClearToken()
	login, err := client.Logical().WriteWithContext(ctx, "auth/approle/login", map[string]any{
		"role_id":   roleID,
		"secret_id": secretID,
	})
	if err != nil {
		return nil, fmt.Errorf("log in to OpenBao with AppRole: %w", err)
	}
	if login == nil || login.Auth == nil || login.Auth.ClientToken == "" {
		return nil, fmt.Errorf("OpenBao AppRole login did not return a client token")
	}
	client.SetToken(login.Auth.ClientToken)

	return &OpenBaoStore{
		client: client,
		mount:  mount,
	}, nil
}

func (s *OpenBaoStore) Get(ctx context.Context, path string) (map[string]string, error) {

	secret, err := s.client.KVv2(s.mount).Get(ctx, path)
	if err != nil {
		return nil, fmt.Errorf("get secret %q: %w", path, err)
	}

	if secret == nil {
		return nil, fmt.Errorf("secret %q is missing", path)
	}

	// Reject malformed secret fields before they can be interpreted as connection settings.
	result := make(map[string]string, len(secret.Data))

	for key, value := range secret.Data {

		str, ok := value.(string)
		if !ok {
			return nil, fmt.Errorf("secret %q field %q is not a string", path, key)
		}

		result[key] = str
	}

	return result, nil
}

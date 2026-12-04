package account

import (
	"errors"
	"fmt"
	"os"

	"github.com/zalando/go-keyring"
)

// PasswordEnv names the variable that supplies the password where no keychain
// is available, such as in Docker and CI.
const PasswordEnv = "PIM_MCP_PASSWORD"

const keyringService = "pim-mcp"

// Where a password came from, as account show prints it.
const (
	SourceKeychain    = "keychain"
	SourceEnvironment = PasswordEnv
)

// ErrNoPassword means neither the environment nor the keychain has a password.
var ErrNoPassword = fmt.Errorf("no password found, run: pim-mcp account add, or set %s", PasswordEnv)

// ErrEnvSeveralAccounts means the environment password was refused. It is one
// password, and with several accounts it would go to the servers of each.
var ErrEnvSeveralAccounts = fmt.Errorf("%s holds one password, so it only works with a single account: unset it and use the keychain", PasswordEnv)

// EnvPassword returns the password the environment supplies, if any.
func EnvPassword() string {
	return os.Getenv(PasswordEnv)
}

// CheckEnvForNewAccount refuses to let the environment password serve an
// account that would be one of several.
func (s *Store) CheckEnvForNewAccount() error {
	if EnvPassword() == "" {
		return nil
	}
	accounts, err := s.List()
	if err != nil && !errors.Is(err, ErrNoAccount) {
		return err
	}
	if len(accounts) >= 1 {
		return ErrEnvSeveralAccounts
	}
	return nil
}

// Password returns the password of the account with that email address, and
// where it came from. The environment wins while one account is configured,
// like it does over the config file, and then the keychain isn't touched,
// which matters where there is none. With several accounts the environment
// password is never used, as it would be sent to the servers of every one of
// them, and asking while it is set is an error rather than a quiet fallback to
// the keychain.
func (s *Store) Password(email string) (password, source string, err error) {
	if password := EnvPassword(); password != "" {
		accounts, err := s.List()
		if err != nil && !errors.Is(err, ErrNoAccount) {
			return "", "", err
		}
		if len(accounts) > 1 {
			return "", "", ErrEnvSeveralAccounts
		}
		return password, SourceEnvironment, nil
	}
	password, err = keyring.Get(keyringService, email)
	if errors.Is(err, keyring.ErrNotFound) {
		return "", "", ErrNoPassword
	}
	if err != nil {
		return "", "", fmt.Errorf("read keychain: %w", err)
	}
	return password, SourceKeychain, nil
}

// SavePassword stores the password in the keychain.
func SavePassword(email, password string) error {
	if err := keyring.Set(keyringService, email, password); err != nil {
		return fmt.Errorf("write keychain: %w", err)
	}
	return nil
}

// DeletePassword removes the password from the keychain, if it is there.
func DeletePassword(email string) error {
	if err := keyring.Delete(keyringService, email); err != nil && !errors.Is(err, keyring.ErrNotFound) {
		return fmt.Errorf("delete from keychain: %w", err)
	}
	return nil
}

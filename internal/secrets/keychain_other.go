//go:build !darwin

package secrets

type unsupportedStore struct{}

func NewStore() Store {
	return unsupportedStore{}
}

func (unsupportedStore) SetToken(_, _ string) error {
	return ErrUnsupported
}

func (unsupportedStore) GetToken(_ string) (string, error) {
	return "", ErrUnsupported
}

func (unsupportedStore) DeleteToken(_ string) error {
	return ErrUnsupported
}

package compute

import "errors"

var (
	ErrCredentialsRefused = errors.New("compute provider refused the credentials")
	ErrAppNotFound        = errors.New("compute provider app not found")
	ErrIdentityNotFound   = errors.New("compute provider identity not found")
)

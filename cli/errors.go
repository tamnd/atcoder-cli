package cli

import (
	"errors"

	"github.com/tamnd/atcoder-cli/atcoder"
)

func isNotFound(err error) bool {
	return errors.Is(err, atcoder.ErrNotFound)
}

package encoders

import "errors"

const MaxRequestBodyBytes int64 = 10 * 1024 * 1024

var ErrRequestBodyTooLarge = errors.New("request body too large")

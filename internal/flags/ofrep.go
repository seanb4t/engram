// SPDX-License-Identifier: Apache-2.0
// Copyright 2026 Sean Brandt

package flags

import (
	"time"

	"github.com/open-feature/go-sdk-contrib/providers/ofrep"
	"github.com/open-feature/go-sdk/openfeature"
)

// ofrepTimeout bounds one remote evaluation. A slow flag service then costs a
// request at most this long before the declared default is returned.
const ofrepTimeout = time.Second

// newOFREPProvider builds the opt-in remote provider. It holds no init step,
// so registering it makes no network call.
func newOFREPProvider(url, token string) openfeature.FeatureProvider {
	opts := []ofrep.Option{ofrep.WithTimeout(ofrepTimeout)}
	if token != "" {
		opts = append(opts, ofrep.WithBearerToken(token))
	}
	return ofrep.NewProvider(url, opts...)
}

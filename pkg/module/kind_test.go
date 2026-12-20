/*
 *  Copyright (c) 2022-2026 Mikhail Knyazhev <markus621@yandex.com>. All rights reserved.
 *  Use of this source code is governed by a BSD 3-Clause license that can be found in the LICENSE file.
 */

package module_test

import (
	"testing"

	"go.osspkg.com/casecheck"

	"go.osspkg.com/eco/pkg/module"
)

func TestKinds_Inject(t *testing.T) {
	k := module.Kinds{}
	casecheck.Equal(t, 0, len(k))

	k = k.Inject(0)
	casecheck.Equal(t, 1, len(k))

	k = k.Inject(module.Kind{})
	casecheck.Equal(t, 2, len(k))

	k = k.Inject(module.Kinds{}.Inject(0))
	casecheck.Equal(t, 3, len(k))

	k = k.Inject(module.Inject(1))
	casecheck.Equal(t, 4, len(k))
}

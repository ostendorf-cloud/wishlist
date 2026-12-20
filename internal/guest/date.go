// SPDX-License-Identifier: Apache-2.0

package guest

import (
	"time"

	oapitypes "github.com/oapi-codegen/runtime/types"
)

func toDate(t time.Time) *oapitypes.Date { return &oapitypes.Date{Time: t} }

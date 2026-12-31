package v2_4_0

import (
	utypes "pkg.akt.dev/node/v3/upgrades/types"
)

func init() {
	utypes.RegisterUpgrade(UpgradeName, NewUpgrade)
}

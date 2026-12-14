//go:build e2e.upgrade

package upgrade

import (
	"context"
	"testing"

	sdkclient "github.com/cosmos/cosmos-sdk/client"
	sdk "github.com/cosmos/cosmos-sdk/types"
	authtypes "github.com/cosmos/cosmos-sdk/x/auth/types"
	t "github.com/stretchr/testify/require"

	cflags "pkg.akt.dev/go/cli/flags"
	arpcclient "pkg.akt.dev/go/node/client"
	client "pkg.akt.dev/go/node/client/discovery"
	cltypes "pkg.akt.dev/go/node/client/types"
	vtypes "pkg.akt.dev/go/node/verification/v1"
	"pkg.akt.dev/go/sdkutil"

	akash "pkg.akt.dev/node/v3/app"
	uttypes "pkg.akt.dev/node/v3/tests/upgrade/types"
	v300 "pkg.akt.dev/node/v3/upgrades/software/v3.0.0"
)

func init() {
	uttypes.RegisterPostUpgradeWorker(v300.UpgradeName, &verificationPostUpgrade{})
}

type verificationPostUpgrade struct{}

var _ uttypes.TestWorker = (*verificationPostUpgrade)(nil)

func (pu *verificationPostUpgrade) Run(ctx context.Context, t *testing.T, params uttypes.TestParams) {
	t.Run("verification", func(t *testing.T) {
		pu.checkParams(ctx, t, params)
	})
}

func (*verificationPostUpgrade) checkParams(ctx context.Context, t *testing.T, params uttypes.TestParams) {
	t.Helper()

	encCfg := sdkutil.MakeEncodingConfig()
	akash.ModuleBasics().RegisterInterfaces(encCfg.InterfaceRegistry)
	rpcClient, err := arpcclient.NewClient(ctx, params.Node)
	require.NoError(t, err)

	cctx := sdkclient.Context{}.
		WithCodec(encCfg.Codec).
		WithInterfaceRegistry(encCfg.InterfaceRegistry).
		WithTxConfig(encCfg.TxConfig).
		WithLegacyAmino(encCfg.Amino).
		WithAccountRetriever(authtypes.AccountRetriever{}).
		WithBroadcastMode(cflags.BroadcastBlock).
		WithHomeDir(params.Home).
		WithChainID(params.ChainID).
		WithNodeURI(params.Node).
		WithClient(rpcClient).
		WithSkipConfirmation(true).
		WithFrom(params.From).
		WithKeyringDir(params.Home).
		WithSignModeStr("direct")

	kr, err := sdkclient.NewKeyringFromBackend(cctx, params.KeyringBackend)
	require.NoError(t, err)

	cctx = cctx.WithKeyring(kr)

	info, err := kr.Key(params.From)
	require.NoError(t, err)

	mainAddr, err := info.GetAddress()
	require.NoError(t, err)

	mainCctx := cctx.WithFromName(info.Name).
		WithFromAddress(mainAddr)

	opts := []cltypes.ClientOption{
		cltypes.WithGasPrices("0.025uakt"),
		cltypes.WithGas(cltypes.GasSetting{
			Simulate: false,
			Gas:      1000000,
		}),
		cltypes.WithGasAdjustment(2),
	}

	mcl, err := client.DiscoverClient(ctx, mainCctx, opts...)
	require.NoError(t, err)
	require.NotNil(t, mcl)

	verificationParams, err := mcl.Query().Verification().Params(ctx, &vtypes.QueryParamsRequest{})
	require.NoError(t, err)
	require.NotNil(t, verificationParams)
	require.False(t, verificationParams.Params.VerificationModuleActive)

	_, err = mcl.Tx().BroadcastMsgs(ctx, []sdk.Msg{&vtypes.MsgUpdateParams{
		Authority: mainAddr.String(),
		Params:    verificationParams.Params,
	}})
	require.ErrorContains(t, err, "invalid authority")
}

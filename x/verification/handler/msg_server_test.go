package handler

import (
	"crypto/sha256"
	"testing"

	"cosmossdk.io/math"
	"github.com/stretchr/testify/require"

	govtypes "github.com/cosmos/cosmos-sdk/x/gov/types"

	vtypes "pkg.akt.dev/go/node/verification/v1"

	"pkg.akt.dev/node/v2/x/verification/keeper"
	moduletypes "pkg.akt.dev/node/v2/x/verification/types"
)

// Any command that reaches the embedded keeper fails the test.
type authorityKeeper struct {
	keeper.Keeper
}

func (authorityKeeper) GetAuthority() string {
	return "gov"
}

func TestMsgServerRejectsWrongAuthorityBeforeCommand(t *testing.T) {
	server := NewMsgServerImpl(authorityKeeper{})
	ctx := t.Context()

	_, err := server.RegisterAuditor(ctx, &vtypes.MsgRegisterAuditor{Authority: "other"})
	require.ErrorIs(t, err, moduletypes.ErrAuditorUnauthorizedTier)

	_, err = server.RenewAuditor(ctx, &vtypes.MsgRenewAuditor{Authority: "other"})
	require.ErrorIs(t, err, moduletypes.ErrAuditorUnauthorizedTier)

	_, err = server.RemoveAuditor(ctx, &vtypes.MsgRemoveAuditor{Authority: "other"})
	require.ErrorIs(t, err, moduletypes.ErrAuditorUnauthorizedTier)

	_, err = server.SettleAuditEscrow(ctx, &vtypes.MsgSettleAuditEscrow{Authority: "other"})
	require.ErrorIs(t, err, moduletypes.ErrUnauthorizedAuditEscrowSettlement)

	_, err = server.ResolveDiscrepancy(ctx, &vtypes.MsgResolveDiscrepancy{Authority: "other"})
	require.ErrorIs(t, err, govtypes.ErrInvalidSigner)

	_, err = server.SlashProviderBond(ctx, &vtypes.MsgSlashProviderBond{Authority: "other"})
	require.ErrorIs(t, err, govtypes.ErrInvalidSigner)

	_, err = server.RevokeProviderAttestation(ctx, &vtypes.MsgRevokeProviderAttestation{Authority: "other"})
	require.ErrorIs(t, err, govtypes.ErrInvalidSigner)

	_, err = server.RevokeAllProviderAttestations(ctx, &vtypes.MsgRevokeAllProviderAttestations{Authority: "other"})
	require.ErrorIs(t, err, govtypes.ErrInvalidSigner)

	_, err = server.RevokeAuditorAttestations(ctx, &vtypes.MsgRevokeAuditorAttestations{Authority: "other"})
	require.ErrorIs(t, err, govtypes.ErrInvalidSigner)
}

func TestMsgServerRejectsMalformedHashes(t *testing.T) {
	server := NewMsgServerImpl(authorityKeeper{})
	ctx := t.Context()
	short := []byte("short")

	_, err := server.PostSnapshotHash(ctx, &vtypes.MsgPostSnapshotHash{SnapshotHash: short})
	require.ErrorIs(t, err, moduletypes.ErrInvalidReason)

	_, err = server.SubmitAttestation(ctx, &vtypes.MsgSubmitAttestation{
		Tier:         vtypes.TierIdentified,
		EvidenceHash: short,
	})
	require.ErrorIs(t, err, moduletypes.ErrInvalidReason)

	_, err = server.RevokeAttestation(ctx, &vtypes.MsgRevokeAttestation{EvidenceHash: short})
	require.ErrorIs(t, err, moduletypes.ErrInvalidReason)

	_, err = server.SettleAuditEscrow(ctx, &vtypes.MsgSettleAuditEscrow{
		Authority:    "gov",
		EvidenceHash: short,
	})
	require.ErrorIs(t, err, moduletypes.ErrInvalidReason)

	_, err = server.SlashProviderBond(ctx, &vtypes.MsgSlashProviderBond{
		Authority:     "gov",
		SlashFraction: math.LegacyOneDec(),
		EvidenceHash:  short,
	})
	require.ErrorIs(t, err, moduletypes.ErrInvalidReason)
}

func TestMsgServerRejectsInvalidVerificationInputs(t *testing.T) {
	server := NewMsgServerImpl(authorityKeeper{})
	ctx := t.Context()

	_, err := server.RegisterAuditor(ctx, &vtypes.MsgRegisterAuditor{Authority: "gov"})
	require.ErrorIs(t, err, moduletypes.ErrInvalidReason)

	_, err = server.SubmitAttestation(ctx, &vtypes.MsgSubmitAttestation{
		Tier:         vtypes.TierIdentified,
		Capabilities: []vtypes.CapabilityFlag{vtypes.CapabilityFlag(999)},
		EvidenceHash: make([]byte, sha256.Size),
	})
	require.ErrorIs(t, err, moduletypes.ErrInvalidReason)

	_, err = server.OpenAuditEscrow(ctx, &vtypes.MsgOpenAuditEscrow{
		RequestedTier:         vtypes.TierIdentified,
		RequestedCapabilities: []vtypes.CapabilityFlag{vtypes.CapabilityBareMetal, vtypes.CapabilityBareMetal},
	})
	require.ErrorIs(t, err, moduletypes.ErrInvalidReason)

	_, err = server.PostAuditorBond(ctx, &vtypes.MsgPostAuditorBond{})
	require.ErrorIs(t, err, moduletypes.ErrInsufficientDeposit)

	_, err = server.PostProviderBond(ctx, &vtypes.MsgPostProviderBond{})
	require.ErrorIs(t, err, moduletypes.ErrInsufficientDeposit)

	_, err = server.WithdrawProviderBond(ctx, &vtypes.MsgWithdrawProviderBond{})
	require.ErrorIs(t, err, moduletypes.ErrInsufficientDeposit)
}

func TestMsgServerRejectsInvalidSlashFractions(t *testing.T) {
	server := NewMsgServerImpl(authorityKeeper{})
	for _, fraction := range []math.LegacyDec{{}, math.LegacyZeroDec(), math.LegacyMustNewDecFromStr("1.1")} {
		_, err := server.SlashProviderBond(t.Context(), &vtypes.MsgSlashProviderBond{
			Authority:     "gov",
			SlashFraction: fraction,
			EvidenceHash:  make([]byte, sha256.Size),
		})
		require.ErrorIs(t, err, moduletypes.ErrInvalidReason)
	}
}

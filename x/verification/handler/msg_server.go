package handler

import (
	"context"
	"crypto/sha256"

	errorsmod "cosmossdk.io/errors"
	"cosmossdk.io/math"
	sdk "github.com/cosmos/cosmos-sdk/types"
	govtypes "github.com/cosmos/cosmos-sdk/x/gov/types"

	vtypes "pkg.akt.dev/go/node/verification/v1"

	"pkg.akt.dev/node/v3/x/verification/keeper"
	moduletypes "pkg.akt.dev/node/v3/x/verification/types"
)

type msgServer struct {
	vtypes.UnimplementedMsgServer
	keeper keeper.Keeper
}

func NewMsgServerImpl(k keeper.Keeper) vtypes.MsgServer {
	return &msgServer{keeper: k}
}

var _ vtypes.MsgServer = (*msgServer)(nil)

func (ms msgServer) RegisterAuditor(goCtx context.Context, msg *vtypes.MsgRegisterAuditor) (*vtypes.MsgRegisterAuditorResponse, error) {
	if ms.keeper.GetAuthority() != msg.Authority {
		return nil, errorsmod.Wrapf(moduletypes.ErrAuditorUnauthorizedTier, "invalid authority %s", msg.Authority)
	}
	if err := validateMsgTier(msg.MaxAttestationTier); err != nil {
		return nil, err
	}

	ctx := sdk.UnwrapSDKContext(goCtx)
	auditor, err := sdk.AccAddressFromBech32(msg.Auditor)
	if err != nil {
		return nil, err
	}

	err = ms.keeper.RegisterAuditor(ctx, auditor, msg.MaxAttestationTier, msg.MetadataHash)
	if err != nil {
		return nil, err
	}

	return &vtypes.MsgRegisterAuditorResponse{}, nil
}

func (ms msgServer) UpdateParams(goCtx context.Context, msg *vtypes.MsgUpdateParams) (*vtypes.MsgUpdateParamsResponse, error) {
	if ms.keeper.GetAuthority() != msg.Authority {
		return nil, govtypes.ErrInvalidSigner.Wrapf("invalid authority; expected %s, got %s", ms.keeper.GetAuthority(), msg.Authority)
	}
	if err := keeper.ValidateParams(msg.Params); err != nil {
		return nil, err
	}

	ctx := sdk.UnwrapSDKContext(goCtx)
	ms.keeper.SetParams(ctx, msg.Params)

	return &vtypes.MsgUpdateParamsResponse{}, nil
}

func (ms msgServer) PostAuditorBond(goCtx context.Context, msg *vtypes.MsgPostAuditorBond) (*vtypes.MsgPostAuditorBondResponse, error) {
	if err := validatePositiveCoin(msg.Amount); err != nil {
		return nil, err
	}

	ctx := sdk.UnwrapSDKContext(goCtx)
	auditor, err := sdk.AccAddressFromBech32(msg.Auditor)
	if err != nil {
		return nil, err
	}

	if err = ms.keeper.PostAuditorBond(ctx, auditor, msg.Amount); err != nil {
		return nil, err
	}

	return &vtypes.MsgPostAuditorBondResponse{}, nil
}

func (ms msgServer) RenewAuditor(goCtx context.Context, msg *vtypes.MsgRenewAuditor) (*vtypes.MsgRenewAuditorResponse, error) {
	if ms.keeper.GetAuthority() != msg.Authority {
		return nil, errorsmod.Wrapf(moduletypes.ErrAuditorUnauthorizedTier, "invalid authority %s", msg.Authority)
	}

	ctx := sdk.UnwrapSDKContext(goCtx)
	auditor, err := sdk.AccAddressFromBech32(msg.Auditor)
	if err != nil {
		return nil, err
	}

	if err = ms.keeper.RenewAuditor(ctx, auditor); err != nil {
		return nil, err
	}

	return &vtypes.MsgRenewAuditorResponse{}, nil
}

func (ms msgServer) RemoveAuditor(goCtx context.Context, msg *vtypes.MsgRemoveAuditor) (*vtypes.MsgRemoveAuditorResponse, error) {
	if ms.keeper.GetAuthority() != msg.Authority {
		return nil, errorsmod.Wrapf(moduletypes.ErrAuditorUnauthorizedTier, "invalid authority %s", msg.Authority)
	}

	ctx := sdk.UnwrapSDKContext(goCtx)
	auditor, err := sdk.AccAddressFromBech32(msg.Auditor)
	if err != nil {
		return nil, err
	}

	if err = ms.keeper.RemoveAuditor(ctx, auditor); err != nil {
		return nil, err
	}

	return &vtypes.MsgRemoveAuditorResponse{}, nil
}

func (ms msgServer) ResignAuditor(goCtx context.Context, msg *vtypes.MsgResignAuditor) (*vtypes.MsgResignAuditorResponse, error) {
	ctx := sdk.UnwrapSDKContext(goCtx)
	auditor, err := sdk.AccAddressFromBech32(msg.Auditor)
	if err != nil {
		return nil, err
	}

	if err = ms.keeper.ResignAuditor(ctx, auditor); err != nil {
		return nil, err
	}

	return &vtypes.MsgResignAuditorResponse{}, nil
}

func (ms msgServer) PostProviderBond(goCtx context.Context, msg *vtypes.MsgPostProviderBond) (*vtypes.MsgPostProviderBondResponse, error) {
	if err := validatePositiveCoin(msg.Amount); err != nil {
		return nil, err
	}

	ctx := sdk.UnwrapSDKContext(goCtx)
	provider, err := sdk.AccAddressFromBech32(msg.Provider)
	if err != nil {
		return nil, err
	}

	if err = ms.keeper.PostProviderBond(ctx, provider, msg.Amount); err != nil {
		return nil, err
	}

	return &vtypes.MsgPostProviderBondResponse{}, nil
}

func (ms msgServer) WithdrawProviderBond(goCtx context.Context, msg *vtypes.MsgWithdrawProviderBond) (*vtypes.MsgWithdrawProviderBondResponse, error) {
	if err := validatePositiveCoin(msg.Amount); err != nil {
		return nil, err
	}

	ctx := sdk.UnwrapSDKContext(goCtx)
	provider, err := sdk.AccAddressFromBech32(msg.Provider)
	if err != nil {
		return nil, err
	}

	if err = ms.keeper.WithdrawProviderBond(ctx, provider, msg.Amount); err != nil {
		return nil, err
	}

	return &vtypes.MsgWithdrawProviderBondResponse{}, nil
}

func (ms msgServer) PostSnapshotHash(goCtx context.Context, msg *vtypes.MsgPostSnapshotHash) (*vtypes.MsgPostSnapshotHashResponse, error) {
	if err := validateHash(msg.SnapshotHash, "snapshot hash"); err != nil {
		return nil, err
	}

	ctx := sdk.UnwrapSDKContext(goCtx)
	provider, err := sdk.AccAddressFromBech32(msg.Provider)
	if err != nil {
		return nil, err
	}

	err = ms.keeper.PostSnapshotHash(ctx, provider, msg.SnapshotHash, msg.ResourceSummary, msg.SnapshotTimestamp)
	if err != nil {
		return nil, err
	}

	return &vtypes.MsgPostSnapshotHashResponse{}, nil
}

func (ms msgServer) OpenAuditEscrow(goCtx context.Context, msg *vtypes.MsgOpenAuditEscrow) (*vtypes.MsgOpenAuditEscrowResponse, error) {
	if err := validateMsgTier(msg.RequestedTier); err != nil {
		return nil, err
	}
	if err := validateCapabilities(msg.RequestedCapabilities); err != nil {
		return nil, err
	}

	ctx := sdk.UnwrapSDKContext(goCtx)
	provider, err := sdk.AccAddressFromBech32(msg.Provider)
	if err != nil {
		return nil, err
	}

	id, err := ms.keeper.OpenAuditEscrow(
		ctx,
		provider,
		msg.RequestedTier,
		msg.RequestedCapabilities,
		msg.Fee,
		msg.ProviderDeposit,
		msg.ExpiresAt,
		msg.MetadataHash,
	)
	if err != nil {
		return nil, err
	}

	return &vtypes.MsgOpenAuditEscrowResponse{AuditEscrowID: id}, nil
}

func (ms msgServer) CancelAuditEscrow(goCtx context.Context, msg *vtypes.MsgCancelAuditEscrow) (*vtypes.MsgCancelAuditEscrowResponse, error) {
	ctx := sdk.UnwrapSDKContext(goCtx)
	provider, err := sdk.AccAddressFromBech32(msg.Provider)
	if err != nil {
		return nil, err
	}

	if err = ms.keeper.CancelAuditEscrow(ctx, provider, msg.AuditEscrowID); err != nil {
		return nil, err
	}

	return &vtypes.MsgCancelAuditEscrowResponse{}, nil
}

func (ms msgServer) SettleAuditEscrow(goCtx context.Context, msg *vtypes.MsgSettleAuditEscrow) (*vtypes.MsgSettleAuditEscrowResponse, error) {
	if ms.keeper.GetAuthority() != msg.Authority {
		return nil, errorsmod.Wrapf(moduletypes.ErrUnauthorizedAuditEscrowSettlement, "invalid authority %s", msg.Authority)
	}
	if err := validateHash(msg.EvidenceHash, "evidence hash"); err != nil {
		return nil, err
	}

	ctx := sdk.UnwrapSDKContext(goCtx)
	err := ms.keeper.SettleAuditEscrow(ctx, msg.AuditEscrowID, msg.Reason, msg.FaultAttribution)
	if err != nil {
		return nil, err
	}

	return &vtypes.MsgSettleAuditEscrowResponse{}, nil
}

func (ms msgServer) SubmitAttestation(goCtx context.Context, msg *vtypes.MsgSubmitAttestation) (*vtypes.MsgSubmitAttestationResponse, error) {
	if err := validateMsgTier(msg.Tier); err != nil {
		return nil, err
	}
	if err := validateCapabilities(msg.Capabilities); err != nil {
		return nil, err
	}
	if err := validateHash(msg.EvidenceHash, "evidence hash"); err != nil {
		return nil, err
	}

	ctx := sdk.UnwrapSDKContext(goCtx)
	provider, auditor, err := parseProviderAuditor(msg.Provider, msg.Auditor)
	if err != nil {
		return nil, err
	}

	err = ms.keeper.SubmitAttestation(
		ctx,
		provider,
		auditor,
		msg.Tier,
		msg.Capabilities,
		msg.EvidenceHash,
		msg.Fee,
		msg.Deposit,
		msg.AuditEscrowID,
	)
	if err != nil {
		return nil, err
	}

	return &vtypes.MsgSubmitAttestationResponse{}, nil
}

func (ms msgServer) RevokeAttestation(goCtx context.Context, msg *vtypes.MsgRevokeAttestation) (*vtypes.MsgRevokeAttestationResponse, error) {
	if err := validateHash(msg.EvidenceHash, "evidence hash"); err != nil {
		return nil, err
	}

	ctx := sdk.UnwrapSDKContext(goCtx)
	provider, auditor, err := parseProviderAuditor(msg.Provider, msg.Auditor)
	if err != nil {
		return nil, err
	}

	err = ms.keeper.RevokeAttestation(ctx, provider, auditor, msg.Reason)
	if err != nil {
		return nil, err
	}

	return &vtypes.MsgRevokeAttestationResponse{}, nil
}

func (ms msgServer) RemoveAttestation(goCtx context.Context, msg *vtypes.MsgRemoveAttestation) (*vtypes.MsgRemoveAttestationResponse, error) {
	ctx := sdk.UnwrapSDKContext(goCtx)
	provider, auditor, err := parseProviderAuditor(msg.Provider, msg.Auditor)
	if err != nil {
		return nil, err
	}

	err = ms.keeper.RemoveAttestation(ctx, provider, auditor)
	if err != nil {
		return nil, err
	}

	return &vtypes.MsgRemoveAttestationResponse{}, nil
}

func (ms msgServer) RevokeProviderAttestation(goCtx context.Context, msg *vtypes.MsgRevokeProviderAttestation) (*vtypes.MsgRevokeProviderAttestationResponse, error) {
	if ms.keeper.GetAuthority() != msg.Authority {
		return nil, govtypes.ErrInvalidSigner.Wrapf("invalid authority; expected %s, got %s", ms.keeper.GetAuthority(), msg.Authority)
	}
	if err := validateHash(msg.EvidenceHash, "evidence hash"); err != nil {
		return nil, err
	}

	ctx := sdk.UnwrapSDKContext(goCtx)
	provider, auditor, err := parseProviderAuditor(msg.Provider, msg.Auditor)
	if err != nil {
		return nil, err
	}

	err = ms.keeper.RevokeProviderAttestation(ctx, provider, auditor, msg.Reason, msg.FaultAttribution)
	if err != nil {
		return nil, err
	}

	return &vtypes.MsgRevokeProviderAttestationResponse{}, nil
}

func (ms msgServer) RevokeAllProviderAttestations(goCtx context.Context, msg *vtypes.MsgRevokeAllProviderAttestations) (*vtypes.MsgRevokeAllProviderAttestationsResponse, error) {
	if ms.keeper.GetAuthority() != msg.Authority {
		return nil, govtypes.ErrInvalidSigner.Wrapf("invalid authority; expected %s, got %s", ms.keeper.GetAuthority(), msg.Authority)
	}
	if err := validateHash(msg.EvidenceHash, "evidence hash"); err != nil {
		return nil, err
	}

	ctx := sdk.UnwrapSDKContext(goCtx)
	provider, err := sdk.AccAddressFromBech32(msg.Provider)
	if err != nil {
		return nil, err
	}

	err = ms.keeper.RevokeAllProviderAttestations(ctx, provider, msg.Reason, msg.FaultAttribution)
	if err != nil {
		return nil, err
	}

	return &vtypes.MsgRevokeAllProviderAttestationsResponse{}, nil
}

func (ms msgServer) RevokeAuditorAttestations(goCtx context.Context, msg *vtypes.MsgRevokeAuditorAttestations) (*vtypes.MsgRevokeAuditorAttestationsResponse, error) {
	if ms.keeper.GetAuthority() != msg.Authority {
		return nil, govtypes.ErrInvalidSigner.Wrapf("invalid authority; expected %s, got %s", ms.keeper.GetAuthority(), msg.Authority)
	}
	if err := validateHash(msg.EvidenceHash, "evidence hash"); err != nil {
		return nil, err
	}

	ctx := sdk.UnwrapSDKContext(goCtx)
	auditor, err := sdk.AccAddressFromBech32(msg.Auditor)
	if err != nil {
		return nil, err
	}

	err = ms.keeper.RevokeAuditorAttestations(ctx, auditor, msg.Reason, msg.FaultAttribution)
	if err != nil {
		return nil, err
	}

	return &vtypes.MsgRevokeAuditorAttestationsResponse{}, nil
}

func (ms msgServer) ResolveDiscrepancy(goCtx context.Context, msg *vtypes.MsgResolveDiscrepancy) (*vtypes.MsgResolveDiscrepancyResponse, error) {
	if ms.keeper.GetAuthority() != msg.Authority {
		return nil, govtypes.ErrInvalidSigner.Wrapf("invalid authority; expected %s, got %s", ms.keeper.GetAuthority(), msg.Authority)
	}
	if err := validateHash(msg.EvidenceHash, "evidence hash"); err != nil {
		return nil, err
	}

	ctx := sdk.UnwrapSDKContext(goCtx)
	err := ms.keeper.ResolveDiscrepancy(
		ctx,
		msg.DiscrepancyID,
		msg.VindicatedAuditor,
		msg.SlashAuditorA,
		msg.SlashAuditorB,
		msg.Reason,
		msg.FaultAttribution,
		msg.EvidenceHash,
	)
	if err != nil {
		return nil, err
	}

	return &vtypes.MsgResolveDiscrepancyResponse{}, nil
}

func (ms msgServer) SlashProviderBond(goCtx context.Context, msg *vtypes.MsgSlashProviderBond) (*vtypes.MsgSlashProviderBondResponse, error) {
	if ms.keeper.GetAuthority() != msg.Authority {
		return nil, govtypes.ErrInvalidSigner.Wrapf("invalid authority; expected %s, got %s", ms.keeper.GetAuthority(), msg.Authority)
	}
	if err := validateHash(msg.EvidenceHash, "evidence hash"); err != nil {
		return nil, err
	}
	if msg.SlashFraction.IsNil() || !msg.SlashFraction.IsPositive() || msg.SlashFraction.GT(math.LegacyOneDec()) {
		return nil, errorsmod.Wrap(moduletypes.ErrInvalidReason, "slash fraction must be in (0, 1]")
	}

	ctx := sdk.UnwrapSDKContext(goCtx)
	provider, err := sdk.AccAddressFromBech32(msg.Provider)
	if err != nil {
		return nil, err
	}

	err = ms.keeper.SlashProviderBond(ctx, provider, msg.SlashFraction, msg.Reason)
	if err != nil {
		return nil, err
	}

	return &vtypes.MsgSlashProviderBondResponse{}, nil
}

func parseProviderAuditor(provider, auditor string) (sdk.AccAddress, sdk.AccAddress, error) {
	providerAddr, err := sdk.AccAddressFromBech32(provider)
	if err != nil {
		return nil, nil, err
	}
	auditorAddr, err := sdk.AccAddressFromBech32(auditor)
	if err != nil {
		return nil, nil, err
	}
	return providerAddr, auditorAddr, nil
}

func validatePositiveCoin(coin sdk.Coin) error {
	if !coin.IsValid() || !coin.IsPositive() {
		return moduletypes.ErrInsufficientDeposit
	}
	return nil
}

func validateMsgTier(tier vtypes.VerificationTier) error {
	switch tier {
	case vtypes.TierIdentified, vtypes.TierVerified, vtypes.TierEstablished, vtypes.TierTrusted:
		return nil
	default:
		return errorsmod.Wrapf(moduletypes.ErrInvalidReason, "invalid tier %d", tier)
	}
}

func validateCapabilities(capabilities []vtypes.CapabilityFlag) error {
	seen := make(map[vtypes.CapabilityFlag]struct{}, len(capabilities))
	for _, capability := range capabilities {
		switch capability {
		case vtypes.CapabilityTEEHardwareAttestation,
			vtypes.CapabilityConfidentialComputing,
			vtypes.CapabilityPersistentStorage,
			vtypes.CapabilityBareMetal:
		default:
			return errorsmod.Wrapf(moduletypes.ErrInvalidReason, "invalid capability %d", capability)
		}

		if _, found := seen[capability]; found {
			return errorsmod.Wrapf(moduletypes.ErrInvalidReason, "duplicate capability %s", capability)
		}
		seen[capability] = struct{}{}
	}

	return nil
}

func validateHash(hash []byte, name string) error {
	if len(hash) != sha256.Size {
		return errorsmod.Wrapf(moduletypes.ErrInvalidReason, "%s must be %d bytes", name, sha256.Size)
	}
	return nil
}

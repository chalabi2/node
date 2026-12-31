package keeper

import (
	"testing"
	"time"

	"github.com/stretchr/testify/require"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	"github.com/cosmos/cosmos-sdk/baseapp"
	sdk "github.com/cosmos/cosmos-sdk/types"
	testutilmod "github.com/cosmos/cosmos-sdk/types/module/testutil"
	sdkquery "github.com/cosmos/cosmos-sdk/types/query"

	vtypes "pkg.akt.dev/go/node/verification/v1"
	"pkg.akt.dev/go/testutil"
)

func TestGRPCQueries(t *testing.T) {
	ctx, k := setupStoreKeeper(t)
	provider := testutil.AccAddress(t)
	auditor := testutil.AccAddress(t)
	auditorB := testutil.AccAddress(t)

	require.NoError(t, k.SetAuditor(ctx, auditorRecord(auditor)))
	require.NoError(t, k.SetAttestation(ctx, attestationRecord(provider, auditor)))
	require.NoError(t, k.SetProviderBond(ctx, providerBondRecord(provider)))
	require.NoError(t, k.SetProviderSnapshot(ctx, providerSnapshotRecord(provider)))
	require.NoError(t, k.SetAuditEscrow(ctx, auditEscrowRecord(provider, auditor)))
	require.NoError(t, k.SetProviderVerificationGrace(ctx, graceRecord(provider)))
	k.SetDiscrepancy(ctx, discrepancyRecord(provider, auditor, auditorB))

	client := queryClient(t, ctx, k)

	auditorRes, err := client.Auditor(ctx, &vtypes.QueryAuditorRequest{Auditor: auditor.String()})
	require.NoError(t, err)
	require.Equal(t, auditor.String(), auditorRes.Auditor.Address)

	auditorsRes, err := client.Auditors(ctx, &vtypes.QueryAuditorsRequest{
		StatusFilter: vtypes.AuditorStatusActive,
		Pagination:   &sdkquery.PageRequest{Limit: 1},
	})
	require.NoError(t, err)
	require.Len(t, auditorsRes.Auditors, 1)

	attestationRes, err := client.Attestation(ctx, &vtypes.QueryAttestationRequest{
		Provider: provider.String(),
		Auditor:  auditor.String(),
	})
	require.NoError(t, err)
	require.Equal(t, vtypes.TierVerified, attestationRes.Attestation.Tier)

	providerAttestationsRes, err := client.ProviderAttestations(ctx, &vtypes.QueryProviderAttestationsRequest{
		Provider:     provider.String(),
		StatusFilter: vtypes.AttestationStatusValid,
	})
	require.NoError(t, err)
	require.Len(t, providerAttestationsRes.Attestations, 1)

	auditorAttestationsRes, err := client.AuditorAttestations(ctx, &vtypes.QueryAuditorAttestationsRequest{
		Auditor: auditor.String(),
	})
	require.NoError(t, err)
	require.Len(t, auditorAttestationsRes.Attestations, 1)

	discrepancyRes, err := client.Discrepancy(ctx, &vtypes.QueryDiscrepancyRequest{Id: 11})
	require.NoError(t, err)
	require.Equal(t, provider.String(), discrepancyRes.Discrepancy.Provider)

	discrepanciesRes, err := client.Discrepancies(ctx, &vtypes.QueryDiscrepanciesRequest{
		StatusFilter: vtypes.DiscrepancyStatusPending,
	})
	require.NoError(t, err)
	require.Len(t, discrepanciesRes.Discrepancies, 1)

	escrowRes, err := client.AuditEscrow(ctx, &vtypes.QueryAuditEscrowRequest{Id: 7})
	require.NoError(t, err)
	require.Equal(t, provider.String(), escrowRes.Escrow.Provider)

	providerEscrowsRes, err := client.ProviderAuditEscrows(ctx, &vtypes.QueryProviderAuditEscrowsRequest{
		Provider:     provider.String(),
		StatusFilter: vtypes.AuditEscrowStatusOpen,
	})
	require.NoError(t, err)
	require.Len(t, providerEscrowsRes.Escrows, 1)

	graceRes, err := client.ProviderVerificationGrace(ctx, &vtypes.QueryProviderVerificationGraceRequest{
		Provider: provider.String(),
	})
	require.NoError(t, err)
	require.Equal(t, uint64(9), graceRes.Grace.ID)

	bondRes, err := client.ProviderBond(ctx, &vtypes.QueryProviderBondRequest{Provider: provider.String()})
	require.NoError(t, err)
	require.Equal(t, provider.String(), bondRes.Bond.Provider)
	require.Equal(t, int64(104500000), bondRes.RequiredForCurrentTier.Amount.Int64())

	snapshotRes, err := client.ProviderSnapshot(ctx, &vtypes.QueryProviderSnapshotRequest{Provider: provider.String()})
	require.NoError(t, err)
	require.Equal(t, []byte("snapshot"), snapshotRes.Snapshot.SnapshotHash)

	paramsRes, err := client.Params(ctx, &vtypes.QueryParamsRequest{})
	require.NoError(t, err)
	require.Equal(t, DefaultParams(), paramsRes.Params)
}

func TestGRPCQueryMissingRecords(t *testing.T) {
	ctx, k := setupStoreKeeper(t)
	client := queryClient(t, ctx, k)

	_, err := client.Auditor(ctx, &vtypes.QueryAuditorRequest{Auditor: testutil.AccAddress(t).String()})
	require.Error(t, err)

	provider := testutil.AccAddress(t)
	_, err = client.ProviderBond(ctx, &vtypes.QueryProviderBondRequest{Provider: provider.String()})
	require.Equal(t, codes.NotFound, status.Code(err))

	_, err = client.ProviderSnapshot(ctx, &vtypes.QueryProviderSnapshotRequest{Provider: provider.String()})
	require.Equal(t, codes.NotFound, status.Code(err))
}

func TestGRPCProviderSnapshotReturnsSuspendedRecord(t *testing.T) {
	ctx, k := setupStoreKeeper(t)
	provider := testutil.AccAddress(t)
	record := providerSnapshotRecord(provider)
	record.Suspended = true
	require.NoError(t, k.SetProviderSnapshot(ctx, record))

	client := queryClient(t, ctx, k)
	res, err := client.ProviderSnapshot(ctx, &vtypes.QueryProviderSnapshotRequest{Provider: provider.String()})
	require.NoError(t, err)
	require.True(t, res.Snapshot.Suspended)
	require.Equal(t, record.SnapshotHash, res.Snapshot.SnapshotHash)
}

func TestGRPCFilteredQueriesPaginateMatchingRecords(t *testing.T) {
	ctx, k := setupStoreKeeper(t)
	provider := testutil.AccAddress(t)
	auditorA := testutil.AccAddress(t)
	auditorB := testutil.AccAddress(t)
	auditorC := testutil.AccAddress(t)

	activeA := auditorRecord(auditorA)
	activeB := auditorRecord(auditorB)
	lapsed := auditorRecord(auditorC)
	lapsed.Status = vtypes.AuditorStatusLapsed
	lapsed.RenewalDeadline = time.Time{}
	require.NoError(t, k.SetAuditor(ctx, activeA))
	require.NoError(t, k.SetAuditor(ctx, lapsed))
	require.NoError(t, k.SetAuditor(ctx, activeB))

	validA := attestationRecord(provider, auditorA)
	validB := attestationRecord(provider, auditorB)
	expired := attestationRecord(provider, auditorC)
	expired.Status = vtypes.AttestationStatusExpired
	require.NoError(t, k.SetAttestation(ctx, validA))
	require.NoError(t, k.SetAttestation(ctx, expired))
	require.NoError(t, k.SetAttestation(ctx, validB))

	pendingA := discrepancyRecord(provider, auditorA, auditorB)
	pendingA.ID = 1
	pendingB := discrepancyRecord(provider, auditorB, auditorC)
	pendingB.ID = 3
	resolved := discrepancyRecord(provider, auditorA, auditorC)
	resolved.ID = 2
	resolved.ResolutionStatus = vtypes.DiscrepancyStatusResolved
	k.SetDiscrepancy(ctx, pendingA)
	k.SetDiscrepancy(ctx, resolved)
	k.SetDiscrepancy(ctx, pendingB)

	openA := auditEscrowRecord(provider, auditorA)
	openA.ID = 1
	openB := auditEscrowRecord(provider, auditorB)
	openB.ID = 3
	settled := auditEscrowRecord(provider, auditorC)
	settled.ID = 2
	settled.Status = vtypes.AuditEscrowStatusSettled
	require.NoError(t, k.SetAuditEscrow(ctx, openA))
	require.NoError(t, k.SetAuditEscrow(ctx, settled))
	require.NoError(t, k.SetAuditEscrow(ctx, openB))

	client := queryClient(t, ctx, k)
	page := &sdkquery.PageRequest{
		Limit:      1,
		CountTotal: true,
	}

	auditors, err := client.Auditors(ctx, &vtypes.QueryAuditorsRequest{
		StatusFilter: vtypes.AuditorStatusActive,
		Pagination:   page,
	})
	require.NoError(t, err)
	require.Len(t, auditors.Auditors, 1)
	require.Equal(t, uint64(2), auditors.Pagination.Total)
	require.NotEmpty(t, auditors.Pagination.NextKey)

	attestations, err := client.ProviderAttestations(ctx, &vtypes.QueryProviderAttestationsRequest{
		Provider:     provider.String(),
		StatusFilter: vtypes.AttestationStatusValid,
		Pagination:   page,
	})
	require.NoError(t, err)
	require.Len(t, attestations.Attestations, 1)
	require.Equal(t, uint64(2), attestations.Pagination.Total)
	require.NotEmpty(t, attestations.Pagination.NextKey)

	discrepancies, err := client.Discrepancies(ctx, &vtypes.QueryDiscrepanciesRequest{
		StatusFilter: vtypes.DiscrepancyStatusPending,
		Pagination:   page,
	})
	require.NoError(t, err)
	require.Len(t, discrepancies.Discrepancies, 1)
	require.Equal(t, uint64(2), discrepancies.Pagination.Total)
	require.NotEmpty(t, discrepancies.Pagination.NextKey)

	escrows, err := client.ProviderAuditEscrows(ctx, &vtypes.QueryProviderAuditEscrowsRequest{
		Provider:     provider.String(),
		StatusFilter: vtypes.AuditEscrowStatusOpen,
		Pagination:   page,
	})
	require.NoError(t, err)
	require.Len(t, escrows.Escrows, 1)
	require.Equal(t, uint64(2), escrows.Pagination.Total)
	require.NotEmpty(t, escrows.Pagination.NextKey)
}

func TestGRPCAuditorAttestationsIncludesTerminalRecords(t *testing.T) {
	ctx, k := setupStoreKeeper(t)
	provider := testutil.AccAddress(t)
	auditor := testutil.AccAddress(t)
	record := attestationRecord(provider, auditor)
	record.Status = vtypes.AttestationStatusExpired
	require.NoError(t, k.SetAttestation(ctx, record))

	client := queryClient(t, ctx, k)
	response, err := client.AuditorAttestations(ctx, &vtypes.QueryAuditorAttestationsRequest{
		Auditor: auditor.String(),
	})
	require.NoError(t, err)
	require.Equal(t, []vtypes.AttestationRecord{record}, response.Attestations)
}

func queryClient(t testing.TB, ctx sdk.Context, k Keeper) vtypes.QueryClient {
	t.Helper()

	cfg := testutilmod.MakeTestEncodingConfig()
	queryHelper := baseapp.NewQueryServerTestHelper(ctx, cfg.InterfaceRegistry)
	vtypes.RegisterQueryServer(queryHelper, k.NewQuerier())
	return vtypes.NewQueryClient(queryHelper)
}

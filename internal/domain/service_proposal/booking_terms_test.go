package serviceproposal_test

import (
	"testing"
	"time"

	serviceproposal "github.com/LoResuelvo/loresuelvo-api/internal/domain/service_proposal"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestBookingPolicyCalculatesProposalTerms(t *testing.T) {
	policy := serviceproposal.NewBookingPolicy()
	scheduledOn := time.Date(2026, time.July, 5, 14, 0, 0, 0, time.UTC)

	terms, err := policy.Calculate(10000000, scheduledOn)

	require.NoError(t, err)
	assert.Equal(t, "ARS", terms.Currency())
	assert.Equal(t, int64(10000000), terms.ServiceTotalCents())
	assert.Equal(t, int64(2000000), terms.DepositCents())
	assert.Equal(t, int64(8000000), terms.RemainingServiceBalanceCents())
	assert.Equal(t, int64(1000000), terms.PlatformFeeTotalCents())
	assert.Equal(t, int64(200000), terms.PlatformFeeDueNowCents())
	assert.Equal(t, int64(800000), terms.RemainingPlatformFeeCents())
	assert.Equal(t, int64(2200000), terms.AmountDueNowCents())
	assert.Equal(t, int64(8800000), terms.RemainingAmountDueCents())
	assert.Equal(t, int64(11000000), terms.ContractTotalCents())
	assert.Equal(t, scheduledOn.Add(-24*time.Hour), terms.BookingPaymentDeadline())
}

func TestBookingPolicyRoundsInitialAmountsToNearestCent(t *testing.T) {
	policy := serviceproposal.NewBookingPolicy()

	terms, err := policy.Calculate(10000003, time.Date(2026, time.July, 5, 14, 0, 0, 0, time.UTC))

	require.NoError(t, err)
	assert.Equal(t, int64(2000001), terms.DepositCents())
	assert.Equal(t, int64(200000), terms.PlatformFeeDueNowCents())
	assert.Equal(t, int64(2200001), terms.AmountDueNowCents())
	assert.Equal(t, int64(8800002), terms.RemainingAmountDueCents())
	assert.Equal(t, int64(11000003), terms.ContractTotalCents())
	assert.Equal(t, terms.ContractTotalCents(), terms.AmountDueNowCents()+terms.RemainingAmountDueCents())
}

func TestBookingPolicyChargesTenPercentPlatformFeeWithinLimits(t *testing.T) {
	policy := serviceproposal.NewBookingPolicy()
	scheduledOn := time.Date(2026, time.July, 5, 14, 0, 0, 0, time.UTC)
	cases := []struct {
		name              string
		serviceTotalCents int64
		platformFeeCents  int64
	}{
		{"minimum applies to small jobs", 1500000, 200000},
		{"minimum boundary", 2000000, 200000},
		{"ten percent", 8100000, 810000},
		{"maximum boundary", 20000000, 2000000},
		{"maximum applies to large jobs", 50000000, 2000000},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			terms, err := policy.Calculate(tc.serviceTotalCents, scheduledOn)

			require.NoError(t, err)
			assert.Equal(t, tc.platformFeeCents, terms.PlatformFeeTotalCents())
			assert.Equal(t, tc.platformFeeCents/5, terms.PlatformFeeDueNowCents())
		})
	}
}

func TestBookingPolicyRejectsNonPositiveServiceTotal(t *testing.T) {
	policy := serviceproposal.NewBookingPolicy()

	terms, err := policy.Calculate(0, time.Date(2026, time.July, 5, 14, 0, 0, 0, time.UTC))

	assert.ErrorIs(t, err, serviceproposal.ErrInvalidAmount)
	assert.Equal(t, serviceproposal.BookingTerms{}, terms)
}

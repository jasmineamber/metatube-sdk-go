package avbase

import (
	"errors"
	"net/http"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/metatube-community/metatube-sdk-go/provider/internal/testkit"
)

func TestAVBase_GetMovieInfoByID(t *testing.T) {
	testkit.Test(t, New, []string{
		"prestige:ABP-588",
		"tameike:MEYD-856",
		"SSIS-354",
		"glory:GVH-186",
	})
}

func TestAVBase_SearchMovie(t *testing.T) {
	testkit.Test(t, New, []string{
		"ABP-588",
		"MEYD-856",
		"SSIS-354",
		"HMN",
	})
}

func TestAVBase_isNotFoundError(t *testing.T) {
	assert.False(t, isNotFoundError(nil))
	assert.True(t, isNotFoundError(errors.New(http.StatusText(http.StatusNotFound))))
	assert.False(t, isNotFoundError(errors.New(http.StatusText(http.StatusForbidden))))
	assert.False(t, isNotFoundError(errors.New("empty build id")))
}

func TestAVBase_InvalidateBuildID(t *testing.T) {
	ab := New()
	ab.buildID = "stale-build-id"
	ab.buildIDExpiry = time.Now().Add(time.Hour)

	// A mismatching id must not drop the cached value.
	ab.invalidateBuildID("other-build-id")
	assert.Equal(t, "stale-build-id", ab.buildID)
	assert.False(t, ab.buildIDExpiry.IsZero())

	// A matching id drops the cached value so the next lookup refreshes it.
	ab.invalidateBuildID("stale-build-id")
	assert.Empty(t, ab.buildID)
	assert.True(t, ab.buildIDExpiry.IsZero())
}

package decode

import (
	"testing"

	"github.com/stretchr/testify/require"
)

// 3GPP TS 29.500 clause 6.6.2: "Unknown attributes and values shall be ignored by the receiving
// entity." These tests only use OneOf, so that they also run on the versions before the tolerant
// decoding; there, the first two fail.

func TestOneOfIgnoresUnknownMember(t *testing.T) {
	var animal Animal
	err := OneOf([]byte(`{"Wings":2,"Tail":true,"Color":"red"}`), &animal)
	require.NoError(t, err)
	require.Equal(t, &Bird{Wings: 2, Tail: true}, animal.Bird)
	require.Nil(t, animal.Fish)
}

func TestOneOfUnknownMemberPicksBestFit(t *testing.T) {
	// Both alternatives accept the data when unknown members are ignored: Bird leaves Scales and
	// Teeth unknown, Fish only Wings, so Fish is the better fit even though Bird comes first.
	var animal Animal
	err := OneOf([]byte(`{"Wings":2,"Scales":3,"Teeth":true}`), &animal)
	require.NoError(t, err)
	require.Nil(t, animal.Bird)
	require.Equal(t, &Fish{Scales: 3, Teeth: true}, animal.Fish)
}

// Control: data without unknown members decodes into the same alternative as before.
func TestOneOfExactMatchUnchanged(t *testing.T) {
	var animal Animal
	require.NoError(t, OneOf([]byte(`{"Wings":2,"Tail":true}`), &animal))
	require.Equal(t, &Bird{Wings: 2, Tail: true}, animal.Bird)
	require.Nil(t, animal.Fish)

	animal = Animal{}
	require.NoError(t, OneOf([]byte(`{"Scales":2}`), &animal))
	require.Nil(t, animal.Bird)
	require.Equal(t, &Fish{Scales: 2}, animal.Fish)
}

// Control: data that no alternative recognizes, or with a type error in the only alternative that
// knows the member, is still rejected.
func TestOneOfNoKnownMemberFails(t *testing.T) {
	var animal Animal
	require.Error(t, OneOf([]byte(`{"Color":"red"}`), &animal))
	require.Error(t, OneOf([]byte(`{"Wings":"two"}`), &animal))
	require.Error(t, OneOf([]byte(`[1, 2]`), &animal))
}

// Control: when unknown members leave two alternatives fitting equally well, the data is ambiguous
// and is still rejected, instead of going to the first alternative.
func TestOneOfAmbiguousUnknownMemberFails(t *testing.T) {
	var animal Animal
	require.Error(t, OneOf([]byte(`{"Wings":2,"Scales":3,"Color":"red"}`), &animal))
}

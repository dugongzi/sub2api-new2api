package handler

import (
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"encoding/base64"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestOIDCJWKECPublicKey(t *testing.T) {
	for _, tc := range []struct {
		name  string
		curve elliptic.Curve
	}{
		{"P-256", elliptic.P256()}, {"P-384", elliptic.P384()}, {"P-521", elliptic.P521()},
	} {
		t.Run(tc.name, func(t *testing.T) {
			private, err := ecdsa.GenerateKey(tc.curve, rand.Reader)
			require.NoError(t, err)
			point, err := private.PublicKey.Bytes()
			require.NoError(t, err)
			size := (tc.curve.Params().BitSize + 7) / 8
			key := oidcJWK{Kty: "EC", Crv: tc.name, X: base64.RawURLEncoding.EncodeToString(point[1 : 1+size]), Y: base64.RawURLEncoding.EncodeToString(point[1+size:])}
			parsed, err := key.publicKey()
			require.NoError(t, err)
			public, ok := parsed.(*ecdsa.PublicKey)
			require.True(t, ok)
			require.True(t, private.PublicKey.Equal(public))
			t.Run("off_curve", func(t *testing.T) {
				invalid := key
				invalid.X, invalid.Y = "AA", "AA"
				_, err := invalid.publicKey()
				require.Error(t, err)
			})
			t.Run("oversized_coordinate", func(t *testing.T) {
				invalid := key
				coordinate := make([]byte, size+1)
				coordinate[0] = 1
				invalid.X = base64.RawURLEncoding.EncodeToString(coordinate)
				_, err := invalid.publicKey()
				require.Error(t, err)
			})
		})
	}
}

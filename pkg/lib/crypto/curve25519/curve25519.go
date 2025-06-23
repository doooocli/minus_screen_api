package curve25519

import (
	"crypto/rand"
	"golang.org/x/crypto/curve25519"
	"io"
)

type PrivateKey struct{ Bytes [32]byte }
type PublicKey struct{ Bytes [32]byte }

func GenerateKeyPair() (*PrivateKey, *PublicKey, error) {
	priv, err := GeneratePrivateKey()
	if err != nil {
		return nil, nil, err
	}
	pub := priv.GeneratePublicKey()
	return priv, pub, nil
}

func GenerateKeyPairForSign() (*PrivateKey, *PublicKey, error) {
	priv, err := GeneratePrivateKeyForSign()
	if err != nil {
		return nil, nil, err
	}
	pub := priv.GeneratePublicKey()
	return priv, pub, nil
}

func GeneratePrivateKey() (*PrivateKey, error) {
	priv := &PrivateKey{}
	if err := randFull(priv.Bytes[:]); err != nil {
		return nil, err
	}
	return priv, nil
}

func GeneratePrivateKeyForSign() (*PrivateKey, error) {
	priv, err := GeneratePrivateKey()
	if err != nil {
		return nil, err
	}
	priv.Bytes[0] &= 248
	priv.Bytes[31] &= 127
	priv.Bytes[31] |= 64
	return priv, nil
}

func (k *PrivateKey) GeneratePublicKey() *PublicKey {
	pub := &PublicKey{}
	curve25519.ScalarBaseMult(&pub.Bytes, &k.Bytes)
	return pub
}

func randFull(b []byte) error {
	_, err := io.ReadFull(rand.Reader, b)
	return err
}

func (k *PrivateKey) GenerateSharedKey(otherPub *PublicKey) ([]byte, error) {
	return curve25519.X25519(k.Bytes[:], otherPub.Bytes[:])
}

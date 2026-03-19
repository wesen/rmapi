package api

import (
	"testing"
)

func TestAuthHttpCtx(t *testing.T) {
	t.Skip("TODO: AuthHttpCtx currently requires real tokens/config; add an injectable transport+config for unit testing")
}

func Test_readCode(t *testing.T) {
	t.Skip("TODO: readCode reads stdin; refactor to inject reader for unit testing")
}

func Test_newDeviceToken(t *testing.T) {
	t.Skip("TODO: newDeviceToken performs network calls; add transport mocking for unit testing")
}

func Test_newUserToken(t *testing.T) {
	t.Skip("TODO: newUserToken performs network calls; add transport mocking for unit testing")
}

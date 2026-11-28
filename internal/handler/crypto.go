package handler

import (
	"strings"

	"github.com/gin-gonic/gin"

	"mycloud-tools-admin/internal/param"
)

// RSAKeygen 生成 RSA 密钥对（PEM 与 JWK）。
func (a *API) RSAKeygen(_ *gin.Context, values param.Values) (any, error) {
	bits := values.ClampInt("modulusLength", 2048, 2048, 4096)

	usage := strings.ToLower(strings.TrimSpace(values.String("usage", "encrypt")))
	if usage != "sign" {
		usage = "encrypt"
	}

	hash := strings.ToUpper(strings.TrimSpace(values.String("hash", "SHA-256")))
	switch hash {
	case "SHA-256", "SHA-384", "SHA-512":
	default:
		hash = "SHA-256"
	}

	return a.Svc.GenerateRSAKey(bits, usage, hash)
}

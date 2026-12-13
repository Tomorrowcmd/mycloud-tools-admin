package handler

import (
	"strings"

	"github.com/gin-gonic/gin"

	"mycloud-tools-admin/internal/param"
)

// RSAKeygen 生成 RSA 密钥对（PEM 与 JWK）。
func (a *API) RSAKeygen(_ *gin.Context, values param.Values) (any, error) {
	// 模长限定在 2048-4096：再低安全性不足，再高生成耗时明显增加
	bits := values.ClampInt("modulusLength", 2048, 2048, 4096)

	// usage 只允许 sign / encrypt 两种，无法识别的值收敛为默认 encrypt
	usage := strings.ToLower(strings.TrimSpace(values.String("usage", "encrypt")))
	if usage != "sign" {
		usage = "encrypt"
	}

	// 哈希白名单与前端下拉框一致，其他值回退 SHA-256
	hash := strings.ToUpper(strings.TrimSpace(values.String("hash", "SHA-256")))
	switch hash {
	case "SHA-256", "SHA-384", "SHA-512":
	default:
		hash = "SHA-256"
	}

	return a.Svc.GenerateRSAKey(bits, usage, hash)
}

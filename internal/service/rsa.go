package service

import (
	"crypto/rand"
	"crypto/rsa"
	"crypto/sha256"
	"crypto/x509"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"encoding/pem"
	"fmt"
	"math/big"
	"strings"

	"mycloud-tools-admin/internal/resp"
)

// GenerateRSAKey 生成 RSA 密钥对，输出与前端 Web Crypto 本地模式一致的 PEM 与 JWK 格式。
func (s *Services) GenerateRSAKey(bits int, usage, hash string) (map[string]any, error) {
	if bits < 2048 || bits > 4096 {
		return nil, resp.OutOfRange("密钥长度需在 2048-4096 之间，当前 %d", bits)
	}
	if bits%8 != 0 {
		return nil, resp.BadParam("密钥长度需为 8 的倍数，当前 %d", bits)
	}
	usage = strings.ToLower(strings.TrimSpace(usage))
	if usage != "sign" {
		usage = "encrypt"
	}
	hash = normalizeHash(hash)

	key, err := rsa.GenerateKey(rand.Reader, bits)
	if err != nil {
		return nil, resp.Internal(err)
	}

	spki, err := x509.MarshalPKIXPublicKey(&key.PublicKey)
	if err != nil {
		return nil, resp.Internal(err)
	}
	pkcs8, err := x509.MarshalPKCS8PrivateKey(key)
	if err != nil {
		return nil, resp.Internal(err)
	}

	algorithm, usages, alg := rsaAlgorithmNames(usage, hash)
	jwk := buildJWK(&key.PublicKey, alg, usage, usages)
	prettyJWK, err := json.MarshalIndent(jwk, "", "  ")
	if err != nil {
		return nil, resp.Internal(err)
	}

	fingerprint := sha256.Sum256(spki)
	info := resp.NewKV()
	info.Set("算法", algorithm)
	info.Set("密钥长度", fmt.Sprintf("%d bit", key.N.BitLen()))
	info.Set("公钥指数", fmt.Sprint(key.PublicKey.E))
	info.Set("摘要算法", hash)
	info.Set("用途", strings.Join(usages, " / "))
	info.Set("公钥格式", "X.509 SubjectPublicKeyInfo（PEM）")
	info.Set("私钥格式", "PKCS#8（PEM）")
	info.Set("JWK 算法标识", alg)
	info.Set("公钥指纹（SHA-256）", hex.EncodeToString(fingerprint[:]))
	info.Set("生成时间", s.Now().Format("2006-01-02 15:04:05"))
	info.Set("生成方", "后端 crypto/rand（CSPRNG）")

	return map[string]any{
		"publicKey":  pemBlock("PUBLIC KEY", spki),
		"privateKey": pemBlock("PRIVATE KEY", pkcs8),
		"jwk":        string(prettyJWK),
		"info":       info,
	}, nil
}

func normalizeHash(hash string) string {
	switch strings.ToUpper(strings.TrimSpace(hash)) {
	case "SHA-384":
		return "SHA-384"
	case "SHA-512":
		return "SHA-512"
	default:
		return "SHA-256"
	}
}

func rsaAlgorithmNames(usage, hash string) (algorithm string, usages []string, alg string) {
	if usage == "sign" {
		switch hash {
		case "SHA-384":
			return "RSASSA-PKCS1-v1_5", []string{"sign", "verify"}, "RS384"
		case "SHA-512":
			return "RSASSA-PKCS1-v1_5", []string{"sign", "verify"}, "RS512"
		default:
			return "RSASSA-PKCS1-v1_5", []string{"sign", "verify"}, "RS256"
		}
	}
	switch hash {
	case "SHA-384":
		return "RSA-OAEP", []string{"encrypt", "decrypt"}, "RSA-OAEP-384"
	case "SHA-512":
		return "RSA-OAEP", []string{"encrypt", "decrypt"}, "RSA-OAEP-512"
	default:
		return "RSA-OAEP", []string{"encrypt", "decrypt"}, "RSA-OAEP-256"
	}
}

// buildJWK 按 RFC 7517/7518 输出公钥 JWK，n 与 e 使用 base64url 无填充编码。
func buildJWK(public *rsa.PublicKey, alg, usage string, usages []string) map[string]any {
	exponent := big.NewInt(int64(public.E))
	jwk := map[string]any{
		"kty": "RSA",
		"n":   base64.RawURLEncoding.EncodeToString(public.N.Bytes()),
		"e":   base64.RawURLEncoding.EncodeToString(exponent.Bytes()),
		"alg": alg,
	}
	if usage == "sign" {
		jwk["use"] = "sig"
	} else {
		jwk["use"] = "enc"
	}
	jwk["key_ops"] = usages
	jwk["ext"] = true
	return jwk
}

func pemBlock(kind string, der []byte) string {
	return string(pem.EncodeToMemory(&pem.Block{Type: kind, Bytes: der}))
}

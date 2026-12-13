package handler

import (
	"regexp"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"

	"mycloud-tools-admin/internal/param"
	"mycloud-tools-admin/internal/resp"
	"mycloud-tools-admin/internal/store"
)

var sha256HexPattern = regexp.MustCompile(`^[0-9a-fA-F]{64}$`)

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

// Argon2Hash 生成或校验 Argon2id / Argon2i 密码哈希。
func (a *API) Argon2Hash(_ *gin.Context, values param.Values) (any, error) {
	password, err := values.Require("password", "口令")
	if err != nil {
		return nil, err
	}
	mode := strings.ToLower(strings.TrimSpace(values.String("mode", "hash")))
	encodedHash := strings.TrimSpace(values.String("hash", ""))
	if mode == "verify" && encodedHash == "" {
		return nil, resp.MissingParam("待校验哈希")
	}
	return a.Svc.Argon2Hash(
		mode,
		values.String("variant", "argon2id"),
		password,
		encodedHash,
		values.ClampInt("memory", 65536, 4096, 131072),
		values.ClampInt("time", 3, 1, 10),
		values.ClampInt("threads", 1, 1, 8),
		values.ClampInt("keyLen", 32, 16, 64),
		values.ClampInt("saltLen", 16, 8, 32),
		values.ClampInt("count", 1, 1, 5),
	)
}

// ScryptHash 生成或校验 scrypt 密码哈希。
func (a *API) ScryptHash(_ *gin.Context, values param.Values) (any, error) {
	password, err := values.Require("password", "口令")
	if err != nil {
		return nil, err
	}
	mode := strings.ToLower(strings.TrimSpace(values.String("mode", "hash")))
	encodedHash := strings.TrimSpace(values.String("hash", ""))
	if mode == "verify" && encodedHash == "" {
		return nil, resp.MissingParam("待校验哈希")
	}
	return a.Svc.ScryptHash(
		mode,
		password,
		encodedHash,
		values.ClampInt("costLogN", 14, 10, 17),
		values.ClampInt("blockR", 8, 1, 16),
		values.ClampInt("parallelP", 1, 1, 8),
		values.ClampInt("keyLen", 32, 16, 64),
		values.ClampInt("saltLen", 16, 8, 32),
		values.ClampInt("count", 1, 1, 5),
	)
}

// PBKDF2Password 生成或校验 PBKDF2 / Django / Spring / 加盐摘要格式的用户密码哈希。
func (a *API) PBKDF2Password(_ *gin.Context, values param.Values) (any, error) {
	password, err := values.Require("password", "口令")
	if err != nil {
		return nil, err
	}
	mode := strings.ToLower(strings.TrimSpace(values.String("mode", "hash")))
	encodedHash := strings.TrimSpace(values.String("hash", ""))
	if mode == "verify" && encodedHash == "" {
		return nil, resp.MissingParam("待校验哈希")
	}
	return a.Svc.PBKDF2PasswordHash(
		mode,
		values.String("format", "django-sha256"),
		password,
		encodedHash,
		values.String("salt", ""),
		values.ClampInt("iterations", 100000, 1000, 600000),
		values.ClampInt("keyLen", 32, 16, 64),
	)
}

// ListISOChecksums 查询已保存的 ISO 镜像 SHA-256 校验记录。
func (a *API) ListISOChecksums(_ *gin.Context, values param.Values) (any, error) {
	keyword := strings.TrimSpace(values.String("keyword", ""))
	limit := values.ClampInt("limit", 200, 1, 500)
	items, total, err := a.Svc.Store.ListISOChecksums(keyword, limit)
	if err != nil {
		return nil, err
	}
	return gin.H{
		"items": items,
		"total": total,
	}, nil
}

// SaveISOChecksum 保存或更新一条 ISO 镜像 SHA-256 校验记录。
func (a *API) SaveISOChecksum(_ *gin.Context, values param.Values) (any, error) {
	fileName, err := values.Require("fileName", "镜像文件名")
	if err != nil {
		return nil, err
	}
	sha, err := values.Require("sha256", "SHA-256 值")
	if err != nil {
		return nil, err
	}
	sha = strings.ToLower(strings.TrimSpace(sha))
	if !sha256HexPattern.MatchString(sha) {
		return nil, resp.BadParam("SHA-256 值格式非法，应为 64 位十六进制字符")
	}
	official := strings.ToLower(strings.TrimSpace(values.String("officialSha256", "")))
	if official != "" && !sha256HexPattern.MatchString(official) {
		return nil, resp.BadParam("官网 SHA-256 值格式非法，应为 64 位十六进制字符")
	}

	row := store.ISOChecksumRow{
		ID:             int64(values.Int("id", 0)),
		FileName:       fileName,
		FileSize:       int64(values.Float("fileSize", 0)),
		SHA256:         sha,
		OfficialSHA256: official,
		Remark:         strings.TrimSpace(values.String("remark", "")),
	}
	saved, err := a.Svc.Store.SaveISOChecksum(row)
	if err != nil {
		return nil, err
	}
	return gin.H{"item": saved}, nil
}

// DeleteISOChecksum 按路径参数 :id 删除 ISO 校验记录。
func (a *API) DeleteISOChecksum(c *gin.Context, _ param.Values) (any, error) {
	idText := strings.TrimSpace(c.Param("id"))
	id, err := strconv.ParseInt(idText, 10, 64)
	if err != nil || id <= 0 {
		return nil, resp.BadParam("记录 ID 非法：%s", idText)
	}
	deleted, err := a.Svc.Store.DeleteISOChecksum(id)
	if err != nil {
		return nil, err
	}
	return gin.H{"deleted": deleted, "id": id}, nil
}

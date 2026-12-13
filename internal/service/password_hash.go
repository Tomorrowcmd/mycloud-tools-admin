package service

import (
	"crypto/md5"
	"crypto/rand"
	"crypto/sha256"
	"crypto/sha512"
	"crypto/subtle"
	"encoding/base64"
	"encoding/hex"
	"fmt"
	"hash"
	"strconv"
	"strings"
	"time"

	"golang.org/x/crypto/argon2"
	"golang.org/x/crypto/pbkdf2"
	"golang.org/x/crypto/scrypt"

	"mycloud-tools-admin/internal/resp"
)

// Argon2Hash 生成或校验标准 PHC 格式的 Argon2id / Argon2i 密码哈希。
// 格式：$argon2id$v=19$m=65536,t=3,p=1$<base64-no-pad-salt>$<base64-no-pad-hash>
func (s *Services) Argon2Hash(mode, variant, password, encodedHash string, memoryKB, timeCost, threads, keyLen, saltLen, count int) (map[string]any, error) {
	started := time.Now()
	mode = strings.ToLower(strings.TrimSpace(mode))
	if mode == "verify" {
		return verifyArgon2(password, encodedHash, started)
	}

	variant = strings.ToLower(strings.TrimSpace(variant))
	if variant != "argon2i" {
		variant = "argon2id"
	}
	// 安全与资源上限保护：单次内存最多 128 MiB、迭代最多 10 次、并行度 1~8、批量最多 5 条
	mem := uint32(clampInt(memoryKB, 4096, 131072))
	iter := uint32(clampInt(timeCost, 1, 10))
	par := uint8(clampInt(threads, 1, 8))
	kLen := uint32(clampInt(keyLen, 16, 64))
	sLen := clampInt(saltLen, 8, 32)
	count = clampInt(count, 1, 5)

	list := make([]string, 0, count)
	for i := 0; i < count; i++ {
		salt := make([]byte, sLen)
		if _, err := rand.Read(salt); err != nil {
			return nil, resp.Internal(err)
		}
		var derived []byte
		if variant == "argon2i" {
			derived = argon2.Key([]byte(password), salt, iter, mem, par, kLen)
		} else {
			derived = argon2.IDKey([]byte(password), salt, iter, mem, par, kLen)
		}
		phc := fmt.Sprintf(
			"$%s$v=%d$m=%d,t=%d,p=%d$%s$%s",
			variant,
			argon2.Version,
			mem,
			iter,
			par,
			base64.RawStdEncoding.EncodeToString(salt),
			base64.RawStdEncoding.EncodeToString(derived),
		)
		list = append(list, phc)
	}

	elapsed := float64(time.Since(started).Microseconds()) / 1000
	info := resp.NewKV()
	info.Set("算法", strings.ToUpper(variant[:1])+variant[1:]+"（PHC 标准格式）")
	info.Set("版本", fmt.Sprintf("v=%d（0x13）", argon2.Version))
	info.Set("内存开销", fmt.Sprintf("%d KiB（%.1f MiB）", mem, float64(mem)/1024))
	info.Set("迭代次数", fmt.Sprint(iter))
	info.Set("并行度", fmt.Sprint(par))
	info.Set("盐 / 密钥长度", fmt.Sprintf("%d 字节 / %d 字节", sLen, kLen))
	info.Set("总耗时", fmt.Sprintf("%.2f ms（单次 %.2f ms）", elapsed, elapsed/float64(count)))
	info.Set("适用场景", "OWASP 首推的数据库口令哈希，Go / Spring / Python 通用")

	return map[string]any{
		"list":    list,
		"matched": []string{},
		"info":    info,
	}, nil
}

// verifyArgon2 解析 PHC 格式字符串并使用恒定时间比对校验口令。
func verifyArgon2(password, encodedHash string, started time.Time) (map[string]any, error) {
	trimmed := strings.TrimSpace(encodedHash)
	parts := strings.Split(trimmed, "$")
	// 正确 PHC 格式以 $ 开头，拆分后为 ["", variant, "v=19", "m=...,t=...,p=...", salt, hash]
	if len(parts) != 6 || parts[0] != "" {
		return nil, resp.BadParam("Argon2 哈希格式非法，标准格式如：$argon2id$v=19$m=65536,t=3,p=1$<salt>$<hash>")
	}
	variant := parts[1]
	if variant != "argon2id" && variant != "argon2i" {
		return nil, resp.BadParam("暂仅支持 argon2id 与 argon2i，当前为：%s", variant)
	}
	var version int
	if _, err := fmt.Sscanf(parts[2], "v=%d", &version); err != nil || version != argon2.Version {
		return nil, resp.BadParam("不支持的 Argon2 版本：%s（需 v=19）", parts[2])
	}
	var mem, iter uint32
	var par uint8
	if _, err := fmt.Sscanf(parts[3], "m=%d,t=%d,p=%d", &mem, &iter, &par); err != nil {
		return nil, resp.BadParam("无法解析 Argon2 参数段：%s", parts[3])
	}
	if mem < 64 || mem > 262144 || iter < 1 || iter > 20 || par < 1 || par > 16 {
		return nil, resp.OutOfRange("Argon2 参数超出服务端安全校验上限（m≤262144, t≤20, p≤16）")
	}
	salt, err := decodeRawOrStdBase64(parts[4])
	if err != nil {
		return nil, resp.BadParam("Argon2 盐值 Base64 解码失败")
	}
	expected, err := decodeRawOrStdBase64(parts[5])
	if err != nil || len(expected) == 0 {
		return nil, resp.BadParam("Argon2 摘要 Base64 解码失败")
	}

	var computed []byte
	if variant == "argon2i" {
		computed = argon2.Key([]byte(password), salt, iter, mem, par, uint32(len(expected)))
	} else {
		computed = argon2.IDKey([]byte(password), salt, iter, mem, par, uint32(len(expected)))
	}
	ok := subtle.ConstantTimeCompare(computed, expected) == 1
	elapsed := float64(time.Since(started).Microseconds()) / 1000

	info := resp.NewKV()
	info.Set("算法", variant)
	info.Set("参数", fmt.Sprintf("m=%d KiB, t=%d, p=%d", mem, iter, par))
	info.Set("盐 / 密钥长度", fmt.Sprintf("%d 字节 / %d 字节", len(salt), len(expected)))
	info.Set("校验方式", "恒定时间比对（ConstantTimeCompare）")
	info.Set("校验耗时", fmt.Sprintf("%.2f ms", elapsed))

	matched := []string{"匹配失败"}
	if ok {
		matched = []string{"匹配成功"}
	}
	return map[string]any{
		"list":    []string{},
		"matched": matched,
		"info":    info,
	}, nil
}

// ScryptHash 生成或校验标准格式 $scrypt$ln=14,r=8,p=1$<b64salt>$<b64hash> 的 scrypt 密码哈希。
func (s *Services) ScryptHash(mode, password, encodedHash string, costLogN, blockR, parallelP, keyLen, saltLen, count int) (map[string]any, error) {
	started := time.Now()
	mode = strings.ToLower(strings.TrimSpace(mode))
	if mode == "verify" {
		return verifyScrypt(password, encodedHash, started)
	}

	// log2(N) 限定在 10~17（N = 1024 ~ 131072），防止单请求吃光内存
	ln := clampInt(costLogN, 10, 17)
	n := 1 << ln
	r := clampInt(blockR, 1, 16)
	p := clampInt(parallelP, 1, 8)
	kLen := clampInt(keyLen, 16, 64)
	sLen := clampInt(saltLen, 8, 32)
	count = clampInt(count, 1, 5)

	// 内存估算：128 * N * r 字节，限制不超过 128 MiB
	if int64(128)*int64(n)*int64(r) > 128<<20 {
		return nil, resp.OutOfRange("当前 N=%d、r=%d 内存开销超过 128 MiB 上限，请调小参数", n, r)
	}

	list := make([]string, 0, count)
	firstHex := ""
	for i := 0; i < count; i++ {
		salt := make([]byte, sLen)
		if _, err := rand.Read(salt); err != nil {
			return nil, resp.Internal(err)
		}
		derived, err := scrypt.Key([]byte(password), salt, n, r, p, kLen)
		if err != nil {
			return nil, resp.BadParam("scrypt 参数非法：%v", err)
		}
		if i == 0 {
			firstHex = hex.EncodeToString(derived)
		}
		phc := fmt.Sprintf(
			"$scrypt$ln=%d,r=%d,p=%d$%s$%s",
			ln, r, p,
			base64.RawStdEncoding.EncodeToString(salt),
			base64.RawStdEncoding.EncodeToString(derived),
		)
		list = append(list, phc)
	}

	elapsed := float64(time.Since(started).Microseconds()) / 1000
	memMiB := float64(128*n*r) / (1024 * 1024)
	info := resp.NewKV()
	info.Set("算法", "scrypt（RFC 7914）")
	info.Set("参数", fmt.Sprintf("N=2^%d (%d), r=%d, p=%d", ln, n, r, p))
	info.Set("估算内存", fmt.Sprintf("%.2f MiB", memMiB))
	info.Set("盐 / 密钥长度", fmt.Sprintf("%d 字节 / %d 字节", sLen, kLen))
	info.Set("首个派生密钥（Hex）", firstHex)
	info.Set("总耗时", fmt.Sprintf("%.2f ms（单次 %.2f ms）", elapsed, elapsed/float64(count)))
	info.Set("适用场景", "Go x/crypto/scrypt、Node.js crypto.scrypt、Spring SCryptPasswordEncoder")

	return map[string]any{
		"list":    list,
		"matched": []string{},
		"info":    info,
	}, nil
}

func verifyScrypt(password, encodedHash string, started time.Time) (map[string]any, error) {
	trimmed := strings.TrimSpace(encodedHash)
	parts := strings.Split(trimmed, "$")
	if len(parts) != 5 || parts[0] != "" || parts[1] != "scrypt" {
		return nil, resp.BadParam("scrypt 哈希格式非法，标准格式如：$scrypt$ln=14,r=8,p=1$<salt>$<hash>")
	}
	var ln, r, p int
	if _, err := fmt.Sscanf(parts[2], "ln=%d,r=%d,p=%d", &ln, &r, &p); err != nil {
		return nil, resp.BadParam("无法解析 scrypt 参数段：%s", parts[2])
	}
	if ln < 8 || ln > 18 || r < 1 || r > 16 || p < 1 || p > 8 {
		return nil, resp.OutOfRange("scrypt 参数超出服务端安全校验上限")
	}
	n := 1 << ln
	if int64(128)*int64(n)*int64(r) > 128<<20 {
		return nil, resp.OutOfRange("scrypt 内存开销超过 128 MiB 安全上限")
	}
	salt, err := decodeRawOrStdBase64(parts[3])
	if err != nil {
		return nil, resp.BadParam("scrypt 盐值解码失败")
	}
	expected, err := decodeRawOrStdBase64(parts[4])
	if err != nil || len(expected) == 0 {
		return nil, resp.BadParam("scrypt 摘要解码失败")
	}

	computed, err := scrypt.Key([]byte(password), salt, n, r, p, len(expected))
	if err != nil {
		return nil, resp.BadParam("scrypt 计算失败：%v", err)
	}
	ok := subtle.ConstantTimeCompare(computed, expected) == 1
	elapsed := float64(time.Since(started).Microseconds()) / 1000

	info := resp.NewKV()
	info.Set("算法", "scrypt（RFC 7914）")
	info.Set("参数", fmt.Sprintf("N=2^%d (%d), r=%d, p=%d", ln, n, r, p))
	info.Set("盐 / 密钥长度", fmt.Sprintf("%d 字节 / %d 字节", len(salt), len(expected)))
	info.Set("校验方式", "恒定时间比对（ConstantTimeCompare）")
	info.Set("校验耗时", fmt.Sprintf("%.2f ms", elapsed))

	matched := []string{"匹配失败"}
	if ok {
		matched = []string{"匹配成功"}
	}
	return map[string]any{
		"list":    []string{},
		"matched": matched,
		"info":    info,
	}, nil
}

// PBKDF2PasswordHash 生成或校验常见后端框架的数据库密码哈希格式：
// django-sha256 / phc-sha512 / spring-pbkdf2 / salted-sha256 / salted-sha512 / salted-md5。
func (s *Services) PBKDF2PasswordHash(mode, format, password, encodedHash, customSalt string, iterations, keyLen int) (map[string]any, error) {
	started := time.Now()
	mode = strings.ToLower(strings.TrimSpace(mode))
	if mode == "verify" {
		return verifyPBKDF2Password(password, encodedHash, started)
	}

	format = strings.ToLower(strings.TrimSpace(format))
	iter := clampInt(iterations, 1000, 600000)
	kLen := clampInt(keyLen, 16, 64)

	saltText := strings.TrimSpace(customSalt)
	if saltText == "" {
		saltText = randomAlphaNum(16)
	}

	var output, algoLabel, dbHint string
	switch format {
	case "phc-sha512":
		derived := pbkdf2.Key([]byte(password), []byte(saltText), iter, kLen, sha512.New)
		output = fmt.Sprintf("$pbkdf2-sha512$i=%d$%s$%s", iter, base64.RawStdEncoding.EncodeToString([]byte(saltText)), base64.RawStdEncoding.EncodeToString(derived))
		algoLabel = "PBKDF2-HMAC-SHA512（PHC 标准）"
		dbHint = "Passlib / Python / Go 通用 PHC 格式"
	case "spring-pbkdf2":
		// 模拟 Spring Security Pbkdf2PasswordEncoder 常见存储风格（含 {pbkdf2} 前缀）
		derived := pbkdf2.Key([]byte(password), []byte(saltText), iter, kLen, sha256.New)
		output = fmt.Sprintf("{pbkdf2}sha256$%d$%s$%s", iter, hex.EncodeToString([]byte(saltText)), hex.EncodeToString(derived))
		algoLabel = "PBKDF2-HMAC-SHA256（Spring 风格）"
		dbHint = "Java Spring Security DelegatingPasswordEncoder 测试格式"
	case "salted-sha256":
		sum := sha256.Sum256([]byte(saltText + password))
		output = fmt.Sprintf("$sha256$%s$%s", saltText, hex.EncodeToString(sum[:]))
		algoLabel = "加盐 SHA-256（salt + password）"
		dbHint = "轻量系统/历史项目常见加盐哈希（新项目建议改用 Argon2id 或 bcrypt）"
	case "salted-sha512":
		sum := sha512.Sum512([]byte(saltText + password))
		output = fmt.Sprintf("$sha512$%s$%s", saltText, hex.EncodeToString(sum[:]))
		algoLabel = "加盐 SHA-512（salt + password）"
		dbHint = "轻量系统/历史项目常见加盐哈希"
	case "salted-md5":
		sum := md5.Sum([]byte(saltText + password))
		output = fmt.Sprintf("$md5$%s$%s", saltText, hex.EncodeToString(sum[:]))
		algoLabel = "加盐 MD5（salt + password）"
		dbHint = "仅用于兼容旧库调试，生产环境禁止新用 MD5 存密码"
	default:
		// django-sha256：Django 默认格式 pbkdf2_sha256$<iterations>$<salt>$<base64>
		derived := pbkdf2.Key([]byte(password), []byte(saltText), iter, 32, sha256.New)
		output = fmt.Sprintf("pbkdf2_sha256$%d$%s$%s", iter, saltText, base64.StdEncoding.EncodeToString(derived))
		algoLabel = "PBKDF2-HMAC-SHA256（Django 格式）"
		dbHint = "Django auth_user.password 标准格式，可直接入库测试"
		kLen = 32
	}

	elapsed := float64(time.Since(started).Microseconds()) / 1000
	info := resp.NewKV()
	info.Set("格式 / 算法", algoLabel)
	info.Set("盐值", saltText)
	if strings.HasPrefix(format, "salted-") {
		info.Set("迭代次数", "1（单轮加盐摘要）")
	} else {
		info.Set("迭代次数", fmt.Sprint(iter))
		info.Set("派生长度", fmt.Sprintf("%d 字节（%d bit）", kLen, kLen*8))
	}
	info.Set("输出长度", fmt.Sprintf("%d 字符", len(output)))
	info.Set("计算耗时", fmt.Sprintf("%.2f ms", elapsed))
	info.Set("说明", dbHint)

	return map[string]any{
		"output":  output,
		"matched": []string{},
		"info":    info,
	}, nil
}

func verifyPBKDF2Password(password, encodedHash string, started time.Time) (map[string]any, error) {
	trimmed := strings.TrimSpace(encodedHash)
	var ok bool
	var detected string

	switch {
	case strings.HasPrefix(trimmed, "pbkdf2_sha256$") || strings.HasPrefix(trimmed, "pbkdf2_sha512$"):
		parts := strings.Split(trimmed, "$")
		if len(parts) != 4 {
			return nil, resp.BadParam("Django PBKDF2 格式非法，应为 pbkdf2_sha256$<iter>$<salt>$<base64>")
		}
		iter, err := strconv.Atoi(parts[1])
		if err != nil || iter < 1 || iter > 2000000 {
			return nil, resp.BadParam("迭代次数非法：%s", parts[1])
		}
		expected, err := decodeRawOrStdBase64(parts[3])
		if err != nil || len(expected) == 0 {
			return nil, resp.BadParam("摘要 Base64 解码失败")
		}
		var hashFn func() hash.Hash = sha256.New
		if parts[0] == "pbkdf2_sha512" {
			hashFn = sha512.New
		}
		computed := pbkdf2.Key([]byte(password), []byte(parts[2]), iter, len(expected), hashFn)
		ok = subtle.ConstantTimeCompare(computed, expected) == 1
		detected = fmt.Sprintf("%s（%d 次迭代）", parts[0], iter)

	case strings.HasPrefix(trimmed, "$pbkdf2-sha256$") || strings.HasPrefix(trimmed, "$pbkdf2-sha512$"):
		parts := strings.Split(trimmed, "$")
		if len(parts) != 5 {
			return nil, resp.BadParam("PHC PBKDF2 格式非法，应为 $pbkdf2-sha512$i=<iter>$<salt>$<hash>")
		}
		var iter int
		if _, err := fmt.Sscanf(parts[2], "i=%d", &iter); err != nil || iter < 1 || iter > 2000000 {
			return nil, resp.BadParam("迭代参数非法：%s", parts[2])
		}
		salt, err := decodeRawOrStdBase64(parts[3])
		if err != nil {
			return nil, resp.BadParam("盐值 Base64 解码失败")
		}
		expected, err := decodeRawOrStdBase64(parts[4])
		if err != nil || len(expected) == 0 {
			return nil, resp.BadParam("摘要 Base64 解码失败")
		}
		var hashFn func() hash.Hash = sha512.New
		if parts[1] == "pbkdf2-sha256" {
			hashFn = sha256.New
		}
		computed := pbkdf2.Key([]byte(password), salt, iter, len(expected), hashFn)
		ok = subtle.ConstantTimeCompare(computed, expected) == 1
		detected = fmt.Sprintf("%s（%d 次迭代）", parts[1], iter)

	case strings.HasPrefix(trimmed, "{pbkdf2}"):
		body := strings.TrimPrefix(trimmed, "{pbkdf2}")
		parts := strings.Split(body, "$")
		if len(parts) != 4 {
			return nil, resp.BadParam("Spring PBKDF2 格式非法，应为 {pbkdf2}sha256$<iter>$<hexSalt>$<hexHash>")
		}
		iter, err := strconv.Atoi(parts[1])
		if err != nil || iter < 1 || iter > 2000000 {
			return nil, resp.BadParam("迭代次数非法：%s", parts[1])
		}
		salt, err := hex.DecodeString(parts[2])
		if err != nil {
			return nil, resp.BadParam("盐值 Hex 解码失败")
		}
		expected, err := hex.DecodeString(parts[3])
		if err != nil || len(expected) == 0 {
			return nil, resp.BadParam("摘要 Hex 解码失败")
		}
		var hashFn func() hash.Hash = sha256.New
		if strings.EqualFold(parts[0], "sha512") {
			hashFn = sha512.New
		}
		computed := pbkdf2.Key([]byte(password), salt, iter, len(expected), hashFn)
		ok = subtle.ConstantTimeCompare(computed, expected) == 1
		detected = fmt.Sprintf("Spring PBKDF2-%s（%d 次迭代）", strings.ToUpper(parts[0]), iter)

	case strings.HasPrefix(trimmed, "$sha256$") || strings.HasPrefix(trimmed, "$sha512$") || strings.HasPrefix(trimmed, "$md5$"):
		parts := strings.Split(trimmed, "$")
		if len(parts) != 4 {
			return nil, resp.BadParam("加盐哈希格式非法，应为 $<algo>$<salt>$<hex>")
		}
		algo, saltText, expectedHex := parts[1], parts[2], strings.ToLower(parts[3])
		var computedHex string
		switch algo {
		case "sha256":
			sum := sha256.Sum256([]byte(saltText + password))
			computedHex = hex.EncodeToString(sum[:])
		case "sha512":
			sum := sha512.Sum512([]byte(saltText + password))
			computedHex = hex.EncodeToString(sum[:])
		default:
			sum := md5.Sum([]byte(saltText + password))
			computedHex = hex.EncodeToString(sum[:])
		}
		ok = subtle.ConstantTimeCompare([]byte(computedHex), []byte(expectedHex)) == 1
		detected = "加盐 " + strings.ToUpper(algo)

	default:
		return nil, resp.BadParam("无法识别的密码哈希格式（支持 Django PBKDF2 / PHC PBKDF2 / {pbkdf2} / $sha256$ / $sha512$ / $md5$）")
	}

	elapsed := float64(time.Since(started).Microseconds()) / 1000
	info := resp.NewKV()
	info.Set("识别格式", detected)
	info.Set("校验方式", "恒定时间比对（ConstantTimeCompare）")
	info.Set("校验耗时", fmt.Sprintf("%.2f ms", elapsed))
	matched := []string{"匹配失败"}
	if ok {
		matched = []string{"匹配成功"}
	}
	return map[string]any{
		"output":  trimmed,
		"matched": matched,
		"info":    info,
	}, nil
}

// decodeRawOrStdBase64 兼容带填充与无填充的 Base64 / Base64URL 字符串。
func decodeRawOrStdBase64(text string) ([]byte, error) {
	cleaned := strings.TrimSpace(text)
	cleaned = strings.ReplaceAll(cleaned, "-", "+")
	cleaned = strings.ReplaceAll(cleaned, "_", "/")
	cleaned = strings.TrimRight(cleaned, "=")
	return base64.RawStdEncoding.DecodeString(cleaned)
}

// randomAlphaNum 生成指定长度的安全随机字母数字盐。
func randomAlphaNum(length int) string {
	const alphabet = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789"
	buf := make([]byte, length)
	raw := make([]byte, length)
	_, _ = rand.Read(raw)
	for i := 0; i < length; i++ {
		buf[i] = alphabet[int(raw[i])%len(alphabet)]
	}
	return string(buf)
}

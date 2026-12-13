package service

import (
	"net"
	"path/filepath"
	"strings"
	"testing"

	"mycloud-tools-admin/internal/config"
	"mycloud-tools-admin/internal/store"
)

func TestIsBlockedIP_FakeIPAllowedByDefault(t *testing.T) {
	cfg := config.Load()
	svc := New(cfg, nil)

	// Fake-IP (198.18.0.80) 默认应放行，解决宿主机代理 TUN 模式下公网域名误拦截问题
	if svc.isBlockedIP(net.ParseIP("198.18.0.80")) {
		t.Fatalf("expected 198.18.0.80 to be allowed when AllowFakeIP=true")
	}
	// 真实内网与回环地址默认仍应被 SSRF 防护拦截
	for _, addr := range []string{"127.0.0.1", "10.0.0.1", "172.16.0.1", "192.168.1.1", "169.254.169.254"} {
		if !svc.isBlockedIP(net.ParseIP(addr)) {
			t.Fatalf("expected private ip %s to be blocked", addr)
		}
	}
	// 关闭 AllowFakeIP 时应拦截 Fake-IP
	cfg.AllowFakeIP = false
	if !svc.isBlockedIP(net.ParseIP("198.18.0.80")) {
		t.Fatalf("expected 198.18.0.80 to be blocked when AllowFakeIP=false")
	}
}

func TestPasswordHashesRoundtrip(t *testing.T) {
	cfg := config.Load()
	svc := New(cfg, nil)

	// 1. Argon2id 生成与校验
	res, err := svc.Argon2Hash("hash", "argon2id", "Secret#2026", "", 16384, 2, 1, 32, 16, 1)
	if err != nil {
		t.Fatalf("argon2 hash failed: %v", err)
	}
	list := res["list"].([]string)
	if len(list) != 1 || !strings.HasPrefix(list[0], "$argon2id$v=19$") {
		t.Fatalf("unexpected argon2 output: %v", list)
	}
	ver, err := svc.Argon2Hash("verify", "argon2id", "Secret#2026", list[0], 0, 0, 0, 0, 0, 1)
	if err != nil || ver["matched"].([]string)[0] != "匹配成功" {
		t.Fatalf("argon2 verify failed: %v %v", ver, err)
	}
	badVer, err := svc.Argon2Hash("verify", "argon2id", "WrongPass", list[0], 0, 0, 0, 0, 0, 1)
	if err != nil || badVer["matched"].([]string)[0] != "匹配失败" {
		t.Fatalf("argon2 wrong password should fail: %v %v", badVer, err)
	}

	// 2. scrypt 生成与校验
	sRes, err := svc.ScryptHash("hash", "Secret#2026", "", 12, 8, 1, 32, 16, 1)
	if err != nil {
		t.Fatalf("scrypt hash failed: %v", err)
	}
	sList := sRes["list"].([]string)
	if len(sList) != 1 || !strings.HasPrefix(sList[0], "$scrypt$ln=12,r=8,p=1$") {
		t.Fatalf("unexpected scrypt output: %v", sList)
	}
	sVer, err := svc.ScryptHash("verify", "Secret#2026", sList[0], 0, 0, 0, 0, 0, 1)
	if err != nil || sVer["matched"].([]string)[0] != "匹配成功" {
		t.Fatalf("scrypt verify failed: %v %v", sVer, err)
	}

	// 3. PBKDF2 / Django / Spring / Salted SHA256 生成与校验
	for _, format := range []string{"django-sha256", "phc-sha512", "spring-pbkdf2", "salted-sha256", "salted-sha512", "salted-md5"} {
		pRes, pErr := svc.PBKDF2PasswordHash("hash", format, "Admin@2026", "", "", 5000, 32)
		if pErr != nil {
			t.Fatalf("pbkdf2 %s hash failed: %v", format, pErr)
		}
		encoded := pRes["output"].(string)
		pVer, pErr := svc.PBKDF2PasswordHash("verify", format, "Admin@2026", encoded, "", 0, 0)
		if pErr != nil || pVer["matched"].([]string)[0] != "匹配成功" {
			t.Fatalf("pbkdf2 %s verify failed: %v %v", format, pVer, pErr)
		}
	}
}

func TestISOChecksumStoreCRUD(t *testing.T) {
	cfg := config.Load()
	cfg.DBPath = filepath.Join(t.TempDir(), "test.db")
	st, err := store.Open(cfg)
	if err != nil {
		t.Fatalf("open store failed: %v", err)
	}
	defer st.Close()

	sha := "e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855"
	saved, err := st.SaveISOChecksum(store.ISOChecksumRow{
		FileName:       "Rocky-10.0-x86_64-dvd.iso",
		FileSize:       10737418240,
		SHA256:         sha,
		OfficialSHA256: sha,
		Remark:         "官网校验通过",
	})
	if err != nil {
		t.Fatalf("save iso checksum failed: %v", err)
	}
	if saved.ID <= 0 || saved.Matched != 1 {
		t.Fatalf("expected matched=1 and id>0, got %+v", saved)
	}

	// 同文件名+同 SHA256 二次保存应幂等更新而非重复插入
	updated, err := st.SaveISOChecksum(store.ISOChecksumRow{
		FileName:       "Rocky-10.0-x86_64-dvd.iso",
		FileSize:       10737418240,
		SHA256:         sha,
		OfficialSHA256: sha,
		Remark:         "已更新备注",
	})
	if err != nil || updated.ID != saved.ID || updated.Remark != "已更新备注" {
		t.Fatalf("expected upsert same id, got %+v err=%v", updated, err)
	}

	items, total, err := st.ListISOChecksums("Rocky", 50)
	if err != nil || total != 1 || len(items) != 1 {
		t.Fatalf("list failed: total=%d len=%d err=%v", total, len(items), err)
	}

	deleted, err := st.DeleteISOChecksum(saved.ID)
	if err != nil || !deleted {
		t.Fatalf("delete failed: deleted=%v err=%v", deleted, err)
	}
}

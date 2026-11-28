package service

import (
	"crypto/rand"
	"fmt"
	"strconv"
	"strings"

	"mycloud-tools-admin/internal/netx"
	"mycloud-tools-admin/internal/resp"
)

// MACLookup 校验并转换 MAC 地址，厂商前缀优先查 SQLite oui_vendor 表（完整 IEEE OUI 库）。
func (s *Services) MACLookup(input, style string) (map[string]any, error) {
	clean, err := netx.NormalizeMAC(input)
	if err != nil {
		return nil, err
	}
	bytes := netx.MACBytes(clean)
	firstByte := bytes[0]

	list := make([]string, 0, len(netx.MACStyles))
	for _, item := range netx.MACStyles {
		list = append(list, fmt.Sprintf("%s：%s", item.Name, netx.FormatMAC(clean, item.Value)))
	}

	// EUI-64：翻转首字节 U/L 位，中间插入 ff:fe
	eui64 := fmt.Sprintf("%02x", firstByte^0x02) + clean[2:6] + "fffe" + clean[6:]
	eui64Groups := make([]string, 0, 4)
	for i := 0; i+4 <= len(eui64); i += 4 {
		eui64Groups = append(eui64Groups, eui64[i:i+4])
	}

	oui := clean[:6]
	vendor, found, err := s.Store.LookupOui(oui)
	if err != nil {
		return nil, resp.Internal(err)
	}
	vendorText := fmt.Sprintf("未收录（本地 OUI 库无 %s 前缀，可导入完整 IEEE OUI 后重试）", oui[:2]+":"+oui[2:4]+":"+oui[4:6])
	if found {
		vendorText = vendor
	}

	decimal := int64(0)
	for _, b := range bytes {
		decimal = decimal*256 + int64(b)
	}

	info := resp.NewKV()
	info.Set("标准格式", netx.FormatMAC(clean, netx.MACStyleColon))
	info.Set("OUI前缀", fmt.Sprintf("%s:%s:%s", oui[0:2], oui[2:4], oui[4:6]))
	info.Set("厂商", vendorText)
	info.Set("NIC部分", clean[6:])
	if firstByte&0x01 == 0 {
		info.Set("单播/组播", "单播地址")
	} else {
		info.Set("单播/组播", "组播地址")
	}
	if firstByte&0x02 == 0 {
		info.Set("全局/本地", "全球唯一（OUI 分配）")
	} else {
		info.Set("全局/本地", "本地管理地址")
	}
	if clean == "FFFFFFFFFFFF" {
		info.Set("广播地址", "是")
	} else {
		info.Set("广播地址", "否")
	}
	info.Set("十进制", strconv.FormatInt(decimal, 10))
	info.Set("EUI64格式", strings.Join(eui64Groups, ":"))
	info.Set("IPv6链路本地", "fe80::"+strings.Join(eui64Groups[2:], ":"))

	return map[string]any{"list": list, "info": info}, nil
}

// MACGenerate 随机生成 MAC 地址，可按需置位本地管理位与组播位。
func (s *Services) MACGenerate(style string, count int, locallyAdministered, multicast bool) (map[string]any, error) {
	if count < 1 || count > 50 {
		return nil, resp.OutOfRange("生成数量需在 1-50 之间，当前 %d", count)
	}
	list := make([]string, 0, count)
	for i := 0; i < count; i++ {
		buffer := make([]byte, 6)
		if _, err := rand.Read(buffer); err != nil {
			return nil, resp.Internal(err)
		}
		first := buffer[0]
		if multicast {
			first |= 0x01
		} else {
			first &^= 0x01
		}
		if locallyAdministered {
			first |= 0x02
		} else {
			first &^= 0x02
		}
		buffer[0] = first
		hexText := strings.ToUpper(fmt.Sprintf("%02x%02x%02x%02x%02x%02x",
			buffer[0], buffer[1], buffer[2], buffer[3], buffer[4], buffer[5]))
		list = append(list, netx.FormatMAC(hexText, style))
	}

	info := resp.NewKV()
	info.Set("数量", strconv.Itoa(count))
	if locallyAdministered {
		info.Set("本地管理位", "已置位")
	} else {
		info.Set("本地管理位", "未置位")
	}
	if multicast {
		info.Set("组播位", "已置位")
	} else {
		info.Set("组播位", "未置位")
	}
	return map[string]any{"list": list, "info": info}, nil
}

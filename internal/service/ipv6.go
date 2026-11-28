package service

import (
	"fmt"
	"strconv"
	"strings"

	"mycloud-tools-admin/internal/netx"
	"mycloud-tools-admin/internal/resp"
)

// IPv6Lookup 展开/压缩 IPv6 地址并给出分组明细与分析，字段与前端 ipv6-lookup 结果一一对应。
func (s *Services) IPv6Lookup(input string, prefix int) (map[string]any, error) {
	full, err := netx.ExpandIPv6(input)
	if err != nil {
		return nil, err
	}
	compressed := netx.CompressIPv6(full)
	if prefix < 0 {
		prefix = 0
	}
	if prefix > 128 {
		prefix = 128
	}

	groups := strings.Split(full, ":")
	var bits strings.Builder
	rows := make([]map[string]any, 0, len(groups))
	for index, group := range groups {
		value, parseErr := strconv.ParseInt(group, 16, 32)
		if parseErr != nil {
			return nil, resp.BadParam("非法的 IPv6 分组：%s", group)
		}
		binary := strconv.FormatInt(value, 2)
		if pad := 16 - len(binary); pad > 0 {
			binary = strings.Repeat("0", pad) + binary
		}
		bits.WriteString(binary)
		rows = append(rows, map[string]any{
			"index":   strconv.Itoa(index + 1),
			"hex":     group,
			"binary":  binary,
			"decimal": strconv.FormatInt(value, 10),
		})
	}
	allBits := bits.String()

	result := resp.NewKV()
	result.Set("完整形式", full)
	result.Set("压缩形式", compressed)
	result.Set("带前缀", fmt.Sprintf("%s/%d", compressed, prefix))
	result.Set("反向解析", netx.IPv6ReversePtr(full))
	result.Set("大写形式", strings.ToUpper(full))

	info := resp.NewKV()
	info.Set("类型", netx.IPv6Type(full))
	info.Set("总位数", "128 bit")
	info.Set("子网前缀", allBits[:prefix])
	info.Set("接口标识", allBits[prefix:])
	if prefix == 64 {
		network := compressed
		if left, _, found := strings.Cut(compressed, "::"); found {
			network = left
		}
		info.Set("子网ID", fmt.Sprintf("%s::/%d", network, prefix))
	} else {
		info.Set("子网ID", fmt.Sprintf("按 /%d 划分", prefix))
	}
	if strings.HasPrefix(full, "0000:0000:0000:0000:0000:ffff") {
		info.Set("是否IPv4映射", "是")
	} else {
		info.Set("是否IPv4映射", "否")
	}

	return map[string]any{"result": result, "groups": rows, "info": info}, nil
}

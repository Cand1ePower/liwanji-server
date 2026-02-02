package utils

import (
	"fmt"
	"os"
	"path/filepath"
	"sync"

	"github.com/lionsoul2014/ip2region/binding/golang/xdb"
)

var (
	searcher     *xdb.Searcher
	searcherOnce sync.Once
	searcherErr  error
)

// InitIP2Region 初始化 IP2Region 搜索器
func InitIP2Region() error {
	searcherOnce.Do(func() {
		// 获取当前工作目录
		cwd, err := os.Getwd()
		if err != nil {
			searcherErr = fmt.Errorf("failed to get working directory: %w", err)
			return
		}

		// xdb 文件路径
		dbPath := filepath.Join(cwd, "data", "ip2region.xdb")

		// 检查文件是否存在
		if _, err := os.Stat(dbPath); os.IsNotExist(err) {
			searcherErr = fmt.Errorf("ip2region.xdb not found at %s", dbPath)
			return
		}

		// 加载 xdb 文件内容到内存
		cBuff, err := xdb.LoadContentFromFile(dbPath)
		if err != nil {
			searcherErr = fmt.Errorf("failed to load ip2region.xdb: %w", err)
			return
		}

		// 创建搜索器（使用 VectorIndex 版本）
		searcher, err = xdb.NewWithBuffer(xdb.VectorIndex, cBuff)
		if err != nil {
			searcherErr = fmt.Errorf("failed to create searcher: %w", err)
			return
		}
	})

	return searcherErr
}

// GetCityByIP 根据 IP 地址获取城市信息
// 返回格式示例："中国|0|广东省|深圳市|电信"
func GetCityByIP(ip string) (string, error) {
	if searcher == nil {
		if err := InitIP2Region(); err != nil {
			return "", err
		}
	}

	region, err := searcher.SearchByStr(ip)
	if err != nil {
		return "", fmt.Errorf("failed to search IP %s: %w", ip, err)
	}

	return region, nil
}

// ParseCityName 从 IP2Region 返回的字符串中提取城市名
// 输入格式："中国|0|广东省|深圳市|电信"
// 返回："深圳市" 或 "广东省"（如果没有城市信息）
func ParseCityName(region string) string {
	if region == "" {
		return "未知"
	}

	// 简单解析：分割字符串
	// 格式：国家|区域|省份|城市|ISP
	parts := []rune(region)
	cityStart := -1
	pipeCount := 0

	for i, ch := range parts {
		if ch == '|' {
			pipeCount++
			if pipeCount == 3 {
				cityStart = i + 1
				break
			}
		}
	}

	if cityStart == -1 {
		return "未知"
	}

	// 找到城市部分的结束位置
	cityEnd := cityStart
	for i := cityStart; i < len(parts); i++ {
		if parts[i] == '|' {
			cityEnd = i
			break
		}
	}

	if cityEnd == cityStart {
		cityEnd = len(parts)
	}

	city := string(parts[cityStart:cityEnd])
	if city == "" || city == "0" {
		// 如果没有城市信息，尝试返回省份
		provinceStart := -1
		pipeCount = 0
		for i, ch := range parts {
			if ch == '|' {
				pipeCount++
				if pipeCount == 2 {
					provinceStart = i + 1
					break
				}
			}
		}

		if provinceStart != -1 {
			provinceEnd := provinceStart
			for i := provinceStart; i < len(parts); i++ {
				if parts[i] == '|' {
					provinceEnd = i
					break
				}
			}
			province := string(parts[provinceStart:provinceEnd])
			if province != "" && province != "0" {
				return province
			}
		}

		return "未知"
	}

	return city
}

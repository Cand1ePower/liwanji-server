package utils

import (
	"fmt"
	"net"
	"os"
	"path/filepath"
	"strings"
	"sync"

	"github.com/lionsoul2014/ip2region/binding/golang/xdb"
)

var (
	searcher     *xdb.Searcher
	searcherOnce sync.Once
	searcherErr  error
	xdbAvailable bool
)

// InitIP2Region 初始化 IP2Region 搜索器
func InitIP2Region() error {
	searcherOnce.Do(func() {
		// 获取当前工作目录
		cwd, err := os.Getwd()
		if err != nil {
			searcherErr = fmt.Errorf("failed to get working directory: %w", err)
			xdbAvailable = false
			fmt.Printf("Error getting CWD: %v\n", err)
			return
		}

		// 调试：打印当前工作目录
		fmt.Printf("InitIP2Region: Current DB Path: %s\n", cwd)

		// xdb 文件路径 - 尝试多种可能
		// 1. 默认: ./data/ip2region.xdb
		dbPath := filepath.Join(cwd, "data", "ip2region.xdb")
		fmt.Printf("InitIP2Region: Trying path: %s\n", dbPath)

		// 检查文件是否存在
		if _, err := os.Stat(dbPath); os.IsNotExist(err) {
			// 2. 尝试在上级目录找 (utils/../data)
			dbPath = filepath.Join(cwd, "..", "data", "ip2region.xdb")
			fmt.Printf("InitIP2Region: Trying fallback path: %s\n", dbPath)

			if _, err := os.Stat(dbPath); os.IsNotExist(err) {
				searcherErr = fmt.Errorf("ip2region.xdb not found (tried ./data and ../data)")
				xdbAvailable = false
				fmt.Println(searcherErr)
				return
			}
		}

		fmt.Printf("InitIP2Region: Loading xdb from %s\n", dbPath)

		// 加载 xdb 文件内容到内存
		cBuff, err := xdb.LoadContentFromFile(dbPath)
		if err != nil {
			searcherErr = fmt.Errorf("failed to load xdb content: %w", err)
			xdbAvailable = false
			fmt.Println(searcherErr)
			return
		}

		// 创建搜索器
		searcher, err = xdb.NewWithBuffer(&xdb.Version{}, cBuff)
		if err != nil {
			searcherErr = fmt.Errorf("failed to create searcher: %w", err)
			xdbAvailable = false
			fmt.Println(searcherErr)
			return
		}

		xdbAvailable = true
		fmt.Println("InitIP2Region: Success")
	})

	return searcherErr
}

// GetCityByIP 根据 IP 地址获取城市信息
// 返回格式示例："中国|0|广东省|深圳市|电信"
// 如果 xdb 文件不可用，返回空字符串（不报错）
func GetCityByIP(ip string) string {
	if searcher == nil {
		InitIP2Region()
	}

	// 如果 xdb 不可用，返回空字符串
	if !xdbAvailable || searcher == nil {
		return ""
	}

	// 将 IP 字符串转换为字节数组
	ipBytes := net.ParseIP(ip)
	if ipBytes == nil {
		return ""
	}

	region, err := searcher.Search(ipBytes)
	if err != nil {
		return ""
	}

	return string(region)
}

// ParseCityName 从 IP2Region 返回的字符串中提取城市名
// 输入格式："中国|0|广东省|深圳市|电信"
// 返回："深圳市" 或 "广东省"（如果没有城市信息）
func ParseCityName(region string) string {
	if region == "" {
		return ""
	}

	// 使用 strings.Split 分割
	// 格式：国家|区域|省份|城市|ISP
	parts := strings.Split(region, "|")
	if len(parts) < 4 {
		return ""
	}

	// 获取城市（索引 3）
	city := strings.TrimSpace(parts[3])
	if city != "" && city != "0" {
		return city
	}

	// 如果没有城市信息，返回省份（索引 2）
	if len(parts) > 2 {
		province := strings.TrimSpace(parts[2])
		if province != "" && province != "0" {
			return province
		}
	}

	return ""
}

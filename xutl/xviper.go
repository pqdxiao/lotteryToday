package xutil

import (
	"fmt"

	"github.com/spf13/viper"
)

// viper 调用封装库
// example:
// v, err := NewViperReader().SetFileName("srv").SetSuffixType("toml").Read()
// v, err := NewViperReader().SetFileName("srv").SetSuffixType("toml").AddSearchPath("./config/").Read()
// .SetDefaultSet(func(v *viper.Viper) {v.SetDefault("cros", []string{"*"}) }).Read()

type ViperReader struct {
	Vip           *viper.Viper
	FileName      string             // 文件名
	SuffixType    string             // optional:后缀类型名称
	SearchCfgPath []string           // 全局配置搜索路径
	DefaultSet    func(*viper.Viper) // optional:默认设置函数  func(*viper.Viper)
	err           error
}

// NewViperReader 创建新的构建器实例
func NewViperReader() *ViperReader {
	return &ViperReader{
		SearchCfgPath: []string{"../", ".", "./config_client/", "../config-srv-api/config/",
			"../config-srv-api/", "./config-srv-api/", "./configd/", "./config/", "./cfg/",
			"./web/", "./dist/", "$HOME",
		},
	}
}

// SetFileName 设置文件名(不含后缀)
func (vb *ViperReader) SetFileName(fileName string) *ViperReader {
	if vb.err != nil {
		return vb
	}
	vb.FileName = fileName
	return vb
}

// SetSuffixType 设置后缀类型名称
func (vb *ViperReader) SetSuffixType(suffixType string) *ViperReader {
	if vb.err != nil {
		return vb
	}
	vb.SuffixType = suffixType
	return vb
}

// AddSearchPath 添加搜索路径,默认搜索路径在NewViperBuilder()创建的时候初始化
func (vb *ViperReader) AddSearchPath(path string) *ViperReader {
	if vb.err != nil {
		return vb
	}
	vb.SearchCfgPath = append(vb.SearchCfgPath, path)
	return vb
}

// Read 获取 viper 配置,根据 文件名,后缀类型名称(可选),默认设置函数(可选)
func (vb *ViperReader) Read() (*viper.Viper, error) {
	if vb.err != nil {
		return nil, vb.err
	}

	vb.Vip = viper.New()
	if vb.DefaultSet != nil {
		vb.DefaultSet(vb.Vip)
	}
	for _, path := range vb.SearchCfgPath {
		vb.Vip.AddConfigPath(path)
	}

	if vb.FileName == "" {
		return nil, fmt.Errorf("$fileName is empty")
	}
	vb.Vip.SetConfigName(vb.FileName)
	if vb.SuffixType != "" { //不设置情况默认:json > toml > yaml > properties
		vb.Vip.SetConfigType(vb.SuffixType)
	}
	if err := vb.Vip.ReadInConfig(); err != nil {
		if e, ok := err.(viper.ConfigFileNotFoundError); ok {
			return nil, e
		}
		return nil, fmt.Errorf("$config file was found but: %w", err)
	}
	return vb.Vip, vb.err
}

func (vb *ViperReader) ValidateError() error {
	return vb.err
}

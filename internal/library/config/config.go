package config

import (
	"fmt"

	"emptyProStruct/internal/library/log"

	"github.com/BurntSushi/toml"
)

type Config struct {
	Auths map[string]AuthCredentials `toml:"auths"`

	Kafka Kafka `toml:"kafka"`

	TestApp TestApp `toml:"testapp"`

	TestApp2 TestApp2 `toml:"testapp2"`

	Log log.Config `toml:"log"`
	// 服务配置
	Server Server `toml:"server"`
}
type AuthCredentials struct {
	SK string `toml:"sk"`
}
type TestApp struct {
	AK string `toml:"ak"`
	SK string `toml:"sk"`
}
type TestApp2 struct {
	AK string `toml:"ak"`
	SK string `toml:"sk"`
}

// Kafka 配置信息
type Kafka struct {
	Certificate struct {
		ClientPem string `toml:"client_pem"`
		ClientKey string `toml:"client_key"`
		CaPem     string `toml:"ca_pem"`
	}
	Topics map[string]struct {
		T string   `toml:"T"` // Topic
		G string   `toml:"G"` // Group
		B []string `toml:"B"` // Brokers
	} `toml:"topics"`
}

type Server struct {
	Host         string `toml:"host"`
	Port         string `toml:"port"`
	ReadTimeout  int    `toml:"readTimeout"`  // ms
	WriteTimeout int    `toml:"writeTimeout"` // ms
	IdleTimeout  int    `toml:"idleTimeout"`  // ms
}

var (
	Conf Config
)

func LoadConfig(confFile string, conf *Config) {

	// 读取并解析TOML文件
	if _, err := toml.DecodeFile(confFile, &conf); err != nil {
		fmt.Println("Error reading config file:", err)
		return
	}
	// 打印解析结果
	fmt.Println("Loaded configuration:")
	// fmt.Println(conf.TestApp.AK)
	// fmt.Println(conf.TestApp.SK)
	// 初始化Auths map（如果为空）
	if conf.Auths == nil {
		conf.Auths = make(map[string]AuthCredentials)
	}
	// 3. 合并所有AK/SK到Auths
	mergeCredentials(conf)

	// 4. 打印结果验证
	fmt.Println("Merged Auths:")
	for ak, cred := range conf.Auths {
		fmt.Printf("AK: %s, SK: %s\n", ak, cred.SK)
	}
	return
}

// mergeCredentials 将所有AK/SK合并到Auths中
func mergeCredentials(config *Config) {
	// 合并TestApp的AK/SK
	if config.TestApp.AK != "" && config.TestApp.SK != "" {
		config.Auths[config.TestApp.AK] = AuthCredentials{SK: config.TestApp.SK}
	}

	// 合并TestApp2的AK/SK
	if config.TestApp2.AK != "" && config.TestApp2.SK != "" {
		config.Auths[config.TestApp2.AK] = AuthCredentials{SK: config.TestApp2.SK}
	}

	// 可以继续添加其他需要合并的结构...
}

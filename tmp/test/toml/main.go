package main

import (
	"fmt"

	"github.com/BurntSushi/toml"
)

type Config struct {
	Auths map[string]AuthCredentials `toml:"auths"`

	Kafka Kafka `toml:"kafka"`

	TestApp TestApp `toml:"testapp"`

	TestApp2 TestApp2 `toml:"testapp2"`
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

func main() {
	var config Config

	// 读取并解析TOML文件
	if _, err := toml.DecodeFile("config.toml", &config); err != nil {
		fmt.Println("Error reading config file:", err)
		return
	}

	// 打印解析结果
	fmt.Println("Loaded configuration:")
	fmt.Println(config.TestApp.AK)
	fmt.Println(config.TestApp.SK)
	// 初始化Auths map（如果为空）
	if config.Auths == nil {
		config.Auths = make(map[string]AuthCredentials)
	}
	// 3. 合并所有AK/SK到Auths
	mergeCredentials(&config)

	// 4. 打印结果验证
	fmt.Println("Merged Auths:")
	for ak, cred := range config.Auths {
		fmt.Printf("AK: %s, SK: %s\n", ak, cred.SK)
	}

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

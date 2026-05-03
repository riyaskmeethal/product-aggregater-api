package configs

import (
	"log"
	"os"

	"gopkg.in/yaml.v2"
)

type Configs struct {
	Host string `yaml:"host"`

	Providers map[string]string `yaml:"providers"`
}

func ReadConf() (cfg Configs) {
	f, err := os.Open("config.yaml")
	if err != nil {
		log.Println(err)
	}
	defer f.Close()

	decoder := yaml.NewDecoder(f)
	err = decoder.Decode(&cfg)
	if err != nil {
		log.Println(err)
	}

	log.Println(cfg)
	return
}

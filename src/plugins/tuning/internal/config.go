package internal

import (
	"encoding/json"
	"fmt"

	"github.com/suvarshachennareddy/minicni/common/types"
)

type Config struct {
	types.PluginConfigBase
	Name          string               `json:"name"`
	Sysctl        map[string]string    `json:"sysctl"`
	RuntimeConfig map[string]any       `json:"runtimeConfig"`
	PrevResult    types.AttachmentBody `json:"prevResult"`
}

func parseConfig(stdinData []byte) (*Config, error) {
	conf := &Config{}

	err := json.Unmarshal(stdinData, conf)
	if err != nil {
		return nil, err
	}

	if conf.Type != "tuning" {
		return nil, fmt.Errorf("plugin type is not tuning, input given: %v", conf.Type)
	}

	return conf, nil
}

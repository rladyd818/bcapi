package utility

import (
	bcncommon "bcapi/com/bizconst/common"
	"fmt"
	"os"
	"strings"

	"github.com/pinpoint-apm/pinpoint-go-agent"
)

type ApmConfig interface {
	SetDefaultOpts() error
}

type PinpointConfig struct {
	configuration []pinpoint.ConfigOption
	cfg           *pinpoint.Config
}

type ApmManager interface {
	ApmConfig
	NewAgent() error
}

type PinpointManager struct {
	Agent pinpoint.Agent
	PinpointConfig
}

func (c *PinpointConfig) SetDefaultOpts() error {
	hostname, err := os.Hostname()
	if err != nil {
		hostname = "MAFIA-NON-HOSTNAME"
	}

	// 데이터베이스, 핀포인트 로그레벨
	ppLogLvl := bcncommon.PpLogLvlFatal
	switch useConfig.SystemMode {
	case bcncommon.SystemModeReal:
		ppLogLvl = bcncommon.PpLogLvlError
	case bcncommon.SystemModeDev:
		ppLogLvl = bcncommon.PpLogLvlDebug
	case bcncommon.SystemModeLocal:
		ppLogLvl = bcncommon.PpLogLvlInfo
	}

	c.configuration = []pinpoint.ConfigOption{
		pinpoint.WithAppName(fmt.Sprintf("MAFIA-%s-%s", useConfig.SystemRunMode, useConfig.SystemMode)),
		pinpoint.WithAgentId(hostname),
		pinpoint.WithCollectorHost(useConfig.Host),
		pinpoint.WithLogLevel(ppLogLvl),
	}

	// 시스템 로그를 출력하지 않을 때는 핀포인트 로그의 fatal 레벨 이상만 출력
	if strings.Compare(useConfig.SystemLogFlag, "N") == 0 {
		c.configuration = append(c.configuration, pinpoint.WithLogLevel(bcncommon.PpLogLvlFatal))
	}

	cfg, err := pinpoint.NewConfig(c.configuration...)
	if err != nil {
		return err
	}

	c.cfg = cfg

	return nil
}

func (c *PinpointConfig) GetConfig() *pinpoint.Config {
	return c.cfg
}

func (p *PinpointManager) NewAgent() error {
	var pp PinpointConfig
	pp.SetDefaultOpts()

	cfg := pp.GetConfig()
	agent, err := pinpoint.NewAgent(cfg)
	if err != nil {
		return err
	}

	p.Agent = agent
	p.PinpointConfig = pp

	return nil
}

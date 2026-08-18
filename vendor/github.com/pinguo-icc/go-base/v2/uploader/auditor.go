package uploader

import (
	"fmt"

	"github.com/pinguo-icc/go-base/v2/uploader/qiniu"
)

type Status string

const (
	Pass     Status = "pass"
	Suspect  Status = "suspect"
	FailPass Status = "failPass"
)

type MachineAuditor struct {
	qiniu *qiniu.QiNiu
	cfg   *Config
}

func NewMachineAuditor(qiniu *qiniu.QiNiu, cfg *Config) *MachineAuditor {
	if cfg.Provider.String() == "" {
		cfg.Provider = "qiniu"
	}
	return &MachineAuditor{
		qiniu: qiniu,
		cfg:   cfg,
	}
}

func (ma *MachineAuditor) Text(content string) (*qiniu.AuditResult, error) {
	switch ma.cfg.Provider {
	case Providers.QiNiu:
		return ma.qiniu.TextAudit(content)
	}

	return nil, fmt.Errorf("invalid uploader provider=%s", ma.cfg.Provider.String())
}

func (ma *MachineAuditor) Image(uri string) (*qiniu.AuditResult, error) {
	switch ma.cfg.Provider {
	case Providers.QiNiu:
		return ma.qiniu.ImageAudit(uri)
	}

	return nil, fmt.Errorf("invalid uploader provider=%s", ma.cfg.Provider.String())
}

func (ma *MachineAuditor) Video(uri string) (*qiniu.AuditResult, error) {
	switch ma.cfg.Provider {
	case Providers.QiNiu:
		return ma.qiniu.VideoAudit(uri)
	}

	return nil, fmt.Errorf("invalid uploader provider=%s", ma.cfg.Provider.String())
}

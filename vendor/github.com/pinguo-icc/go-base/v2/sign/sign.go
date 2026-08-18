package sign

import (
	"crypto/md5"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"net/url"
	"sort"
	"strings"
)

// security  configuration:

//   security:
//     secrets:
//         Android:
//             Camera360: "49BC34172930E461AFA85C3C7ACFCEC2" // 密钥
//             C360Lite:  "8BA11567228C5A820DD1AD7AB43EA62B"
//         iOS:
//             Camera360: "49BC34172930E461AFA65C4C7ACFCEC2"
//             Mix:       "8721455AE9238C399878EFF32A754483"
//     tryUrlEncode: true // 是否尝试url encode
//     testingSig:   "56610f9fce1cdd07098cd80d" // 测试sig
//     testingEnv:   ["docker", "testing-dev", "testing-qa"] // 测试环境
//     ignoreParam:  ["sig", "data"] // 忽略签名的参数
//     ignoreVersion: // 忽略签名的版本
//         Android:
//             Camera360: ["9.1.7", "9.1.8"]
//             Bestie:    ["4.0.2.8", "4.0.2.9", "4.0.3.0"]
// use sign := &sign.new(config)
func New(config *Config) (*Sign, error) {
	s := &Sign{}
	if config.Secrets == nil {
		return nil, errors.New("missing secrets")
	}

	s.SetSecrets(config.Secrets)
	s.SetUrlEncode(config.TryUrlEncode)
	s.SetTestingSig(config.TestingSig)
	s.SetTestingEnv(config.TestingEnv)
	s.SetIgnoreParam(config.IgnoreParam)
	s.SetIgnoreVersion(config.IgnoreVersion)

	return s, nil
}

type Sign struct {
	secrets       map[string]string
	tryUrlEncode  bool
	testingSig    string
	testingEnv    map[string]bool
	ignoreParam   map[string]bool
	ignoreVersion map[string]bool
}

func (s *Sign) SetSecrets(v map[string]map[string]string) {
	s.secrets = make(map[string]string)
	for os, appSecrets := range v {
		for app, secret := range appSecrets {
			key := app + "." + os
			s.secrets[key] = secret
		}
	}
}

func (s *Sign) SetUrlEncode(v bool) {
	s.tryUrlEncode = v
}

func (s *Sign) SetTestingSig(sig string) {
	s.testingSig = sig
}

func (s *Sign) SetTestingEnv(v []string) {
	s.testingEnv = make(map[string]bool)
	for _, env := range v {
		s.testingEnv[env] = true
	}
}

func (s *Sign) SetIgnoreParam(v []string) {
	s.ignoreParam = make(map[string]bool)
	for _, param := range v {
		s.ignoreParam[param] = true
	}
}

func (s *Sign) SetIgnoreVersion(v map[string]map[string][]string) {
	s.ignoreVersion = make(map[string]bool)
	for os, appVersions := range v {
		for app, versions := range appVersions {
			for _, ver := range versions {
				key := app + "." + os + ":" + ver
				s.ignoreVersion[key] = true
			}
		}
	}
}

func (s *Sign) GetSecret(appId, os string) (string, error) {
	appKey := appId + "." + os
	if secret := s.secrets[appKey]; len(secret) == 0 {
		return "", errors.New(fmt.Sprintf("security: invalid %s or %s", appId, os))
	} else {
		return secret, nil
	}
}

func (s *Sign) CalcSign(appId, os string, params map[string]string) (string, error) {
	secret, err := s.GetSecret(appId, os)
	if err != nil {
		return "", err
	}
	return PinguoMD5(s.GetSignData(params, false), secret), nil
}

func (s *Sign) GetSignData(params map[string]string, urlEncode bool) string {
	data := make([]string, 0, len(params))
	for k, v := range params {
		if s.ignoreParam[k] {
			continue
		}

		if urlEncode {
			k = url.QueryEscape(k)
			v = url.QueryEscape(v)
		}
		data = append(data, k+"="+v)
	}

	sort.Strings(data)
	return strings.Join(data, "")
}

// CalcServerSign 服务端后台加密规则不一样
func (s *Sign) CalcServerSign(appId, os string, params map[string]string) (string, error) {
	secret, err := s.GetSecret(appId, os)
	if err != nil {
		return "", err
	}
	return s.GetServerSignData(params, secret, true), nil
}

// GetServerSignData 获取服务端后台的加密
func (s *Sign) GetServerSignData(params map[string]string, secret string, urlEncode bool) string {
	pinguoSecret := "pinguoSecret"
	data := make([]string, 0, len(params))
	for k, v := range params {
		if s.ignoreParam[k] {
			continue
		}
		if urlEncode {
			k = url.QueryEscape(k)
			v = url.QueryEscape(v)
		}
		data = append(data, k+"="+v)
	}
	sort.Strings(data)
	dataString := strings.Join(data, "&")
	pinguoSecretString := secret + pinguoSecret
	//首先md5加密 pinguoSecretString
	pinguoMd5 := md5.New()
	io.WriteString(pinguoMd5, pinguoSecretString)
	pinguoMd5String := hex.EncodeToString(pinguoMd5.Sum(nil))
	//对参数string+secret+pinguoMd5String再进行md5加密
	secretString := dataString + secret + pinguoMd5String
	secretMd5 := md5.New()
	io.WriteString(secretMd5, secretString)
	secretMd5String := hex.EncodeToString(secretMd5.Sum(nil))

	return secretMd5String
}

// VerifyServerSign 验证服务端后台的签名(godman/comfort)
func (s *Sign) VerifyServerSign(appInfo, params map[string]string) error {
	secret, err := s.GetSecret(appInfo["app"], appInfo["os"])
	if err != nil {
		return err
	}

	// skip testing env check
	if appInfo["sig"] == s.testingSig && s.testingEnv[appInfo["env"]] {
		return nil
	}

	// verify pinguo md5
	if s.GetServerSignData(params, secret, true) == appInfo["sig"] {
		return nil
	}

	return errors.New("security: invalid sign")
}

// VerifySign 验证签名
func (s *Sign) VerifySign(appInfo, params map[string]string) error {
	secret, err := s.GetSecret(appInfo["app"], appInfo["os"])

	if err != nil {
		return err
	}
	// skip testing env check
	if appInfo["sig"] == s.testingSig && s.testingEnv[appInfo["env"]] {
		return nil
	}

	// skip ignore version check
	verKey := appInfo["app"] + "." + appInfo["os"] + ":" + appInfo["ver"]
	if s.ignoreVersion[verKey] {
		return nil
	}

	// verify pinguo md5
	if PinguoMD5(s.GetSignData(params, false), secret) == appInfo["sig"] {
		return nil
	}

	// for client backward compatible
	if s.tryUrlEncode && PinguoMD5(s.GetSignData(params, true), secret) == appInfo["sig"] {
		return nil
	}

	return errors.New("security: invalid sign")
}

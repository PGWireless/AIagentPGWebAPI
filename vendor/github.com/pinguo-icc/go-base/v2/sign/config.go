package sign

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
type Config struct {
	Secrets       map[string]map[string]string
	TryUrlEncode  bool
	TestingSig    string
	TestingEnv    []string
	IgnoreParam   []string
	IgnoreVersion map[string]map[string][]string
}

package backend

const (
	mixedPort        = 7890
	apiHost          = "127.0.0.1"
	apiPort          = 9090
	// 本地控制接口令牌：避免本机任意进程无凭据改写 mihomo 配置。
	apiSecret        = "easyclash-local-controller-9f3a72c1"
	delayTestURL     = "http://www.gstatic.com/generate_204"
	delayTimeoutMs   = 5000
	delayMaxUsableMs = 3000
	preferredGroup   = "PROXY"
	configFileName   = "config.yaml"
	proxyServerValue = "127.0.0.1:7890"
	subscriptionGroupPrefix = "SUB_"
)

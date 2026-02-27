package proxy

import (
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"simpleParser/internal/config"

	"golang.org/x/net/proxy"
	gProxy "golang.org/x/net/proxy"
)

//var ErrorProxyNotAlowed = errors.New("proxy not allowed")

func CreateProxyClient(proxyCfg config.ProxyConfig) (*http.Client, error) {
	resultError := errors.New("create proxy client wraper")
	for _, p := range proxyCfg.ProxyList {
		url, err := url.Parse(p)
		if err != nil {
			resultError = fmt.Errorf("failed parse proxy url %s: %w", p, err)
			continue
		}
		dialer, err := gProxy.FromURL(url, proxy.Direct)
		if err != nil {
			resultError = fmt.Errorf("failed create socks5 dialer %s: %w", p, err)
			continue
		}

		transport := &http.Transport{
			Dial: dialer.Dial,
		}
		return &http.Client{
			Transport: transport,
			Timeout:   proxyCfg.Timeout,
		}, nil
	}

	return nil, resultError
}

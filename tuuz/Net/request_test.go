package Net

import (
	"crypto/tls"
	"net/http"
	"testing"
)

func TestTransportIsolation(t *testing.T) {
	a := Net{}.New()
	b := Net{}.New()

	if a.curl.request.transport == b.curl.request.transport {
		t.Fatal("两个 Net 实例共享了同一个 transport")
	}

	// 模拟 NetRpc()：每个实例都会设置自己的 TLSClientConfig。
	a.curl.request.SetTLSClient(&tls.Config{InsecureSkipVerify: true})
	b.curl.request.SetTLSClient(&tls.Config{InsecureSkipVerify: false})

	trA := a.curl.request.getTransport().(*http.Transport)
	trB := b.curl.request.getTransport().(*http.Transport)

	if trA.TLSClientConfig == nil || !trA.TLSClientConfig.InsecureSkipVerify {
		t.Fatal("AllowInsecure 没有生效")
	}
	if trB.TLSClientConfig == nil || trB.TLSClientConfig.InsecureSkipVerify {
		t.Fatal("AllowInsecure 污染了另一个实例的 TLS 配置")
	}
	if trA == trB {
		t.Fatal("getTransport 返回了同一个 transport")
	}
}

func TestGetTransportDoesNotMutateSource(t *testing.T) {
	shared := newTransport()
	r := &request{}
	r.Transport(shared)
	r.SetTLSClient(&tls.Config{InsecureSkipVerify: true})
	r.DisableKeepAlives(true)

	tr := r.getTransport().(*http.Transport)
	if !tr.TLSClientConfig.InsecureSkipVerify || !tr.DisableKeepAlives {
		t.Fatal("getTransport 没有应用实例配置")
	}
	if shared.TLSClientConfig != nil || shared.DisableKeepAlives {
		t.Fatal("getTransport 修改了注入的共享 transport")
	}
}

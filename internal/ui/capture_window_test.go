package ui

import (
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/KevinXC5/flyshadow-bar/internal/capture"
	"github.com/KevinXC5/flyshadow-bar/internal/config"
	"github.com/KevinXC5/flyshadow-bar/internal/engine"
)

func TestCaptureWindowRendersHTTPAndUDPAndCertSafetyModal(t *testing.T) {
	now := time.Now()
	vm := &captureViewModel{
		udpExpanded: make(map[int]bool),
		status: engine.CaptureStatus{
			Enabled:     true,
			ProxyPort:   7890,
			MITMEnabled: true,
			MITMHosts:   []string{"api.github.com"},
			Cert: capture.CertStatus{
				Generated:         true,
				CertPath:          "/tmp/mock/flyshadow-bar-ca.crt",
				FingerprintSHA256: "ABCDEF0123456789ABCDEF0123456789",
				NotAfter:          now.AddDate(10, 0, 0),
				Installed:         false,
				Trusted:           false,
				StatusDetail:      "证书尚未安装到系统根证书库",
				InstallPromptHint: "安装时会弹出系统原生安全确认弹窗，确认后即生效。",
				EnvSnippets: []capture.EnvSnippet{
					{Label: "Node.js", Value: `export NODE_EXTRA_CA_CERTS="/tmp/mock/flyshadow-bar-ca.crt"`},
				},
			},
		},
		entries: []capture.Entry{
			{
				ID:              1,
				Kind:            capture.KindHTTPS,
				Protocol:        "HTTPS",
				StartedAt:       now,
				DurationMs:      48,
				Host:            "api.github.com",
				Port:            443,
				Method:          "POST",
				URL:             "https://api.github.com/repos/demo?page=1",
				Path:            "/repos/demo",
				QueryParams:     []capture.KV{{Key: "page", Value: "1"}},
				StatusCode:      200,
				StatusText:      "200 OK",
				MITMDecrypted:   true,
				TLSVersion:      "TLS 1.3",
				TLSSNI:          "api.github.com",
				ProcessName:     "git-remote-http",
				ReqHeaders:      []capture.KV{{Key: "Accept", Value: "application/json"}},
				RespHeaders:     []capture.KV{{Key: "Content-Type", Value: "application/json"}},
				ReqBody:         []byte(`{"hello":"world"}`),
				ReqBodySize:     17,
				ReqContentType:  "application/json",
				RespBody:        []byte(`{"ok":true}`),
				RespBodySize:    11,
				RespContentType: "application/json",
			},
			{
				ID:          2,
				Kind:        capture.KindUDP,
				Protocol:    "DNS",
				UDPProtocol: "DNS",
				StartedAt:   now,
				DurationMs:  12,
				Host:        "8.8.8.8",
				Port:        53,
				PacketsSent: 1,
				PacketsRecv: 1,
				BytesSent:   42,
				BytesRecv:   58,
				DNSRecords: []capture.DNSRecordSummary{
					{Timestamp: now, Direction: "answer", Name: "example.com", QType: "A", RCode: "NOERROR", Answers: []string{"93.184.216.34"}},
				},
				UDPSamples: []capture.UDPPacketSample{
					{Timestamp: now, Direction: "out", Size: 42, Summary: "查询 example.com (A)", Preview: []byte{0x12, 0x34, 0x01, 0x00}},
				},
			},
		},
		selectedID: 1,
	}

	tester := ui.NewTester(vm.render, 1360, 860)
	tester.Frame()

	// 验证 HTTP 已解密请求各子 Tab 及折叠 Headers 均能无 panic 正常渲染
	for tab := 0; tab < 4; tab++ {
		vm.detailTab = tab
		tester.Frame()
	}
	vm.detailTab = 3
	vm.respHeadersCollapsed = true
	tester.Frame()

	// 切换到 UDP 记录并展开样本预览
	vm.selectedID = 2
	vm.udpExpanded[0] = true
	tester.Frame()

	// 打开自签证书与白名单安全引导弹窗
	vm.certModalOpen = true
	tester.Frame()

	// 关闭证书弹窗并打开抓包窗口内的 TUN 二次确认弹窗
	vm.certModalOpen = false
	vm.tunModalOpen = true
	tester.Frame()
	if !tester.HasText("捕获全部流量需先开启 TUN 模式") || !tester.HasText("确认并开启 TUN") {
		t.Fatalf("expected capture TUN confirm modal texts, got %v", tester.Texts())
	}

	// 切换到 TUN 已激活态渲染管理弹窗
	vm.status.TunActive = true
	vm.status.TunDevice = "utun8"
	tester.Frame()
	if !tester.HasText("全机流量抓包已启用（TUN 模式）") || !tester.HasText("关闭 TUN（切回仅代理抓包）") {
		t.Fatalf("expected active TUN modal texts, got %v", tester.Texts())
	}

	// 默认拟物风；切回简约风渲染抓包列表、详情与弹窗同样应干净无错
	if !vm.isSmartisan() {
		t.Fatalf("抓包窗口默认应启用拟物风格")
	}
	vm.uiStyleOverride = config.UIStyleClassic
	if vm.isSmartisan() {
		t.Fatalf("设置 uiStyleOverride=classic 后应切回简约风格")
	}
	vm.tunModalOpen = false
	vm.selectedID = 1
	vm.detailTab = 0
	tester.Frame()
	vm.certModalOpen = true
	tester.Frame()
}

func TestTunSafetyBulletsPlatformLocalization(t *testing.T) {
	winBullets := strings.Join(tunSafetyBullets("windows", true), "\n")
	if !strings.Contains(winBullets, "Wintun") || !strings.Contains(winBullets, "UAC") {
		t.Fatalf("expected Windows TUN bullets to mention Wintun/UAC, got: %s", winBullets)
	}
	if strings.Contains(winBullets, "macOS") || strings.Contains(winBullets, "utun") {
		t.Fatalf("Windows TUN bullets must not contain macOS terms: %s", winBullets)
	}

	macBullets := strings.Join(tunSafetyBullets("darwin", false), "\n")
	if !strings.Contains(macBullets, "utun") || !strings.Contains(macBullets, "100.64.0.0/10") {
		t.Fatalf("expected macOS TUN bullets to mention utun and 100.64.0.0/10 protection, got: %s", macBullets)
	}
}

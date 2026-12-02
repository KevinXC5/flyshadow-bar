package ui

import (
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/chart"

	"github.com/KevinXC5/flyshadow-bar/internal/config"
	"github.com/KevinXC5/flyshadow-bar/internal/engine"
)

// smartisanStyle 集中描述锤子 OS（轻拟物工业设计）双色材质细节：
// 浅色为暖象牙纸白压纹 + 纯白实体卡片，深色为纯正中性炭黑拉丝 + 阳极氧化倒角描边。
type smartisanStyle struct {
	dark bool

	// 背景条纹压纹
	stripeColor ui.Color

	// 顶栏与底栏独立物理面板渐变
	chromeTopFrom    ui.Color
	chromeTopTo      ui.Color
	chromeBottomFrom ui.Color
	chromeBottomTo   ui.Color
	chromeDivider    ui.Color
	chromeHighlight  ui.Color

	// 卡片外投影与顶边微高光
	cardShadow    ui.Color
	cardHighlight ui.Color
	cardFooterBg  ui.Color
	cardDivider   ui.Color

	// 凹陷仪表槽与输入框内阴影
	wellBg          ui.Color
	wellBorder      ui.Color
	wellInsetShadow ui.Color
	inputBg         ui.Color
	inputBorder     ui.Color
	inputInset      ui.Color

	// 实体物理按键渐变与倒角
	btnFrom       ui.Color
	btnTo         ui.Color
	btnHoverFrom  ui.Color
	btnHoverTo    ui.Color
	btnBorder     ui.Color
	btnHighlight  ui.Color
	btnShadow     ui.Color
	btnInsetPress ui.Color

	// 标志性锤子拨动开关（凹槽 + 发光蓝点 + 立体圆钮）
	swTrackBg       ui.Color
	swTrackOnBg     ui.Color
	swTrackBorder   ui.Color
	swTrackInset    ui.Color
	swTrackBottomHi ui.Color
	swKnobFrom      ui.Color
	swKnobTo        ui.Color
	swKnobBorder    ui.Color
	swKnobHighlight ui.Color
	swKnobShadow    ui.Color
	swLedOn         ui.Color
	swLedGlow       ui.Color
	swLedOff        ui.Color

	// 硬件感圆形状态徽章（通电绿 / 断电暗哑金属）
	badgeOffFrom   ui.Color
	badgeOffTo     ui.Color
	badgeOffBorder ui.Color
	badgeOffIcon   ui.Color
	badgeOnFrom    ui.Color
	badgeOnTo      ui.Color
	badgeOnBorder  ui.Color
	badgeOnGlow    ui.Color
	badgeWarnFrom  ui.Color
	badgeWarnTo    ui.Color
	badgeErrFrom   ui.Color
	badgeErrTo     ui.Color
	badgeHighlight ui.Color
}

func smartisanStyleFor(dark bool) smartisanStyle {
	if dark {
		return smartisanStyle{
			dark:             true,
			stripeColor:      ui.RGBA(0, 0, 0, 0.24),
			chromeTopFrom:    ui.Hex("#25262a"),
			chromeTopTo:      ui.Hex("#1f2023"),
			chromeBottomFrom: ui.Hex("#222327"),
			chromeBottomTo:   ui.Hex("#1b1c1f"),
			chromeDivider:    ui.RGBA(255, 255, 255, 0.08),
			chromeHighlight:  ui.RGBA(255, 255, 255, 0.055),
			cardShadow:       ui.RGBA(0, 0, 0, 0.36),
			cardHighlight:    ui.RGBA(255, 255, 255, 0.06),
			cardFooterBg:     ui.Hex("#1e1f23"),
			cardDivider:      ui.RGBA(255, 255, 255, 0.065),
			wellBg:           ui.Hex("#16171a"),
			wellBorder:       ui.RGBA(255, 255, 255, 0.065),
			wellInsetShadow:  ui.RGBA(0, 0, 0, 0.48),
			inputBg:          ui.Hex("#18191d"),
			inputBorder:      ui.RGBA(255, 255, 255, 0.095),
			inputInset:       ui.RGBA(0, 0, 0, 0.42),
			btnFrom:          ui.Hex("#33353b"),
			btnTo:            ui.Hex("#28292e"),
			btnHoverFrom:     ui.Hex("#3b3d44"),
			btnHoverTo:       ui.Hex("#2e3036"),
			btnBorder:        ui.RGBA(255, 255, 255, 0.12),
			btnHighlight:     ui.RGBA(255, 255, 255, 0.10),
			btnShadow:        ui.RGBA(0, 0, 0, 0.40),
			btnInsetPress:    ui.RGBA(0, 0, 0, 0.45),
			swTrackBg:        ui.Hex("#131416"),
			swTrackOnBg:      ui.Hex("#15171b"),
			swTrackBorder:    ui.RGBA(255, 255, 255, 0.10),
			swTrackInset:     ui.RGBA(0, 0, 0, 0.72),
			swTrackBottomHi:  ui.RGBA(255, 255, 255, 0.055),
			swKnobFrom:       ui.Hex("#52545d"),
			swKnobTo:         ui.Hex("#383a41"),
			swKnobBorder:     ui.RGBA(255, 255, 255, 0.16),
			swKnobHighlight:  ui.RGBA(255, 255, 255, 0.22),
			swKnobShadow:     ui.RGBA(0, 0, 0, 0.62),
			swLedOn:          ui.Hex("#5c9eff"),
			swLedGlow:        ui.RGBA(92, 158, 255, 0.88),
			swLedOff:         ui.RGBA(255, 255, 255, 0.09),
			badgeOffFrom:     ui.Hex("#27292e"),
			badgeOffTo:       ui.Hex("#1d1e22"),
			badgeOffBorder:   ui.RGBA(255, 255, 255, 0.08),
			badgeOffIcon:     ui.Hex("#6d7078"),
			badgeOnFrom:      ui.Hex("#2ecb7c"),
			badgeOnTo:        ui.Hex("#199657"),
			badgeOnBorder:    ui.RGBA(110, 242, 175, 0.38),
			badgeOnGlow:      ui.RGBA(46, 203, 124, 0.36),
			badgeWarnFrom:    ui.Hex("#ebaa34"),
			badgeWarnTo:      ui.Hex("#bd7d14"),
			badgeErrFrom:     ui.Hex("#e05252"),
			badgeErrTo:       ui.Hex("#ad3232"),
			badgeHighlight:   ui.RGBA(255, 255, 255, 0.26),
		}
	}

	return smartisanStyle{
		dark:             false,
		stripeColor:      ui.RGBA(116, 108, 94, 0.048),
		chromeTopFrom:    ui.Hex("#fbfbf9"),
		chromeTopTo:      ui.Hex("#f4f3ef"),
		chromeBottomFrom: ui.Hex("#f8f7f3"),
		chromeBottomTo:   ui.Hex("#efeee9"),
		chromeDivider:    ui.RGBA(42, 38, 32, 0.10),
		chromeHighlight:  ui.RGBA(255, 255, 255, 0.92),
		cardShadow:       ui.RGBA(32, 28, 20, 0.065),
		cardHighlight:    ui.RGBA(255, 255, 255, 0.95),
		cardFooterBg:     ui.Hex("#f5f4f0"),
		cardDivider:      ui.RGBA(42, 38, 32, 0.075),
		wellBg:           ui.Hex("#eae8e1"),
		wellBorder:       ui.RGBA(42, 38, 32, 0.10),
		wellInsetShadow:  ui.RGBA(32, 28, 20, 0.075),
		inputBg:          ui.Hex("#faf9f6"),
		inputBorder:      ui.RGBA(42, 38, 32, 0.14),
		inputInset:       ui.RGBA(32, 28, 20, 0.065),
		btnFrom:          ui.Hex("#ffffff"),
		btnTo:            ui.Hex("#f3f2ee"),
		btnHoverFrom:     ui.Hex("#ffffff"),
		btnHoverTo:       ui.Hex("#ebe9e2"),
		btnBorder:        ui.RGBA(42, 38, 32, 0.15),
		btnHighlight:     ui.RGBA(255, 255, 255, 0.98),
		btnShadow:        ui.RGBA(32, 28, 20, 0.075),
		btnInsetPress:    ui.RGBA(32, 28, 20, 0.11),
		swTrackBg:        ui.Hex("#dedcd4"),
		swTrackOnBg:      ui.Hex("#e3e6ed"),
		swTrackBorder:    ui.RGBA(42, 38, 32, 0.14),
		swTrackInset:     ui.RGBA(32, 28, 20, 0.16),
		swTrackBottomHi:  ui.RGBA(255, 255, 255, 0.85),
		swKnobFrom:       ui.Hex("#ffffff"),
		swKnobTo:         ui.Hex("#efeeea"),
		swKnobBorder:     ui.RGBA(42, 38, 32, 0.15),
		swKnobHighlight:  ui.RGBA(255, 255, 255, 1.0),
		swKnobShadow:     ui.RGBA(32, 28, 20, 0.26),
		swLedOn:          ui.Hex("#3b82f6"),
		swLedGlow:        ui.RGBA(59, 130, 246, 0.72),
		swLedOff:         ui.RGBA(42, 38, 32, 0.10),
		badgeOffFrom:     ui.Hex("#e6e4dd"),
		badgeOffTo:       ui.Hex("#dad7ce"),
		badgeOffBorder:   ui.RGBA(42, 38, 32, 0.13),
		badgeOffIcon:     ui.Hex("#8e8a82"),
		badgeOnFrom:      ui.Hex("#27be71"),
		badgeOnTo:        ui.Hex("#169654"),
		badgeOnBorder:    ui.RGBA(16, 128, 70, 0.35),
		badgeOnGlow:      ui.RGBA(34, 181, 103, 0.28),
		badgeWarnFrom:    ui.Hex("#e59d23"),
		badgeWarnTo:      ui.Hex("#c27b0e"),
		badgeErrFrom:     ui.Hex("#dc4c4c"),
		badgeErrTo:       ui.Hex("#b53232"),
		badgeHighlight:   ui.RGBA(255, 255, 255, 0.34),
	}
}

// smartisanControlHeight 统一所有同行相邻输入框、实体文字按钮、图标按钮与分段器的标准高度。
const smartisanControlHeight float32 = 28

// applySmartisanCanvas 拟物风铺设细腻竖向压纹底板；简约风铺设纯净底色。
func applySmartisanCanvas(el ui.Element, p palette) ui.Element {
	if !p.smartisan {
		return el.Background(p.canvas)
	}
	return el.Background(p.canvas).Stripes(p.sm.stripeColor, 1, 2.5, 0)
}

// applySmartisanCard 拟物风应用实体卡片材质（细描边 + 轻投影 + 顶部高光）；简约风应用清爽扁平圆角卡。
func applySmartisanCard(el ui.Element, p palette, radius float32) ui.Element {
	if !p.smartisan {
		return el.Radius(radius).Background(p.card).Border(1, p.border)
	}
	return el.Radius(radius).
		Background(p.card).
		Border(1, p.border).
		Shadow(0, 1.5, 4, 0, p.sm.cardShadow).
		InsetShadow(0, 1, 0, 0, p.sm.cardHighlight)
}

// applySmartisanWell 拟物风应用微凹仪表槽材质；简约风应用次级柔和扁平底面。
func applySmartisanWell(el ui.Element, p palette, radius float32) ui.Element {
	if !p.smartisan {
		return el.Radius(radius).Background(p.cardElevated).Border(1, p.border)
	}
	return el.Radius(radius).
		Background(p.sm.wellBg).
		Border(1, p.sm.wellBorder).
		InsetShadow(0, 1, 2.5, 0, p.sm.wellInsetShadow)
}

// applySmartisanInput 拟物风赋予微凹输入槽质感；简约风保持原生清爽输入外观（统一等高）。
func applySmartisanInput(el ui.Element, p palette) ui.Element {
	if !p.smartisan {
		return el.Height(smartisanControlHeight).Radius(8)
	}
	return el.Height(smartisanControlHeight).
		Radius(7.5).
		Background(p.sm.inputBg).
		Border(1, p.sm.inputBorder).
		InsetShadow(0, 1, 2, 0, p.sm.inputInset)
}

// applySmartisanButton 拟物风应用实体微凸键帽材质；简约风应用干净扁平按键底面。
func applySmartisanButton(el ui.Element, p palette, radius float32, hovered bool) ui.Element {
	if !p.smartisan {
		bg := p.card
		if hovered {
			bg = p.cardHover
		}
		return el.Radius(radius).Background(bg).Border(1, p.border)
	}
	from, to := p.sm.btnFrom, p.sm.btnTo
	if hovered {
		from, to = p.sm.btnHoverFrom, p.sm.btnHoverTo
	}
	return el.Radius(radius).
		LinearGradient(ui.LinearGradient{From: from, To: to, Angle: 180}).
		Border(1, p.sm.btnBorder).
		Shadow(0, 1, 2, 0, p.sm.btnShadow).
		InsetShadow(0, 1, 0, 0, p.sm.btnHighlight)
}

// applySmartisanPrimaryButton 拟物风应用温润立体彩色主按键；简约风应用纯色圆角主按键。
func applySmartisanPrimaryButton(el ui.Element, p palette, base ui.Color, radius float32, hovered bool) ui.Element {
	if !p.smartisan {
		if hovered {
			el.Opacity(0.92)
		}
		return el.Radius(radius).Background(base)
	}
	top := base
	bottom := base.Alpha(0.92)
	if p.sm.dark {
		bottom = ui.Hex("#2b6cd4")
		if base == p.success {
			top = ui.Hex("#2ec97a")
			bottom = ui.Hex("#1c9859")
		} else if base == p.danger {
			top = ui.Hex("#ea6060")
			bottom = ui.Hex("#be3434")
		}
	} else {
		bottom = ui.Hex("#2968d8")
		if base == p.success {
			top = ui.Hex("#26bc70")
			bottom = ui.Hex("#189655")
		} else if base == p.danger {
			top = ui.Hex("#e05050")
			bottom = ui.Hex("#b83030")
		}
	}
	if hovered {
		el.Opacity(0.94)
	}
	return el.Radius(radius).
		LinearGradient(ui.LinearGradient{From: top, To: bottom, Angle: 180}).
		Border(1, ui.RGBA(0, 0, 0, 0.16)).
		Shadow(0, 1.5, 3, 0, base.Alpha(0.28)).
		InsetShadow(0, 1, 0, 0, ui.RGBA(255, 255, 255, 0.30))
}

// applySmartisanPressed 拟物风呈现真实机械按键按下凹陷锁定态；简约风使用柔和主题色高亮框。
func applySmartisanPressed(el ui.Element, p palette, radius float32, accentBorder ui.Color, hovered bool) ui.Element {
	if !p.smartisan {
		bdr := accentBorder
		if bdr == (ui.Color{}) {
			bdr = p.borderStrong
		}
		return el.Radius(radius).NoShadow().Background(p.accentSoft).Border(1, bdr)
	}
	bg := p.sm.wellBg
	if p.sm.dark {
		bg = ui.Hex("#151619")
		if hovered {
			bg = ui.Hex("#181a1e")
		}
	} else {
		bg = ui.Hex("#e7e5de")
		if hovered {
			bg = ui.Hex("#e2e0d8")
		}
	}
	bdr := accentBorder
	if bdr == (ui.Color{}) {
		bdr = p.sm.wellBorder
	}
	topShadow := ui.RGBA(30, 26, 18, 0.16)
	innerRim := ui.RGBA(30, 26, 18, 0.08)
	bottomLight := ui.RGBA(255, 255, 255, 0.72)
	if p.sm.dark {
		topShadow = ui.RGBA(0, 0, 0, 0.68)
		innerRim = ui.RGBA(0, 0, 0, 0.35)
		bottomLight = ui.RGBA(255, 255, 255, 0.06)
	}
	return el.Radius(radius).
		NoShadow().
		Background(bg).
		Border(1, bdr).
		InsetShadow(0, 2, 4.5, 0, topShadow).
		InsetShadow(0, 0.5, 1.5, 0, innerRim).
		InsetShadow(0, -1, 0, 0, bottomLight)
}

// applyStyleModalPanel 为各类模态弹窗应用对应风格的容器材质与阴影。
func applyStyleModalPanel(panel ui.Element, p palette, dark bool, radius float32) ui.Element {
	shadowAlpha := float32(0.22)
	if dark {
		shadowAlpha = 0.48
	}
	if !p.smartisan {
		return panel.Radius(radius).Background(p.card).Border(1, p.borderStrong).
			Shadow(0, 10, 30, 0, ui.RGBA(0, 0, 0, shadowAlpha))
	}
	return panel.Radius(radius).
		Background(p.card).
		Border(1, p.sm.btnBorder).
		InsetShadow(0, 1, 0, 0, p.sm.cardHighlight).
		Shadow(0, 14, 36, 0, ui.RGBA(0, 0, 0, shadowAlpha))
}

// renderSmartisanDivider 绘制卡片内部 1px 极细水平分割线。
func renderSmartisanDivider(c *ui.Context, p palette) {
	if !p.smartisan {
		ui.Divider(c)
		return
	}
	ui.Box(c).Height(1).Background(p.sm.cardDivider)
}

// renderStateHardwareBadge 绘制主概览卡左侧的圆形拟物硬件状态徽章：
// 已连接点亮为翡翠绿阳极金属通电圆盘，连接中为琥珀金旋钮，异常为朱砂红，未连接为断电暗哑灰凹圆盘。
func renderStateHardwareBadge(c *ui.Context, p palette, state engine.TunnelState) {
	badge := ui.Box(c).Size(36, 36).Shrink(0).Radius(99).Center()
	switch state {
	case engine.StateConnected:
		badge.LinearGradient(ui.LinearGradient{From: p.sm.badgeOnFrom, To: p.sm.badgeOnTo, Angle: 180}).
			Border(1, p.sm.badgeOnBorder).
			InsetShadow(0, 1, 0, 0, p.sm.badgeHighlight).
			Shadow(0, 2, 7, 0, p.sm.badgeOnGlow)
		badge.Children(func() {
			ui.Icon(c, svgGlobe).Size(17.5, 17.5).TextColor(ui.Hex("#ffffff"))
		})
	case engine.StateConnecting:
		badge.LinearGradient(ui.LinearGradient{From: p.sm.badgeWarnFrom, To: p.sm.badgeWarnTo, Angle: 180}).
			Border(1, p.warning.Alpha(0.45)).
			InsetShadow(0, 1, 0, 0, p.sm.badgeHighlight).
			Shadow(0, 2, 6, 0, p.warning.Alpha(0.28))
		badge.Children(func() {
			ui.Spinner(c).Size(15, 15)
		})
	case engine.StateError:
		badge.LinearGradient(ui.LinearGradient{From: p.sm.badgeErrFrom, To: p.sm.badgeErrTo, Angle: 180}).
			Border(1, p.danger.Alpha(0.45)).
			InsetShadow(0, 1, 0, 0, p.sm.badgeHighlight).
			Shadow(0, 2, 6, 0, p.danger.Alpha(0.28))
		badge.Children(func() {
			ui.Icon(c, svgGlobe).Size(17.5, 17.5).TextColor(ui.Hex("#ffffff"))
		})
	default:
		badge.LinearGradient(ui.LinearGradient{From: p.sm.badgeOffFrom, To: p.sm.badgeOffTo, Angle: 180}).
			Border(1, p.sm.badgeOffBorder).
			InsetShadow(0, 1.5, 3, 0, p.sm.wellInsetShadow)
		badge.Children(func() {
			ui.Icon(c, svgPower).Size(16, 16).TextColor(p.sm.badgeOffIcon)
		})
	}
}

// renderSmartisanSwitch 绘制双风格自适应拨动开关：
// 拟物风使用锤子 OS 标志性 44x24 经典蓝灯立体拨动开关；简约风使用原生 ui.Switch。
func renderSmartisanSwitch(c *ui.Context, p palette, key, label, tooltip string, val *bool, disabled bool) ui.Element {
	if !p.smartisan {
		sw := ui.Switch(c.Key(key), val)
		if label != "" {
			sw.Label(label)
		}
		if tooltip != "" {
			sw.Tooltip(tooltip)
		}
		if disabled {
			sw.Disabled(true)
		} else {
			sw.Cursor(ui.CursorPointer)
		}
		return sw
	}
	return renderSmartisanSwitchCustom(c, p, key, label, tooltip, val, disabled, 44, 24, 18, 5.5, p.sm.swTrackOnBg, p.sm.swLedOn, p.sm.swLedGlow)
}

func renderSmartisanSwitchCustom(
	c *ui.Context,
	p palette,
	key, label, tooltip string,
	val *bool,
	disabled bool,
	trackW, trackH, knobD, ledD float32,
	trackOnBg, ledOnCol, ledGlowCol ui.Color,
) ui.Element {
	const borderW float32 = 1
	innerW := trackW - borderW*2
	innerH := trackH - borderW*2
	pad := (innerH - knobD) / 2 // 扣除 1px 边框后上下左右等距严格居中

	sw := ui.SwitchBase(c.Key(key), val).
		Size(trackW, trackH).
		Radius(99).
		Border(borderW, p.sm.swTrackBorder).
		InsetShadow(0, 1.5, 3, 0, p.sm.swTrackInset).
		InsetShadow(0, -1, 1, 0, p.sm.swTrackBottomHi)
	if label != "" {
		sw.Label(label)
	}
	if tooltip != "" {
		sw.Tooltip(tooltip)
	}
	if disabled {
		sw.Disabled(true).Opacity(0.55)
	} else {
		sw.Cursor(ui.CursorPointer)
	}

	on := *val
	if on {
		sw.Background(trackOnBg)
	} else {
		sw.Background(p.sm.swTrackBg)
	}

	target := float32(0)
	if on {
		target = 1
	}
	pos := sw.Spring("smartisan-sw-pos", target)
	if pos < 0 {
		pos = 0
	} else if pos > 1 {
		pos = 1
	}

	knobX := pad + pos*(innerW-knobD-pad*2)
	knobY := (innerH - knobD) / 2
	// 开启时左侧剩余槽宽 = innerW - knobD - pad，将指示灯水平居中于左侧槽内
	ledX := (innerW - knobD - pad - ledD) / 2
	ledY := (innerH - ledD) / 2

	sw.Children(func() {
		led := ui.Box(c).Absolute().Left(ledX).Top(ledY).Size(ledD, ledD).Radius(99)
		if on {
			led.Background(ledOnCol).
				Shadow(0, 0, 5.5, 0.7, ledGlowCol).
				Opacity(0.25 + 0.75*pos)
		} else {
			led.Background(p.sm.swLedOff).Opacity(0.6)
		}

		// 立体圆钮（上亮下暗渐变 + 顶边反光 + 柔和下投影）
		ui.Box(c).Absolute().Left(knobX).Top(knobY).Size(knobD, knobD).Radius(99).
			LinearGradient(ui.LinearGradient{
				From:  p.sm.swKnobFrom,
				To:    p.sm.swKnobTo,
				Angle: 180,
			}).
			Border(0.75, p.sm.swKnobBorder).
			InsetShadow(0, 1, 0, 0, p.sm.swKnobHighlight).
			Shadow(0, 1.5, 3, 0, p.sm.swKnobShadow)
	})
	return sw
}

// renderSmartisanGroup 绘制分组区块：
// 拟物风使用锤子外部小标题 + 圆角实体卡片；简约风使用原版卡片内标题样式。
func renderSmartisanGroup(c *ui.Context, p palette, title, rightMeta string, body func()) {
	if !p.smartisan {
		ui.Column(c).Padding(12).Gap(9).Radius(12).Background(p.card).Border(1, p.border).Children(func() {
			if title != "" || rightMeta != "" {
				ui.Row(c).AlignItems(ui.Center).Children(func() {
					if title != "" {
						ui.Text(c, title).FontSize(11.5).Bold().TextColor(p.textMuted)
					}
					ui.Spacer(c)
					if rightMeta != "" {
						ui.Text(c, rightMeta).FontSize(10.5).TextColor(p.textMuted)
					}
				})
			}
			body()
		})
		return
	}
	ui.Column(c).Gap(4.5).Children(func() {
		if title != "" || rightMeta != "" {
			ui.Row(c).AlignItems(ui.Center).Padding(0, 4).Children(func() {
				if title != "" {
					ui.Text(c, title).FontSize(10.5).FontWeight(500).TextColor(p.textMuted).NoWrap()
				}
				ui.Spacer(c)
				if rightMeta != "" {
					ui.Text(c, rightMeta).FontSize(10).TextColor(p.textMuted).NoWrap()
				}
			})
		}
		card := applySmartisanCard(ui.Column(c).Padding(9.5, 12).Gap(7.5), p, 11.5)
		card.Children(body)
	})
}

// renderSmartisanTactileButton 绘制 28px 高度的标准小按钮（拟物微凸键帽 / 简约圆角按钮）。
func renderSmartisanTactileButton(c *ui.Context, p palette, key, text, tooltip string, disabled bool) ui.Element {
	btn := ui.ButtonBase(c.Key(key)).Height(smartisanControlHeight).Padding(0, 11).
		AlignItems(ui.Center).Center().Label(text)
	if tooltip != "" {
		btn.Tooltip(tooltip)
	}
	if disabled {
		btn.Disabled(true).Opacity(0.5)
	} else {
		btn.Cursor(ui.CursorPointer)
	}
	applySmartisanButton(btn, p, 7.5, !disabled && btn.Hovered())
	btn.Children(func() {
		ui.Text(c, text).FontSize(11.5).FontWeight(500).TextColor(p.text).NoWrap()
	})
	return btn
}

// renderStyleMiniTag 绘制行内精致小标签（如 UDP加速、UDP、1.5x、HTTP 方法、状态码、进程名）：
// 拟物风使用微凸精工金属/树脂铭牌（柔色底 + 细描边 + 顶部 1px 玻璃高光 + 微影）；简约风保持扁平柔色块。
func renderStyleMiniTag(c *ui.Context, p palette, text string, fg, bg ui.Color) {
	tag := ui.Row(c).Padding(1.5, 5.5).Radius(5).AlignItems(ui.Center)
	if p.smartisan {
		bdr := fg.Alpha(0.24)
		hi := ui.RGBA(255, 255, 255, 0.65)
		sh := ui.RGBA(30, 26, 20, 0.06)
		if p.sm.dark {
			bdr = fg.Alpha(0.30)
			hi = ui.RGBA(255, 255, 255, 0.08)
			sh = ui.RGBA(0, 0, 0, 0.28)
		}
		tag.Background(bg).Border(0.75, bdr).
			InsetShadow(0, 1, 0, 0, hi).
			Shadow(0, 0.5, 1.5, 0, sh)
	} else {
		tag.Background(bg)
	}
	tag.Children(func() {
		ui.Text(c, text).FontSize(9.5).Bold().FontFeatures("tnum").TextColor(fg).NoWrap()
	})
}

// renderStylePill 绘制胶囊状态/动作标签（如 代理/直连/拒绝、证书状态、抓包状态）：
// 拟物风使用轻浮雕金属圆胶囊（细色边 + 顶部反光 + 微投影）；简约风保持扁平胶囊。
func renderStylePill(c *ui.Context, p palette, text string, fg, bg ui.Color) {
	pill := ui.Row(c).Padding(2, 7.5).Radius(99).AlignItems(ui.Center)
	if p.smartisan {
		bdr := fg.Alpha(0.28)
		hi := ui.RGBA(255, 255, 255, 0.72)
		sh := ui.RGBA(30, 26, 20, 0.07)
		if p.sm.dark {
			bdr = fg.Alpha(0.34)
			hi = ui.RGBA(255, 255, 255, 0.09)
			sh = ui.RGBA(0, 0, 0, 0.30)
		}
		pill.Background(bg).Border(0.75, bdr).
			InsetShadow(0, 1, 0, 0, hi).
			Shadow(0, 1, 2, 0, sh)
	} else {
		pill.Background(bg)
	}
	pill.Children(func() {
		ui.Text(c, text).FontSize(10).Bold().FontFeatures("tnum").TextColor(fg).NoWrap()
	})
}

// renderMiniIconBtn 绘制行内小型图标按钮（24x24，用于规则编辑/删除、连接断开、复制、弹窗关闭等）：
// 拟物风使用实体微凸小物理方键（激活态凹陷锁定，危险键悬停显露柔红描边）；简约风保持清爽透明悬停态。
func renderMiniIconBtn(c *ui.Context, p palette, key, label, tip string, svg *ui.SVG, size, iconSize float32, active, danger bool) bool {
	btn := ui.ButtonBase(c.Key(key)).Size(size, size).AlignItems(ui.Center).Center().
		Cursor(ui.CursorPointer).Label(label)
	if tip != "" {
		btn.Tooltip(tip)
	}
	hovered := btn.Hovered()
	fg := p.textMuted
	if p.smartisan {
		if active {
			applySmartisanPressed(btn, p, 6, p.borderStrong, hovered)
			fg = p.accent
		} else {
			applySmartisanButton(btn, p, 6, hovered)
			fg = p.textSecondary
			if hovered {
				if danger {
					btn.Border(1, p.danger.Alpha(0.55))
					fg = p.danger
				} else {
					fg = p.text
				}
			}
		}
	} else {
		btn.Radius(6)
		if active {
			btn.Background(p.accentSoft)
			fg = p.accent
		} else if hovered {
			if danger {
				btn.Background(p.dangerSoft)
				fg = p.danger
			} else {
				btn.Background(p.pillBg)
				fg = p.text
			}
		}
	}
	btn.Children(func() {
		ui.Icon(c, svg).Size(iconSize, iconSize).TextColor(fg)
	})
	return btn.Clicked()
}

// renderCompactActionBtn 绘制行内小型文字操作键（24px 高，如连接行「直连/代理」、抓包详情页操作键等）：
// 拟物风为微凸小物理键帽，简约风为清爽圆角扁平小键。
func renderCompactActionBtn(c *ui.Context, p palette, key, text, tooltip string, fg ui.Color, active bool) bool {
	if fg == (ui.Color{}) {
		fg = p.textSecondary
	}
	btn := ui.ButtonBase(c.Key(key)).Height(24).Padding(0, 8.5).AlignItems(ui.Center).Center().
		Cursor(ui.CursorPointer).Label(text)
	if tooltip != "" {
		btn.Tooltip(tooltip)
	}
	hovered := btn.Hovered()
	if p.smartisan {
		if active {
			applySmartisanPressed(btn, p, 6, fg.Alpha(0.45), hovered)
		} else {
			applySmartisanButton(btn, p, 6, hovered)
			if hovered && fg == p.textSecondary {
				fg = p.text
			}
		}
	} else {
		btn.Radius(6).Border(1, p.border)
		if active {
			btn.Background(p.accentSoft).Border(1, p.borderStrong)
		} else if hovered {
			btn.Background(p.cardHover)
		} else {
			btn.Background(p.cardElevated)
		}
	}
	btn.Children(func() {
		txt := ui.Text(c, text).FontSize(10.5).FontWeight(500).TextColor(fg).NoWrap()
		if active {
			txt.Bold()
		}
	})
	return btn.Clicked()
}

// renderSelectableChip 绘制可勾选/筛选的物理小芯片（规则匹配类型/动作/分组、生效规则筛选、排序方向等）：
// 拟物风未选中呈微凸实体键帽，选中呈按下凹陷锁定态；简约风呈柔和扁平药丸。
func renderSelectableChip(c *ui.Context, p palette, key, a11yLabel, text, tooltip string, selected bool, activeFg, activeBg ui.Color, radius float32) bool {
	if a11yLabel == "" {
		a11yLabel = text
	}
	if activeFg == (ui.Color{}) {
		activeFg = p.accent
	}
	if activeBg == (ui.Color{}) {
		activeBg = p.accentSoft
	}
	chip := ui.ButtonBase(c.Key(key)).Padding(3, 8).AlignItems(ui.Center).Center().
		Cursor(ui.CursorPointer).Label(a11yLabel)
	if tooltip != "" {
		chip.Tooltip(tooltip)
	}
	hovered := chip.Hovered()
	if p.smartisan {
		if selected {
			applySmartisanPressed(chip, p, radius, activeFg.Alpha(0.48), hovered)
		} else {
			applySmartisanButton(chip, p, radius, hovered)
		}
	} else {
		chip.Radius(radius)
		if selected {
			chip.Background(activeBg).Border(1, activeFg.Alpha(0.55))
		} else {
			bg := p.cardElevated
			if hovered {
				bg = p.cardHover
			}
			chip.Background(bg).Border(1, p.border)
		}
	}
	chip.Children(func() {
		txt := ui.Text(c, text).FontSize(10.5).FontFeatures("tnum").NoWrap()
		if selected {
			txt.Bold().TextColor(activeFg)
		} else {
			txt.TextColor(p.textSecondary)
		}
	})
	return chip.Clicked()
}

// renderStatusLed 绘制带微光晕的精密小指示灯圆点（用于状态铭牌、示波仪与快捷按键）。
func renderStatusLed(c *ui.Context, col ui.Color, size float32, glow bool) {
	dot := ui.Box(c).Size(size, size).Radius(99).Background(col)
	if glow {
		dot.Shadow(0, 0, 4.5, 0.4, col.Alpha(0.75))
	}
}

// renderUIStylePicker 绘制设置页「界面风格」可视化微缩预览双卡片选择器：
// 左卡实时渲染拟物风（压纹底板、绿圆标、蓝灯立体拨动开关、双联示波分段 LED 仪表、机械方键），
// 右卡实时渲染简约风（纯净冷灰底、扁平胶囊、红框电源键、独立双卡与平滑进度条、柔和 Bento），
// 且两张缩略图均自动跟随当前浅色 / 深色主题联动。
func renderUIStylePicker(c *ui.Context, p palette, currentStyle string, onSelect func(string)) {
	cur := config.NormalizeUIStyle(currentStyle)
	ui.Column(c).Gap(8).Children(func() {
		ui.Row(c).AlignItems(ui.Center).Gap(6).Children(func() {
			ui.Text(c, "界面风格").FontSize(12.5).TextColor(p.text)
			ui.Spacer(c)
			ui.Text(c, "点击卡片即时切换").FontSize(10.5).TextColor(p.textMuted)
		})

		ui.Row(c).Gap(10).Children(func() {
			renderUIStyleCard(c, p, "style-card-smartisan", config.UIStyleSmartisan, "拟物", "轻拟物质感", cur == config.UIStyleSmartisan, func() {
				renderStylePreviewSmartisan(c, p.sm.dark)
			}, onSelect)

			renderUIStyleCard(c, p, "style-card-classic", config.UIStyleClassic, "简约", "经典扁平", cur == config.UIStyleClassic, func() {
				renderStylePreviewClassic(c, p.sm.dark)
			}, onSelect)
		})
	})
}

func renderUIStyleCard(
	c *ui.Context,
	p palette,
	key, styleVal, title, subtitle string,
	selected bool,
	renderPreview func(),
	onSelect func(string),
) {
	btn := ui.ButtonBase(c.Key(key)).Grow(1).MinWidth(0).Padding(7).
		Cursor(ui.CursorPointer).Label(title).Tooltip(title + " · " + subtitle)
	hovered := btn.Hovered()
	if p.smartisan {
		if selected {
			applySmartisanPressed(btn, p, 11, p.accent, hovered)
			btn.Border(1.5, p.accent).Shadow(0, 1, 6, 0, p.accent.Alpha(0.22))
		} else {
			applySmartisanButton(btn, p, 11, hovered)
		}
	} else {
		btn.Radius(11)
		if selected {
			btn.Background(p.accentSoft).Border(1.5, p.accent)
		} else {
			bg := p.cardElevated
			if hovered {
				bg = p.cardHover
			}
			btn.Background(bg).Border(1, p.border)
		}
	}

	btn.Children(func() {
		ui.Column(c).Grow(1).MinWidth(0).Gap(7).Children(func() {
			// 微缩界面视窗预览
			renderPreview()

			// 卡片底部风格名 + 选中状态指示标
			ui.Row(c).Padding(0, 2).AlignItems(ui.Center).Gap(5).Children(func() {
				titleCol := p.text
				if selected {
					titleCol = p.accent
				}
				ui.Text(c, title).FontSize(12).Bold().TextColor(titleCol).NoWrap()
				ui.Text(c, subtitle).Grow(1).MinWidth(0).FontSize(10).TextColor(p.textMuted).Ellipsis("…")

				if selected {
					checkBadge := ui.Box(c).Size(16, 16).Shrink(0).Radius(99).Center().Background(p.accent)
					if p.smartisan {
						checkBadge.InsetShadow(0, 0.8, 0, 0, ui.RGBA(255, 255, 255, 0.35)).
							Shadow(0, 1, 4, 0, p.accent.Alpha(0.45))
					}
					checkBadge.Children(func() {
						ui.Icon(c, svgCheck).Size(10, 10).TextColor(ui.Hex("#ffffff"))
					})
				} else {
					ui.Box(c).Size(15, 15).Shrink(0).Radius(99).Border(1.2, p.border)
				}
			})
		})
	})

	if btn.Clicked() && !selected && onSelect != nil {
		onSelect(styleVal)
	}
}

// renderStylePreviewSmartisan 绘制「拟物」风格微缩界面预览窗（真实采用拟物浅/深双色色板）。
func renderStylePreviewSmartisan(c *ui.Context, dark bool) {
	sp := paletteForStyle(dark, true)
	skelStrong := ui.RGBA(24, 28, 36, 0.72)
	skelMuted := ui.RGBA(24, 28, 36, 0.22)
	if dark {
		skelStrong = ui.RGBA(236, 239, 244, 0.78)
		skelMuted = ui.RGBA(236, 239, 244, 0.22)
	}

	frame := ui.Column(c).Height(116).Radius(8).Clip().
		Background(sp.canvas).Border(1, sp.border).
		Stripes(sp.sm.stripeColor, 1, 2.5, 0)
	frame.Children(func() {
		// 独立质感微缩顶栏
		ui.Row(c).Height(16).Shrink(0).Padding(0, 6).AlignItems(ui.Center).Gap(4).
			LinearGradient(ui.LinearGradient{From: sp.sm.chromeTopFrom, To: sp.sm.chromeTopTo, Angle: 180}).
			InsetShadow(0, 0.8, 0, 0, sp.sm.chromeHighlight).Children(func() {
			ui.Box(c).Size(7, 7).Radius(2).Background(sp.accent)
			ui.Box(c).Size(24, 3.5).Radius(99).Background(skelStrong)
			ui.Spacer(c)
			// 微缩分段凹槽
			ui.Row(c).Height(9).Padding(1.5).Radius(3.5).Background(sp.sm.wellBg).
				Border(0.6, sp.sm.wellBorder).Gap(2).AlignItems(ui.Center).Children(func() {
				ui.Box(c).Size(11, 6).Radius(2).Background(sp.card)
				ui.Box(c).Size(8, 2.5).Radius(99).Background(skelMuted)
				ui.Box(c).Size(8, 2.5).Radius(99).Background(skelMuted)
			})
		})
		ui.Box(c).Height(1).Shrink(0).Background(sp.sm.chromeDivider)

		// 中央微缩硬件卡片（绿圆标 + 蓝灯立体开关 + 双联精密仪表 + 机械快捷键）
		ui.Column(c).Grow(1).Padding(6).Children(func() {
			ui.Column(c).Grow(1).Radius(7).Padding(6).Gap(5).Justify(ui.SpaceBetween).
				Background(sp.card).Border(0.8, sp.border).
				InsetShadow(0, 0.8, 0, 0, sp.sm.cardHighlight).
				Shadow(0, 1.5, 4, 0, sp.sm.cardShadow).Children(func() {
				// 1. 绿圆标 + 节点骨架条 + 蓝灯立体拨动开关
				ui.Row(c).Height(14).Shrink(0).AlignItems(ui.Center).Gap(4.5).Children(func() {
					ui.Box(c).Size(14, 14).Shrink(0).Radius(99).
						LinearGradient(ui.LinearGradient{From: sp.sm.badgeOnFrom, To: sp.sm.badgeOnTo, Angle: 180}).
						Border(0.6, sp.sm.badgeOnBorder).
						Shadow(0, 1, 3, 0, sp.sm.badgeOnGlow).Center().Children(func() {
						ui.Box(c).Size(5.5, 5.5).Radius(99).Border(0.9, ui.RGBA(255, 255, 255, 0.88))
					})
					ui.Box(c).Size(44, 4.5).Radius(99).Background(skelStrong)
					ui.Box(c).Size(18, 7).Radius(99).Background(sp.successSoft).Border(0.6, sp.success.Alpha(0.4)).Center().Children(func() {
						ui.Box(c).Size(9, 2).Radius(99).Background(sp.success.Alpha(0.8))
					})
					ui.Spacer(c)
					// 微缩蓝灯立体拨动开关（24×13）
					knobFrom, knobTo := sp.sm.swKnobFrom, sp.sm.swKnobTo
					if dark {
						knobFrom = ui.Hex("#646874")
						knobTo = ui.Hex("#474a54")
					}
					ui.Box(c).Size(24, 13).Shrink(0).Radius(99).Background(sp.sm.swTrackOnBg).
						Border(0.7, sp.sm.swTrackBorder).InsetShadow(0, 1, 2, 0, sp.sm.swTrackInset).Children(func() {
						ui.Box(c).Absolute().Left(4.5).Top(4.1).Size(3.4, 3.4).Radius(99).
							Background(sp.sm.swLedOn).Shadow(0, 0, 3, 0.35, sp.sm.swLedGlow)
						ui.Box(c).Absolute().Right(1.3).Top(1.3).Size(9, 9).Radius(99).
							LinearGradient(ui.LinearGradient{From: knobFrom, To: knobTo, Angle: 180}).
							Border(0.6, sp.sm.swKnobBorder)
					})
				})

				// 2. 一体化微凹双联精密仪表视窗（左示波折线 + 中竖线 + 右 6 格 LED 分段条）
				ui.Row(c).Height(32).Shrink(0).Radius(5.5).Background(sp.sm.wellBg).
					Border(0.7, sp.sm.wellBorder).InsetShadow(0, 1, 2, 0, sp.sm.wellInsetShadow).
					AlignItems(ui.Stretch).Children(func() {
					// 左舱：微缩示波器曲线
					ui.Box(c).Grow(1.25).Padding(3, 4).Draw(func(pt *ui.Painter, r ui.Rect) {
						drawMiniSparkline(pt, r, sp.accent, sp.sm.cardDivider, true)
					})
					ui.Box(c).Width(0.8).Margin(4, 0).Background(sp.sm.cardDivider)
					// 右舱：微缩 6 格机械 LED 流量计量条
					ui.Column(c).Grow(1).Padding(4.5, 5).Justify(ui.SpaceBetween).Children(func() {
						ui.Row(c).AlignItems(ui.Center).Gap(3).Children(func() {
							ui.Box(c).Size(17, 5).Radius(2.5).Background(sp.card).Border(0.5, sp.border)
							ui.Spacer(c)
							ui.Box(c).Size(14, 3).Radius(99).Background(skelMuted)
						})
						ui.Row(c).Height(6.5).Padding(1).Radius(2.5).Background(sp.sm.inputBg).
							Border(0.5, sp.sm.cardDivider).Gap(1.5).AlignItems(ui.Stretch).Children(func() {
							for i := 0; i < 6; i++ {
								seg := ui.Box(c).Grow(1).Radius(1)
								if i < 3 {
									seg.Background(sp.accent)
								} else {
									seg.Background(sp.sm.cardDivider.Alpha(0.65))
								}
							}
						})
						ui.Box(c).Size(28, 2.5).Radius(99).Background(skelMuted)
					})
				})

				// 3. 底部三联机械小方键（凹陷蓝灯 / 凸起待按 / 凹陷绿灯）
				ui.Row(c).Height(19).Shrink(0).Gap(4).AlignItems(ui.Stretch).Children(func() {
					// 键 1：凹陷锁定 + 蓝 LED
					ui.Box(c).Grow(1).Height(19).Radius(4.5).Background(sp.sm.wellBg).
						Border(0.75, sp.accent.Alpha(0.6)).InsetShadow(0, 1, 2, 0, sp.sm.btnInsetPress).Children(func() {
						ui.Box(c).Absolute().Top(2.5).Right(2.5).Size(2.8, 2.8).Radius(99).Background(sp.accent)
						ui.Box(c).Absolute().Left(8).Right(8).Top(6).Height(3).Radius(99).Background(sp.accent.Alpha(0.85))
						ui.Box(c).Absolute().Left(11).Right(11).Bottom(3.5).Height(2.2).Radius(99).Background(skelStrong.Alpha(0.55))
					})
					// 键 2：凸起待按
					ui.Box(c).Grow(1).Height(19).Radius(4.5).
						LinearGradient(ui.LinearGradient{From: sp.sm.btnFrom, To: sp.sm.btnTo, Angle: 180}).
						Border(0.75, sp.sm.btnBorder).
						InsetShadow(0, 0.8, 0, 0, sp.sm.btnHighlight).Children(func() {
						ui.Box(c).Absolute().Left(8).Right(8).Top(6).Height(3).Radius(99).Background(skelMuted)
						ui.Box(c).Absolute().Left(11).Right(11).Bottom(3.5).Height(2.2).Radius(99).Background(skelMuted)
					})
					// 键 3：凹陷锁定 + 绿 LED
					ui.Box(c).Grow(1).Height(19).Radius(4.5).Background(sp.sm.wellBg).
						Border(0.75, sp.success.Alpha(0.6)).InsetShadow(0, 1, 2, 0, sp.sm.btnInsetPress).Children(func() {
						ui.Box(c).Absolute().Top(2.5).Right(2.5).Size(2.8, 2.8).Radius(99).Background(sp.success)
						ui.Box(c).Absolute().Left(8).Right(8).Top(6).Height(3).Radius(99).Background(sp.success.Alpha(0.85))
						ui.Box(c).Absolute().Left(11).Right(11).Bottom(3.5).Height(2.2).Radius(99).Background(skelStrong.Alpha(0.55))
					})
				})
			})
		})
	})
}

// renderStylePreviewClassic 绘制「简约」风格微缩界面预览窗（真实采用原版经典扁平浅/深双色色板）。
func renderStylePreviewClassic(c *ui.Context, dark bool) {
	cp := paletteForStyle(dark, false)
	skelStrong := ui.RGBA(15, 23, 42, 0.72)
	skelMuted := ui.RGBA(15, 23, 42, 0.20)
	if dark {
		skelStrong = ui.RGBA(241, 245, 249, 0.78)
		skelMuted = ui.RGBA(241, 245, 249, 0.20)
	}

	frame := ui.Column(c).Height(116).Radius(8).Clip().
		Background(cp.canvas).Border(1, cp.border)
	frame.Children(func() {
		// 极简无分界扁平顶栏
		ui.Row(c).Height(16).Shrink(0).Padding(0, 6).AlignItems(ui.Center).Gap(4).Children(func() {
			ui.Box(c).Size(7, 7).Radius(2).Background(cp.accent)
			ui.Box(c).Size(24, 3.5).Radius(99).Background(skelStrong)
			ui.Spacer(c)
			ui.Row(c).Height(9).Padding(1.5).Radius(3.5).Background(cp.cardElevated).
				Border(0.6, cp.border).Gap(2).AlignItems(ui.Center).Children(func() {
				ui.Box(c).Size(11, 6).Radius(2).Background(cp.card)
				ui.Box(c).Size(8, 2.5).Radius(99).Background(skelMuted)
				ui.Box(c).Size(8, 2.5).Radius(99).Background(skelMuted)
			})
		})

		// 经典清爽扁平单层总览卡（绿胶囊 + 红框电源方键 + 独立双并排卡片 + 柔和 Bento 色块）
		ui.Column(c).Grow(1).Padding(5, 6, 6, 6).Children(func() {
			ui.Column(c).Grow(1).Radius(7).Padding(6).Gap(5).Justify(ui.SpaceBetween).
				Background(cp.card).Border(0.8, cp.border).Children(func() {
				// 1. 浅绿状态胶囊 + 骨架条 + 红框方圆电源键
				ui.Row(c).Height(14).Shrink(0).AlignItems(ui.Center).Gap(4.5).Children(func() {
					ui.Box(c).Size(19, 8.5).Shrink(0).Radius(99).Background(cp.successSoft).
						Border(0.6, cp.success.Alpha(0.35)).Center().Children(func() {
						ui.Box(c).Size(10, 2.2).Radius(99).Background(cp.success.Alpha(0.85))
					})
					ui.Box(c).Size(44, 4.5).Radius(99).Background(skelStrong)
					ui.Spacer(c)
					ui.Box(c).Size(13, 13).Shrink(0).Radius(4).Background(cp.dangerSoft).Border(0.85, cp.danger).Center().Children(func() {
						ui.Box(c).Size(5, 5).Radius(99).Border(0.85, cp.danger)
					})
				})

				// 2. 两个独立并排圆角小卡片（左无刻度单线折线 + 右平滑进度条）
				ui.Row(c).Height(32).Shrink(0).Gap(4).AlignItems(ui.Stretch).Children(func() {
					ui.Box(c).Grow(1.25).Radius(5).Background(cp.cardElevated).Border(0.7, cp.border).Padding(3, 4).
						Draw(func(pt *ui.Painter, r ui.Rect) {
							drawMiniSparkline(pt, r, cp.accent, cp.border, false)
						})
					ui.Column(c).Grow(1).Radius(5).Background(cp.cardElevated).Border(0.7, cp.border).
						Padding(4.5, 5).Justify(ui.SpaceBetween).Children(func() {
						ui.Box(c).Size(17, 4.5).Radius(99).Background(cp.accentSoft)
						ui.Box(c).Height(4).Radius(99).Background(cp.border).Clip().Children(func() {
							ui.Box(c).WidthPercent(48).Height(4).Radius(99).Background(cp.accent)
						})
						ui.Box(c).Size(26, 2.5).Radius(99).Background(skelMuted)
					})
				})

				// 3. 底部三块柔和扁平色块 Bento 卡片
				ui.Row(c).Height(19).Shrink(0).Gap(4).Children(func() {
					ui.Column(c).Grow(1).Radius(4.5).Background(cp.accentSoft).Border(0.75, cp.borderStrong).
						Center().Gap(3).Children(func() {
						ui.Box(c).Size(18, 3).Radius(99).Background(cp.accent.Alpha(0.85))
						ui.Box(c).Size(14, 2).Radius(99).Background(cp.accent.Alpha(0.45))
					})
					ui.Column(c).Grow(1).Radius(4.5).Background(cp.cardElevated).Border(0.75, cp.border).
						Center().Gap(3).Children(func() {
						ui.Box(c).Size(16, 3).Radius(99).Background(skelMuted)
						ui.Box(c).Size(12, 2).Radius(99).Background(skelMuted)
					})
					ui.Column(c).Grow(1).Radius(4.5).Background(cp.successSoft).Border(0.75, cp.success.Alpha(0.45)).
						Center().Gap(3).Children(func() {
						ui.Box(c).Size(18, 3).Radius(99).Background(cp.success.Alpha(0.85))
						ui.Box(c).Size(14, 2).Radius(99).Background(cp.success.Alpha(0.45))
					})
				})
			})
		})
	})
}

// drawMiniSparkline 在微缩风格卡片内绘制示意波形曲线（示波网格态与简约态）。
func drawMiniSparkline(pt *ui.Painter, r ui.Rect, lineCol, gridCol ui.Color, oscilloscope bool) {
	if r.W <= 6 || r.H <= 6 {
		return
	}
	plot := ui.Rect{X: r.X + 2, Y: r.Y + 3, W: r.W - 4, H: r.H - 6}
	if oscilloscope {
		pt.Line(plot.X, plot.Y+plot.H*0.5, plot.X+plot.W, plot.Y+plot.H*0.5, 0.55, gridCol.Alpha(0.75))
		pt.Line(plot.X, plot.Y+plot.H, plot.X+plot.W, plot.Y+plot.H, 0.65, gridCol)
	} else {
		pt.Line(plot.X, plot.Y+plot.H, plot.X+plot.W, plot.Y+plot.H, 0.55, gridCol)
	}
	xs := []float32{0.0, 0.2, 0.4, 0.6, 0.8, 1.0}
	ys := []float32{0.20, 0.36, 0.58, 0.84, 0.68, 0.78}
	if area := chart.Area(plot, xs, nil, ys, chart.CurveMonotone); area != nil {
		pt.FillPathGradient(area, ui.LinearGradient{
			From:  lineCol.Alpha(0.24),
			To:    lineCol.Alpha(0.02),
			Angle: 180,
		})
	}
	if line := chart.Line(plot, xs, ys, chart.CurveMonotone); line != nil {
		pt.StrokePath(line, 1.3, lineCol)
	}
	if oscilloscope {
		endX := plot.X + plot.W
		endY := plot.Y + plot.H*(1-ys[len(ys)-1])
		pt.Fill(ui.Rect{X: endX - 3, Y: endY - 3, W: 6, H: 6}, lineCol.Alpha(0.26), 99)
		pt.Fill(ui.Rect{X: endX - 1.7, Y: endY - 1.7, W: 3.4, H: 3.4}, lineCol, 99)
	}
}

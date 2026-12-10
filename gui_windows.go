//go:build windows

// Yerel pencere: WebView ya da ek program yok. Her şey Windows'un kendi çizim işlevleriyle (GDI) çizilir,
// yazı kutuları Windows'un EDIT denetimleridir. Böylece LocalDNS'in toplam belleği motorla birlikte ~15 MB
// civarında kalır. Pencere gizliyken (tepside) hiçbir şey çizilmez, zamanlayıcı durur ve boş bellek
// Windows'a geri verilir.
package main

import (
	"fmt"
	"runtime"
	"runtime/debug"
	"strings"
	"sync"
	"syscall"
	"time"
	"unsafe"

	"golang.org/x/sys/windows"
)

var (
	gdi32   = windows.NewLazySystemDLL("gdi32.dll")
	dwmapi  = windows.NewLazySystemDLL("dwmapi.dll")
	uxtheme = windows.NewLazySystemDLL("uxtheme.dll")
	psapi   = windows.NewLazySystemDLL("psapi.dll")

	pRegisterClassExW    = user32.NewProc("RegisterClassExW")
	pCreateWindowExW     = user32.NewProc("CreateWindowExW")
	pGetMessageW         = user32.NewProc("GetMessageW")
	pTranslateMessage    = user32.NewProc("TranslateMessage")
	pDispatchMessageW    = user32.NewProc("DispatchMessageW")
	pBeginPaint          = user32.NewProc("BeginPaint")
	pEndPaint            = user32.NewProc("EndPaint")
	pInvalidateRect      = user32.NewProc("InvalidateRect")
	pGetClientRect       = user32.NewProc("GetClientRect")
	pSetTimer            = user32.NewProc("SetTimer")
	pKillTimer           = user32.NewProc("KillTimer")
	pLoadCursorW         = user32.NewProc("LoadCursorW")
	pSetCursor           = user32.NewProc("SetCursor")
	pTrackMouseEvent     = user32.NewProc("TrackMouseEvent")
	pSetWindowPos        = user32.NewProc("SetWindowPos")
	pSendMessageW        = user32.NewProc("SendMessageW")
	pSetWindowTextW      = user32.NewProc("SetWindowTextW")
	pGetWindowTextW      = user32.NewProc("GetWindowTextW")
	pGetWindowTextLength = user32.NewProc("GetWindowTextLengthW")
	pAdjustWindowRectEx  = user32.NewProc("AdjustWindowRectEx")
	pIsWindowVisible     = user32.NewProc("IsWindowVisible")
	pSetFocus            = user32.NewProc("SetFocus")
	pDestroyWindow       = user32.NewProc("DestroyWindow")
	pDrawTextW           = user32.NewProc("DrawTextW")
	pFillRect            = user32.NewProc("FillRect")
	pGetScrollInfo       = user32.NewProc("GetScrollInfo")
	pIsIconic            = user32.NewProc("IsIconic")
	pScreenToClient      = user32.NewProc("ScreenToClient")
	pGetTextExtent       = gdi32.NewProc("GetTextExtentPoint32W")

	pCreateCompatibleDC     = gdi32.NewProc("CreateCompatibleDC")
	pCreateCompatibleBitmap = gdi32.NewProc("CreateCompatibleBitmap")
	pSelectObject           = gdi32.NewProc("SelectObject")
	pDeleteObject           = gdi32.NewProc("DeleteObject")
	pDeleteDC               = gdi32.NewProc("DeleteDC")
	pBitBlt                 = gdi32.NewProc("BitBlt")
	pCreateSolidBrush       = gdi32.NewProc("CreateSolidBrush")
	pCreatePen              = gdi32.NewProc("CreatePen")
	pRoundRect              = gdi32.NewProc("RoundRect")
	pEllipse                = gdi32.NewProc("Ellipse")
	pSetBkMode              = gdi32.NewProc("SetBkMode")
	pSetTextColor           = gdi32.NewProc("SetTextColor")
	pSetBkColor             = gdi32.NewProc("SetBkColor")
	pCreateFontW            = gdi32.NewProc("CreateFontW")
	pGetStockObject         = gdi32.NewProc("GetStockObject")
	pMoveToEx               = gdi32.NewProc("MoveToEx")
	pLineTo                 = gdi32.NewProc("LineTo")
	pIntersectClipRect      = gdi32.NewProc("IntersectClipRect")
	pSelectClipRgn          = gdi32.NewProc("SelectClipRgn")

	pDwmSetWindowAttribute = dwmapi.NewProc("DwmSetWindowAttribute")
	pSetWindowTheme        = uxtheme.NewProc("SetWindowTheme")
	pEmptyWorkingSet       = psapi.NewProc("EmptyWorkingSet")
	pGetCurrentProcess     = kernel32.NewProc("GetCurrentProcess")
)

const (
	wmCreate       = 0x0001
	wmDestroy      = 0x0002
	wmSize         = 0x0005
	wmPaint        = 0x000F
	wmEraseBkgnd   = 0x0014
	wmSetCursor    = 0x0020
	wmTimer        = 0x0113
	wmCommand      = 0x0111
	wmMouseMove    = 0x0200
	wmLButtonDown  = 0x0201
	wmMouseWheel   = 0x020A
	wmMouseLeave   = 0x02A3
	wmKeyDown      = 0x0100
	wmChar         = 0x0102
	wmCtlColorEdit = 0x0133
	wmCtlColorStat = 0x0138
	wmSetFont      = 0x0030
	wmShowWindow   = 0x0018
	wmApp          = 0x8000
	wmCall         = wmApp + 1 // başka iş parçacığından gelen işi çalıştır
	wmQuitApp      = wmApp + 2

	wsOverlapped  = 0x00000000
	wsCaption     = 0x00C00000
	wsSysMenu     = 0x00080000
	wsMinimizeBox = 0x00020000
	wsChild       = 0x40000000
	wsVisible     = 0x10000000
	wsClipChild   = 0x02000000
	wsVScroll     = 0x00200000
	wsTabStop     = 0x00010000

	esAutoHScroll = 0x0080
	esMultiline   = 0x0004
	esReadOnly    = 0x0800
	esAutoVScroll = 0x0040

	emSetSel       = 0x00B1
	emScrollCaret  = 0x00B7
	emSetCueBanner = 0x1501
	emSetMargins   = 0x00D3
	emGetLineCount = 0x00BA
	emLineScroll   = 0x00B6

	swpNoZOrder   = 0x0004
	swpNoActivate = 0x0010
	swpNoCopyBits = 0x0100
	swpShowWindow = 0x0040
	swpHideWindow = 0x0080

	dtLeft       = 0x0000
	dtCenter     = 0x0001
	dtRight      = 0x0002
	dtVCenter    = 0x0004
	dtSingleLine = 0x0020
	dtWordBreak  = 0x0010
	dtCalcRect   = 0x0400
	dtNoPrefix   = 0x0800
	dtEndEllips  = 0x8000

	timerPoll = 1
	timerTray = 2
)

// Renkler (COLORREF: 0x00BBGGRR)
func rgb(r, g, b uint32) uint32 { return r | g<<8 | b<<16 }

var (
	cBg     = rgb(0x14, 0x17, 0x1c)
	cCard   = rgb(0x1d, 0x21, 0x27)
	cCard2  = rgb(0x23, 0x28, 0x2f)
	cLine   = rgb(0x2a, 0x2f, 0x37)
	cLine2  = rgb(0x3a, 0x41, 0x4c)
	cFg     = rgb(0xe6, 0xe9, 0xee)
	cMut    = rgb(0x8b, 0x93, 0x9f)
	cDim    = rgb(0x55, 0x5c, 0x66)
	cAc     = rgb(0x2d, 0xd4, 0xbf)
	cAcInk  = rgb(0x0f, 0x2f, 0x2b)
	cAcSoft = rgb(0x1e, 0x3a, 0x3b)
	cAcHalo = rgb(0x1b, 0x33, 0x34)
	cWarn   = rgb(0xf5, 0xb0, 0x41)
	cErr    = rgb(0xf2, 0x6d, 0x6d)
	cEdit   = rgb(0x12, 0x15, 0x19)
)

type rect struct{ L, T, R, B int32 }

type hit struct {
	r  rect
	id string
	on bool // tıklanabilir mi
	fn func()
}

// snap: pencerenin gösterdiği her şey, tek seferde toplanır
type snap struct {
	State, Mode, Msg                      string
	ZapretState, ZapretMsg, ZapretVersion string
	ZapretOn                              bool
	Since                                 int64
	Profile                               int
	AV                                    bool
	RunFor                                int64
	Total, Tunnels, Failures              int64
	Errors                                int64
	PacFetches, BrowserConns              int64
	Blocked                               []string
	DNS                                   dnsInfo
	Log                                   []string
	ShowReq                               int64
}

func collect() snap {
	e := eng.snapshot()
	s := snap{State: e.State, Mode: e.Mode, Msg: e.Msg, ZapretState: e.ZapretState, ZapretMsg: e.ZapretMsg,
		ZapretVersion: e.ZapretVersion, ZapretOn: e.ZapretOn, Since: e.Since}
	s.Profile = zapretProfile()
	s.AV = s.ZapretState == "hata" && strings.HasPrefix(s.ZapretMsg, avPrefix)
	if s.Since > 0 {
		s.RunFor = nowUnix() - s.Since
	}
	s.Total, s.Tunnels, s.Failures, s.Errors = stats.total.Load(), stats.tunnels.Load(), stats.failures.Load(), stats.errors.Load()
	s.PacFetches, s.BrowserConns = pacFetches.Load(), browserConns.Load()
	if s.State == "açık" && s.Mode == "web" {
		s.Blocked = blockedNames()
	}
	s.DNS = dnsStatus()
	s.Log = recentLog(150)
	s.ShowReq = showReq.Load()
	return s
}

type gui struct {
	hwnd, page  uintptr
	dpi         float64
	tab         int
	scroll      [3]int32
	contentH    int32
	hits, phits []hit
	hover       string
	press       string
	s           snap
	sel         string
	upd         updInfo
	updChecking bool
	site        *siteReport
	siteMsg     string
	siteBusy    bool
	fixBusy     bool
	eDoH, eSite uintptr
	eLog        uintptr
	lastLog     string
	editRects   map[uintptr]rect
	fonts       map[string]uintptr
	brushes     map[uint32]uintptr
	pens        map[[2]uint32]uintptr
	buf         map[uintptr][3]uintptr // pencere -> (dc, bitmap, eski bitmap)
	bufSize     map[uintptr][2]int32
	visible     bool
	polling     uint32
	lastShow    int64
	calls       chan func()
	mu          sync.Mutex
	tracking    map[uintptr]bool
	arrow, hand uintptr
	edBrush     uintptr
	logBrush    uintptr
	oldEdit     map[uintptr]uintptr
}

var theGUI *gui

func (g *gui) px(v float64) int32 { return int32(v*g.dpi/96 + 0.5) }

// do: başka bir iş parçacığından pencereye iş gönderir (pencere iş parçacığında çalışır)
func (g *gui) do(fn func()) {
	select {
	case g.calls <- fn:
		pPostMessageW.Call(g.hwnd, wmCall, 0, 0)
	default: // kuyruk doluysa yine de sıraya koy (kaybolmasın)
		go func() { g.calls <- fn; pPostMessageW.Call(g.hwnd, wmCall, 0, 0) }()
	}
}

func (g *gui) redraw() {
	pInvalidateRect.Call(g.hwnd, 0, 0)
	pInvalidateRect.Call(g.page, 0, 0)
}

// ---- GDI yardımcıları ----

func (g *gui) brush(c uint32) uintptr {
	if b, ok := g.brushes[c]; ok {
		return b
	}
	b, _, _ := pCreateSolidBrush.Call(uintptr(c))
	g.brushes[c] = b
	return b
}

func (g *gui) pen(c uint32, w uint32) uintptr {
	k := [2]uint32{c, w}
	if p, ok := g.pens[k]; ok {
		return p
	}
	p, _, _ := pCreatePen.Call(0, uintptr(w), uintptr(c))
	g.pens[k] = p
	return p
}

func (g *gui) font(name string, size float64, bold bool) uintptr {
	k := fmt.Sprintf("%s/%v/%v", name, size, bold)
	if f, ok := g.fonts[k]; ok {
		return f
	}
	w := 400
	if bold {
		w = 600
	}
	n, _ := windows.UTF16PtrFromString(name)
	h := -int32(size*g.dpi/96 + 0.5)
	f, _, _ := pCreateFontW.Call(uintptr(h), 0, 0, 0, uintptr(w), 0, 0, 0, 1 /*DEFAULT_CHARSET*/, 0, 0,
		5 /*CLEARTYPE_QUALITY*/, 0, uintptr(unsafe.Pointer(n)))
	g.fonts[k] = f
	return f
}

func (g *gui) ui(size float64, bold bool) uintptr { return g.font("Segoe UI", size, bold) }
func (g *gui) icon(size float64) uintptr          { return g.font("Segoe MDL2 Assets", size, false) }

type canvas struct {
	g     *gui
	dc    uintptr
	hits  *[]hit
	dy    int32 // kaydırma
	w     int32
	clipT int32
}

func (c *canvas) round(x, y, w, h, r int32, fill, border uint32) {
	g := c.g
	pSelectObject.Call(c.dc, g.brush(fill))
	if border == fill {
		pSelectObject.Call(c.dc, g.pen(fill, 1))
	} else {
		pSelectObject.Call(c.dc, g.pen(border, 1))
	}
	pRoundRect.Call(c.dc, uintptr(x), uintptr(y), uintptr(x+w), uintptr(y+h), uintptr(r), uintptr(r))
}

func (c *canvas) circle(x, y, d int32, fill, border uint32, bw uint32) {
	pSelectObject.Call(c.dc, c.g.brush(fill))
	pSelectObject.Call(c.dc, c.g.pen(border, bw))
	pEllipse.Call(c.dc, uintptr(x), uintptr(y), uintptr(x+d), uintptr(y+d))
}

func (c *canvas) line(x1, y1, x2, y2 int32, col uint32, w uint32) {
	pSelectObject.Call(c.dc, c.g.pen(col, w))
	pMoveToEx.Call(c.dc, uintptr(x1), uintptr(y1), 0)
	pLineTo.Call(c.dc, uintptr(x2), uintptr(y2))
}

func (c *canvas) fill(r rect, col uint32) {
	pFillRect.Call(c.dc, uintptr(unsafe.Pointer(&r)), c.g.brush(col))
}

// text: yazar ve yüksekliğini döndürür
func (c *canvas) text(s string, x, y, w, h int32, f uintptr, col uint32, flags uint32) int32 {
	if s == "" {
		return 0
	}
	u, _ := syscall.UTF16FromString(s)
	pSelectObject.Call(c.dc, f)
	pSetTextColor.Call(c.dc, uintptr(col))
	r := rect{x, y, x + w, y + h}
	ret, _, _ := pDrawTextW.Call(c.dc, uintptr(unsafe.Pointer(&u[0])), uintptr(len(u)-1), uintptr(unsafe.Pointer(&r)), uintptr(flags|dtNoPrefix))
	return int32(ret)
}

// textW: tek satırlık yazının genişliği
func (c *canvas) textW(s string, f uintptr) int32 {
	u, _ := syscall.UTF16FromString(s)
	pSelectObject.Call(c.dc, f)
	var sz struct{ W, H int32 }
	pGetTextExtent.Call(c.dc, uintptr(unsafe.Pointer(&u[0])), uintptr(len(u)-1), uintptr(unsafe.Pointer(&sz)))
	return sz.W
}

// measure: çok satırlı yazının yüksekliği
func (c *canvas) measure(s string, w int32, f uintptr) int32 {
	if s == "" {
		return 0
	}
	u, _ := syscall.UTF16FromString(s)
	pSelectObject.Call(c.dc, f)
	r := rect{0, 0, w, 0}
	pDrawTextW.Call(c.dc, uintptr(unsafe.Pointer(&u[0])), uintptr(len(u)-1), uintptr(unsafe.Pointer(&r)), dtWordBreak|dtCalcRect|dtNoPrefix)
	return r.B
}

// para: kelime kaydırmalı paragraf; yüksekliğini döndürür
func (c *canvas) para(s string, x, y, w int32, f uintptr, col uint32) int32 {
	h := c.measure(s, w, f)
	c.text(s, x, y, w, h+2, f, col, dtWordBreak)
	return h
}

func (c *canvas) addHit(x, y, w, h int32, id string, on bool, fn func()) {
	*c.hits = append(*c.hits, hit{rect{x, y, x + w, y + h}, id, on, fn})
}

// button: yuvarlak köşeli düğme
func (c *canvas) button(id, label string, x, y, w, h int32, primary, on bool, fn func()) {
	g := c.g
	hov := g.hover == id && on
	fill, border, ink := cCard2, cLine, cFg
	if primary {
		fill, border, ink = cAc, cAc, cAcInk
		if hov {
			fill, border = rgb(0x4f, 0xe0, 0xcd), rgb(0x4f, 0xe0, 0xcd)
		}
	} else if hov {
		border = cAc
	}
	if !on {
		ink = cDim
		if primary {
			fill, border, ink = cAcSoft, cAcSoft, cMut
		}
	}
	c.round(x, y, w, h, g.px(10), fill, border)
	c.text(label, x, y, w, h, g.ui(13, true), ink, dtCenter|dtVCenter|dtSingleLine|dtEndEllips)
	c.addHit(x, y, w, h, id, on, fn)
}

// ---- Pencere ----

type wndClassEx struct {
	Size, Style                        uint32
	WndProc                            uintptr
	ClsExtra, WndExtra                 int32
	Instance, Icon, Cursor, Background uintptr
	MenuName, ClassName                *uint16
	IconSm                             uintptr
}

type paintStruct struct {
	Hdc       uintptr
	Erase     int32
	Rc        rect
	Restore   int32
	IncUpdate int32
	Reserved  [32]byte
}

const guiClass = "LocalDNSWindow"

func newEdit(parent uintptr, style uintptr, cue string, f uintptr) uintptr {
	cls, _ := windows.UTF16PtrFromString("EDIT")
	h, _, _ := pCreateWindowExW.Call(0, uintptr(unsafe.Pointer(cls)), 0, wsChild|wsTabStop|style, 0, 0, 10, 10, parent, 0, 0, 0)
	pSendMessageW.Call(h, wmSetFont, f, 1)
	if cue != "" {
		u, _ := windows.UTF16PtrFromString(cue)
		pSendMessageW.Call(h, emSetCueBanner, 1, uintptr(unsafe.Pointer(u)))
	}
	return h
}

func editText(h uintptr) string {
	n, _, _ := pGetWindowTextLength.Call(h)
	buf := make([]uint16, n+1)
	pGetWindowTextW.Call(h, uintptr(unsafe.Pointer(&buf[0])), n+1)
	return strings.TrimSpace(windows.UTF16ToString(buf))
}

func setText(h uintptr, s string) {
	u, _ := windows.UTF16PtrFromString(s)
	pSetWindowTextW.Call(h, uintptr(unsafe.Pointer(u)))
}

func nowUnix() int64 { return time.Now().Unix() }

// runGUI: pencereyi açar ve Çıkış seçilene kadar döner
func runGUI() {
	runtime.LockOSThread()
	g := &gui{dpi: float64(systemDPI()), fonts: map[string]uintptr{}, brushes: map[uint32]uintptr{}, pens: map[[2]uint32]uintptr{},
		buf: map[uintptr][3]uintptr{}, bufSize: map[uintptr][2]int32{}, calls: make(chan func(), 64), tracking: map[uintptr]bool{},
		editRects: map[uintptr]rect{}, oldEdit: map[uintptr]uintptr{}}
	theGUI = g
	g.s = collect()
	g.sel = g.s.Mode
	g.upd = checkUpdate(false)
	g.lastShow = g.s.ShowReq

	var hinst windows.Handle
	_ = windows.GetModuleHandleEx(0, nil, &hinst)
	g.arrow, _, _ = pLoadCursorW.Call(0, 32512)
	g.hand, _, _ = pLoadCursorW.Call(0, 32649)
	icon, _, _ := pLoadImageW.Call(uintptr(hinst), 1, 1, 0, 0, 0x40 /*LR_DEFAULTSIZE*/)
	proc := windows.NewCallback(guiProc)
	cls, _ := windows.UTF16PtrFromString(guiClass)
	wc := wndClassEx{WndProc: proc, Instance: uintptr(hinst), Icon: icon, IconSm: icon, ClassName: cls}
	wc.Size = uint32(unsafe.Sizeof(wc))
	pRegisterClassExW.Call(uintptr(unsafe.Pointer(&wc)))
	pcls, _ := windows.UTF16PtrFromString("LocalDNSPage")
	wp := wndClassEx{WndProc: proc, Instance: uintptr(hinst), ClassName: pcls}
	wp.Size = uint32(unsafe.Sizeof(wp))
	pRegisterClassExW.Call(uintptr(unsafe.Pointer(&wp)))

	style := uintptr(wsOverlapped | wsCaption | wsSysMenu | wsMinimizeBox | wsClipChild)
	r := rect{0, 0, g.px(380), g.px(720)}
	pAdjustWindowRectEx.Call(uintptr(unsafe.Pointer(&r)), style, 0, 0)
	w, h := r.R-r.L, r.B-r.T
	sw, _, _ := pGetSystemMetrics.Call(0)
	sh, _, _ := pGetSystemMetrics.Call(1)
	x, y := (int32(sw)-w)/2, (int32(sh)-h)/2
	title, _ := windows.UTF16PtrFromString("LocalDNS")
	g.hwnd, _, _ = pCreateWindowExW.Call(0, uintptr(unsafe.Pointer(cls)), uintptr(unsafe.Pointer(title)), style,
		uintptr(x), uintptr(y), uintptr(w), uintptr(h), 0, 0, uintptr(hinst), 0)
	if g.hwnd == 0 {
		msgBox("LocalDNS penceresi açılamadı.", true)
		return
	}
	dark := int32(1)
	pDwmSetWindowAttribute.Call(g.hwnd, 20 /*DWMWA_USE_IMMERSIVE_DARK_MODE*/, uintptr(unsafe.Pointer(&dark)), 4)
	g.page, _, _ = pCreateWindowExW.Call(0, uintptr(unsafe.Pointer(pcls)), 0, wsChild|wsVisible|wsClipChild,
		0, uintptr(g.px(108)), uintptr(g.px(380)), uintptr(g.px(720-108)), g.hwnd, 0, uintptr(hinst), 0)
	g.edBrush = g.brush(cEdit)
	g.logBrush = g.brush(cCard)
	g.eDoH = newEdit(g.page, esAutoHScroll, "https://dns.ornek.com/dns-query", g.ui(13, false))
	g.eSite = newEdit(g.page, esAutoHScroll, "ornek.com", g.ui(13, false))
	g.eLog = newEdit(g.page, esMultiline|esReadOnly|wsVScroll|esAutoVScroll, "", g.font("Consolas", 12, false))
	dm, _ := windows.UTF16PtrFromString("DarkMode_Explorer")
	pSetWindowTheme.Call(g.eLog, uintptr(unsafe.Pointer(dm)), 0)
	m := uintptr(g.px(10))
	pSendMessageW.Call(g.eLog, emSetMargins, 3, m|m<<16)
	editProc := windows.NewCallback(editSubProc)
	for _, e := range []uintptr{g.eDoH, g.eSite} {
		old, _, _ := pSetWindowLongPtrW.Call(e, ^uintptr(3) /*GWLP_WNDPROC*/, editProc)
		g.oldEdit[e] = old
	}
	setText(g.eDoH, g.s.DNS.Custom)

	tr := setupTray(g.hwnd)
	defer tr.remove()
	quitFn = func() { pPostMessageW.Call(g.hwnd, wmQuitApp, 0, 0) }
	pSetTimer.Call(g.hwnd, timerTray, 2000, 0)
	g.show()

	var msg [48]byte
	for {
		r, _, _ := pGetMessageW.Call(uintptr(unsafe.Pointer(&msg[0])), 0, 0, 0)
		if r == 0 || int32(r) == -1 {
			return
		}
		pTranslateMessage.Call(uintptr(unsafe.Pointer(&msg[0])))
		pDispatchMessageW.Call(uintptr(unsafe.Pointer(&msg[0])))
	}
}

func guiShow() {
	if g := theGUI; g != nil {
		g.show()
	}
}

func guiHide() {
	if g := theGUI; g != nil {
		g.hide()
	}
}

func guiQuit() {
	if g := theGUI; g != nil {
		pDestroyWindow.Call(g.hwnd)
	}
	pPostQuitMessage.Call(0)
}

func (g *gui) show() {
	pShowWindow.Call(g.hwnd, swShow)
	pShowWindow.Call(g.hwnd, swRestore)
	pSetForeground.Call(g.hwnd)
	g.visible = true
	g.refresh()
}

// hide: pencere tepsiye iner; çizim tamponları silinir, boş bellek Windows'a verilir
func (g *gui) hide() {
	pShowWindow.Call(g.hwnd, swHide)
	g.visible = false
	g.setPoll(0)
	g.freeBuffers()
	go func() {
		debug.FreeOSMemory()
		p, _, _ := pGetCurrentProcess.Call()
		pEmptyWorkingSet.Call(p)
	}()
}

func (g *gui) freeBuffers() {
	for w, b := range g.buf {
		pSelectObject.Call(b[0], b[2])
		pDeleteObject.Call(b[1])
		pDeleteDC.Call(b[0])
		delete(g.buf, w)
	}
	g.lastLog = ""
	setText(g.eLog, "")
}

func busyState(st string) bool { return st == "başlıyor" || st == "duruyor" || st == "yeniden" }

func (g *gui) setPoll(ms uint32) {
	if ms == g.polling {
		return
	}
	g.polling = ms
	if ms == 0 {
		pKillTimer.Call(g.hwnd, timerPoll)
		return
	}
	pSetTimer.Call(g.hwnd, timerPoll, uintptr(ms), 0)
}

// refresh: durumu yeniden toplar ve çizer (yalnızca pencere görünürken)
func (g *gui) refresh() {
	g.s = collect()
	if busyState(g.s.State) || g.s.State == "açık" {
		g.sel = g.s.Mode
	}
	if g.upd.State == "indiriliyor" || g.upd.State == "yeniden başlatılıyor" {
		g.upd = checkUpdate(false)
	}
	if !g.visible {
		return
	}
	if busyState(g.s.State) || g.upd.State == "indiriliyor" {
		g.setPoll(250)
	} else {
		g.setPoll(1000)
	}
	g.redraw()
}

func guiProc(hwnd, msg, wp, lp uintptr) uintptr {
	g := theGUI
	if g == nil {
		r, _, _ := pDefWindowProcW.Call(hwnd, msg, wp, lp)
		return r
	}
	if hwnd == g.hwnd && theTray != nil {
		if r, ok := theTray.handle(hwnd, msg, wp, lp); ok {
			return r
		}
	}
	switch msg {
	case wmEraseBkgnd:
		return 1
	case wmPaint:
		g.paint(hwnd)
		return 0
	case wmTimer:
		switch wp {
		case timerPoll:
			if iconic, _, _ := pIsIconic.Call(g.hwnd); iconic == 0 {
				g.refresh()
			}
		case timerTray:
			if theTray != nil {
				theTray.setTip(trayTip())
			}
			if n := showReq.Load(); n != g.lastShow { // ikinci kez açılan LocalDNS pencereyi istiyor
				g.lastShow = n
				g.show()
			}
		}
		return 0
	case wmCall:
		for {
			select {
			case fn := <-g.calls:
				fn()
				continue
			default:
			}
			break
		}
		g.refresh()
		return 0
	case wmQuitApp:
		guiQuit()
		return 0
	case wmSetCursor:
		if lp&0xFFFF == 1 /*HTCLIENT*/ {
			if hit := g.hitAt(hwnd); hit != nil && hit.on {
				pSetCursor.Call(g.hand)
			} else {
				pSetCursor.Call(g.arrow)
			}
			return 1
		}
	case wmMouseMove:
		id := ""
		if h := g.hitAt(hwnd); h != nil && h.on {
			id = h.id
		}
		if id != g.hover {
			g.hover = id
			g.redraw()
		}
		if !g.tracking[hwnd] {
			tme := struct {
				Size, Flags uint32
				Hwnd        uintptr
				Hover       uint32
			}{Flags: 2 /*TME_LEAVE*/, Hwnd: hwnd}
			tme.Size = uint32(unsafe.Sizeof(tme))
			pTrackMouseEvent.Call(uintptr(unsafe.Pointer(&tme)))
			g.tracking[hwnd] = true
		}
		return 0
	case wmMouseLeave:
		g.tracking[hwnd] = false
		if g.hover != "" {
			g.hover = ""
			g.redraw()
		}
		return 0
	case wmLButtonDown:
		pSetFocus.Call(g.page)
		if h := g.hitAt(hwnd); h != nil && h.on && h.fn != nil {
			h.fn()
			g.redraw()
		}
		return 0
	case wmMouseWheel:
		if g.tab == 1 {
			d := int32(int16(wp >> 16))
			g.scroll[1] -= d * g.px(60) / 120
			g.clampScroll()
			pInvalidateRect.Call(g.page, 0, 0)
		}
		return 0
	case wmCtlColorEdit, wmCtlColorStat:
		pSetTextColor.Call(wp, uintptr(cFg))
		if lp == g.eLog {
			pSetTextColor.Call(wp, uintptr(rgb(0xc3, 0xca, 0xd4)))
			pSetBkColor.Call(wp, uintptr(cCard))
			return g.logBrush
		}
		pSetBkColor.Call(wp, uintptr(cEdit))
		return g.edBrush
	case wmKeyDown:
		if wp == 0x1B { // Escape
			g.setTab(0)
		}
		return 0
	}
	r, _, _ := pDefWindowProcW.Call(hwnd, msg, wp, lp)
	return r
}

// editSubProc: yazı kutusunda Enter = ilgili düğme
func editSubProc(hwnd, msg, wp, lp uintptr) uintptr {
	g := theGUI
	if msg == wmChar && wp == 13 {
		if hwnd == g.eDoH {
			g.saveDoH()
		} else if hwnd == g.eSite {
			g.runSiteTest()
		}
		g.redraw()
		return 0
	}
	r, _, _ := pCallWindowProcW.Call(g.oldEdit[hwnd], hwnd, msg, wp, lp)
	return r
}

func (g *gui) hitAt(hwnd uintptr) *hit {
	var pt struct{ X, Y int32 }
	pGetCursorPos.Call(uintptr(unsafe.Pointer(&pt)))
	pScreenToClient.Call(hwnd, uintptr(unsafe.Pointer(&pt)))
	list := g.hits
	if hwnd == g.page {
		list = g.phits
	}
	for i := len(list) - 1; i >= 0; i-- {
		r := list[i].r
		if pt.X >= r.L && pt.X < r.R && pt.Y >= r.T && pt.Y < r.B {
			return &list[i]
		}
	}
	return nil
}

func (g *gui) setTab(t int) {
	if g.tab == t {
		return
	}
	g.tab = t
	g.hover = ""
	pSetFocus.Call(g.page)
	g.redraw()
}

func (g *gui) clampScroll() {
	var cr rect
	pGetClientRect.Call(g.page, uintptr(unsafe.Pointer(&cr)))
	max := g.contentH - cr.B
	if max < 0 {
		max = 0
	}
	if g.scroll[1] > max {
		g.scroll[1] = max
	}
	if g.scroll[1] < 0 {
		g.scroll[1] = 0
	}
}

// paint: çift tamponla çizer (titreme olmaz)
func (g *gui) paint(hwnd uintptr) {
	var ps paintStruct
	hdc, _, _ := pBeginPaint.Call(hwnd, uintptr(unsafe.Pointer(&ps)))
	defer pEndPaint.Call(hwnd, uintptr(unsafe.Pointer(&ps)))
	var cr rect
	pGetClientRect.Call(hwnd, uintptr(unsafe.Pointer(&cr)))
	if cr.R <= 0 || cr.B <= 0 {
		return
	}
	b, ok := g.buf[hwnd]
	if sz := g.bufSize[hwnd]; !ok || sz != [2]int32{cr.R, cr.B} {
		if ok {
			pSelectObject.Call(b[0], b[2])
			pDeleteObject.Call(b[1])
			pDeleteDC.Call(b[0])
		}
		dc, _, _ := pCreateCompatibleDC.Call(hdc)
		bm, _, _ := pCreateCompatibleBitmap.Call(hdc, uintptr(cr.R), uintptr(cr.B))
		old, _, _ := pSelectObject.Call(dc, bm)
		b = [3]uintptr{dc, bm, old}
		g.buf[hwnd], g.bufSize[hwnd] = b, [2]int32{cr.R, cr.B}
	}
	dc := b[0]
	pSetBkMode.Call(dc, 1 /*TRANSPARENT*/)
	c := &canvas{g: g, dc: dc, w: cr.R}
	c.fill(cr, cBg)
	if hwnd == g.hwnd {
		g.hits = g.hits[:0]
		c.hits = &g.hits
		g.paintHeader(c)
	} else {
		g.phits = g.phits[:0]
		c.hits = &g.phits
		g.paintPage(c, cr)
	}
	pBitBlt.Call(hdc, 0, 0, uintptr(cr.R), uintptr(cr.B), dc, 0, 0, 0x00CC0020 /*SRCCOPY*/)
}

func (g *gui) paintHeader(c *canvas) {
	p := g.px
	// logo: turkuaz kare içinde düğüm simgesi
	lx, ly, ls := p(16), p(16), p(30)
	c.round(lx, ly, ls, ls, p(8), cAc, cAc)
	cx, cy := lx+ls/2, ly+ls/2
	pw := uint32(p(2))
	c.line(cx-p(7), cy-p(6), cx, cy, cAcInk, pw)
	c.line(cx+p(7), cy-p(6), cx, cy, cAcInk, pw)
	c.line(cx, cy, cx, cy+p(8), cAcInk, pw)
	for _, d := range [][3]int32{{0, 0, 6}, {-7, -6, 4}, {7, -6, 4}, {0, 8, 4}} {
		r := p(float64(d[2]))
		c.circle(cx+p(float64(d[0]))-r/2, cy+p(float64(d[1]))-r/2, r, cAc, cAcInk, pw)
	}
	c.text("LocalDNS", p(56), ly, p(200), ls, g.ui(16, true), cFg, dtVCenter|dtSingleLine)
	// Çıkış
	qx := p(380 - 16 - 32)
	if g.hover == "quit" {
		c.round(qx, ly-p(1), p(32), p(32), p(8), cCard, cCard)
	}
	qc := cMut
	if g.hover == "quit" {
		qc = cErr
	}
	c.text("", qx, ly-p(1), p(32), p(32), g.icon(15), qc, dtCenter|dtVCenter|dtSingleLine)
	c.addHit(qx, ly-p(1), p(32), p(32), "quit", true, func() {
		if askYesNo("LocalDNS tamamen kapatılsın mı?\n\nBağlantı kesilir ve DNS/proxy ayarları geri alınır.") {
			guiQuit()
		}
	})
	// Sekmeler
	tx, ty, tw, th := p(16), p(60), p(348), p(38)
	c.round(tx, ty, tw, th, p(12), cCard, cCard)
	names := []string{"Ana sayfa", "Ayarlar", "Loglar"}
	bw := (tw - p(8)) / 3
	for i, n := range names {
		bx := tx + p(4) + int32(i)*bw
		id := fmt.Sprintf("tab%d", i)
		col := cMut
		if i == g.tab {
			c.round(bx, ty+p(4), bw, th-p(8), p(9), cCard2, cLine)
			col = cFg
		} else if g.hover == id {
			col = cFg
		}
		c.text(n, bx, ty+p(4), bw, th-p(8), g.ui(13, true), col, dtCenter|dtVCenter|dtSingleLine)
		if i == 1 && g.upd.Available {
			c.circle(bx+bw/2+p(34), ty+th/2-p(3), p(7), cAc, cAc, 1)
		}
		t := i
		c.addHit(bx, ty+p(4), bw, th-p(8), id, true, func() { g.setTab(t) })
	}
}

// placeEdit: yazı kutusunu konumlar (yalnızca yeri değişince taşır)
func (g *gui) placeEdit(e uintptr, r rect, show bool) {
	old, had := g.editRects[e]
	if show && had && old == r {
		return
	}
	if !show {
		if had {
			pSetWindowPos.Call(e, 0, 0, 0, 0, 0, swpHideWindow|swpNoZOrder|swpNoActivate)
			delete(g.editRects, e)
		}
		return
	}
	g.editRects[e] = r
	pSetWindowPos.Call(e, 0, uintptr(r.L), uintptr(r.T), uintptr(r.R-r.L), uintptr(r.B-r.T), swpNoZOrder|swpNoActivate|swpNoCopyBits|swpShowWindow)
}

func (g *gui) paintPage(c *canvas, cr rect) {
	switch g.tab {
	case 0:
		g.placeEdit(g.eDoH, rect{}, false)
		g.placeEdit(g.eSite, rect{}, false)
		g.placeEdit(g.eLog, rect{}, false)
		g.paintHome(c)
	case 1:
		g.placeEdit(g.eLog, rect{}, false)
		c.dy = g.scroll[1]
		h := g.paintSettings(c)
		g.contentH = h
		if h > cr.B { // kaydırma çubuğu
			track := cr.B - g.px(8)
			th := track * cr.B / h
			ty := g.px(4) + (track-th)*g.scroll[1]/(h-cr.B)
			c.round(cr.R-g.px(6), ty, g.px(4), th, g.px(4), cLine2, cLine2)
		}
		if g.scroll[1] > 0 && g.scroll[1] > h-cr.B {
			g.clampScroll()
			pInvalidateRect.Call(g.page, 0, 0)
		}
	case 2:
		g.placeEdit(g.eDoH, rect{}, false)
		g.placeEdit(g.eSite, rect{}, false)
		g.paintLogs(c, cr)
	}
}

func stateTitle(st string) string {
	switch st {
	case "açık":
		return "Bağlı"
	case "başlıyor":
		return "Bağlanıyor…"
	case "duruyor":
		return "Kesiliyor…"
	case "yeniden":
		return "İzin bekleniyor"
	case "hata":
		return "Hata"
	}
	return "Kapalı"
}

var modeDesc = map[string]string{
	"discord": "Yalnızca Discord adresleri yönlendirilir (ses dahil). Diğer siteler ve uygulamalar normal DNS'i kullanır. Yönetici izni ister.",
	"web":     "Erişim engelli siteler için: adresler güvenli DNS'ten çözülür, engelli siteler kendiliğinden algılanıp Discord modundaki gibi tünelden açılır. Yönetici izni ister.",
}

type tileVal struct {
	label, main, extra string
	col                uint32
	wide               bool
}

func (g *gui) tiles(s snap) []tileVal {
	var out []tileVal
	if s.State != "açık" {
		return nil
	}
	if s.Mode == "discord" {
		out = append(out, tileVal{label: "Ses sunucusu", main: "Doğrudan", extra: "güvenli DNS", col: cAc})
		z := tileVal{label: "UDP ses aşması"}
		switch s.ZapretState {
		case "açık":
			z.main, z.extra, z.col = "Açık", fmt.Sprintf("Yöntem %d", s.Profile), cAc
		case "indiriliyor":
			z.main, z.col = orStr(s.ZapretMsg, "İndiriliyor…"), cWarn
		case "hata":
			z.main, z.col = "Hata", cErr
			if s.AV {
				z.extra = "Antivirüs engelledi"
			} else {
				z.extra = s.ZapretMsg
			}
		default:
			z.main, z.col = "Kapalı", cMut
			if !s.ZapretOn {
				z.extra = "ayarlardan aç"
			}
		}
		out = append(out, z)
	} else {
		b := tileVal{label: "Engelli siteler", wide: true}
		if n := len(s.Blocked); n > 0 {
			b.main, b.col = fmt.Sprintf("%d engelli site tünelden açılıyor", n), cAc
			l := s.Blocked
			if len(l) > 4 {
				l = l[:4]
			}
			b.extra = strings.Join(l, ", ")
			if n > 4 {
				b.extra += "…"
			}
		} else {
			b.main, b.col = "Henüz engelli site açılmadı", cMut
		}
		out = append(out, b)
		p := tileVal{label: "Tarayıcı", wide: true}
		switch {
		case s.BrowserConns > 0:
			p.main, p.extra, p.col = "Proxy'yi kullanıyor", fmt.Sprintf("%d bağlantı tünelden geçti", s.BrowserConns), cAc
		case s.PacFetches > 0:
			p.main, p.col = "Proxy ayarını aldı, henüz site açılmadı", cMut
		default:
			p.main, p.extra, p.col = "Tarayıcı proxy ayarını henüz almadı", "Tarayıcıyı tamamen kapatıp yeniden aç; tarayıcının VPN'i kapalı olmalı.", cWarn
		}
		out = append(out, p)
	}
	t := s.RunFor
	up := fmt.Sprintf("%02d:%02d", t/60%60, t%60)
	if t >= 3600 {
		up = fmt.Sprintf("%d sa %d dk", t/3600, t%3600/60)
	}
	out = append(out, tileVal{label: "Çalışma süresi", main: up, col: cFg}, tileVal{label: "DNS sorgusu", main: fmt.Sprint(s.Total), col: cFg})
	return out
}

func orStr(a, b string) string {
	if a != "" {
		return a
	}
	return b
}

func (g *gui) paintHome(c *canvas) {
	p, s := g.px, g.s
	busy := busyState(s.State)
	run := busy || s.State == "açık"
	x, w := p(16), p(348)
	y := p(4)

	// Güç kartı
	tx, tw := x+p(124), w-p(124)-p(16)
	sub := s.Msg
	if sub == "" {
		switch {
		case s.State == "açık" && s.Mode == "web":
			sub = "Web modu etkin. Engelli siteler algılanıp tünelden açılıyor."
		case s.State == "açık":
			sub = "Discord modu etkin. Discord adresleri yönlendiriliyor; diğer her şey normal."
		case s.State == "yeniden":
			sub = modeNames[s.Mode] + " modu için Windows yönetici izni istiyor."
		default:
			sub = modeDesc[g.sel]
		}
	}
	subH := c.measure(sub, tw, g.ui(12.5, false))
	ch := p(36) + subH + p(30) + p(28)
	if ch < p(128) {
		ch = p(128)
	}
	c.round(x, y, w, ch, p(14), cCard, cLine)
	gd := p(92)
	gx, gy := x+p(18), y+(ch-gd)/2
	col, fill, ring := cMut, cCard2, cLine
	switch {
	case s.State == "açık":
		col, fill, ring = cAcInk, cAc, cAc
		c.circle(gx-p(6), gy-p(6), gd+p(12), cAcHalo, cAcHalo, 1)
	case busy:
		col, ring = cWarn, cWarn
	case s.State == "hata":
		col, ring = cErr, cErr
	}
	if g.hover == "go" && !busy && s.State != "açık" {
		ring, col = cLine2, cFg
	}
	c.circle(gx, gy, gd, fill, ring, uint32(p(2)))
	c.text("", gx, gy, gd, gd, g.icon(34), col, dtCenter|dtVCenter|dtSingleLine)
	c.addHit(gx, gy, gd, gd, "go", !busy, func() {
		mode := g.sel
		if g.s.State == "açık" {
			go eng.Stop()
		} else {
			go eng.Start(mode)
		}
		g.setPoll(250)
	})
	tc := cFg
	switch {
	case s.State == "açık":
		tc = cAc
	case busy:
		tc = cWarn
	case s.State == "hata":
		tc = cErr
	}
	ty := y + p(18)
	c.text(stateTitle(s.State), tx, ty, tw, p(30), g.ui(21, true), tc, dtSingleLine|dtVCenter)
	ty += p(32)
	ty += c.para(sub, tx, ty, tw, g.ui(12.5, false), cMut) + p(8)
	gol := "Bağlanmak için tıkla"
	if s.State == "açık" {
		gol = "Kesmek için tıkla"
	} else if busy {
		gol = "Bekleyin…"
	}
	pf := g.ui(11.5, false)
	gw := c.textW(gol, pf) + p(16)
	c.round(tx, ty, gw, p(20), p(6), cCard2, cCard2)
	c.text(gol, tx, ty, gw, p(20), pf, cMut, dtCenter|dtVCenter|dtSingleLine)
	y += ch + p(14)

	// Modlar
	c.text("Mod", x+p(2), y, w, p(18), g.ui(12, true), cMut, dtSingleLine)
	y += p(22)
	mw := (w - p(8)) / 2
	for i, m := range []struct{ id, name, desc, glyph string }{
		{"discord", "Discord", "Sadece Discord, ses dahil", ""},
		{"web", "Web", "Erişim engelli siteler", ""},
	} {
		mx := x + int32(i)*(mw+p(8))
		selm := g.sel == m.id
		id := "mode-" + m.id
		fillc, bord, ink, mut, ic := cCard, cLine, cFg, cMut, cMut
		if selm {
			fillc, bord, ic = cAcSoft, cAc, cAc
		} else if run {
			ink, mut, ic = cDim, cDim, cDim
		} else if g.hover == id {
			bord = cLine2
		}
		c.round(mx, y, mw, p(80), p(14), fillc, bord)
		c.text(m.glyph, mx+p(12), y+p(12), p(24), p(22), g.icon(17), ic, dtSingleLine|dtVCenter)
		c.text(m.name, mx+p(12), y+p(36), mw-p(20), p(18), g.ui(14, true), ink, dtSingleLine)
		c.text(m.desc, mx+p(12), y+p(56), mw-p(20), p(16), g.ui(11.5, false), mut, dtSingleLine|dtEndEllips)
		mid := m.id
		c.addHit(mx, y, mw, p(80), id, !run && !selm, func() { g.sel = mid; eng.setMode(mid) })
	}
	y += p(80) + p(14)

	// Durum
	c.text("Durum", x+p(2), y, w, p(18), g.ui(12, true), cMut, dtSingleLine)
	y += p(22)
	tl := g.tiles(s)
	if len(tl) == 0 {
		c.round(x, y, w, p(48), p(12), cBg, cLine)
		c.text("Bağlanınca durum bilgileri burada görünür.", x, y, w, p(48), g.ui(12.5, false), cMut, dtCenter|dtVCenter|dtSingleLine)
		return
	}
	half := (w - p(8)) / 2
	col2 := int32(0)
	ef := g.ui(11.5, false)
	for _, t := range tl {
		if t.wide {
			if col2 == 1 {
				y += p(68)
				col2 = 0
			}
			th := p(48)
			if t.extra != "" {
				th += c.measure(t.extra, w-p(24), ef) + p(2)
			}
			c.round(x, y, w, th, p(12), cCard, cLine)
			c.text(t.label, x+p(12), y+p(8), w-p(24), p(16), ef, cMut, dtSingleLine)
			c.text(t.main, x+p(12), y+p(24), w-p(24), p(18), g.ui(13.5, true), t.col, dtSingleLine|dtEndEllips)
			if t.extra != "" {
				c.para(t.extra, x+p(12), y+p(44), w-p(24), ef, cMut)
			}
			y += th + p(8)
			continue
		}
		tx := x + col2*(half+p(8))
		c.round(tx, y, half, p(60), p(12), cCard, cLine)
		c.text(t.label, tx+p(12), y+p(8), half-p(24), p(16), ef, cMut, dtSingleLine)
		c.text(t.main, tx+p(12), y+p(24), half-p(24), p(18), g.ui(13.5, true), t.col, dtSingleLine|dtEndEllips)
		if t.extra != "" {
			c.text(t.extra, tx+p(12), y+p(41), half-p(24), p(16), ef, cMut, dtSingleLine|dtEndEllips)
		}
		if col2 == 0 {
			col2 = 1
		} else {
			col2 = 0
			y += p(68)
		}
	}
	if col2 == 1 {
		y += p(68)
	}
	if s.AV && s.Mode == "discord" {
		c.button("zav", "Defender istisnası ekle ve yeniden indir", x, y, w, p(36), false, true, g.excludeAV)
	}
}

func (g *gui) excludeAV() {
	go func() {
		if err := eng.ExcludeZapret(); err != nil {
			g.do(func() { msgBox(err.Error(), true) })
		}
	}()
}

// card: başlıklı kart; içerik çizen işlev yüksekliği döndürür
func (g *gui) card(c *canvas, y int32, draw func(c *canvas, x, y, w int32) int32) int32 {
	p := g.px
	x, w := p(16), p(348)
	// önce ölç: aynı işlevi çizmeden çalıştırmak yerine iki geçiş yapılır (çizim ucuz)
	tmpHits := len(*c.hits)
	h := draw(&canvas{g: g, dc: c.dc, hits: &[]hit{}, dy: c.dy, w: c.w}, x+p(14), y+p(14), w-p(28)) + p(28)
	*c.hits = (*c.hits)[:tmpHits]
	c.round(x, y, w, h, p(14), cCard, cLine)
	draw(c, x+p(14), y+p(14), w-p(28))
	return h
}

func (g *gui) paintSettings(c *canvas) int32 {
	p := g.px
	y := p(4) - c.dy
	start := y
	hf, tf := g.ui(14, true), g.ui(12.5, false)

	// Güncelleme
	y += g.card(c, y, func(c *canvas, x, y, w int32) int32 {
		y0 := y
		u := g.upd
		c.text("Güncelleme", x, y, w, p(20), hf, cFg, dtSingleLine)
		cur := u.Current
		if cur == "dev" {
			cur = "geliştirici sürümü"
		}
		c.text("Kullandığın: "+cur, x, y, w, p(20), g.ui(12, false), cMut, dtSingleLine|dtRight|dtVCenter)
		y += p(26)
		msg, mc := "LocalDNS kendiliğinden hiçbir şey indirmez. Denetleyince yayımlanmış sürümler yenilikleriyle listelenir; istediğini sen seçip kurarsın.", cMut
		switch {
		case u.Error != "":
			msg, mc = u.Error, cErr
		case u.State == "indiriliyor":
			msg, mc = u.Target+" indiriliyor ve doğrulanıyor…", cWarn
		case u.State == "yeniden başlatılıyor":
			msg, mc = u.Target+" kuruldu. LocalDNS kapanıp yeni sürümle açılıyor…", cAc
		case u.State == "hata":
			msg, mc = "Kurulamadı: "+u.StateErr, cErr
		case u.Checked && u.Available:
			msg, mc = "Yeni sürüm var. Aşağıdan istediğin sürümü seçip kurabilirsin.", cAc
		case u.Checked:
			msg = "En son sürümü kullanıyorsun. Aşağıda önceki sürümler de var."
		}
		y += c.para(msg, x, y, w, tf, mc) + p(10)
		lbl := "Güncellemeleri denetle"
		if g.updChecking {
			lbl = "Denetleniyor…"
		}
		c.button("upk", lbl, x, y, w, p(36), false, !g.updChecking, func() {
			g.updChecking = true
			go func() {
				u := checkUpdate(true)
				g.do(func() { g.upd, g.updChecking = u, false })
			}()
		})
		y += p(36)
		busy := u.State == "indiriliyor" || u.State == "yeniden başlatılıyor"
		for _, r := range u.Releases {
			y += p(12)
			c.line(x, y, x+w, y, cLine, 1)
			y += p(10)
			c.text(r.Version, x, y, w, p(20), g.ui(14, true), cFg, dtSingleLine)
			c.text(r.Date, x+c.textW(r.Version, g.ui(14, true))+p(8), y, w, p(20), g.ui(12, false), cMut, dtSingleLine|dtVCenter)
			tag, tc, tb := "Eski", cMut, cCard2
			if r.Current {
				tag = "Kullandığın"
			} else if r.Newer {
				tag, tc, tb = "Yeni", cAc, cAcSoft
			}
			tw := c.textW(tag, g.ui(11, true)) + p(14)
			c.round(x+w-tw, y, tw, p(20), p(6), tb, tb)
			c.text(tag, x+w-tw, y, tw, p(20), g.ui(11, true), tc, dtCenter|dtVCenter|dtSingleLine)
			y += p(24)
			if len(r.Notes) == 0 {
				y += c.para("Değişiklik notu yok.", x, y, w, tf, cMut)
			}
			for _, n := range r.Notes {
				c.text("•", x+p(4), y, p(10), p(18), tf, cMut, dtSingleLine)
				y += c.para(n, x+p(16), y, w-p(16), tf, cMut) + p(2)
			}
			if !r.Current && u.CanApply {
				y += p(8)
				lbl := "Bu sürüme geri dön"
				if r.Newer {
					lbl = "Bu sürümü kur"
				}
				v := r.Version
				c.button("inst-"+v, lbl, x, y, w, p(34), r.Newer, !busy, func() { g.install(v) })
				y += p(34)
			}
		}
		return y - y0
	}) + p(12)

	// DNS
	y += g.card(c, y, func(c *canvas, x, y, w int32) int32 {
		y0 := y
		d := g.s.DNS
		c.text("DNS sunucusu", x, y, w, p(20), hf, cFg, dtSingleLine)
		y += p(24)
		y += c.para("Adres sorguları şifreli (DoH) olarak seçtiğin sunuculara aynı anda sorulur, en hızlı cevap kullanılır. Birden fazla seçebilirsin; biri engellenirse diğeri çalışır.", x, y, w, tf, cMut) + p(10)
		bw := (w - p(6)) / 2
		for i, pr := range d.Providers {
			bx, by := x+int32(i%2)*(bw+p(6)), y+int32(i/2)*p(40)
			on := contains(d.Selected, pr.ID)
			id := "dns-" + pr.ID
			fill, bord, ink := cCard2, cLine, cMut
			if on {
				fill, bord, ink = cAcSoft, cAc, cFg
			} else if g.hover == id {
				bord, ink = cLine2, cFg
			}
			c.round(bx, by, bw, p(34), p(9), fill, bord)
			c.text(pr.Name, bx, by, bw, p(34), g.ui(13, true), ink, dtCenter|dtVCenter|dtSingleLine)
			pid := pr.ID
			c.addHit(bx, by, bw, p(34), id, true, func() { g.toggleDNS(pid) })
		}
		y += int32((len(d.Providers)+1)/2)*p(40) + p(4)
		c.text("Özel DoH adresi (isteğe bağlı)", x, y, w, p(18), g.ui(12, true), cMut, dtSingleLine)
		y += p(22)
		ew := w - p(86)
		c.round(x, y, ew, p(34), p(9), cEdit, cLine)
		g.placeEditIn(c, g.eDoH, x+p(10), y+p(8), ew-p(20), p(20))
		c.button("doh", "Kaydet", x+ew+p(8), y, p(78), p(34), true, true, g.saveDoH)
		y += p(42)
		var parts []string
		for _, u := range d.Upstreams {
			v := "—"
			if u.Ms > 0 {
				v = fmt.Sprintf("%d ms", u.Ms)
			} else if u.Fails > 0 {
				v = "ulaşılamıyor"
			}
			parts = append(parts, u.Name+": "+v)
		}
		st := strings.Join(parts, " · ")
		sc := cMut
		if strings.Contains(st, "ulaşılamıyor") {
			sc = cWarn
		}
		y += c.para(st, x, y, w, g.ui(11.5, false), sc)
		return y - y0
	}) + p(12)

	// zapret
	y += g.card(c, y, func(c *canvas, x, y, w int32) int32 {
		y0 := y
		s := g.s
		c.text("Ses düzeltmesi (zapret)", x, y, w-p(50), p(24), hf, cFg, dtSingleLine|dtVCenter)
		// anahtar
		sx := x + w - p(42)
		fill := rgb(0x36, 0x3c, 0x46)
		kx := sx + p(3)
		if s.ZapretOn {
			fill, kx = cAc, sx+p(21)
		}
		c.round(sx, y, p(42), p(24), p(24), fill, fill)
		kc := rgb(0xcf, 0xd5, 0xde)
		if s.ZapretOn {
			kc = 0xffffff
		}
		c.circle(kx, y+p(3), p(18), kc, kc, 1)
		on := s.ZapretOn
		c.addHit(sx, y, p(42), p(24), "zsw", true, func() { go eng.SetZapretEnabled(!on) })
		y += p(32)
		ver := "Henüz kurulmadı."
		if s.ZapretVersion != "" {
			ver = "Kurulu: " + s.ZapretVersion + "."
		}
		y += c.para("Varsayılan olarak kapalı. Yalnızca Discord modunda, Discord uygulamasında ses hâlâ bağlanmıyorsa aç; sağlayıcın ses paketlerini engelliyorsa gerekir. Bağlanınca resmi zapret sürümü otomatik indirilir ve yalnızca Discord ses portlarına dokunur. "+ver, x, y, w, tf, cMut) + p(10)
		c.text("Yöntem", x, y, w, p(18), g.ui(12, true), cMut, dtSingleLine)
		y += p(22)
		c.round(x, y, w, p(38), p(10), cEdit, cLine)
		sw := (w - p(8)) / 3
		for i, n := range []string{"1 · Standart", "2 · Güçlü", "3 · Alternatif"} {
			bx := x + p(4) + int32(i)*sw
			id := fmt.Sprintf("prof%d", i+1)
			ink := cMut
			if s.Profile == i+1 {
				c.round(bx, y+p(4), sw, p(30), p(7), cAc, cAc)
				ink = cAcInk
			} else if g.hover == id {
				ink = cFg
			}
			c.text(n, bx, y+p(4), sw, p(30), g.ui(12.5, true), ink, dtCenter|dtVCenter|dtSingleLine)
			pr := i + 1
			c.addHit(bx, y+p(4), sw, p(30), id, true, func() { go eng.SetZapretProfile(pr) })
		}
		y += p(46)
		y += c.para("Uygulamada ses hâlâ \"RTC Bağlanıyor\"da kalıyorsa sıradaki yöntemi seç; her seçimden sonra Discord'da ses kanalından çıkıp tekrar gir. Discord'da Ayarlar > Ses ve Görüntü > \"Hizmet Kalitesi Yüksek Paket Önceliği\"ni kapatmak da yardımcı olur.", x, y, w, tf, cMut) + p(10)
		dl := "Şimdi indir"
		if s.ZapretVersion != "" {
			dl = "Yeniden indir"
		}
		downloading := s.ZapretState == "indiriliyor"
		if downloading {
			dl = orStr(s.ZapretMsg, "İndiriliyor…")
		}
		c.button("zupd", dl, x, y, w, p(36), false, !downloading, func() { go eng.UpdateZapret() })
		y += p(36)
		if s.AV {
			y += p(8)
			c.button("zav2", "Defender istisnası ekle ve yeniden indir", x, y, w, p(36), false, true, g.excludeAV)
			y += p(42)
			y += c.para("Windows Defender, zapret'in kullandığı WinDivert sürücüsünü \"HackTool\" diye işaretleyebilir (yanlış alarm). Düğme yalnızca LocalDNS\\zapret klasörünü istisnaya ekler.", x, y, w, g.ui(11.5, false), cMut)
		}
		return y - y0
	}) + p(12)

	// Site testi
	y += g.card(c, y, func(c *canvas, x, y, w int32) int32 {
		y0 := y
		c.text("Site testi", x, y, w, p(20), hf, cFg, dtSingleLine)
		y += p(24)
		y += c.para("Açılmayan bir siteyi yaz: sağlayıcının DNS'i, sitenin adresi ve LocalDNS'in her yöntemi tek tek denenir, engelin türü bulunur. Sonuç Loglar'a da yazılır.", x, y, w, tf, cMut) + p(10)
		ew := w - p(96)
		c.round(x, y, ew, p(34), p(9), cEdit, cLine)
		g.placeEditIn(c, g.eSite, x+p(10), y+p(8), ew-p(20), p(20))
		lbl := "Test et"
		if g.siteBusy {
			lbl = "Test…"
		}
		c.button("site", lbl, x+ew+p(8), y, p(88), p(34), true, !g.siteBusy, g.runSiteTest)
		y += p(34)
		if g.siteMsg != "" {
			y += p(10)
			mc := cMut
			if !g.siteBusy {
				mc = cErr
			}
			y += c.para(g.siteMsg, x, y, w, tf, mc)
		}
		if r := g.site; r != nil && !g.siteBusy {
			y += p(12)
			vc := cWarn
			switch r.Kind {
			case "ok", "dns", "sni":
				vc = cAc
			case "dpi", "ip":
				vc = cErr
			}
			y += c.para(r.Verdict, x, y, w, g.ui(13, true), vc) + p(6)
			row := func(k, v string, col uint32) {
				c.line(x, y, x+w, y, cLine, 1)
				c.text(k, x, y+p(5), w, p(18), g.ui(12, false), cMut, dtSingleLine)
				vh := c.measure(v, w-p(130), g.ui(12, true))
				c.text(v, x+p(130), y+p(5), w-p(130), vh+2, g.ui(12, true), col, dtRight|dtWordBreak)
				if vh < p(18) {
					vh = p(18)
				}
				y += vh + p(10)
			}
			isp := "bulunamadı"
			if len(r.ISPServers) > 0 {
				switch {
				case !r.ISPAnswered:
					isp = "cevap vermedi"
				case len(r.ISP) > 0:
					isp = strings.Join(r.ISP, ", ")
				default:
					isp = "adres yok"
				}
			}
			ic := cFg
			if r.DNSBlocked {
				ic = cErr
			}
			row("Sağlayıcının DNS'i", isp, ic)
			row("Güvenli DNS", orStr(strings.Join(r.DoH, ", "), "adres yok"), cFg)
			okc := func(ok bool) uint32 {
				if ok {
					return cAc
				}
				return cErr
			}
			if r.TCP != "" {
				row("Siteye bağlantı", r.TCP, okc(r.TCPOK))
			}
			for _, st := range r.Strats {
				row(st.Name, fmt.Sprintf("%s · %d ms", st.Res, st.Ms), okc(st.OK))
			}
			if r.Direct != "" {
				row("Yöntemsiz (doğrudan)", r.Direct, okc(r.DirectOK))
			}
		}
		return y - y0
	}) + p(12)

	// Onarım
	y += g.card(c, y, func(c *canvas, x, y, w int32) int32 {
		y0 := y
		c.text("Onarım", x, y, w, p(20), hf, cFg, dtSingleLine)
		y += p(24)
		y += c.para("Program çökerse ya da internet gitmişse DNS ve proxy ayarını eski hâline döndürür.", x, y, w, tf, cMut) + p(10)
		lbl := "DNS'i onar"
		if g.fixBusy {
			lbl = "Onarılıyor…"
		}
		c.button("fix", lbl, x, y, w, p(36), false, !g.fixBusy, func() {
			g.fixBusy = true
			go func() { eng.Repair(); g.do(func() { g.fixBusy = false }) }()
		})
		y += p(36)
		return y - y0
	}) + p(12)
	return y - start
}

// placeEditIn: yalnızca gerçek çizim geçişinde (ölçüm geçişinde değil) yazı kutusunu yerleştirir
func (g *gui) placeEditIn(c *canvas, e uintptr, x, y, w, h int32) {
	if c.hits != &g.phits {
		return
	}
	var cr rect
	pGetClientRect.Call(g.page, uintptr(unsafe.Pointer(&cr)))
	g.placeEdit(e, rect{x, y, x + w, y + h}, y+h > 0 && y < cr.B)
}

func contains(l []string, s string) bool {
	for _, x := range l {
		if x == s {
			return true
		}
	}
	return false
}

func (g *gui) toggleDNS(id string) {
	d := g.s.DNS
	var ids []string
	if contains(d.Selected, id) {
		for _, x := range d.Selected {
			if x != id {
				ids = append(ids, x)
			}
		}
	} else {
		ids = append(append(ids, d.Selected...), id)
	}
	if len(ids) == 0 && d.Custom == "" {
		msgBox("En az bir DNS sunucusu seçili kalmalı.", false)
		return
	}
	if err := applyDNS(ids, d.Custom); err != nil {
		msgBox(err.Error(), true)
	}
	g.refresh()
}

func (g *gui) saveDoH() {
	if err := applyDNS(g.s.DNS.Selected, editText(g.eDoH)); err != nil {
		msgBox(err.Error(), true)
		return
	}
	g.refresh()
	setText(g.eDoH, g.s.DNS.Custom)
	pSetFocus.Call(g.page)
}

func (g *gui) runSiteTest() {
	if g.siteBusy {
		return
	}
	h, err := normalizeHost(editText(g.eSite))
	if err != nil {
		g.site, g.siteMsg = nil, err.Error()
		return
	}
	if !siteTestMu.TryLock() {
		g.siteMsg = "Başka bir test sürüyor, bitmesini bekle."
		return
	}
	g.siteBusy, g.site, g.siteMsg = true, nil, "Test ediliyor… (en fazla 20 saniye)"
	go func() {
		r := siteTest(h)
		siteTestMu.Unlock()
		g.do(func() { g.site, g.siteBusy, g.siteMsg = &r, false, "" })
	}()
}

func (g *gui) install(v string) {
	if !askYesNo("LocalDNS " + v + " indirilip kurulacak. Program kısa bir süre kapanıp bu sürümle yeniden açılır; bağlıysa yeniden bağlanır. Devam edilsin mi?") {
		return
	}
	if err := startUpdate(v); err != nil {
		msgBox(err.Error(), true)
		return
	}
	g.upd = checkUpdate(false)
	g.setPoll(250)
}

func (g *gui) paintLogs(c *canvas, cr rect) {
	p, s := g.px, g.s
	x, w := p(16), p(348)
	y := p(4)
	bw := (w - p(16)) / 3
	for i, it := range []struct {
		n int64
		l string
	}{{s.Total, "DNS sorgusu"}, {s.Tunnels, "tünel"}, {s.Failures + s.Errors, "hata"}} {
		bx := x + int32(i)*(bw+p(8))
		c.round(bx, y, bw, p(56), p(12), cCard, cLine)
		c.text(fmt.Sprint(it.n), bx+p(12), y+p(8), bw-p(20), p(24), g.ui(18, true), cFg, dtSingleLine)
		c.text(it.l, bx+p(12), y+p(32), bw-p(20), p(18), g.ui(12, false), cMut, dtSingleLine)
	}
	y += p(68)
	lh := cr.B - y - p(14)
	c.round(x, y, w, lh, p(12), cCard, cLine)
	g.placeEdit(g.eLog, rect{x + p(2), y + p(8), x + w - p(2), y + lh - p(8)}, true)
	txt := strings.Join(s.Log, "\r\n")
	if txt != g.lastLog {
		// kullanıcı yukarı kaydırmadıysa en alta in
		si := struct {
			Size, Mask    uint32
			Min, Max      int32
			Page          uint32
			Pos, TrackPos int32
		}{Mask: 0x17 /*SIF_ALL*/}
		si.Size = uint32(unsafe.Sizeof(si))
		pGetScrollInfo.Call(g.eLog, 1 /*SB_VERT*/, uintptr(unsafe.Pointer(&si)))
		atBottom := g.lastLog == "" || si.Max <= 0 || si.Pos+int32(si.Page) >= si.Max-1
		g.lastLog = txt
		setText(g.eLog, txt)
		if atBottom {
			pSendMessageW.Call(g.eLog, emLineScroll, 0, 1<<20)
		} else {
			pSendMessageW.Call(g.eLog, emLineScroll, 0, uintptr(si.Pos))
		}
	}
}

func askYesNo(text string) bool {
	t, _ := windows.UTF16PtrFromString(text)
	c, _ := windows.UTF16PtrFromString("LocalDNS")
	var owner uintptr
	if theGUI != nil {
		owner = theGUI.hwnd
	}
	r, _, _ := pMessageBoxW.Call(owner, uintptr(unsafe.Pointer(t)), uintptr(unsafe.Pointer(c)), 0x4|0x20 /*MB_YESNO|MB_ICONQUESTION*/)
	return r == 6 // IDYES
}
